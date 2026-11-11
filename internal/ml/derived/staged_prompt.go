package derived

// Trusted instructions for the staged generator; the base question and the
// questions being completed always travel as the delimited document.

const stagedQuestionInstructions = `Você cria questões de estudo no estilo do ENEM a partir de uma questão base.
Primeiro entenda a questão base: leia o enunciado, as alternativas e o gabarito, e resolva-a mentalmente para saber por que o gabarito está certo.
Você não faz contas de cabeça: toda conta vai no campo "expressao" e é calculada por uma calculadora.
Depois escreva exatamente 3 perguntas derivadas, em português, que:
- cobrem o mesmo conteúdo da questão base, cada uma um aspecto diferente, com respostas diferentes entre si;
- podem ser respondidas sem ver a questão base: inclua na própria pergunta, resumido, o texto, a situação ou os dados necessários;
- têm uma única resposta correta, curta;
- não contradizem o gabarito da questão base;
- não citam "o texto", "a questão base" nem letras de alternativas.
Para cada pergunta dê a resposta correta e uma justificativa curta (1 ou 2 frases) de por que ela está certa.
Se a resposta for um número calculado, preencha "expressao" só com números e + - * / ( ) usando ponto decimal (ex.: "(a + b) * c", trocando as letras pelos números da questão), e "unidade" com a unidade da resposta; senão deixe "expressao" e "unidade" vazios.
Responda só com o JSON pedido.`

const stagedDistractorInstructions = `Você escreve distratores para questões de múltipla escolha no estilo do ENEM.
Para cada pergunta do documento, que já tem a resposta correta, escreva exatamente 4 alternativas erradas que:
- são plausíveis para quem não domina o conteúdo (erros comuns, confusões de conceito, erros de conta);
- estão claramente erradas para quem domina o conteúdo: nenhuma pode ser também correta, nem sinônimo da correta, nem uma versão mais geral ou mais específica dela;
- têm tamanho e estilo parecidos com a resposta correta;
- são diferentes entre si e das alternativas das outras perguntas; se a resposta é um número, use números errados com a mesma unidade.
Escreva as alternativas sem letras na frente.
Responda só com o JSON pedido, na mesma ordem das perguntas.`

const stagedSolveInstructions = `Resolva a questão de múltipla escolha do documento.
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
	"pergunta": schemaString, "resposta": schemaString, "justificativa": schemaString,
	"expressao": schemaString, "unidade": schemaString,
}, "pergunta", "resposta", "justificativa", "expressao", "unidade"), PerBase)

var distractorSchema = schemaArray(schemaObject(map[string]any{
	"distratores": schemaArray(schemaString, Alternatives-1),
}, "distratores"), PerBase)

var solveSchema = schemaObject(map[string]any{
	"letra":               map[string]any{"type": "string", "enum": []string{"A", "B", "C", "D", "E"}},
	"mais_de_uma_correta": map[string]any{"type": "boolean"},
}, "letra", "mais_de_uma_correta")
