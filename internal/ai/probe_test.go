package ai

import (
	"context"
	"errors"
	"os/exec"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestNvidiaSMIProbeTimeoutAllowsColdGPUWakeup(t *testing.T) {
	t.Parallel()

	if nvidiaSMIProbeTimeout < 8*time.Second {
		t.Fatalf("nvidiaSMIProbeTimeout = %v, want at least 8s for laptop GPU wake-up", nvidiaSMIProbeTimeout)
	}
}

func TestVRAMCacheCoalescesConcurrentProbesAndCachesDetectedGPU(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32
	started := make(chan struct{})
	release := make(chan struct{})
	var cache vramCache
	probe := func() (float64, error) {
		if calls.Add(1) == 1 {
			close(started)
			<-release
		}
		return 6.0, nil
	}

	const callers = 4
	results := make([]float64, callers)
	var wg sync.WaitGroup
	wg.Add(callers)
	for i := range callers {
		go func(idx int) {
			defer wg.Done()
			vram, err := cache.get(probe)
			if err != nil {
				t.Errorf("caller %d error = %v", idx, err)
				return
			}
			results[idx] = vram
		}(i)
	}

	<-started
	time.Sleep(15 * time.Millisecond)
	close(release)
	wg.Wait()

	for i, got := range results {
		if got != 6.0 {
			t.Fatalf("caller %d VRAM = %v, want 6.0", i, got)
		}
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("concurrent probes ran %d times, want 1", got)
	}

	// Subsequent call hits the cache without probing again.
	vram, err := cache.get(probe)
	if err != nil || vram != 6.0 {
		t.Fatalf("cached get() = (%v, %v), want (6.0, nil)", vram, err)
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("probe ran %d times after caching, want 1", got)
	}
}

func TestVRAMCacheRetriesAfterTransientFailure(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32
	var cache vramCache
	probe := func() (float64, error) {
		if calls.Add(1) == 1 {
			return 0, context.DeadlineExceeded
		}
		return 6.0, nil
	}

	if vram, err := cache.get(probe); err == nil || vram != 0 {
		t.Fatalf("first get() = (%v, %v), want transient failure", vram, err)
	}
	vram, err := cache.get(probe)
	if err != nil || vram != 6.0 {
		t.Fatalf("retry get() = (%v, %v), want (6.0, nil)", vram, err)
	}
	if got := calls.Load(); got != 2 {
		t.Fatalf("probe ran %d times, want 2", got)
	}
}

func TestVRAMCacheCachesMissingBinary(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32
	var cache vramCache
	probe := func() (float64, error) {
		calls.Add(1)
		return 0, exec.ErrNotFound
	}

	for i := range 3 {
		vram, err := cache.get(probe)
		if !errors.Is(err, exec.ErrNotFound) || vram != 0 {
			t.Fatalf("call %d = (%v, %v), want (0, exec.ErrNotFound)", i, vram, err)
		}
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("missing binary probed %d times, want 1", got)
	}
}
