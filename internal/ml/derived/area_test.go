package derived

import (
	"context"
	"strings"
	"testing"

	"logbook/internal/ml/enem"
)

func TestInstructionsAreChosenByArea(t *testing.T) {
	seen := map[string]enem.Area{}
	for _, area := range enem.Areas {
		q, d := questionInstructions(area), distractorInstructions(area)
		if q == "" || d == "" {
			t.Fatalf("%s: empty instructions", area)
		}
		if other, dup := seen[q]; dup {
			t.Fatalf("%s and %s share question instructions", area, other)
		}
		seen[q] = area
	}
	if !strings.Contains(questionInstructions(enem.AreaMatematica), "expressao") {
		t.Error("math instructions must route the numeric answer through expressao")
	}
	if !strings.Contains(distractorInstructions(enem.AreaMatematica), "proporção") {
		t.Error("math distractors must be typical calculation errors")
	}
	if !strings.Contains(distractorInstructions(enem.AreaHumanas), "extrapolação") {
		t.Error("humanas distractors keep the reading errors")
	}
}

func TestExactSciencePromptsDoNotPushTowardTextInterpretation(t *testing.T) {
	for _, area := range []enem.Area{enem.AreaMatematica, enem.AreaNatureza} {
		for _, p := range []string{questionInstructions(area), distractorInstructions(area)} {
			for _, banned := range []string{"No texto, o autor", "lendo e interpretando", "leituras equivocadas"} {
				if strings.Contains(p, banned) {
					t.Errorf("%s prompt contains %q", area, banned)
				}
			}
		}
	}
	if !strings.Contains(questionInstructions(enem.AreaHumanas), "No texto, o autor") {
		t.Error("humanas keeps the interpretation examples")
	}
}

func TestEveryAreaPromptForbidsCopyingTheSupportText(t *testing.T) {
	for _, area := range enem.Areas {
		if !strings.Contains(questionInstructions(area), "palavras próprias") || !strings.Contains(distractorInstructions(area), "palavras próprias") {
			t.Errorf("%s prompts lack the no-copy rule", area)
		}
	}
}

func TestCopiedFromSupportRejectsCopiedRunsAndAcceptsParaphrases(t *testing.T) {
	support := "A manifestação cultural do Marabaixo reúne famílias negras do Amapá em rodas de dança, cantos e rezas durante o ciclo de festas."
	copied := []string{"Mitocôndria.", "Reúne famílias negras do Amapá em rodas de dança, cantos e rezas."}
	if !copiedFromSupport(support, copied) {
		t.Error("a sentence copied from the support text must be flagged")
	}
	paraphrase := []string{"Preserva a memória coletiva de comunidades negras amapaenses.", "Mostra famílias do Amapá em rodas de dança."}
	if copiedFromSupport(support, paraphrase) {
		t.Error("a paraphrase sharing a few words must not be flagged")
	}
	if copiedFromSupport("curto", []string{"curto"}) {
		t.Error("short runs are not copies")
	}
}

func TestStagedGenerateRejectsAlternativesCopiedFromTheSupportText(t *testing.T) {
	base := baseQuestion("2023-q9", enem.AreaHumanas, 2023)
	base.Stem = "A manifestação cultural do Marabaixo reúne famílias negras do Amapá em rodas de dança, cantos e rezas durante o ciclo de festas.\nO texto evidencia que a manifestação"
	questions := `[{"habilidade":"inferência","comando":"O texto evidencia que a manifestação cumpre qual papel?","resposta":"Reúne famílias negras do Amapá em rodas de dança, cantos e rezas durante o ciclo","trecho":"reúne famílias negras do Amapá","justificativa":"x","expressao":"","unidade":""},
 {"habilidade":"b","comando":"Que papel o Marabaixo cumpre?","resposta":"Preserva a memória coletiva","trecho":"reúne famílias negras do Amapá","justificativa":"x","expressao":"","unidade":""},
 {"habilidade":"c","comando":"O que o Marabaixo representa?","resposta":"Resistência cultural","trecho":"reúne famílias negras do Amapá","justificativa":"x","expressao":"","unidade":""}]`
	distractors := `[
 {"distratores":["Entretém turistas","Substitui a escola","Dispensa a tradição oral","Ignora a comunidade"]},
 {"distratores":["Apenas lazer","Mero comércio","Culto estrangeiro","Disputa política"]},
 {"distratores":["Folclore extinto","Moda recente","Ritual privado","Teatro erudito"]}]`
	completer := &stagedCompleter{questions: questions, distractors: distractors,
		solve: solveCorrectly("Preserva a memória coletiva.", "Resistência cultural.")}
	got, err := StagedGenerator{Completer: completer}.Generate(context.Background(), base, SplitDev, "m")
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Rejected) != 1 || got.Rejected[0].Reason != "alternative copies the support text" {
		t.Fatalf("rejected = %+v, want the copied answer rejected", got.Rejected)
	}
}

func TestQuoteIsOptionalForExactSciencesAndRequiredForReadingAreas(t *testing.T) {
	if quoteRequired(enem.AreaMatematica) || quoteRequired(enem.AreaNatureza) {
		t.Error("exact sciences do not need a quoted passage")
	}
	if !quoteRequired(enem.AreaHumanas) || !quoteRequired(enem.AreaLinguagens) {
		t.Error("humanas and linguagens keep the quoted passage")
	}
	noQuote := strings.ReplaceAll(stagedQuestions, `"trecho":"Qual organela produz ATP"`, `"trecho":""`)
	for area, wantRejected := range map[enem.Area]int{enem.AreaNatureza: 0, enem.AreaHumanas: 1} {
		completer := &stagedCompleter{questions: noQuote, distractors: stagedDistractorsOK,
			solve: solveCorrectly("Mitocôndria.", "5500 litros por minuto", "Ribossomo.")}
		got, _ := StagedGenerator{Completer: completer}.Generate(context.Background(), baseQuestion("2023-q1", area, 2023), SplitDev, "m")
		if len(got.Rejected) != wantRejected {
			t.Errorf("%s: rejected = %+v, want %d", area, got.Rejected, wantRejected)
		}
	}
}

func TestExactAreaDistractorsCoverTheTypicalMistakes(t *testing.T) {
	math := distractorInstructions(enem.AreaMatematica)
	for _, want := range []string{"deslize aritmético", "sinal trocado", "arredondamento", "área no lugar do perímetro", "juros simples no lugar de compostos"} {
		if !strings.Contains(math, want) {
			t.Errorf("math distractors lack %q", want)
		}
	}
	nature := distractorInstructions(enem.AreaNatureza)
	for _, want := range []string{"Química", "mesmo grupo da tabela periódica", "íon no lugar de átomo", "soluto e solvente", "massa e mol", "exotérmico e endotérmico"} {
		if !strings.Contains(nature, want) {
			t.Errorf("natureza distractors lack %q", want)
		}
	}
}
