// Package preferences keeps the choices that belong to this installation of
// Logbook rather than to a workspace: whether the first-run setup was already
// shown, the theme, the interface language and the size of note text.
package preferences

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"logbook/internal/platform"
)

// FileName is the preferences file inside the Logbook app-data folder.
const FileName = "preferences.json"

// Preferences is what the frontend reads at startup.
type Preferences struct {
	// SetupCompleted is false only until the first-run setup ends once.
	SetupCompleted bool `json:"setupCompleted"`
	// Theme is "light", "dark", or empty when the user never chose one.
	Theme string `json:"theme"`
	// Language is the interface-language preference: "auto" (follow the system
	// language), "en" or "pt-BR". Empty means the person never chose, which
	// reads as auto.
	Language string `json:"language"`
	// TextSize is the size of note text: "small", "medium" or "large". Empty
	// when the user never chose one, which reads as medium.
	TextSize string `json:"textSize"`
}

var (
	themes    = map[string]bool{"light": true, "dark": true}
	languages = map[string]bool{"auto": true, "en": true, "pt-BR": true}
	textSizes = map[string]bool{"small": true, "medium": true, "large": true}
)

// ResolveLanguage maps a system locale such as "pt_BR.UTF-8" to the interface
// language Auto uses: Brazilian Portuguese for any Portuguese locale, English
// for everything else, including an unknown locale.
func ResolveLanguage(locale string) string {
	parts := strings.FieldsFunc(locale, func(r rune) bool {
		return r == '-' || r == '_' || r == '.' || r == '@'
	})
	if len(parts) > 0 && strings.EqualFold(parts[0], "pt") {
		return "pt-BR"
	}
	return "en"
}

// Store reads and writes the preferences file.
type Store struct {
	mu   sync.Mutex
	path string
}

func NewStore(path string) *Store {
	return &Store{path: path}
}

// Load returns the saved preferences. A missing or damaged file reads as a
// fresh install, so a bad file can never block startup.
func (s *Store) Load() (Preferences, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.load()
}

// LoadForInstall is Load for startup. An installation that already has a
// workspace went through the earlier onboarding, so it counts as set up, and
// that answer is saved: the setup is for the first launch only.
func (s *Store) LoadForInstall(hasWorkspace bool) (Preferences, error) {
	prefs, err := s.Load()
	if err != nil || prefs.SetupCompleted || !hasWorkspace {
		return prefs, err
	}
	if err := s.CompleteSetup(); err != nil {
		return prefs, err
	}
	prefs.SetupCompleted = true
	return prefs, nil
}

func (s *Store) CompleteSetup() error {
	return s.update(func(p *Preferences) { p.SetupCompleted = true })
}

func (s *Store) SetTheme(theme string) error {
	if !themes[theme] {
		return fmt.Errorf("unknown theme %q", theme)
	}
	return s.update(func(p *Preferences) { p.Theme = theme })
}

func (s *Store) SetLanguage(language string) error {
	if !languages[language] {
		return fmt.Errorf("unknown interface language %q", language)
	}
	return s.update(func(p *Preferences) { p.Language = language })
}

func (s *Store) SetTextSize(size string) error {
	if !textSizes[size] {
		return fmt.Errorf("unknown text size %q", size)
	}
	return s.update(func(p *Preferences) { p.TextSize = size })
}

func (s *Store) load() (Preferences, error) {
	if s.path == "" {
		return Preferences{}, errors.New("preferences path is not available")
	}
	data, err := os.ReadFile(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return Preferences{}, nil
	}
	if err != nil {
		return Preferences{}, fmt.Errorf("read preferences: %w", err)
	}
	var prefs Preferences
	if err := json.Unmarshal(data, &prefs); err != nil {
		return Preferences{}, nil
	}
	if !themes[prefs.Theme] {
		prefs.Theme = ""
	}
	if !languages[prefs.Language] {
		prefs.Language = ""
	}
	if !textSizes[prefs.TextSize] {
		prefs.TextSize = ""
	}
	return prefs, nil
}

func (s *Store) update(change func(*Preferences)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	prefs, err := s.load()
	if err != nil {
		return err
	}
	change(&prefs)
	data, err := json.MarshalIndent(prefs, "", "  ")
	if err != nil {
		return fmt.Errorf("encode preferences: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return fmt.Errorf("create preferences folder: %w", err)
	}
	if err := platform.AtomicReplace(s.path, data, 0o600); err != nil {
		return fmt.Errorf("write preferences: %w", err)
	}
	return nil
}
