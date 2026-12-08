// Package notebooks presents the folders of a workspace's Markdown folder as
// notebooks: a top-level folder is a notebook, a folder inside it is a
// section, and the notes outside any folder are Loose notes. The folders are
// the source of truth; SQLite only keeps a notebook's colour, favourite flag
// and whether the review leaves it out.
package notebooks

import (
	"errors"
	"fmt"
	"hash/fnv"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	ErrInvalidName  = errors.New("invalid notebook name")
	ErrInvalidColor = errors.New("invalid notebook colour")
	ErrNameTaken    = errors.New("a notebook with this name already exists")
	ErrNotFound     = errors.New("notebook not found")
)

// ColorNeutral is the colour of Loose notes. It cannot be chosen.
const ColorNeutral = "neutral"

// Colors are the notebook colours, in complementary pairs.
var Colors = []string{"petrol", "coral", "plum", "moss", "kraft", "slate"}

const maxNameRunes = 80

// legacyImportsFolder held imported notes before notebooks existed. Notes
// still in it are loose notes, and it cannot be used as a notebook name.
const legacyImportsFolder = "imports"

type Section struct {
	Name    string  `json:"name"`
	NoteIDs []int64 `json:"noteIds"`
}

// Notebook is one entry of the shelf. Name is the folder name; it is empty
// for Loose notes. NoteIDs are the notes directly in the notebook, outside
// any section.
type Notebook struct {
	Name        string    `json:"name"`
	Color       string    `json:"color"`
	Favorite    bool      `json:"favorite"`
	FavoritedAt string    `json:"favoritedAt"`
	Loose       bool      `json:"loose"`
	OutOfReview bool      `json:"outOfReview"`
	NoteCount   int       `json:"noteCount"`
	NoteIDs     []int64   `json:"noteIds"`
	Sections    []Section `json:"sections"`
}

// Metadata is what SQLite keeps about a notebook folder.
type Metadata struct {
	Color       string `json:"color"`
	Favorite    bool   `json:"favorite"`
	FavoritedAt string `json:"favoritedAt"`
	OutOfReview bool   `json:"outOfReview,omitempty"`
}

// Placement returns the notebook and section a note file belongs to. Both are
// empty for a loose note.
func Placement(sourcePath string) (notebook string, section string) {
	parts := strings.Split(strings.ReplaceAll(sourcePath, `\`, "/"), "/")
	if len(parts) < 2 || !isNotebookFolder(parts[0]) {
		return "", ""
	}
	if len(parts) >= 3 && !strings.HasPrefix(parts[1], ".") {
		return parts[0], parts[1]
	}
	return parts[0], ""
}

func isNotebookFolder(name string) bool {
	return name != "" && !strings.HasPrefix(name, ".") && !strings.EqualFold(name, legacyImportsFolder)
}

func validColor(color string) bool {
	for _, known := range Colors {
		if color == known {
			return true
		}
	}
	return false
}

// defaultColor gives a folder without stored metadata a stable colour.
func defaultColor(name string) string {
	hash := fnv.New32a()
	_, _ = hash.Write([]byte(strings.ToLower(name)))
	return Colors[int(hash.Sum32()%uint32(len(Colors)))]
}

var windowsDeviceNames = map[string]bool{
	"con": true, "prn": true, "aux": true, "nul": true,
	"com1": true, "com2": true, "com3": true, "com4": true, "com5": true, "com6": true, "com7": true, "com8": true, "com9": true,
	"lpt1": true, "lpt2": true, "lpt3": true, "lpt4": true, "lpt5": true, "lpt6": true, "lpt7": true, "lpt8": true, "lpt9": true,
}

// cleanName trims a notebook or section name and rejects anything that is not
// a single, portable folder name.
func cleanName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if name == "" {
		return "", fmt.Errorf("%w: the name is empty", ErrInvalidName)
	}
	if !utf8.ValidString(name) || utf8.RuneCountInString(name) > maxNameRunes {
		return "", fmt.Errorf("%w: use at most %d characters", ErrInvalidName, maxNameRunes)
	}
	if strings.HasPrefix(name, ".") || strings.HasSuffix(name, ".") {
		return "", fmt.Errorf("%w: the name cannot start or end with a dot", ErrInvalidName)
	}
	for _, r := range name {
		if unicode.IsControl(r) || strings.ContainsRune(`/\:*?"<>|`, r) {
			return "", fmt.Errorf("%w: the name cannot contain / \\ : * ? \" < > |", ErrInvalidName)
		}
	}
	base, _, _ := strings.Cut(strings.ToLower(name), ".")
	if windowsDeviceNames[base] || strings.EqualFold(name, legacyImportsFolder) {
		return "", fmt.Errorf("%w: %q is reserved", ErrInvalidName, name)
	}
	return name, nil
}
