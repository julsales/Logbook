package quizzes

import (
	"context"
	"math/big"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// AnswerJudge says whether a typed answer means the same as the expected one.
// It is asked only about answers the text comparison did not accept.
type AnswerJudge interface {
	Equivalent(ctx context.Context, question, expected, answer string) (bool, error)
}

const (
	// judgeTimeout covers loading a local model; past it the answer keeps the
	// result of the text comparison.
	judgeTimeout = 30 * time.Second
	// minTypoRunes is the shortest word that may carry a typo: shorter words
	// are too often a different term one letter away (mitose, miose).
	minTypoRunes = 7
	// minPluralRunes is the shortest plural accepted for its singular.
	minPluralRunes = 5
	// sentencePunctuation never changes an answer. proseMarks are punctuation
	// in prose and part of the answer in notation ("(2 + 3) * 4", "f'(x)").
	sentencePunctuation = ".,;:?\"`…“”‘«»"
	proseMarks          = "!'’()[]{}"
)

var (
	// fillers are the articles and prepositions an answer may add or leave out.
	fillers = map[string]bool{
		"o": true, "a": true, "os": true, "as": true, "um": true, "uma": true, "uns": true, "umas": true,
		"de": true, "do": true, "da": true, "dos": true, "das": true,
		"the": true, "an": true, "of": true,
	}
	negations = map[string]bool{
		"nao": true, "nem": true, "nunca": true, "jamais": true, "sem": true, "nenhum": true, "nenhuma": true,
		"not": true, "never": true, "without": true, "none": true, "nor": true,
	}
	// afterLetterName are words before which "a" or "o" names something, as in
	// a blood type ("O negativo") or a list ("vitaminas A e C").
	afterLetterName = map[string]bool{
		"positivo": true, "negativo": true, "positive": true, "negative": true,
		"e": true, "ou": true, "and": true, "or": true,
	}
	// notationPattern finds an operator, a call such as f(x) or a leading bracket.
	notationPattern = regexp.MustCompile(`[+*/^=<>×÷√]|[\p{L}\p{N}]['’]*\(|^\s*[(\[{]`)
	numberPattern      = regexp.MustCompile(`(^-)?\d+(\.\d+)?(e[+-]?\d{1,2})?`)
	// datePattern protects dd/mm/yyyy from being read as a fraction.
	datePattern        = regexp.MustCompile(`\b\d{1,2}/\d{1,2}/\d{2,4}\b`)
	fractionPattern    = regexp.MustCompile(`(-?\d+(?:\.\d+)?)\s*/\s*(-?\d+(?:\.\d+)?)`)
	percentPattern     = regexp.MustCompile(`(-?\d+(?:\.\d+)?)\s*(?:%|\bpor\s+cento\b|\bpercent\b)`)
	thousandsDotPat    = regexp.MustCompile(`\b[1-9]\d{0,2}(?:\.\d{3})+\b`)
	thousandsCommaPat  = regexp.MustCompile(`\b[1-9]\d{0,2}(?:,\d{3})+\b`)
	// spacedMinusPattern only joins a unary leading minus ("- 5"), never ranges ("1939 - 1945").
	spacedMinusPattern = regexp.MustCompile(`^\s*-\s+(\d)`)
)

// grade checks a typed answer: the text comparison first and, only when it
// says no, the judge. Without a judge, or when it fails, the text decides.
func (s *Service) grade(question, expected, answer string) bool {
	if answersMatch(expected, answer) {
		return true
	}
	if s.judge == nil || len(answerWords(answer)) == 0 || tooLong(answer, MaxAnswerRunes) || contradicts(expected, answer) {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), judgeTimeout)
	defer cancel()
	equivalent, err := s.judge.Equivalent(ctx, question, expected, strings.TrimSpace(answer))
	return err == nil && equivalent
}

// answersMatch accepts the expected answer written another way: case, accents,
// punctuation, spacing, articles and one typo in a long word do not matter.
// Numbers and symbols must be the same.
func answersMatch(expected, actual string) bool {
	want, got := answerWords(expected), answerWords(actual)
	if len(want) == 0 || len(got) == 0 {
		return normalizeAnswer(expected) == normalizeAnswer(actual)
	}
	return wordsMatch(want, got) || joinedMatch(want, got)
}

// contradicts reports an answer no judge may accept: other numbers than the
// expected ones, or the expected answer with a negation added or removed.
func contradicts(expected, actual string) bool {
	want, got := answerWords(expected), answerWords(actual)
	wantNumbers, gotNumbers := parsedNumbers(expected), parsedNumbers(actual)
	if len(wantNumbers) > 0 && len(gotNumbers) > 0 && !slices.Equal(wantNumbers, gotNumbers) {
		// Allow the LLM judge to settle ambiguous thousands grouping ("1.000" vs "1000")
		// when stripping grouping separators makes the numeric values match.
		if !slices.Equal(parsedNumbers(stripThousands(expected)), parsedNumbers(stripThousands(actual))) {
			return true
		}
	}
	affirmedWant := slices.DeleteFunc(slices.Clone(want), isNegation)
	affirmedGot := slices.DeleteFunc(slices.Clone(got), isNegation)
	negated := len(want)-len(affirmedWant) != len(got)-len(affirmedGot)
	return negated && wordsMatch(affirmedWant, affirmedGot)
}

// answerWords lowercases value, drops accents and sentence punctuation and
// splits it into words. Symbols stay, as do a minus sign, the decimal
// separator of a number, a factorial and the brackets of notation.
func answerWords(value string) []string {
	runes := []rune(foldAccents(strings.ToLower(value)))
	notation := notationPattern.MatchString(value)
	var cleaned strings.Builder
	for i, r := range runes {
		before, after := runeAt(runes, i-1), runeAt(runes, i+1)
		switch {
		case (r == '.' || r == ',') && unicode.IsDigit(before) && unicode.IsDigit(after):
			cleaned.WriteByte('.')
		case strings.ContainsRune(sentencePunctuation, r),
			!notation && strings.ContainsRune(proseMarks, r) && !isFactorial(runes, i):
			cleaned.WriteByte(' ')
		case isDash(r) && unicode.IsLetter(before) && unicode.IsLetter(after):
			cleaned.WriteByte(' ')
		case isDash(r):
			cleaned.WriteByte('-')
		default:
			cleaned.WriteRune(r)
		}
	}
	return strings.Fields(cleaned.String())
}

// foldAccents drops the marks on letters; marks on symbols stay, so "≠" does
// not become "=".
func foldAccents(value string) string {
	var folded strings.Builder
	onLetter := false
	for _, r := range norm.NFD.String(value) {
		if unicode.Is(unicode.Mn, r) && onLetter {
			continue
		}
		onLetter = unicode.IsLetter(r)
		folded.WriteRune(r)
	}
	return norm.NFC.String(folded.String())
}

// isFactorial reports a "!" after a number, a bracket or a one-letter name.
func isFactorial(runes []rune, i int) bool {
	before := runeAt(runes, i-1)
	oneLetter := unicode.IsLetter(before) && !unicode.IsLetter(runeAt(runes, i-2))
	return runes[i] == '!' && (unicode.IsDigit(before) || before == ')' || oneLetter)
}

func isDash(r rune) bool { return r == '-' || r == '–' || r == '—' || r == '−' }

func runeAt(runes []rune, i int) rune {
	if i < 0 || i >= len(runes) {
		return 0
	}
	return runes[i]
}

// wordsMatch compares two answers word by word, letting either side skip a filler.
func wordsMatch(want, got []string) bool {
	i, j := 0, 0
	for i < len(want) && j < len(got) {
		skipWant, skipGot := isFiller(want, i), isFiller(got, j)
		switch {
		case sameWord(want[i], got[j]):
			i, j = i+1, j+1
		case skipWant && !skipGot:
			i++
		case skipGot && !skipWant:
			j++
		// One filler for another, except "a" for "o": those can be names, as
		// in a blood type.
		case skipWant && skipGot && len(want[i])+len(got[j]) > 2:
			i, j = i+1, j+1
		default:
			return false
		}
	}
	return i == len(want) && j == len(got)
}

// isFiller reports a filler that may be skipped. The last word never is: in
// "vitamina A" the letter is the answer.
func isFiller(words []string, i int) bool {
	if i >= len(words)-1 || !fillers[words[i]] {
		return false
	}
	return len(words[i]) > 1 || !afterLetterName[words[i+1]]
}

// joinedMatch accepts words written together or apart ("guardaroupa"). Answers
// with numbers or fillers are left out: "1 5" is not "15", nor "a moral" "amoral".
func joinedMatch(want, got []string) bool {
	hasFillerOrNumber := func(word string) bool { return fillers[word] || strings.ContainsFunc(word, unicode.IsDigit) }
	if slices.ContainsFunc(want, hasFillerOrNumber) || slices.ContainsFunc(got, hasFillerOrNumber) {
		return false
	}
	return strings.Join(want, "") == strings.Join(got, "")
}

// sameWord reports equal words, a plural, or one typo in a long word: two
// letters swapped, one letter missing or extra, or s/z and g/j confused. Other
// changed letters and a changed ending often name another thing (sulfato,
// sulfeto; metano, metanol), so they do not pass.
func sameWord(want, got string) bool {
	if want == got {
		return true
	}
	short, long := []rune(want), []rune(got)
	if len(short) > len(long) {
		short, long = long, short
	}
	notLetter := func(r rune) bool { return !unicode.IsLetter(r) }
	if strings.ContainsFunc(want+got, notLetter) || short[0] != long[0] {
		return false
	}
	if utf8.RuneCountInString(string(long)) >= minPluralRunes && string(long) == string(short)+"s" {
		return true
	}
	if len(long) < minTypoRunes {
		return false
	}
	switch len(long) - len(short) {
	case 0:
		return oneSlip(short, long)
	case 1:
		return oneLetterApart(short, long)
	default:
		return false
	}
}

// oneSlip compares words of one length: two neighbours swapped, or one s/z or g/j.
func oneSlip(a, b []rune) bool {
	first := 0
	for first < len(a) && a[first] == b[first] {
		first++
	}
	rest := first + 1
	switch string([]rune{a[first], b[first]}) {
	case "sz", "zs", "gj", "jg":
	default:
		if rest >= len(a) || a[first] != b[rest] || a[rest] != b[first] {
			return false
		}
		rest++
	}
	return slices.Equal(a[rest:], b[rest:])
}

// oneLetterApart reports that long is short with one letter added before its end.
func oneLetterApart(short, long []rune) bool {
	first := 0
	for first < len(short) && short[first] == long[first] {
		first++
	}
	return first < len(short) && slices.Equal(short[first:], long[first+1:])
}

func isNegation(word string) bool { return negations[word] }

func stripThousands(s string) string {
	// Strip only consistent thousands grouping (no leading zero, no mixing '.' and ','),
	// e.g. "1.000" or "1.000,50" -> "1000" / "1000,50", leaving "3.141" untouched when decimal.
	s = thousandsDotPat.ReplaceAllStringFunc(s, func(m string) string {
		// Only strip dot grouping when there are multiple groups ("1.000.000") or trailing ".000" / PT-BR comma decimal.
		if strings.Count(m, ".") >= 2 || strings.HasSuffix(m, ".000") {
			return strings.ReplaceAll(m, ".", "")
		}
		return m
	})
	s = thousandsCommaPat.ReplaceAllStringFunc(s, func(m string) string {
		if strings.Count(m, ",") >= 2 || strings.HasSuffix(m, ",000") {
			return strings.ReplaceAll(m, ",", "")
		}
		return m
	})
	return s
}

// parsedNumbers extracts rational values from raw text, normalizing decimal
// commas, spaced signs ("- 5"), fractions ("1/2") and percentages ("50%"),
// sorted so order does not matter.
func parsedNumbers(raw string) []string {
	text := spacedMinusPattern.ReplaceAllString(strings.ToLower(raw), "-${1}")
	text = datePattern.ReplaceAllStringFunc(text, func(m string) string {
		return strings.ReplaceAll(m, "/", " ")
	})
	text = strings.Join(answerWords(text), " ")
	var found []string
	hundred := big.NewRat(100, 1)
	text = fractionPattern.ReplaceAllStringFunc(text, func(m string) string {
		parts := fractionPattern.FindStringSubmatch(m)
		num, ok1 := new(big.Rat).SetString(parts[1])
		den, ok2 := new(big.Rat).SetString(parts[2])
		if ok1 && ok2 && den.Sign() != 0 {
			found = append(found, new(big.Rat).Quo(num, den).RatString())
			return " "
		}
		return m
	})
	text = percentPattern.ReplaceAllStringFunc(text, func(m string) string {
		parts := percentPattern.FindStringSubmatch(m)
		if val, ok := new(big.Rat).SetString(parts[1]); ok {
			found = append(found, new(big.Rat).Quo(val, hundred).RatString())
			return " "
		}
		return m
	})
	for _, word := range strings.Fields(text) {
		for _, number := range numberPattern.FindAllString(word, -1) {
			if value, ok := new(big.Rat).SetString(number); ok {
				number = value.RatString()
			}
			found = append(found, number)
		}
	}
	slices.Sort(found)
	return found
}
