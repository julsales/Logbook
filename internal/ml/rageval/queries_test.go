package rageval

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestDerivedFromSourceCasesNeedNoReviewButStayHonest(t *testing.T) {
	derived := Case{ID: "q", Query: "study", Relevant: []string{"a"}, DataKind: "synthetic", RelevanceBasis: DerivedFromSource}
	report, err := Evaluate(context.Background(), []Case{derived}, []string{"a"}, func(context.Context, string) ([]string, error) { return []string{"a"}, nil })
	if err != nil || report.HitAt8 != 1 || report.Derived != 1 || report.Synthetic != 1 {
		t.Fatalf("derived case rejected: %+v, %v", report, err)
	}
	for name, mutate := range map[string]func(*Case){
		"claims review":     func(c *Case) { c.Reviewed = true },
		"claims a rater":    func(c *Case) { c.JudgedBy = "rater-1" },
		"two sources":       func(c *Case) { c.Relevant = []string{"a", "b"} },
		"claims real query": func(c *Case) { c.DataKind = "real" },
		"unknown basis":     func(c *Case) { c.RelevanceBasis = "model-judged" },
	} {
		broken := derived
		mutate(&broken)
		if ValidateCases([]Case{broken}) == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

func TestSourceOrderIsSeededSkipsRepeatedTextAndSpreadsGroups(t *testing.T) {
	items := []Item{
		{ID: "a1", Group: "a", Text: "first"}, {ID: "a2", Group: "a", Text: "second"}, {ID: "a3", Group: "a", Text: "third"},
		{ID: "b1", Group: "b", Text: "fourth"}, {ID: "c1", Group: "c", Text: "Same words."}, {ID: "d1", Group: "d", Text: "same  words"},
	}
	order := Order(items, 7)
	if len(order) != 4 {
		t.Fatalf("items with indistinguishable text must be skipped: %+v", order)
	}
	reversed := []Item{items[5], items[4], items[3], items[2], items[1], items[0]}
	if !reflect.DeepEqual(order, Order(reversed, 7)) {
		t.Fatal("order depends on the input order")
	}
	if order[0].Group == order[1].Group {
		t.Fatalf("one group repeated before the others were used: %+v", order)
	}
}

func TestGenerateQueryRejectsCopiedTextAndGivesUp(t *testing.T) {
	source := "A fotossíntese converte a energia luminosa em energia química nos cloroplastos das plantas."
	replies := []string{
		`{"topic":"a fotossíntese converte a energia luminosa em energia química"}`,
		`not json`,
		`{"topic":"produção de alimento pelos vegetais."}`,
	}
	calls := 0
	generate := func(context.Context, string, string, map[string]any) (string, error) {
		calls++
		return replies[calls-1], nil
	}
	query, err := GenerateQuery(context.Background(), generate, ENEMStyle, source)
	if err != nil || query != "Estou estudando produção de alimento pelos vegetais. Que questão do ENEM aborda esse conteúdo?" {
		t.Fatalf("query=%q err=%v", query, err)
	}
	copying := func(context.Context, string, string, map[string]any) (string, error) {
		return `{"question":"` + source + `"}`, nil
	}
	if _, err := GenerateQuery(context.Background(), copying, ChatStyle, source); !errors.Is(err, ErrUnusableQuery) {
		t.Fatalf("copied source accepted: %v", err)
	}
	long := func(context.Context, string, string, map[string]any) (string, error) {
		return `{"topic":"` + strings.Repeat("palavra ", 40) + `"}`, nil
	}
	if _, err := GenerateQuery(context.Background(), long, ENEMStyle, source); !errors.Is(err, ErrUnusableQuery) {
		t.Fatalf("oversized topic accepted: %v", err)
	}
	down := errors.New("model down")
	failing := func(context.Context, string, string, map[string]any) (string, error) { return "", down }
	if _, err := GenerateQuery(context.Background(), failing, ChatStyle, source); !errors.Is(err, down) {
		t.Fatalf("model failure must stop the run: %v", err)
	}
}
