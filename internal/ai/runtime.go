package ai

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// ServeFunc spawns the Ollama child process. Tests inject a fake implementation.
type ServeFunc func(ctx context.Context, rt *Runtime) (ProcessHandle, error)

// RuntimeConfig configures the embedded Ollama lifecycle.
type RuntimeConfig struct {
	BinPath    string
	Host       string
	ModelsDir  string
	HTTPClient *http.Client

	// HealthCheckURL overrides the derived http://127.0.0.1:<port>/api/tags URL (tests).
	HealthCheckURL string

	// Serve overrides process spawn (tests).
	Serve ServeFunc

	// AppDataRoot is the user-scoped directory that owns the bundled Ollama
	// binary. First model pull downloads the official engine here when missing.
	AppDataRoot string

	// EnsureBinary downloads the official Ollama engine (tests inject a stub).
	EnsureBinary EnsureBinaryFunc

	// InstallURL / InstallSHA256 / InstallHTTPClient override the pinned GitHub
	// release in tests that exercise the real extractor without the network.
	InstallURL        string
	InstallSHA256     string
	InstallHTTPClient *http.Client

	HealthPollInterval time.Duration
	HealthTimeout      time.Duration
}

// Runtime manages an embedded Ollama child process.
type Runtime struct {
	cfg    RuntimeConfig
	logger *slog.Logger

	mu        sync.Mutex
	process   ProcessHandle
	ready     bool
	startWait chan struct{}
	// version is the result of checking a reused system Ollama.
	version OllamaVersionStatus
	// onOutdated hears about an outdated system Ollama once per version,
	// whichever start (app startup or a model download) found it.
	onOutdated func(OllamaVersionStatus)
	announced  string
}

func NewRuntime(cfg RuntimeConfig, logger *slog.Logger) *Runtime {
	if logger == nil {
		logger = slog.Default()
	}
	if cfg.Host == "" {
		cfg.Host = DefaultHost
	}
	return &Runtime{
		cfg:    cfg,
		logger: logger,
	}
}

// NewDefaultRuntime binds loopback Ollama and the bundled binary when present.
// HTTP reuse still works when no bundled binary is installed.
func NewDefaultRuntime(appDataRoot string, logger *slog.Logger) *Runtime {
	modelsDir := ""
	if appDataRoot != "" {
		modelsDir = DefaultModelsDir(appDataRoot)
	}
	return NewRuntime(RuntimeConfig{
		BinPath:     DiscoverOllamaBin(appDataRoot),
		Host:        DefaultHost,
		ModelsDir:   modelsDir,
		AppDataRoot: appDataRoot,
	}, logger)
}

func (r *Runtime) Start(ctx context.Context) error {
	return r.start(ctx, false, nil)
}

// StartForPull starts Ollama for a model download, installing the official
// engine into app-data when the bundled binary is missing.
func (r *Runtime) StartForPull(ctx context.Context, onProgress func(InstallProgress)) error {
	return r.start(ctx, true, onProgress)
}

func (r *Runtime) start(ctx context.Context, install bool, onProgress func(InstallProgress)) error {
	for {
		r.mu.Lock()
		if r.ready {
			r.mu.Unlock()
			return nil
		}
		if wait := r.startWait; wait != nil {
			r.mu.Unlock()
			select {
			case <-ctx.Done():
				return fmt.Errorf("%w: %w", ErrNotReady, ctx.Err())
			case <-wait:
			}
			continue
		}
		wait := make(chan struct{})
		r.startWait = wait
		r.mu.Unlock()

		err := r.startOnce(ctx, install, onProgress)

		r.mu.Lock()
		r.startWait = nil
		close(wait)
		r.mu.Unlock()
		return err
	}
}

func (r *Runtime) startOnce(ctx context.Context, install bool, onProgress func(InstallProgress)) error {
	host := r.cfg.Host
	if host == "" {
		host = DefaultHost
	}
	if err := validateHost(host); err != nil {
		r.logger.Warn("ollama runtime start rejected", "reason", "invalid host")
		return err
	}

	healthURL, err := healthCheckURL(host, r.cfg.HealthCheckURL)
	if err != nil {
		r.logger.Warn("ollama runtime start rejected", "reason", "invalid health url")
		return err
	}

	if probeExistingOllama(ctx, r.cfg.HTTPClient, healthURL) {
		r.mu.Lock()
		r.ready = true
		r.mu.Unlock()
		r.logger.Info("ollama runtime ready", "host", host)
		// Reused, not started by the app: tell the user when it is too old
		// instead of silently switching to the bundled Ollama.
		r.checkSystemVersion(ctx, healthURL)
		return nil
	}

	if err := r.ensureBinaryForServe(ctx, install, onProgress); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("%w: %w", ErrNotReady, err)
	}

	serve := r.cfg.Serve
	if serve == nil {
		serve = defaultServe
	}

	process, err := serve(ctx, r)
	if err != nil {
		r.logger.Error("ollama runtime spawn failed", "err", err)
		return fmt.Errorf("%w: spawn failed: %w", ErrNotReady, err)
	}

	r.mu.Lock()
	if r.process != nil {
		existing := r.process
		r.mu.Unlock()
		_ = process.Shutdown(context.Background())
		_ = existing
		return fmt.Errorf("%w: runtime already starting", ErrNotReady)
	}
	r.process = process
	r.mu.Unlock()

	if err := waitForOllamaHealth(ctx, r.cfg.HTTPClient, healthURL, r.cfg.HealthPollInterval, r.cfg.HealthTimeout); err != nil {
		r.mu.Lock()
		if r.process == process {
			toStop := r.process
			r.process = nil
			r.mu.Unlock()
			_ = toStop.Shutdown(context.Background())
		} else {
			r.mu.Unlock()
		}
		r.logger.Error("ollama runtime health check failed", "err", err)
		return fmt.Errorf("%w: %w", ErrNotReady, err)
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if r.process != process {
		return fmt.Errorf("%w: runtime shut down during health check", ErrNotReady)
	}
	r.ready = true
	r.logger.Info("ollama runtime ready", "host", host)
	return nil
}

func (r *Runtime) Ready() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.ready
}

// NewPuller returns a puller bound to this runtime's host and binary.
func (r *Runtime) NewPuller() *Puller {
	if r == nil {
		return &Puller{Host: DefaultHost}
	}
	host := r.cfg.Host
	if host == "" {
		host = DefaultHost
	}
	return &Puller{
		BinPath:    r.cfg.BinPath,
		Host:       host,
		HTTPClient: r.cfg.HTTPClient,
		TagsURL:    r.cfg.HealthCheckURL,
		Logger:     r.logger,
	}
}

func (r *Runtime) Shutdown(ctx context.Context) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if !r.ready && r.process == nil {
		return nil
	}

	var err error
	if r.process != nil {
		err = r.process.Shutdown(ctx)
	}
	r.process = nil
	r.ready = false
	r.logger.Info("ollama runtime stopped")
	return err
}

func (r *Runtime) ensureBinaryForServe(ctx context.Context, install bool, onProgress func(InstallProgress)) error {
	if strings.TrimSpace(r.cfg.BinPath) != "" && regularFileExists(r.cfg.BinPath) {
		return nil
	}
	if !install {
		return nil
	}

	ensure := r.cfg.EnsureBinary
	if ensure == nil {
		if r.cfg.Serve != nil {
			return nil
		}
		ensure = r.defaultEnsureBinary
	}

	appData := strings.TrimSpace(r.cfg.AppDataRoot)
	if appData == "" {
		root, err := managedAppData()
		if err != nil {
			r.logger.Warn("ollama engine install skipped", "reason", "app-data unavailable")
			return fmt.Errorf("%w: %w", ErrNotReady, err)
		}
		appData = root
	}

	bin, err := ensure(ctx, appData, onProgress)
	if err != nil {
		r.logger.Error("ollama engine install failed")
		return fmt.Errorf("%w: %w", ErrNotReady, err)
	}
	r.cfg.BinPath = bin
	return nil
}

func (r *Runtime) defaultEnsureBinary(ctx context.Context, appData string, onProgress func(InstallProgress)) (string, error) {
	return EnsureOllamaBinary(ctx, appData, InstallOptions{
		URL:        r.cfg.InstallURL,
		SHA256:     r.cfg.InstallSHA256,
		HTTPClient: r.cfg.InstallHTTPClient,
		IncludeGPU: ProbeHardware().VRAMGB >= 1,
	}, onProgress)
}

func netSplitHostPort(host string) (string, string, error) {
	hostname, port, err := net.SplitHostPort(host)
	if err != nil {
		return "", "", fmt.Errorf("invalid ollama host %q: %w", host, err)
	}
	return hostname, port, nil
}
