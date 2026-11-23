package derived

import (
	"context"
	"strings"
	"testing"
)

type verdictCompleter struct {
	correct   map[string]string // question -> letters judged correct
	disagrees map[string]bool   // question -> command and alternatives do not agree
	offArea   map[string]bool   // question -> command does not test the skill of the area
}

func (v verdictCompleter) CompleteJSON(_ context.Context, _, _, document string, _ any, _ bool) (string, error) {
	letters := ""
	for q, l := range v.correct {
		if strings.Contains(document, q) {
			letters = l
		}
	}
	var parts []string
	for _, l := range "ABCDE" {
		parts = append(parts, `{"letra":"`+string(l)+`","correta":`+map[bool]string{true: "true", false: "false"}[strings.ContainsRune(letters, l)]+`,"motivo":"x"}`)
	}
	agrees := "true"
	for q := range v.disagrees {
		if strings.Contains(document, q) {
			agrees = "false"
		}
	}
	keeps := "true"
	for q := range v.offArea {
		if strings.Contains(document, q) {
			keeps = "false"
		}
	}
	return `{"concorda_com_comando":` + agrees + `,"mantem_a_area":` + keeps + `,"julgamentos":[` + strings.Join(parts, ",") + `]}`, nil
}

func pair(q, key string) Pair {
	return Pair{Question: q, Key: key, Alternatives: []string{"a", "b", "c", "d", "e"}, Context: "texto", Signals: &Signals{}}
}

func TestVerifyKeepsOnlyItemsWithExactlyTheKeyCorrect(t *testing.T) {
	g := Generation{FormatValid: true,
		Pairs: []Pair{pair("certa", "B"), pair("duas", "A"), pair("errada", "C")},
		Rejected: []Rejected{
			{Pair: pair("resgatada", "D"), Reason: "self-check chose another letter"},
			{Pair: pair("repetida", "E"), Reason: "repeated alternative"},
		}}
	v := Verifier{Model: "deepseek", Completer: verdictCompleter{correct: map[string]string{"certa": "B", "duas": "AC", "errada": "D", "resgatada": "D", "repetida": "E"}}}
	got, err := v.Verify(context.Background(), g)
	if err != nil {
		t.Fatal(err)
	}
	var kept []string
	for _, p := range got.Pairs {
		kept = append(kept, p.Question)
		if p.Signals.Verifier != "deepseek" {
			t.Fatalf("pair %q lacks the verifier signal", p.Question)
		}
	}
	if strings.Join(kept, ",") != "certa,resgatada" {
		t.Fatalf("kept = %v, want certa and the self-check item the verifier rescued", kept)
	}
	reasons := map[string]string{}
	for _, r := range got.Rejected {
		reasons[r.Question] = r.Reason
	}
	if reasons["duas"] != "verifier found 2 correct alternatives" || reasons["errada"] != "verifier disagrees with the key" || reasons["repetida"] != "repeated alternative" {
		t.Fatalf("reasons = %v", reasons)
	}
}

func TestVerifyRejectsItemsWhoseAlternativesDoNotCompleteTheCommand(t *testing.T) {
	g := Generation{FormatValid: true, Pairs: []Pair{pair("concorda", "B"), pair("desconcorda", "B")}}
	v := Verifier{Model: "deepseek", Completer: verdictCompleter{
		correct:   map[string]string{"concorda": "B", "desconcorda": "B"},
		disagrees: map[string]bool{"desconcorda": true},
	}}
	got, err := v.Verify(context.Background(), g)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Pairs) != 1 || got.Pairs[0].Question != "concorda" {
		t.Fatalf("kept = %+v, want only the item whose alternatives agree with the command", got.Pairs)
	}
	if agrees := got.Pairs[0].Signals.CommandAgrees; agrees == nil || !*agrees {
		t.Fatalf("CommandAgrees = %v, want recorded true", agrees)
	}
	if len(got.Rejected) != 1 || got.Rejected[0].Reason != "command and alternatives do not agree grammatically" {
		t.Fatalf("rejected = %+v", got.Rejected)
	}
	if agrees := got.Rejected[0].Signals.CommandAgrees; agrees == nil || *agrees {
		t.Fatalf("CommandAgrees = %v, want recorded false", agrees)
	}
}

func TestVerifyRejectsExactScienceItemsThatOnlyTestReading(t *testing.T) {
	g := Generation{FormatValid: true, Area: "matematica", Pairs: []Pair{pair("calcula", "B"), pair("so leitura", "B")}}
	v := Verifier{Model: "deepseek", Completer: verdictCompleter{
		correct: map[string]string{"calcula": "B", "so leitura": "B"},
		offArea: map[string]bool{"so leitura": true},
	}}
	got, err := v.Verify(context.Background(), g)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Pairs) != 1 || got.Pairs[0].Question != "calcula" || got.Pairs[0].Signals.KeepsArea == nil || !*got.Pairs[0].Signals.KeepsArea {
		t.Fatalf("kept = %+v", got.Pairs)
	}
	if len(got.Rejected) != 1 || got.Rejected[0].Reason != "command does not test the skill of the area" || *got.Rejected[0].Signals.KeepsArea {
		t.Fatalf("rejected = %+v", got.Rejected)
	}
}

func TestVerifierTellsTheModelWhichAreaTheItemBelongsTo(t *testing.T) {
	var seen string
	c := capture{&seen}
	_, _ = Verifier{Model: "m", Completer: c}.Verify(context.Background(), Generation{FormatValid: true, Area: "natureza", Pairs: []Pair{pair("q", "A")}})
	if !strings.Contains(seen, "Ciências da Natureza") {
		t.Fatalf("document = %q, want the area label", seen)
	}
}

type capture struct{ document *string }

func (c capture) CompleteJSON(_ context.Context, _, _, document string, _ any, _ bool) (string, error) {
	*c.document = document
	return "{}", nil
}
