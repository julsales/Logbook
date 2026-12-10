package ai

import (
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// ContextSettingKey stores the chat context window; absent means Auto.
const ContextSettingKey = "ai.context"

const (
	// MinContextTokens is the smallest window requested: a general-chat prompt
	// with retrieved notes, history and a reply needs about this much.
	MinContextTokens = 8192
	// maxAutoContextTokens caps Auto. Larger windows reserve more memory for
	// little gain in a study chat; users can still pick 64k.
	maxAutoContextTokens = 32768
	// contextOverheadGB is left free next to the weights and the KV cache for
	// compute buffers and the embedding model.
	contextOverheadGB = 1.0
	// cpuMemoryShare is the part of system RAM Auto lets a CPU-only model use,
	// and cpuMaxContextTokens caps Auto there: prompt processing on CPU is slow.
	cpuMemoryShare      = 0.5
	cpuMaxContextTokens = 16384
)

// contextChoices are the windows offered in Settings, smallest first.
var contextChoices = []int{8192, 16384, 32768, 65536}

// modelContext is what a model supports and what its KV cache costs. KV bytes
// per token at Ollama's default f16 cache = 2 (K and V) x layers x KV heads x
// head size x 2 bytes, from each model's published configuration.
type modelContext struct {
	maxTokens       int
	kvBytesPerToken int
}

var modelContexts = map[string]modelContext{
	"qwen3:30b":   {maxTokens: 32768, kvBytesPerToken: 2 * 48 * 4 * 128 * 2},
	"qwen3:14b":   {maxTokens: 32768, kvBytesPerToken: 2 * 40 * 8 * 128 * 2},
	"qwen3:8b":    {maxTokens: 32768, kvBytesPerToken: 2 * 36 * 8 * 128 * 2},
	"qwen3:4b":    {maxTokens: 32768, kvBytesPerToken: 2 * 36 * 8 * 128 * 2},
	"qwen3:1.7b":  {maxTokens: 32768, kvBytesPerToken: 2 * 28 * 8 * 128 * 2},
	"qwen2.5:14b": {maxTokens: 32768, kvBytesPerToken: 2 * 48 * 8 * 128 * 2},
	"qwen2.5:7b":  {maxTokens: 32768, kvBytesPerToken: 2 * 28 * 4 * 128 * 2},
	"qwen2.5:3b":  {maxTokens: 32768, kvBytesPerToken: 2 * 36 * 2 * 128 * 2},
	"llama3.1:8b": {maxTokens: 131072, kvBytesPerToken: 2 * 32 * 8 * 128 * 2},
	"llama3.2:3b": {maxTokens: 131072, kvBytesPerToken: 2 * 28 * 8 * 128 * 2},
	// Gemma 4 E4B uses 18 shared KV layers and sliding-window attention on 35 of 42 layers,
	// leaving 4 global non-shared KV layers (2 KV heads x 512 dim x f16).
	"gemma4:e4b":  {maxTokens: 131072, kvBytesPerToken: 2 * 4 * 2 * 512 * 2},
	"gemma3:4b":   {maxTokens: 131072, kvBytesPerToken: 2 * 34 * 4 * 256 * 2},
	"mistral:7b":  {maxTokens: 32768, kvBytesPerToken: 2 * 32 * 8 * 128 * 2},
}

// AutoContextTokens picks the largest offered window, up to
// maxAutoContextTokens, whose KV cache fits next to the model in GPU memory,
// or in part of system RAM without a GPU. Unknown models and machines without
// a reading get MinContextTokens.
func AutoContextTokens(modelID string, hw Hardware) int {
	info, ok := modelContexts[modelID]
	entry, inCatalog := catalogEntry(modelID)
	if !ok || !inCatalog {
		return MinContextTokens
	}
	limit := maxAutoContextTokens
	freeGB := hw.VRAMGB - entry.WeightGB - contextOverheadGB
	if hw.VRAMGB <= 0 {
		limit = cpuMaxContextTokens
		freeGB = hw.RAMGB*cpuMemoryShare - entry.WeightGB - contextOverheadGB
	}
	best := MinContextTokens
	for _, tokens := range contextChoices {
		if tokens > limit || tokens > info.maxTokens {
			break
		}
		if float64(tokens*info.kvBytesPerToken)/(1<<30) <= freeGB {
			best = tokens
		}
	}
	return best
}

// ResolveContextTokens returns the window for a request: the user's choice,
// capped by what the model supports, or Auto when none is set.
func ResolveContextTokens(selected int, modelID string, hw Hardware) int {
	if selected <= 0 {
		return AutoContextTokens(modelID, hw)
	}
	if info, ok := modelContexts[modelID]; ok && selected > info.maxTokens {
		return info.maxTokens
	}
	return selected
}

func validContextChoice(tokens int) bool {
	for _, choice := range contextChoices {
		if choice == tokens {
			return true
		}
	}
	return false
}

// LoadContextChoice reads the stored window; 0 means Auto.
func LoadContextChoice(db *sql.DB) (int, error) {
	var raw string
	err := db.QueryRow(`SELECT value FROM settings WHERE key = ?`, ContextSettingKey).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("load AI context: %w", err)
	}
	tokens, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || !validContextChoice(tokens) {
		return 0, nil
	}
	return tokens, nil
}

// SaveContextChoice stores a window from contextChoices, or clears it (Auto)
// for 0.
func SaveContextChoice(db *sql.DB, tokens int) error {
	if tokens == 0 {
		_, err := db.Exec(`DELETE FROM settings WHERE key = ?`, ContextSettingKey)
		return err
	}
	if !validContextChoice(tokens) {
		return errors.New("unknown AI context size")
	}
	_, err := db.Exec(`INSERT INTO settings (key,value,updated_at) VALUES (?,?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value,updated_at=excluded.updated_at`,
		ContextSettingKey, strconv.Itoa(tokens), time.Now().UTC().Format(time.RFC3339Nano))
	return err
}

// ContextSettings is what Settings shows: the stored choice (0 = Auto), the
// window the given model gets, and the offered sizes.
type ContextSettings struct {
	Selected int    `json:"selected"`
	Resolved int    `json:"resolved"`
	Model    string `json:"model"`
	Options  []int  `json:"options"`
}

// ContextService resolves the chat context window per request.
type ContextService struct {
	workspaces languageWorkspace
	Hardware   func() Hardware
}

func NewContextService(workspaces languageWorkspace, hardware func() Hardware) *ContextService {
	return &ContextService{workspaces: workspaces, Hardware: hardware}
}

func (s *ContextService) selected() int {
	if s == nil || s.workspaces == nil {
		return 0
	}
	current, err := s.workspaces.Current()
	if err != nil || current == nil {
		return 0
	}
	tokens, err := LoadContextChoice(current.DB())
	if err != nil {
		return 0
	}
	return tokens
}

func (s *ContextService) hardware() Hardware {
	if s == nil || s.Hardware == nil {
		return Hardware{}
	}
	return s.Hardware()
}

// TokensFor is the window requested for modelID.
func (s *ContextService) TokensFor(modelID string) int {
	return ResolveContextTokens(s.selected(), modelID, s.hardware())
}

func (s *ContextService) Settings(modelID string) ContextSettings {
	selected := s.selected()
	return ContextSettings{
		Selected: selected,
		Resolved: ResolveContextTokens(selected, modelID, s.hardware()),
		Model:    modelID,
		Options:  append([]int(nil), contextChoices...),
	}
}

func (s *ContextService) Save(tokens int) error {
	if s == nil || s.workspaces == nil {
		return errors.New("workspace is not open")
	}
	current, err := s.workspaces.Current()
	if err != nil {
		return err
	}
	return SaveContextChoice(current.DB(), tokens)
}
