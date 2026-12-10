package ai

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"logbook/internal/platform"
)

const (
	// nvidiaSMIProbeTimeout leaves room for Windows Optimus laptop GPUs to wake
	// from D3cold on the first query; machines without nvidia-smi fail fast on
	// binary lookup.
	nvidiaSMIProbeTimeout = 10 * time.Second
)

var errNoGPU = errors.New("no gpu vram reported")

var (
	readSystemRAMGB  = defaultReadRAMGB
	readNvidiaVRAMGB = defaultReadVRAMGB
	defaultVRAMCache vramCache
)

type vramCall struct {
	done chan struct{}
	vram float64
	err  error
}

// vramCache coalesces concurrent nvidia-smi probes and caches definitive
// outcomes (a detected GPU or a missing binary) for the process lifetime,
// while letting transient failures like a cold wake-up timeout retry.
type vramCache struct {
	mu       sync.Mutex
	settled  bool
	vram     float64
	err      error
	inFlight *vramCall
}

func (c *vramCache) get(probe func() (float64, error)) (float64, error) {
	c.mu.Lock()
	if c.settled {
		vram, err := c.vram, c.err
		c.mu.Unlock()
		return vram, err
	}
	if call := c.inFlight; call != nil {
		c.mu.Unlock()
		<-call.done
		return call.vram, call.err
	}
	call := &vramCall{done: make(chan struct{})}
	c.inFlight = call
	c.mu.Unlock()

	vram, err := probe()

	c.mu.Lock()
	call.vram, call.err = vram, err
	if (err == nil && vram > 0) || errors.Is(err, exec.ErrNotFound) {
		c.settled = true
		c.vram, c.err = vram, err
	}
	c.inFlight = nil
	close(call.done)
	c.mu.Unlock()
	return vram, err
}

type hardwareProbe struct {
	readRAMGB  func() (float64, error)
	readVRAMGB func() (float64, error)
}

// ProbeHardware reads host RAM and NVIDIA VRAM. Missing GPU tools mean CPU-only.
func ProbeHardware() Hardware {
	return probeHardware(hardwareProbe{
		readRAMGB:  readSystemRAMGB,
		readVRAMGB: readNvidiaVRAMGB,
	})
}

// RecommendForHost probes this machine and returns a compatible recommendation.
func RecommendForHost() Recommendation {
	return Recommend(ProbeHardware())
}

func probeHardware(p hardwareProbe) Hardware {
	var h Hardware
	if p.readRAMGB != nil {
		if ram, err := p.readRAMGB(); err == nil && ram > 0 {
			h.RAMGB = ram
		}
	}
	if p.readVRAMGB != nil {
		if vram, err := p.readVRAMGB(); err == nil && vram > 0 {
			h.VRAMGB = vram
		}
	}
	return h
}

func defaultReadVRAMGB() (float64, error) {
	return defaultVRAMCache.get(runNvidiaSMI)
}

func runNvidiaSMI() (float64, error) {
	bin, err := resolveNvidiaSMIPath()
	if err != nil {
		return 0, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), nvidiaSMIProbeTimeout)
	defer cancel()
	cmd := platform.BackgroundCommandContext(ctx, bin, "--query-gpu=memory.total", "--format=csv,noheader,nounits")
	out, err := cmd.Output()
	if err != nil {
		return 0, errNoGPU
	}
	return parseNvidiaSMITotalGB(string(out))
}

func resolveNvidiaSMIPath() (string, error) {
	if path, err := exec.LookPath("nvidia-smi"); err == nil {
		return path, nil
	}
	if runtime.GOOS != "windows" {
		return "", exec.ErrNotFound
	}
	for _, candidate := range windowsNvidiaSMICandidates() {
		if info, err := os.Stat(candidate); err == nil && info.Mode().IsRegular() {
			return candidate, nil
		}
	}
	return "", exec.ErrNotFound
}

func windowsNvidiaSMICandidates() []string {
	var candidates []string
	if root := strings.TrimSpace(os.Getenv("SystemRoot")); root != "" {
		candidates = append(candidates, filepath.Join(root, "System32", "nvidia-smi.exe"))
	}
	if progFiles := strings.TrimSpace(os.Getenv("ProgramFiles")); progFiles != "" {
		candidates = append(candidates, filepath.Join(progFiles, "NVIDIA Corporation", "NVSMI", "nvidia-smi.exe"))
	}
	return candidates
}

func ramBytesToGB(n uint64) float64 {
	return float64(n) / (1024 * 1024 * 1024)
}

func parseMeminfoTotalGB(data []byte) (float64, error) {
	for _, line := range bytes.Split(data, []byte("\n")) {
		if !bytes.HasPrefix(line, []byte("MemTotal:")) {
			continue
		}
		fields := bytes.Fields(line)
		if len(fields) < 2 {
			break
		}
		kb, err := strconv.ParseFloat(string(fields[1]), 64)
		if err != nil {
			return 0, err
		}
		return kb / 1024 / 1024, nil
	}
	return 0, errors.New("meminfo missing MemTotal")
}

func parseNvidiaSMITotalGB(out string) (float64, error) {
	fields := strings.FieldsFunc(out, func(r rune) bool {
		return r == ',' || r == '\n' || r == '\r' || r == '\t' || r == ' '
	})
	var maxMiB float64
	found := false
	for _, field := range fields {
		field = strings.TrimSuffix(strings.TrimSpace(field), "MiB")
		n, err := strconv.ParseFloat(field, 64)
		if err != nil || n <= 0 {
			continue
		}
		found = true
		if n > maxMiB {
			maxMiB = n
		}
	}
	if !found {
		return 0, errNoGPU
	}
	return maxMiB / 1024, nil
}
