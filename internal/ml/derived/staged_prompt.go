package derived

// The question and distractor instructions depend on the area (area_prompt.go);
// the base question and the questions being completed always travel as the
// delimited document.

const stagedSolveInstructions = `Resolva a questão de múltipla escolha do documento (texto-base, comando e alternativas).
Responda com a letra da alternativa correta e diga se mais de uma alternativa poderia ser considerada correta.
Responda só com o JSON pedido.`

func schemaObject(properties map[string]any, required ...string) map[string]any {
	return map[string]any{"type": "object", "properties": properties, "required": required}
}

func schemaArray(items any, n int) map[string]any {
	return map[string]any{"type": "array", "items": items, "minItems": n, "maxItems": n}
}

var schemaString = map[string]any{"type": "string"}

var questionSchema = schemaArray(schemaObject(map[string]any{
	"habilidade": schemaString, "comando": schemaString, "resposta": schemaString, "trecho": schemaString,
	"justificativa": schemaString, "expressao": schemaString, "unidade": schemaString,
}, "habilidade", "comando", "resposta", "trecho", "justificativa", "expressao", "unidade"), PerBase)

var distractorSchema = schemaArray(schemaObject(map[string]any{
	"distratores": schemaArray(schemaString, Alternatives-1),
}, "distratores"), PerBase)

var solveSchema = schemaObject(map[string]any{
	"letra":               map[string]any{"type": "string", "enum": []string{"A", "B", "C", "D", "E"}},
	"mais_de_uma_correta": map[string]any{"type": "boolean"},
}, "letra", "mais_de_uma_correta")
