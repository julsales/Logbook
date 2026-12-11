package derived

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"logbook/internal/ml/enem"
)

func baseQuestion(id string, area enem.Area, year int) enem.Question {
	return enem.Question{
		ID: id, Year: year, Number: 1, Area: area, Stem: "Qual organela produz ATP?",
		Alternatives: []string{"Ribossomo", "Mitocôndria", "Lisossomo", "Núcleo", "Vacúolo"}, AnswerKey: "B",
	}
}

const validReply = `<think>vou pensar</think>Aqui está:
` + "```json" + `
[{"pergunta":"Em que organela ocorre a respiração celular aeróbica?","alternativas":["Ribossomo","Mitocôndria","Lisossomo","Complexo de Golgi","Núcleo"],"correta":"B"},
 {"pergunta":"Qual molécula energética a mitocôndria produz?","alternativas":["A) Glicose","B) Amido","C) ATP","D) Ureia","E) Celulose"],"correta":"C"},
 {"pergunta":"Que organela sintetiza proteínas a partir do RNA mensageiro?","alternativas":["Vacúolo","Centríolo","Peroxissomo","Lisossomo","Ribossomo"],"correta":"E) Ribossomo"}]
` + "```"

// mcReply builds a reply of three multiple-choice items from (question, correct letter) pairs.
func mcReply(items ...[2]string) string {
	parts := make([]string, len(items))
	for i, item := range items {
		parts[i] = fmt.Sprintf(`{"pergunta":%q,"alternativas":["a%d","b%d","c%d","d%d","e%d"],"correta":%q}`, item[0], i, i, i, i, i, item[1])
	}
	return "[" + strings.Join(parts, ",") + "]"
}

func TestParseReplyAcceptsWrappedMultipleChoiceTriple(t *testing.T) {
	pairs, err := ParseReply(validReply)
	if err != nil {
		t.Fatalf("ParseReply() error = %v", err)
	}
	if len(pairs) != 3 {
		t.Fatalf("len(pairs) = %d, want 3", len(pairs))
	}
	second := pairs[1]
	if second.Key != "C" || second.Answer != "ATP" || second.Alternatives[0] != "Glicose" || len(second.Alternatives) != 5 {
		t.Fatalf("pairs[1] = %+v, want key C, answer ATP and letters stripped", second)
	}
	if third := pairs[2]; third.Key != "E" || third.Answer != "Ribossomo" {
		t.Fatalf("pairs[2] = %+v, want key E read from \"E) Ribossomo\"", third)
	}
}

func TestParseReplyRejectsInvalidFormats(t *testing.T) {
	ok := [2]string{"q?", "A"}
	cases := map[string]string{
		"no json":              "Desculpe, não consigo.",
		"two items":            mcReply(ok, ok),
		"broken json":          `[{"pergunta":"a?",}]`,
		"empty question":       mcReply([2]string{"", "A"}, ok, ok),
		"no correct letter":    mcReply([2]string{"q?", ""}, ok, ok),
		"letter out of A–E":    mcReply([2]string{"q?", "F"}, ok, ok),
		"open answer only":     `[{"pergunta":"a?","resposta":"b"},{"pergunta":"c?","resposta":"d"},{"pergunta":"e?","resposta":"f"}]`,
		"four alternatives":    `[{"pergunta":"a?","alternativas":["1","2","3","4"],"correta":"A"},` + strings.TrimPrefix(mcReply(ok, ok), "["),
		"repeated alternative": `[{"pergunta":"a?","alternativas":["Sol","Lua","sol","Terra","Marte"],"correta":"B"},` + strings.TrimPrefix(mcReply(ok, ok), "["),
		"too long":             mcReply([2]string{strings.Repeat("x", maxQuestionRunes+1), "A"}, ok, ok),
		"think only []":        `<think>` + mcReply(ok, ok, ok) + `</think>`,
	}
	for name, reply := range cases {
		if _, err := ParseReply(reply); err == nil {
			t.Fatalf("%s: ParseReply() error = nil", name)
		}
	}
}

func TestParseReplyAcceptsEnglishKeys(t *testing.T) {
	reply := `[{"question":"a?","alternatives":["1","2","3","4","5"],"correct":"A"},{"question":"c?","alternatives":["1","2","3","4","5"],"correct":"b"},{"question":"e?","alternatives":["1","2","3","4","5"],"correct":"C"}]`
	pairs, err := ParseReply(reply)
	if err != nil {
		t.Fatalf("ParseReply(english keys) error = %v", err)
	}
	if pairs[1].Key != "B" || pairs[1].Answer != "2" {
		t.Fatalf("pairs[1] = %+v, want key B answer 2", pairs[1])
	}
}

func TestDiverseFlagsNearDuplicatesIgnoringCaseAndAccents(t *testing.T) {
	distinct := []Pair{{Question: "Onde ocorre a respiração celular?"}, {Question: "Qual molécula a mitocôndria produz?"}, {Question: "Que organela tem DNA próprio?"}}
	if !Diverse(distinct) {
		t.Fatal("Diverse(distinct) = false")
	}
	duplicated := []Pair{{Question: "Onde ocorre a respiração celular?"}, {Question: "ONDE ocorre a respiracao celular"}, {Question: "Que organela tem DNA próprio?"}}
	if Diverse(duplicated) {
		t.Fatal("Diverse(near duplicates) = true")
	}
}

func TestDiverseFlagsTriplesThatRepeatTheSameAnswer(t *testing.T) {
	sameAnswer := []Pair{
		{Question: "Qual é o principal fator que impede a recuperação do solo degradado?", Answer: "diminuição da fertilidade"},
		{Question: "O que torna difícil recuperar um solo após desmatamento e despejos sem tratamento?", Answer: "Diminuição da fertilidade."},
		{Question: "Que atividade costuma iniciar a degradação do solo?", Answer: "o desmatamento"},
	}
	if Diverse(sameAnswer) {
		t.Fatal("Diverse(same answer twice) = true")
	}
	letterPrefixed := []Pair{
		{Question: "Que processo geológico formou o Himalaia?", Answer: "B) Encontro de placas tectônicas"},
		{Question: "Por que o Everest ainda cresce alguns milímetros por ano?", Answer: "encontro de placas tectonicas"},
		{Question: "Em que continente fica a cordilheira do Himalaia?", Answer: "Ásia"},
	}
	if Diverse(letterPrefixed) {
		t.Fatal("Diverse(same answer with an alternative letter) = true")
	}
	distinct := []Pair{
		{Question: "Que processo geológico formou o Himalaia?", Answer: "Encontro de placas tectônicas"},
		{Question: "Qual é a altitude aproximada do Everest?", Answer: "8 848 metros"},
		{Question: "Em que continente fica a cordilheira do Himalaia?", Answer: "Ásia"},
	}
	if !Diverse(distinct) {
		t.Fatal("Diverse(distinct questions and answers) = false")
	}
}

func TestInstructionsAskForENEMStyleMultipleChoiceItems(t *testing.T) {
	text := Instructions()
	for _, want := range []string{"texto-base", "contexto", "respostas diferentes", "aspectos diferentes", "5 alternativas", "uma única alternativa correta", "distratores", `"correta"`} {
		if !strings.Contains(text, want) {
			t.Errorf("Instructions() missing %q", want)
		}
	}
}

func TestSplitStemAndComposeStemPreserveBaseText(t *testing.T) {
	stem := "As Brigadas Internacionais lutaram na Espanha. SOUZA, I. História Viva, 2009.\nA formação dessas unidades evidenciou o(a)"
	baseText, command := SplitStem(stem)
	if baseText != "As Brigadas Internacionais lutaram na Espanha. SOUZA, I. História Viva, 2009." {
		t.Fatalf("baseText = %q", baseText)
	}
	if command != "A formação dessas unidades evidenciou o(a)" {
		t.Fatalf("command = %q", command)
	}
	composed := ComposeStem(stem, "De acordo com o texto, qual foi a composição política dessas unidades?")
	want := baseText + "\n\nDe acordo com o texto, qual foi a composição política dessas unidades?"
	if composed != want {
		t.Fatalf("ComposeStem() = %q, want %q", composed, want)
	}
	// Do not duplicate the base text if the model already included it.
	if again := ComposeStem(stem, composed); again != composed {
		t.Fatalf("ComposeStem(already prefixed) = %q, want %q", again, composed)
	}
	// Single-line stem with two sentences splits at the last sentence boundary.
	singleLine := "A água bruta tem sólidos suspensos. Para torná-la potável, qual etapa remove esses sólidos?"
	b2, c2 := SplitStem(singleLine)
	if b2 != "A água bruta tem sólidos suspensos." || c2 != "Para torná-la potável, qual etapa remove esses sólidos?" {
		t.Fatalf("SplitStem(singleLine) = (%q, %q)", b2, c2)
	}
	// Short one-sentence stem has no separate base text.
	b3, c3 := SplitStem("Qual organela produz ATP?")
	if b3 != "" || c3 != "Qual organela produz ATP?" {
		t.Fatalf("SplitStem(one sentence) = (%q, %q)", b3, c3)
	}
	if got := ComposeStem("Qual organela produz ATP?", "Onde ocorre a respiração?"); got != "Onde ocorre a respiração?" {
		t.Fatalf("ComposeStem(one sentence) = %q", got)
	}
}

type scriptedCompleter struct {
	reply string
	err   error
	got   struct{ model, instructions, document string }
}

func (c *scriptedCompleter) Complete(_ context.Context, model, instructions, document string) (string, error) {
	c.got.model, c.got.instructions, c.got.document = model, instructions, document
	return c.reply, c.err
}

func steppingClock(step time.Duration) func() time.Time {
	current := time.Unix(0, 0)
	return func() time.Time {
		current = current.Add(step)
		return current
	}
}

func TestGenerateRecordsValidDiverseTripleAndLatency(t *testing.T) {
	completer := &scriptedCompleter{reply: validReply}
	g := Generator{Completer: completer, Now: steppingClock(2 * time.Second)}
	got, err := g.Generate(context.Background(), baseQuestion("2023-q1", enem.AreaNatureza, 2023), SplitDev, "qwen3:4b")
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	if !got.FormatValid || !got.Diverse || len(got.Pairs) != 3 || got.Seconds != 2 || !got.Synthetic {
		t.Fatalf("generation = %+v", got)
	}
	if completer.got.model != "qwen3:4b" || !strings.Contains(completer.got.document, "Gabarito: B) Mitocôndria") {
		t.Fatalf("completer saw model=%q document=%q", completer.got.model, completer.got.document)
	}
	if strings.Contains(completer.got.instructions, "Mitocôndria") {
		t.Fatal("base question leaked into trusted instructions")
	}
}

func TestGenerateRecordsFormatAndModelFailuresWithoutError(t *testing.T) {
	g := Generator{Completer: &scriptedCompleter{reply: "sem json"}}
	got, err := g.Generate(context.Background(), baseQuestion("q", enem.AreaNatureza, 2023), SplitDev, "qwen3:1.7b")
	if err != nil || got.FormatValid || got.FormatError == "" || got.Pairs != nil {
		t.Fatalf("Generate(bad format) = %+v, %v", got, err)
	}
	g = Generator{Completer: &scriptedCompleter{err: errors.New("boom")}}
	got, err = g.Generate(context.Background(), baseQuestion("q", enem.AreaNatureza, 2023), SplitDev, "qwen3:1.7b")
	if err != nil || got.FormatValid || got.FormatError != "model error" {
		t.Fatalf("Generate(model error) = %+v, %v", got, err)
	}
}

func TestGenerateStopsOnCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	g := Generator{Completer: &scriptedCompleter{err: context.Canceled}}
	if _, err := g.Generate(ctx, baseQuestion("q", enem.AreaNatureza, 2023), SplitDev, "qwen3:4b"); !errors.Is(err, context.Canceled) {
		t.Fatalf("Generate(cancelled) error = %v", err)
	}
}

func TestSummarizeComputesRatesAndTargetsPerModel(t *testing.T) {
	var gens []Generation
	for i := 0; i < 20; i++ {
		gens = append(gens, Generation{Model: "qwen3:4b", FormatValid: true, Diverse: true, Seconds: float64(i + 1), Synthetic: true})
	}
	gens = append(gens,
		Generation{Model: "qwen3:1.7b", FormatValid: true, Diverse: false, Seconds: 40},
		Generation{Model: "qwen3:1.7b", FormatValid: false, Seconds: 50},
	)
	reports := Summarize(gens)
	if len(reports) != 2 || reports[0].Model != "qwen3:1.7b" {
		t.Fatalf("reports = %+v", reports)
	}
	small, large := reports[0], reports[1]
	if small.FormatRate != 0.5 || small.DiversityRate != 0 || small.MeetsFormat || small.MeetsLatency {
		t.Fatalf("small = %+v", small)
	}
	if large.FormatRate != 1 || large.DiversityRate != 1 || !large.MeetsFormat || !large.MeetsDiversity || !large.MeetsLatency {
		t.Fatalf("large = %+v", large)
	}
	if large.MedianSeconds != 10 || large.P90Seconds != 18 || !large.Synthetic {
		t.Fatalf("large latency = %+v", large)
	}
}

func TestSummarizeSeparatesDevelopmentFromTest(t *testing.T) {
	reports := Summarize([]Generation{
		{Model: "qwen3:4b", Split: SplitDev, FormatValid: true, Diverse: true},
		{Model: "qwen3:4b", Split: SplitTest, FormatValid: false},
	})
	if len(reports) != 2 || reports[0].Split != SplitDev || reports[1].Split != SplitTest {
		t.Fatalf("reports = %+v", reports)
	}
	if reports[0].FormatRate != 1 || reports[1].FormatRate != 0 {
		t.Fatalf("held-out result blended into development: %+v", reports)
	}
}

func TestGenerateRecordsTimeoutWithoutStoppingTheBatch(t *testing.T) {
	g := Generator{Completer: blockingCompleter{}, Timeout: time.Millisecond}
	got, err := g.Generate(context.Background(), baseQuestion("q", enem.AreaNatureza, 2023), SplitDev, "qwen3:4b")
	if err != nil || got.FormatValid || got.FormatError != "timeout" {
		t.Fatalf("Generate(stalled model) = %+v, %v", got, err)
	}
}

func TestStratifiedSampleTreatsNonPositiveSizeAsEmpty(t *testing.T) {
	if got := StratifiedSample([]enem.Question{baseQuestion("q", enem.AreaNatureza, 2023)}, -1, 1); len(got) != 0 {
		t.Fatalf("StratifiedSample(-1) = %+v", got)
	}
}

type blockingCompleter struct{}

func (blockingCompleter) Complete(ctx context.Context, _, _, _ string) (string, error) {
	<-ctx.Done()
	return "", ctx.Err()
}
