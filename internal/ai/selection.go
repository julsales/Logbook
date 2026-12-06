package ai

import (
	"database/sql"
	"fmt"
	"strings"
	"time"
)

const ChatModelSettingKey = "chat.model"

// ChatModelChoice is one catalog chat model for the UI picker.
type ChatModelChoice struct {
	ID                string  `json:"id"`
	LanguageFit       string  `json:"languageFit"`
	LanguageSupported bool    `json:"languageSupported"`
	Compatible        bool    `json:"compatible"`
	Recommended       bool    `json:"recommended"`
	Installed         bool    `json:"installed"`
	Summary           string  `json:"summary"`
	WeightGB          float64 `json:"weightGB"`
	// NeedsGB is the memory the model takes once loaded; BudgetGB is what
	// this machine can give it, from BudgetSource ("gpu" or "ram"). Compatible
	// is NeedsGB <= BudgetGB: a picker shows these to say why a model fits.
	NeedsGB      float64 `json:"needsGB"`
	BudgetGB     float64 `json:"budgetGB"`
	BudgetSource string  `json:"budgetSource"`
}

// MarkInstalledChoices flags the choices that are already on this machine, so a
// picker can say which selections still need a download.
func MarkInstalledChoices(choices []ChatModelChoice, installed []string) []ChatModelChoice {
	out := make([]ChatModelChoice, len(choices))
	copy(out, choices)
	for i := range out {
		out[i].Installed = modelInstalled(installed, out[i].ID)
	}
	return out
}

// ListChatModelChoices returns catalog chat models for this host.
func ListChatModelChoices() []ChatModelChoice {
	return ListChatModelChoicesFor(ProbeHardware())
}

// ListChatModelChoicesFor is the testable picker list for injected hardware.
func ListChatModelChoicesFor(h Hardware) []ChatModelChoice {
	return ListChatModelChoicesForLanguage(h, "")
}

func ListChatModelChoicesForLanguage(h Hardware, language string) []ChatModelChoice {
	rec := RecommendForLanguage(h, language)
	compat := make(map[string]struct{}, len(rec.Compatible))
	for _, id := range rec.Compatible {
		compat[id] = struct{}{}
	}
	entries := ChatCatalog()
	sortCatalogForLanguage(entries, language)
	budget, source := memoryBudgetGB(h), memoryBudgetSource(h)

	var fitting []ChatModelChoice
	var extra []ChatModelChoice
	for _, entry := range entries {
		_, ok := compat[entry.ID]
		choice := ChatModelChoice{
			ID:                entry.ID,
			LanguageFit:       modelLanguageFit(entry, language),
			LanguageSupported: supportsLanguage(entry, language),
			Compatible:        ok,
			Recommended:       entry.ID == rec.ChatModel,
			Summary:           entry.Summary,
			WeightGB:          entry.WeightGB,
			NeedsGB:           estimatedLoadGB(entry.WeightGB),
			BudgetGB:          budget,
			BudgetSource:      source,
		}
		if ok {
			fitting = append(fitting, choice)
		} else {
			extra = append(extra, choice)
		}
	}
	return append(fitting, extra...)
}

// DownloadableModel is one catalog or embed model for the Settings download list.
type DownloadableModel struct {
	ID                string  `json:"id"`
	LanguageFit       string  `json:"languageFit"`
	LanguageSupported bool    `json:"languageSupported"`
	Installed         bool    `json:"installed"`
	Compatible        bool    `json:"compatible"`
	Recommended       bool    `json:"recommended"`
	Embed             bool    `json:"embed"`
	WeightGB          float64 `json:"weightGB"`
	Summary           string  `json:"summary"`
	// The same fit figures as ChatModelChoice; zero for the embedding model,
	// which fits every machine.
	NeedsGB      float64 `json:"needsGB"`
	BudgetGB     float64 `json:"budgetGB"`
	BudgetSource string  `json:"budgetSource"`
}

// ListDownloadableModels returns catalog chat models plus embeddings for this host.
func ListDownloadableModels() []DownloadableModel {
	return ListDownloadableModelsFor(ProbeHardware(), nil)
}

// ListDownloadableModelsFor is the testable Settings download list.
func ListDownloadableModelsFor(h Hardware, installed []string) []DownloadableModel {
	return ListDownloadableModelsForLanguage(h, installed, "")
}

func ListDownloadableModelsForLanguage(h Hardware, installed []string, language string) []DownloadableModel {
	choices := ListChatModelChoicesForLanguage(h, language)
	out := make([]DownloadableModel, 0, len(choices)+1)
	for _, choice := range choices {
		weight := 0.0
		summary := ""
		if entry, ok := catalogEntry(choice.ID); ok {
			weight = entry.WeightGB
			summary = entry.Summary
		}
		out = append(out, DownloadableModel{
			ID:                choice.ID,
			LanguageFit:       choice.LanguageFit,
			LanguageSupported: choice.LanguageSupported,
			Installed:         modelInstalled(installed, choice.ID),
			Compatible:        choice.Compatible,
			Recommended:       choice.Recommended,
			WeightGB:          weight,
			Summary:           summary,
			NeedsGB:           choice.NeedsGB,
			BudgetGB:          choice.BudgetGB,
			BudgetSource:      choice.BudgetSource,
		})
	}
	out = append(out, DownloadableModel{
		ID:         EmbedModel,
		Installed:  modelInstalled(installed, EmbedModel),
		Compatible: true,
		Embed:      true,
		WeightGB:   0.274,
		Summary:    "Indexes notes so chat can search them",
	})
	return out
}

func modelInstalled(installed []string, id string) bool {
	for _, name := range installed {
		if name == id || strings.HasPrefix(name, id+":") {
			return true
		}
	}
	return false
}

// ResolveChatModel returns a stored catalog chat ID, or the hardware recommendation.
func ResolveChatModel(stored string, h Hardware) string {
	return ResolveChatModelForLanguage(stored, h, "")
}

// ResolveChatModelForLanguage returns a stored catalog chat ID, or the
// recommendation for this hardware and output language.
func ResolveChatModelForLanguage(stored string, h Hardware, language string) string {
	trimmed := strings.TrimSpace(stored)
	if trimmed == "" || trimmed == EmbedModel || ValidateModelID(trimmed) != nil {
		return RecommendForLanguage(h, language).ChatModel
	}
	return trimmed
}

// LoadSelectedChatModel reads the persisted chat model override. Empty means none.
func LoadSelectedChatModel(db *sql.DB) (string, error) {
	var value string
	err := db.QueryRow(`SELECT value FROM settings WHERE key = ?`, ChatModelSettingKey).Scan(&value)
	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("load chat model: %w", err)
	}
	return value, nil
}

// SaveSelectedChatModel persists a catalog chat ID. Empty clears the override.
func SaveSelectedChatModel(db *sql.DB, id string) error {
	trimmed := strings.TrimSpace(id)
	if trimmed == "" {
		_, err := db.Exec(`DELETE FROM settings WHERE key = ?`, ChatModelSettingKey)
		if err != nil {
			return fmt.Errorf("clear chat model: %w", err)
		}
		return nil
	}
	if trimmed == EmbedModel {
		return ErrUnknownModel
	}
	if err := ValidateModelID(trimmed); err != nil {
		return err
	}

	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, err := db.Exec(
		`INSERT INTO settings (key, value, updated_at) VALUES (?, ?, ?)
		 ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
		ChatModelSettingKey, trimmed, now,
	)
	if err != nil {
		return fmt.Errorf("save chat model: %w", err)
	}
	return nil
}
