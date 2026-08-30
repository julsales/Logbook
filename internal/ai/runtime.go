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

	mu              sync.Mutex
	process         ProcessHandle
	ready           bool
	generation      uint64
	activeShutdowns int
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

func (r *Runtime) Start(ctx context.Context) error {
	r.mu.Lock()
	if r.ready {
		r.mu.Unlock()
		return nil
	}
	if r.activeShutdowns > 0 {
		r.mu.Unlock()
		return fmt.Errorf("%w: runtime is shutting down", ErrNotReady)
	}
	generation := r.generation
	r.mu.Unlock()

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
	if r.activeShutdowns > 0 || r.generation != generation {
		r.mu.Unlock()
		_ = process.Shutdown(context.Background())
		return fmt.Errorf("%w: runtime shut down during start", ErrNotReady)
	}
	if r.process != nil {
		r.mu.Unlock()
		_ = process.Shutdown(context.Background())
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
	if r.activeShutdowns > 0 || r.generation != generation || r.process != process {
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

func (r *Runtime) Shutdown(ctx context.Context) error {
	r.mu.Lock()
	r.generation++
	r.activeShutdowns++
	process := r.process
	r.process = nil
	r.ready = false
	r.mu.Unlock()

	defer func() {
		r.mu.Lock()
		r.activeShutdowns--
		r.mu.Unlock()
		r.logger.Info("ollama runtime stopped")
	}()

	if process == nil {
		return nil
	}
	return process.Shutdown(ctx)
}

func netSplitHostPort(host string) (string, string, error) {
	hostname, port, err := net.SplitHostPort(host)
	if err != nil {
		return "", "", fmt.Errorf("invalid ollama host %q: %w", host, err)
	}
	return hostname, port, nil
}
