package ai

import (
	"slices"
	"strings"
	"testing"
)

func TestRecommend_prefersStrongestToolCallingAmongFits(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		hw       Hardware
		wantChat string
	}{
		{name: "4gb vram picks qwen2.5 3b", hw: Hardware{VRAMGB: 4, RAMGB: 16}, wantChat: "qwen2.5:3b"},
		{name: "6gb vram picks qwen3 4b", hw: Hardware{VRAMGB: 6, RAMGB: 16}, wantChat: "qwen3:4b"},
		{name: "6141 MiB laptop gpu picks qwen3 4b", hw: Hardware{VRAMGB: 6141.0 / 1024, RAMGB: 16}, wantChat: "qwen3:4b"},
		{name: "8gb vram picks qwen3 8b not mistral", hw: Hardware{VRAMGB: 8, RAMGB: 16}, wantChat: "qwen3:8b"},
		{name: "12gb vram picks qwen3 14b", hw: Hardware{VRAMGB: 12, RAMGB: 32}, wantChat: "qwen3:14b"},
		{name: "24gb vram picks qwen3 30b", hw: Hardware{VRAMGB: 24, RAMGB: 64}, wantChat: "qwen3:30b"},
		{name: "cpu 8gb ram picks qwen2.5 3b", hw: Hardware{VRAMGB: 0, RAMGB: 8}, wantChat: "qwen2.5:3b"},
		{name: "cpu 16gb ram picks qwen3 8b", hw: Hardware{VRAMGB: 0, RAMGB: 16}, wantChat: "qwen3:8b"},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rec := Recommend(tt.hw)
			if rec.ChatModel != tt.wantChat {
				t.Fatalf("ChatModel = %q, want %q (compatible=%v)", rec.ChatModel, tt.wantChat, rec.Compatible)
			}
			if rec.EmbedModel != EmbedModel {
				t.Fatalf("EmbedModel = %q, want %q", rec.EmbedModel, EmbedModel)
			}
			if !slices.Contains(rec.Compatible, rec.ChatModel) {
				t.Fatalf("Compatible %v must include ChatModel %q", rec.Compatible, rec.ChatModel)
			}
			if slices.Contains(rec.AlternateChat, rec.ChatModel) {
				t.Fatalf("AlternateChat must not repeat ChatModel %q", rec.ChatModel)
			}
		})
	}
}

func TestRecommend_compatibleOnlyModelsThatFit(t *testing.T) {
	t.Parallel()

	cases := []Hardware{
		{VRAMGB: 0, RAMGB: 8},
		{VRAMGB: 0, RAMGB: 16},
		{VRAMGB: 4, RAMGB: 16},
		{VRAMGB: 6, RAMGB: 16},
		{VRAMGB: 8, RAMGB: 16},
		{VRAMGB: 12, RAMGB: 32},
		{VRAMGB: 24, RAMGB: 64},
	}

	catalog := ChatCatalog()
	for _, hw := range cases {
		hw := hw
		rec := Recommend(hw)
		budget := memoryBudgetGB(hw)
		seen := map[string]struct{}{}
		for _, id := range rec.Compatible {
			seen[id] = struct{}{}
			entry, ok := catalogEntry(id)
			if !ok {
				t.Fatalf("Compatible includes unknown id %q", id)
			}
			if estimatedLoadGB(entry) > budget {
				t.Fatalf("hardware %+v: %q load %.2fGB exceeds budget %.2fGB", hw, id, estimatedLoadGB(entry), budget)
			}
		}
		for _, entry := range catalog {
			load := estimatedLoadGB(entry)
			_, included := seen[entry.ID]
			if load <= budget && !included {
				t.Fatalf("hardware %+v: %q fits (%.2f <= %.2f) but missing from Compatible %v", hw, entry.ID, load, budget, rec.Compatible)
			}
			if load > budget && included {
				t.Fatalf("hardware %+v: %q does not fit but is Compatible", hw, entry.ID)
			}
		}
	}
}

func TestRecommend_compatibleSortedByToolCallingThenSize(t *testing.T) {
	t.Parallel()

	rec := Recommend(Hardware{VRAMGB: 8, RAMGB: 16})
	if len(rec.Compatible) < 2 {
		t.Fatalf("Compatible too short: %v", rec.Compatible)
	}
	for i := 1; i < len(rec.Compatible); i++ {
		prev, _ := catalogEntry(rec.Compatible[i-1])
		next, _ := catalogEntry(rec.Compatible[i])
		if prev.ToolCalling < next.ToolCalling {
			t.Fatalf("Compatible not sorted by tool calling: %q (%d) before %q (%d)", prev.ID, prev.ToolCalling, next.ID, next.ToolCalling)
		}
		if prev.ToolCalling == next.ToolCalling && prev.WeightGB < next.WeightGB {
			t.Fatalf("equal tool calling should prefer larger weights: %q before %q", prev.ID, next.ID)
		}
	}
}

func TestRecommend_4gbExcludes7bAndLarger(t *testing.T) {
	t.Parallel()

	rec := Recommend(Hardware{VRAMGB: 4, RAMGB: 16})
	tooBig := []string{"qwen3:8b", "qwen3:14b", "qwen3:30b", "qwen2.5:7b", "llama3.1:8b", "mistral:7b"}
	for _, id := range tooBig {
		if slices.Contains(rec.Compatible, id) {
			t.Fatalf("4GB VRAM must not include %q, got %v", id, rec.Compatible)
		}
	}
}

func TestRecommend_6gbExcludesModelsWhose8kContextOverflowsVRAM(t *testing.T) {
	t.Parallel()

	rec := Recommend(Hardware{VRAMGB: 6, RAMGB: 16})
	for _, id := range []string{"qwen3:8b", "llama3.1:8b", "mistral:7b", "qwen2.5:7b"} {
		if slices.Contains(rec.Compatible, id) {
			t.Fatalf("6GB VRAM must not mark %q compatible (8k KV cache + overhead overflows 6GB), got %v", id, rec.Compatible)
		}
	}
}

func TestRecommend_nothingFitsFallsBackToSmallest(t *testing.T) {
	t.Parallel()

	rec := Recommend(Hardware{VRAMGB: 0, RAMGB: 1})
	smallest := smallestCatalogEntry()
	if rec.ChatModel != smallest.ID {
		t.Fatalf("ChatModel = %q, want smallest %q", rec.ChatModel, smallest.ID)
	}
	if rec.EmbedModel != EmbedModel {
		t.Fatalf("EmbedModel = %q, want %q", rec.EmbedModel, EmbedModel)
	}
}

func TestRecommend_embedAlwaysNomic(t *testing.T) {
	t.Parallel()

	cases := []Hardware{
		{VRAMGB: 0, RAMGB: 8},
		{VRAMGB: 4, RAMGB: 16},
		{VRAMGB: 8, RAMGB: 32},
		{VRAMGB: 24, RAMGB: 64},
	}
	for _, hw := range cases {
		if got := Recommend(hw).EmbedModel; got != "nomic-embed-text" {
			t.Fatalf("Recommend(%+v).EmbedModel = %q, want nomic-embed-text", hw, got)
		}
	}
}

func TestRAMBytesToGB(t *testing.T) {
	t.Parallel()

	got := ramBytesToGB(16 * 1024 * 1024 * 1024)
	if got != 16 {
		t.Fatalf("ramBytesToGB(16GiB) = %v, want 16", got)
	}
}

func TestParseMeminfoTotalGB(t *testing.T) {
	t.Parallel()

	const sample = "MemTotal:       16384000 kB\nMemFree:         1000000 kB\n"
	got, err := parseMeminfoTotalGB([]byte(sample))
	if err != nil {
		t.Fatalf("parseMeminfoTotalGB() error = %v", err)
	}
	if got < 15.5 || got > 16.1 {
		t.Fatalf("parseMeminfoTotalGB() = %v, want ~16", got)
	}
}

func TestParseNvidiaSMITotalGB(t *testing.T) {
	t.Parallel()

	got, err := parseNvidiaSMITotalGB("8192\n")
	if err != nil {
		t.Fatalf("parseNvidiaSMITotalGB() error = %v", err)
	}
	if got != 8 {
		t.Fatalf("parseNvidiaSMITotalGB() = %v, want 8", got)
	}

	got, err = parseNvidiaSMITotalGB("8192, 4096\n")
	if err != nil {
		t.Fatalf("multi-gpu parse error = %v", err)
	}
	if got != 8 {
		t.Fatalf("multi-gpu VRAM = %v, want max 8", got)
	}
}

func TestProbeHardware_usesInjectedRAMAndVRAM(t *testing.T) {
	t.Parallel()

	got := probeHardware(hardwareProbe{
		readRAMGB:  func() (float64, error) { return 32, nil },
		readVRAMGB: func() (float64, error) { return 12, nil },
	})
	if got.RAMGB != 32 || got.VRAMGB != 12 {
		t.Fatalf("probeHardware() = %+v, want VRAM 12 RAM 32", got)
	}

	cpu := probeHardware(hardwareProbe{
		readRAMGB:  func() (float64, error) { return 16, nil },
		readVRAMGB: func() (float64, error) { return 0, errNoGPU },
	})
	if cpu.VRAMGB != 0 {
		t.Fatalf("missing GPU should report VRAM 0, got %+v", cpu)
	}
	if cpu.RAMGB != 16 {
		t.Fatalf("RAMGB = %v, want 16", cpu.RAMGB)
	}
}

func TestRecommendForHost_returnsCatalogModel(t *testing.T) {
	prevRAM, prevVRAM := readSystemRAMGB, readNvidiaVRAMGB
	t.Cleanup(func() {
		readSystemRAMGB = prevRAM
		readNvidiaVRAMGB = prevVRAM
	})
	readSystemRAMGB = func() (float64, error) { return 16, nil }
	readNvidiaVRAMGB = func() (float64, error) { return 8, nil }

	rec := RecommendForHost()
	if rec.ChatModel != "qwen3:8b" {
		t.Fatalf("RecommendForHost().ChatModel = %q, want qwen3:8b", rec.ChatModel)
	}
	if err := ValidateModelID(rec.ChatModel); err != nil {
		t.Fatalf("recommended id must validate: %v", err)
	}
}

func TestCatalogIDsAreOfficialOllamaNames(t *testing.T) {
	t.Parallel()

	reject := []string{"://", ".gguf", "http", "https", "file:"}
	for _, entry := range ChatCatalog() {
		id := entry.ID
		if id == "" || strings.Contains(id, " ") {
			t.Fatalf("invalid catalog id %q", id)
		}
		for _, token := range reject {
			if strings.Contains(id, token) {
				t.Fatalf("catalog id %q contains rejected token %q", id, token)
			}
		}
		if entry.WeightGB <= 0 {
			t.Fatalf("%s weight must be positive", id)
		}
		if entry.ToolCalling <= 0 {
			t.Fatalf("%s tool-calling rank must be positive", id)
		}
	}
}

func TestProbeHardware_liveReturnsValidRecommendation(t *testing.T) {
	h := ProbeHardware()
	rec := Recommend(h)
	if rec.EmbedModel != EmbedModel {
		t.Fatalf("EmbedModel = %q, want %q", rec.EmbedModel, EmbedModel)
	}
	if err := ValidateModelID(rec.ChatModel); err != nil {
		t.Fatalf("live ChatModel %q: %v (hardware=%+v)", rec.ChatModel, err, h)
	}
	t.Logf("probed hardware=%+v chat=%s compatible=%v", h, rec.ChatModel, rec.Compatible)
}
