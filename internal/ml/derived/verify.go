package derived

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

// Verifier re-judges generated items with another, usually larger, model:
// for each item it sees the support text, the command and the five
// alternatives, and judges every alternative. An item passes when exactly one
// alternative is judged correct and it is the key. The generator's own blind
// self-check rejects many good items, so items it discarded are judged again;
// items discarded by structural checks stay discarded.
type Verifier struct {
	Completer StructuredCompleter
	Model     string
}

const verifyInstructions = `Você é um revisor de itens do ENEM. Leia o texto-base, o comando e as cinco alternativas.
Primeiro, julgue UMA vez o item inteiro: "concorda_com_comando" é verdadeiro só se o comando é uma frase completa (pergunta ou termina em ":" ou "...") e TODAS as cinco alternativas têm a mesma forma gramatical e completam o comando sem nenhum ajuste (por exemplo, comando sobre a intenção do autor com alternativas iniciadas por verbo no infinitivo; comando terminado em artigo ou preposição com alternativas iniciadas por substantivo).
Depois, também UMA vez para o item: "mantem_a_area" é falso quando a área é Matemática ou Ciências da Natureza e o comando só testa a leitura do enunciado, sem exigir cálculo, modelagem ou aplicação de um conceito da área; nas demais áreas é verdadeiro quando o comando exige interpretar o texto.
Para CADA alternativa, decida se ela responde corretamente ao comando, considerando o texto-base e o conhecimento escolar. Seja rigoroso: uma alternativa defensável também conta como correta.
Responda só com o JSON pedido, com "concorda_com_comando", "mantem_a_area" e exatamente 5 julgamentos, na ordem A, B, C, D, E.`

var verifySchema = schemaObject(map[string]any{
	"concorda_com_comando": map[string]any{"type": "boolean"},
	"mantem_a_area":        map[string]any{"type": "boolean"},
	"julgamentos": schemaArray(schemaObject(map[string]any{
		"letra":   map[string]any{"type": "string", "enum": []string{"A", "B", "C", "D", "E"}},
		"correta": map[string]any{"type": "boolean"},
		"motivo":  schemaString,
	}, "letra", "correta", "motivo"), Alternatives),
}, "concorda_com_comando", "mantem_a_area", "julgamentos")

// selfCheckReasons are the rejections the verifier may overturn.
var selfCheckReasons = []string{"self-check chose another letter", "self-check saw more than one correct alternative", errNoVerdict.Error()}

func overturnable(reason string) bool {
	for _, r := range selfCheckReasons {
		if reason == r {
			return true
		}
	}
	return false
}

// Verify returns g with Pairs replaced by the items the verifier passes and
// every other judged item moved to Rejected with the verifier's reason. Only
// cancelling ctx returns an error; a verifier failure rejects that item.
func (v Verifier) Verify(ctx context.Context, g Generation) (Generation, error) {
	if !g.FormatValid {
		return g, nil
	}
	candidates := append([]Pair(nil), g.Pairs...)
	var kept []Rejected
	for _, r := range g.Rejected {
		if overturnable(r.Reason) {
			candidates = append(candidates, r.Pair)
		} else {
			kept = append(kept, r)
		}
	}
	out := g
	out.Pairs, out.Rejected = nil, kept
	for _, item := range candidates {
		j, err := v.judge(ctx, g.Area, item)
		correct, agrees := j.correct, j.agrees
		if ctx.Err() != nil {
			return Generation{}, ctx.Err()
		}
		if item.Signals == nil {
			item.Signals = &Signals{}
		}
		item.Signals.Verifier, item.Signals.VerifierCorrect = v.Model, correct
		item.Signals.CommandAgrees = agrees
		item.Signals.KeepsArea = j.keepsArea
		switch {
		case err != nil:
			out.Rejected = append(out.Rejected, Rejected{Pair: item, Reason: "verifier failed"})
		case agrees != nil && !*agrees:
			out.Rejected = append(out.Rejected, Rejected{Pair: item, Reason: "command and alternatives do not agree grammatically"})
		case j.keepsArea != nil && !*j.keepsArea:
			out.Rejected = append(out.Rejected, Rejected{Pair: item, Reason: "command does not test the skill of the area"})
		case len(correct) == 1 && correct[0] == item.Key:
			out.Pairs = append(out.Pairs, item)
		case len(correct) == 0:
			out.Rejected = append(out.Rejected, Rejected{Pair: item, Reason: "verifier found no correct alternative"})
		case len(correct) > 1:
			out.Rejected = append(out.Rejected, Rejected{Pair: item, Reason: fmt.Sprintf("verifier found %d correct alternatives", len(correct))})
		default:
			out.Rejected = append(out.Rejected, Rejected{Pair: item, Reason: "verifier disagrees with the key"})
		}
	}
	return out, nil
}

// judgement is the verifier's verdict on one item: the letters judged correct
// and the per-item judgments, nil when the verifier did not answer them.
type judgement struct {
	correct   []string
	agrees    *bool // the alternatives complete the command with no adjustment
	keepsArea *bool // the command tests the skill of the area
}

func (v Verifier) judge(ctx context.Context, area string, item Pair) (judgement, error) {
	var b strings.Builder
	b.WriteString("Área: " + areaLabel(area) + "\n\nTexto-base:\n" + item.Context + "\n\nComando: " + item.Question + "\n")
	for i, a := range item.Alternatives {
		fmt.Fprintf(&b, "%c) %s\n", 'A'+i, a)
	}
	reply, err := v.Completer.CompleteJSON(ctx, v.Model, verifyInstructions, b.String(), verifySchema, true)
	if err != nil {
		return judgement{}, err
	}
	var verdict struct {
		Concorda    *bool `json:"concorda_com_comando"`
		MantemArea  *bool `json:"mantem_a_area"`
		Julgamentos []struct {
			Letra   string `json:"letra"`
			Correta bool   `json:"correta"`
		} `json:"julgamentos"`
	}
	if err := json.Unmarshal([]byte(reply), &verdict); err != nil || len(verdict.Julgamentos) != Alternatives {
		return judgement{}, fmt.Errorf("verifier reply: %v", err)
	}
	j := judgement{agrees: verdict.Concorda, keepsArea: verdict.MantemArea}
	for _, x := range verdict.Julgamentos {
		if x.Correta {
			j.correct = append(j.correct, x.Letra)
		}
	}
	return j, nil
}
