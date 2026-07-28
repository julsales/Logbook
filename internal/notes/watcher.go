package notes

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
)

type WatcherEvent struct {
	WorkspacePath string
	RelativePath  string
	Status        string
}

type EventEmitter func(event string, payload any)

type Watcher struct {
	service       *Service
	emit          EventEmitter
	logger        *slog.Logger
	lifecycle     sync.Mutex
	mu            sync.Mutex
	cancel        context.CancelFunc
	done          chan struct{}
	workers       sync.WaitGroup
	filesDir      string
	wsPath        string
	periodicEvery time.Duration
}

func NewWatcher(service *Service, emit EventEmitter, logger *slog.Logger) *Watcher {
	if logger == nil {
		logger = slog.Default()
	}
	return &Watcher{service: service, emit: emit, logger: logger, periodicEvery: 30 * time.Second}
}

func (w *Watcher) Start(filesDir string, workspacePath string) error {
	w.lifecycle.Lock()
	defer w.lifecycle.Unlock()
	w.stop()

	ctx, cancel := context.WithCancel(context.Background())
	w.mu.Lock()
	w.cancel = cancel
	w.done = make(chan struct{})
	w.filesDir = filesDir
	w.wsPath = workspacePath
	w.mu.Unlock()

	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		w.mu.Lock()
		close(w.done)
		w.cancel = nil
		w.done = nil
		w.mu.Unlock()
		return err
	}
	if err := addWatchTree(watcher, filesDir); err != nil {
		_ = watcher.Close()
		w.mu.Lock()
		close(w.done)
		w.cancel = nil
		w.done = nil
		w.mu.Unlock()
		return err
	}

	w.workers.Add(3)
	go func() {
		defer w.workers.Done()
		w.loop(ctx, watcher)
	}()
	go func() {
		defer w.workers.Done()
		w.periodic(ctx)
	}()
	go func() {
		defer w.workers.Done()
		// Initial async reconciliation.
		if _, err := w.service.ReconcileAll(); err != nil {
			w.logger.Warn("initial reconciliation failed", "error", err.Error())
		}
	}()
	return nil
}

func (w *Watcher) Stop() {
	w.lifecycle.Lock()
	defer w.lifecycle.Unlock()
	w.stop()
}

func (w *Watcher) stop() {
	w.mu.Lock()
	cancel := w.cancel
	done := w.done
	w.mu.Unlock()
	if cancel == nil {
		return
	}
	cancel()
	<-done
	w.workers.Wait()
	w.mu.Lock()
	w.cancel = nil
	w.done = nil
	w.mu.Unlock()
}

func (w *Watcher) loop(ctx context.Context, watcher *fsnotify.Watcher) {
	defer close(w.done)
	defer watcher.Close()

	pending := map[string]time.Time{}
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case err, ok := <-watcher.Errors:
			if !ok {
				return
			}
			w.logger.Warn("watcher error", "error", err.Error())
		case event, ok := <-watcher.Events:
			if !ok {
				return
			}
			rel, err := filepath.Rel(w.filesDir, event.Name)
			if err != nil {
				continue
			}
			rel = filepath.ToSlash(rel)
			if rel == ".logbook" || strings.HasPrefix(rel, ".logbook/") {
				continue
			}
			if event.Has(fsnotify.Create) {
				if info, err := os.Stat(event.Name); err == nil && info.IsDir() {
					_ = addWatchTree(watcher, event.Name)
				}
			}
			if !strings.HasSuffix(strings.ToLower(rel), ".md") {
				continue
			}
			pending[rel] = time.Now()
		case <-ticker.C:
			now := time.Now()
			ready := make([]string, 0, len(pending))
			for rel, at := range pending {
				if now.Sub(at) < 200*time.Millisecond {
					continue
				}
				delete(pending, rel)
				ready = append(ready, rel)
			}
			if len(ready) > 0 {
				w.reconcileBatch(ready)
			}
		}
	}
}

func (w *Watcher) periodic(ctx context.Context) {
	ticker := time.NewTicker(w.periodicEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.reconcileBatch(nil)
		}
	}
}

func (w *Watcher) reconcileBatch(relativePaths []string) {
	result, err := w.service.ReconcileAll()
	if err != nil {
		w.logger.Warn("reconciliation failed", "error", err.Error())
		return
	}
	if w.emit != nil {
		for _, rel := range relativePaths {
			w.emit("reconcile:progress", WatcherEvent{
				WorkspacePath: filepath.Base(w.wsPath),
				RelativePath:  rel,
				Status:        "updated",
			})
		}
		w.emit("reconcile:done", result)
	}
}

func addWatchTree(watcher *fsnotify.Watcher, root string) error {
	return filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			return nil
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr == nil {
			relSlash := filepath.ToSlash(rel)
			if relSlash == ".logbook" || strings.HasPrefix(relSlash, ".logbook/") {
				return filepath.SkipDir
			}
		}
		return watcher.Add(path)
	})
}
