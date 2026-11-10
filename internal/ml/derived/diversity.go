package derived

import (
	"strings"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// NearDuplicateThreshold is the word-set Jaccard similarity at or above which
// two derived questions count as near-duplicates.
const NearDuplicateThreshold = 0.8

// Diverse reports whether no two questions in the triple are near-duplicates.
func Diverse(pairs []Pair) bool {
	sets := make([]map[string]struct{}, len(pairs))
	for i, pair := range pairs {
		sets[i] = wordSet(pair.Question)
	}
	for i := 0; i < len(sets); i++ {
		for j := i + 1; j < len(sets); j++ {
			if Jaccard(sets[i], sets[j]) >= NearDuplicateThreshold {
				return false
			}
		}
	}
	return true
}

// Jaccard is |a∩b| / |a∪b|; two empty sets are identical.
func Jaccard(a, b map[string]struct{}) float64 {
	if len(a) == 0 && len(b) == 0 {
		return 1
	}
	intersection := 0
	for word := range a {
		if _, ok := b[word]; ok {
			intersection++
		}
	}
	return float64(intersection) / float64(len(a)+len(b)-intersection)
}

var foldAccents = transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)

func wordSet(text string) map[string]struct{} {
	folded, _, err := transform.String(foldAccents, strings.ToLower(text))
	if err != nil {
		folded = strings.ToLower(text)
	}
	words := strings.FieldsFunc(folded, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	set := make(map[string]struct{}, len(words))
	for _, word := range words {
		set[word] = struct{}{}
	}
	return set
}
