package ai

import (
	"bytes"
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"logbook/internal/platform"
)

var errNoGPU = errors.New("no gpu vram reported")

var (
	readSystemRAMGB  = defaultReadRAMGB
	readNvidiaVRAMGB = defaultReadVRAMGB
)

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
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	cmd := platform.BackgroundCommandContext(ctx, "nvidia-smi", "--query-gpu=memory.total", "--format=csv,noheader,nounits")
	out, err := cmd.Output()
	if err != nil {
		return 0, errNoGPU
	}
	return parseNvidiaSMITotalGB(string(out))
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
