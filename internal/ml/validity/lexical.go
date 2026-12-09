package validity

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"

	"logbook/internal/ml/derived"
	"logbook/internal/ml/enem"
)

// LexicalNames are the lexical features of a derived question, in the order
// Logbook-ML computes them (src/enem/atributos_lexicais.py, NOMES). They look
// at the shape of the command, the length and overlap of the alternatives and
// how much the answer leans on the base text; no model and no embedding is
// involved. The Python code is the source of truth: testdata/lexical-paridade.json
// is written by it, and TestLexicalFeaturesMatchPython checks this port against it.
var LexicalNames = []string{
	"cmd_log_palavras", "cmd_termina_pergunta", "cmd_termina_dois_pontos", "cmd_termina_reticencias",
	"cmd_pendente", "cmd_tem_negacao", "cmd_cita_imagem", "cmd_igual_ao_da_base",
	"resp_log_palavras", "resp_mais_longa", "resp_razao_comprimento", "alt_cv_comprimento",
	"resp_jaccard_comando", "alt_max_jaccard_comando", "resp_apoio_no_texto", "alt_apoio_no_texto",
	"resp_apoio_diferenca", "resp_max_jaccard_distrator", "alt_media_jaccard_pares", "alt_duplicadas",
	"resp_jaccard_resposta_base", "resp_maior_trecho_do_texto", "alt_termina_ponto", "alt_inicia_maiuscula",
	"alt_numericas", "resp_tem_absoluto", "alt_absolutos_distratores", "alt_todas_nenhuma",
	"item_copia_texto", "texto_log_palavras", "posicao_gabarito", "area_matematica", "area_natureza", "area_humanas",
}

const (
	answerLetters = "ABCDE"
	// copyWords is how many consecutive words an alternative may repeat from the base text.
	copyWords = 8
)

var (
	negations  = wordSetOf("nao", "exceto", "incorreta", "incorreto", "falsa", "falso", "inadequada", "inadequado")
	absolutes  = wordSetOf("sempre", "nunca", "somente", "apenas", "todos", "todas", "nenhum", "nenhuma", "unico", "unica", "exclusivamente")
	references = wordSetOf("figura", "grafico", "tabela", "imagem", "charge", "mapa", "tirinha", "quadro")
	// pendingWords are function words that do not end a Portuguese sentence.
	pendingWords = wordSetOf("a", "o", "as", "os", "um", "uma", "de", "da", "do", "das", "dos",
		"em", "na", "no", "nas", "nos", "para", "por", "pela", "pelo", "com", "que", "e", "ou", "ao", "à")

	optionLabel   = regexp.MustCompile(`^(?:\s|\p{Z}|\x{85})*[A-Ea-e](?:\s|\p{Z}|\x{85})*[).:-](?:\s|\p{Z}|\x{85})+`)
	numericOption = regexp.MustCompile(`^-?[0-9]`)
	allOrNone     = regexp.MustCompile(`\b(todas|nenhuma) as (alternativas|anteriores)\b`)
	foldMarks     = transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
)

func wordSetOf(words ...string) map[string]bool {
	set := make(map[string]bool, len(words))
	for _, w := range words {
		set[w] = true
	}
	return set
}

// TrainingStyle gives alternatives the style of the training items: no letter
// label, a capital first letter and one final period, numbers untouched.
func TrainingStyle(alternatives []string) []string {
	styled := make([]string, len(alternatives))
	for i, a := range alternatives {
		styled[i] = strings.TrimSpace(optionLabel.ReplaceAllString(styleOption(optionLabel.ReplaceAllString(a, "")), ""))
	}
	return styled
}

// CopiesBase reports whether an alternative repeats a long run of the base
// text, as Logbook-ML checks it for the judge's label.
func CopiesBase(stem string, alternatives []string) bool {
	return copiedFrom(foldedWords(stem), alternatives)
}

// SplitStem splits a base question stem into its base text and command,
// matching Logbook-ML texto.separar_enunciado.
func SplitStem(statement string) (text, command string) {
	return splitStem(statement)
}

// StripOptionLabel removes a leading alternative label ("A) ", "B. ", ...).
func StripOptionLabel(option string) string {
	return strings.TrimSpace(optionLabel.ReplaceAllString(option, ""))
}

// LexicalFeatures computes the lexical features of one derived question
// against its base question. The pair needs its five alternatives and its key;
// a pair without them cannot be scored this way and returns an error.
//
// The alternatives are first given the style every training item has (a
// capital letter and a final period, numbers untouched), because the Logbook-ML
// generator applies it to every item it writes and the style features would
// otherwise read the app generator's habits instead of the question.
func LexicalFeatures(base enem.Question, pair derived.Pair) ([]float64, error) {
	if len(pair.Alternatives) != len(answerLetters) {
		return nil, fmt.Errorf("lexical features need %d alternatives, got %d", len(answerLetters), len(pair.Alternatives))
	}
	key := strings.Index(answerLetters, pair.Key)
	if len(pair.Key) != 1 || key < 0 {
		return nil, errors.New("lexical features need the key of the derived question (A-E)")
	}
	command := strings.TrimSpace(pair.Question)
	alternatives := TrainingStyle(pair.Alternatives)
	words := make([][]string, len(alternatives))
	lengths := make([]float64, len(alternatives))
	for i, a := range alternatives {
		words[i] = foldedWords(a)
		lengths[i] = float64(len(words[i]))
	}
	answer := words[key]
	var distractors [][]string
	var distractorLengths []float64
	for i, w := range words {
		if i != key {
			distractors = append(distractors, w)
			distractorLengths = append(distractorLengths, lengths[i])
		}
	}
	commandWords := foldedWords(command)
	stemWords := foldedWords(base.Stem)
	stemSet := setOf(stemWords)
	_, baseCommand := splitStem(base.Stem)
	baseCommandWords := foldedWords(baseCommand)

	mean := average(lengths)
	if mean == 0 {
		mean = 1
	}
	var squares []float64
	for _, l := range lengths {
		squares = append(squares, (l-mean)*(l-mean))
	}
	support := func(w []string) float64 {
		if len(w) == 0 {
			return 0
		}
		in := 0
		for _, x := range w {
			if stemSet[x] {
				in++
			}
		}
		return float64(in) / float64(len(w))
	}
	answerSupport := support(answer)
	var distractorSupports, commandOverlaps, answerOverlaps []float64
	for _, w := range distractors {
		distractorSupports = append(distractorSupports, support(w))
		commandOverlaps = append(commandOverlaps, wordJaccard(w, commandWords))
		answerOverlaps = append(answerOverlaps, wordJaccard(answer, w))
	}
	distractorSupport := average(distractorSupports)
	var pairs []float64
	for i := range words {
		for j := i + 1; j < len(words); j++ {
			pairs = append(pairs, wordJaccard(words[i], words[j]))
		}
	}
	distinct := map[string]bool{}
	for _, a := range alternatives {
		distinct[foldedKey(a)] = true
	}
	baseKeyText := ""
	if i := strings.Index(answerLetters, base.AnswerKey); len(base.AnswerKey) == 1 && i >= 0 && i < len(base.Alternatives) {
		baseKeyText = base.Alternatives[i]
	}
	var endsInPeriod, startsUpper, numeric, absoluteDistractor []float64
	for _, a := range alternatives {
		endsInPeriod = append(endsInPeriod, b2f(strings.HasSuffix(strings.TrimRightFunc(a, unicode.IsSpace), ".")))
		first, _ := utf8.DecodeRuneInString(a)
		startsUpper = append(startsUpper, b2f(a != "" && unicode.IsUpper(first)))
		numeric = append(numeric, b2f(numericOption.MatchString(a)))
	}
	for _, w := range distractors {
		absoluteDistractor = append(absoluteDistractor, b2f(intersects(w, absolutes)))
	}
	var last string
	if r, _ := utf8.DecodeLastRuneInString(command); command != "" {
		last = string(r)
	}
	allNone := false
	for _, a := range alternatives {
		if allOrNone.MatchString(fold(a)) {
			allNone = true
		}
	}
	longest := 0.0
	for _, l := range lengths {
		longest = max(longest, l)
	}
	distractorMean := average(distractorLengths)
	if distractorMean == 0 {
		distractorMean = 1
	}
	area := string(base.Area)

	return []float64{
		math.Log1p(float64(len(commandWords))), b2f(last == "?"), b2f(last == ":"), b2f(strings.HasSuffix(command, "...") || strings.HasSuffix(command, "…")),
		b2f(pendingCommand(command)), b2f(intersects(commandWords, negations)), b2f(intersects(commandWords, references) && !intersectsSet(stemSet, references)),
		b2f(len(baseCommandWords) > 0 && wordJaccard(commandWords, baseCommandWords) >= 0.8),
		math.Log1p(float64(len(answer))), b2f(float64(len(answer)) >= longest), float64(len(answer)) / distractorMean, math.Sqrt(average(squares)) / mean,
		wordJaccard(answer, commandWords), maxOf(commandOverlaps), answerSupport, distractorSupport,
		answerSupport - distractorSupport, maxOf(answerOverlaps), average(pairs), b2f(len(distinct) < len(alternatives)),
		wordJaccard(answer, foldedWords(baseKeyText)), longestRun(answer, stemWords),
		average(endsInPeriod), average(startsUpper), average(numeric),
		b2f(intersects(answer, absolutes)), average(absoluteDistractor), b2f(allNone),
		b2f(copiedFrom(stemWords, alternatives)), math.Log1p(float64(len(stemWords))), float64(key) / 4,
		b2f(area == "matematica"), b2f(area == "natureza"), b2f(area == "humanas"),
	}, nil
}

// styleOption gives an alternative the style of the training items: trailing
// periods and semicolons dropped, a capital first letter and one final period.
// Numeric alternatives stay as they are.
func styleOption(option string) string {
	a := strings.TrimSpace(strings.TrimRight(strings.TrimSpace(option), ".; "))
	if a == "" || numericOption.MatchString(a) {
		return a
	}
	first, size := utf8.DecodeRuneInString(a)
	return strings.ToUpper(string(first)) + a[size:] + "."
}

// fold lower-cases text and removes accents.
func fold(text string) string {
	folded, _, err := transform.String(foldMarks, strings.ToLower(text))
	if err != nil {
		return strings.ToLower(text)
	}
	return folded
}

// foldedWords returns the words of text in order, folded: runs of letters and
// digits, as Python's [^\W_]+ finds them.
func foldedWords(text string) []string {
	return strings.FieldsFunc(fold(text), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) })
}

func foldedKey(text string) string {
	set := setOf(foldedWords(text))
	words := make([]string, 0, len(set))
	for w := range set {
		words = append(words, w)
	}
	sort.Strings(words)
	return strings.Join(words, " ")
}

func setOf(words []string) map[string]bool {
	set := make(map[string]bool, len(words))
	for _, w := range words {
		set[w] = true
	}
	return set
}

// wordJaccard is the Jaccard similarity of two word lists as sets; two empty sets are identical.
func wordJaccard(a, b []string) float64 {
	sa, sb := setOf(a), setOf(b)
	if len(sa) == 0 && len(sb) == 0 {
		return 1
	}
	in := 0
	for w := range sa {
		if sb[w] {
			in++
		}
	}
	return float64(in) / float64(len(sa)+len(sb)-in)
}

func intersects(words []string, set map[string]bool) bool {
	for _, w := range words {
		if set[w] {
			return true
		}
	}
	return false
}

func intersectsSet(a, b map[string]bool) bool {
	for w := range a {
		if b[w] {
			return true
		}
	}
	return false
}

// longestRun is the longest run of the answer's words that appears unbroken in
// the base text, as a share of the answer.
func longestRun(answer, base []string) float64 {
	if len(answer) == 0 || len(base) == 0 {
		return 0
	}
	best := 0
	for i := range answer {
		for j := range base {
			k := 0
			for i+k < len(answer) && j+k < len(base) && answer[i+k] == base[j+k] {
				k++
			}
			best = max(best, k)
		}
	}
	return float64(best) / float64(len(answer))
}

// copiedFrom reports whether any option repeats copyWords consecutive words of the base text.
func copiedFrom(base []string, options []string) bool {
	if len(base) < copyWords {
		return false
	}
	runs := map[string]bool{}
	for i := 0; i+copyWords <= len(base); i++ {
		runs[strings.Join(base[i:i+copyWords], " ")] = true
	}
	for _, option := range options {
		w := foldedWords(option)
		for i := 0; i+copyWords <= len(w); i++ {
			if runs[strings.Join(w[i:i+copyWords], " ")] {
				return true
			}
		}
	}
	return false
}

// pendingCommand reports a command that ends on a function word with no final
// punctuation, which means the model cut it mid-sentence.
func pendingCommand(command string) bool {
	command = strings.TrimSpace(command)
	if command == "" {
		return false
	}
	if r, _ := utf8.DecodeLastRuneInString(command); strings.ContainsRune("?:.!…", r) {
		return false
	}
	fields := strings.Fields(strings.ToLower(command))
	last := strings.Trim(fields[len(fields)-1], ",;()\"'“”‘’«»")
	return pendingWords[last]
}

// splitStem splits a statement into its base text and its command: the command
// is the last paragraph, or the last sentence.
func splitStem(statement string) (text, command string) {
	r := []rune(strings.TrimSpace(statement))
	if i := lastIndexRune(r, '\n'); i > 0 && len(r)-i < 500 {
		return strings.TrimSpace(string(r[:i])), strings.TrimSpace(string(r[i+1:]))
	}
	trimmed := []rune(strings.TrimRight(string(r), ". "))
	if j := lastIndexRunes(trimmed, []rune(". ")); j > 0 {
		return strings.TrimSpace(string(r[:j+1])), strings.TrimSpace(string(r[j+2:]))
	}
	return string(r), ""
}

func lastIndexRune(r []rune, target rune) int {
	for i := len(r) - 1; i >= 0; i-- {
		if r[i] == target {
			return i
		}
	}
	return -1
}

func lastIndexRunes(r, target []rune) int {
	for i := len(r) - len(target); i >= 0; i-- {
		if string(r[i:i+len(target)]) == string(target) {
			return i
		}
	}
	return -1
}

func average(xs []float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	sum := 0.0
	for _, x := range xs {
		sum += x
	}
	return sum / float64(len(xs))
}

func maxOf(xs []float64) float64 {
	best := math.Inf(-1)
	for _, x := range xs {
		best = max(best, x)
	}
	return best
}

func b2f(b bool) float64 {
	if b {
		return 1
	}
	return 0
}
