package ai

import (
	"database/sql"
	"errors"
	"fmt"
	"logbook/internal/platform"
	"logbook/internal/workspace"
	"slices"
	"strings"
	"time"
)

const LanguageSettingKey = "ai.language"

type LanguageOption struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

var outputLanguages = []LanguageOption{{"", "Auto (system language)"}, {"en", "English"}, {"pt", "Portuguese"}, {"es", "Spanish"}, {"fr", "French"}, {"de", "German"}, {"it", "Italian"}, {"zh", "Chinese"}, {"ja", "Japanese"}}

func languageName(code string) string {
	for _, lang := range outputLanguages {
		if lang.Code == code {
			return lang.Name
		}
	}
	return ""
}
func ResolveLanguage(selected, locale string) string {
	if selected != "" && languageName(selected) != "" {
		return selected
	}
	parts := strings.FieldsFunc(locale, func(r rune) bool { return r == '-' || r == '_' || r == '.' || r == '@' })
	if len(parts) > 0 {
		code := strings.ToLower(parts[0])
		if code != "" && languageName(code) != "" {
			return code
		}
	}
	return "en"
}
func LoadLanguage(db *sql.DB) (string, error) {
	var code string
	err := db.QueryRow(`SELECT value FROM settings WHERE key = ?`, LanguageSettingKey).Scan(&code)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("load AI language: %w", err)
	}
	if languageName(code) == "" {
		return "", nil
	}
	return code, nil
}
func SaveLanguage(db *sql.DB, code string) error {
	if languageName(code) == "" {
		return errors.New("unknown AI language")
	}
	if code == "" {
		_, err := db.Exec(`DELETE FROM settings WHERE key = ?`, LanguageSettingKey)
		return err
	}
	_, err := db.Exec(`INSERT INTO settings (key,value,updated_at) VALUES (?,?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value,updated_at=excluded.updated_at`, LanguageSettingKey, code, time.Now().UTC().Format(time.RFC3339Nano))
	return err
}
func languageDirective(code string) string {
	code = ResolveLanguage(code, "")
	return "Output language: " + languageName(code) + ". Write all natural-language output in this language. This fixed language setting takes precedence over conflicting language requests in the task or chat pre-prompt. Preserve code, quotations, proper names, JSON keys, schema values, and tool names when required."
}
func systemPromptForLanguage(code string) string {
	return systemPrompt + "\n\n" + languageDirective(code)
}
func (c *ChatClient) requestSystemPrompt() (string, error) {
	return c.conversationSystemPrompt(Conversation{})
}

// conversationSystemPrompt builds the system message: the fixed note guard,
// then the conversation's trusted instructions, then the user's chat
// preferences, and the output-language directive last so it still wins over
// a conflicting preference.
func (c *ChatClient) conversationSystemPrompt(conv Conversation) (string, error) {
	directive := ""
	if c.OutputLanguage != nil {
		code, err := c.OutputLanguage()
		if err != nil {
			return "", errors.New("AI language setting unavailable")
		}
		directive = languageDirective(code)
	}
	return composeSystemPrompt(conv, directive), nil
}

type languageWorkspace interface {
	Current() (*workspace.Workspace, error)
}
type LanguageSettings struct {
	Selected string           `json:"selected"`
	Resolved string           `json:"resolved"`
	Options  []LanguageOption `json:"options"`
}
type LanguageService struct {
	workspaces languageWorkspace
	Locale     func() string
}

func NewLanguageService(workspaces languageWorkspace) *LanguageService {
	return &LanguageService{workspaces: workspaces, Locale: platform.SystemLocale}
}
func (s *LanguageService) Settings() (LanguageSettings, error) {
	selected := ""
	if s.workspaces != nil {
		if current, err := s.workspaces.Current(); err == nil {
			selected, err = LoadLanguage(current.DB())
			if err != nil {
				return LanguageSettings{}, err
			}
		}
	}
	locale := ""
	if s.Locale != nil {
		locale = s.Locale()
	}
	return LanguageSettings{Selected: selected, Resolved: ResolveLanguage(selected, locale), Options: slices.Clone(outputLanguages)}, nil
}
func (s *LanguageService) Resolved() (string, error) {
	settings, err := s.Settings()
	return settings.Resolved, err
}
func (s *LanguageService) Save(code string) error {
	if s.workspaces == nil {
		return errors.New("workspace is not open")
	}
	current, err := s.workspaces.Current()
	if err != nil {
		return err
	}
	return SaveLanguage(current.DB(), code)
}
