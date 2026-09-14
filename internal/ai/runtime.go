package ai

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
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

// NewDefaultRuntime binds loopback Ollama, the bundled binary when present,
// otherwise PATH, and still allows HTTP reuse when no binary is installed.
func NewDefaultRuntime(appDataRoot string, logger *slog.Logger) *Runtime {
	modelsDir := ""
	if appDataRoot != "" {
		modelsDir = DefaultModelsDir(appDataRoot)
	}
	return NewRuntime(RuntimeConfig{
		BinPath:   DiscoverOllamaBin(appDataRoot),
		Host:      DefaultHost,
		ModelsDir: modelsDir,
	}, logger)
}

func (r *Runtime) Start(ctx context.Context) error {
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

		err := r.startOnce(ctx)

		r.mu.Lock()
		r.startWait = nil
		close(wait)
		r.mu.Unlock()
		return err
	}
}

func (r *Runtime) startOnce(ctx context.Context) error {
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
		return nil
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

func netSplitHostPort(host string) (string, string, error) {
	hostname, port, err := net.SplitHostPort(host)
	if err != nil {
		return "", "", fmt.Errorf("invalid ollama host %q: %w", host, err)
	}
	return hostname, port, nil
}
