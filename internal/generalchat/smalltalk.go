package generalchat

import (
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// Small talk is answered from the conversation alone: searching notes for
// "kkkk" or "valeu" only returns unrelated notes, which small models then
// summarize. "sim" and "não" are not small talk: they answer a question.

// smallTalkPhrases are greetings, acknowledgements and thanks in Portuguese
// and English, written without accents. They are compared after
// normalizeSmallTalk, so case, accents, end punctuation and repeated letters
// ("valeuuu", "okkk") do not matter.
var smallTalkPhrases = func() map[string]struct{} {
	phrases := []string{
		"oi", "ola", "opa", "eae", "eai", "e ai", "bom dia", "boa tarde", "boa noite",
		"valeu", "vlw", "obrigado", "obrigada", "brigado", "brigada", "massa", "show",
		"top", "beleza", "blz", "ok", "okay", "certo", "entendi", "legal", "hmm", "hm",
		"uhum", "tchau", "hi", "hello", "hey", "thanks", "thank you", "thx", "cool", "nice",
	}
	set := make(map[string]struct{}, len(phrases))
	for _, phrase := range phrases {
		set[collapseRepeats(phrase)] = struct{}{}
	}
	return set
}()

// laughter matches one laughing token, such as "kkkk", "hahaha", "rsrs" or
// "kkkkj".
var laughter = regexp.MustCompile(`^(k+j*k*|a?(ha)+h?|(he)+h?|(hi)+h?|(hu)+h?|(rs)+|lol|lmao)$`)

var accentStripper = transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)

// isSmallTalk reports whether the message is only laughter, emoji or
// punctuation, or a greeting, acknowledgement or thanks.
func isSmallTalk(message string) bool {
	text := normalizeSmallTalk(message)
	if text == "" {
		return true
	}
	if allLaughter(text) {
		return true
	}
	_, ok := smallTalkPhrases[collapseRepeats(text)]
	return ok
}

// normalizeSmallTalk lowercases, strips accents, replaces anything that is not
// a letter or digit with spaces and collapses whitespace.
func normalizeSmallTalk(message string) string {
	stripped, _, err := transform.String(accentStripper, strings.ToLower(message))
	if err != nil {
		stripped = strings.ToLower(message)
	}
	cleaned := strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return r
		}
		return ' '
	}, stripped)
	return strings.Join(strings.Fields(cleaned), " ")
}

func allLaughter(text string) bool {
	for _, token := range strings.Fields(text) {
		if !laughter.MatchString(token) {
			return false
		}
	}
	return true
}

// collapseRepeats turns runs of one letter into a single letter, so "valeuuu"
// and "valeu", or "massa" and "masa", compare equal.
func collapseRepeats(text string) string {
	var b strings.Builder
	var last rune
	for i, r := range text {
		if i > 0 && r == last {
			continue
		}
		b.WriteRune(r)
		last = r
	}
	return b.String()
}
