package derived

import (
	"fmt"
	"strings"

	"logbook/internal/ml/enem"
)

// instructions are trusted task text; the base question travels separately as
// the delimited document so its content is never treated as instructions.
const instructions = `Você cria questões de estudo a partir de uma questão do ENEM.
Leia a questão base no documento e escreva exatamente 3 questões derivadas, cada uma com pergunta e resposta, em português.
Cada questão derivada deve:
- cobrar o mesmo conteúdo da questão base;
- poder ser respondida sem ver a questão base: se a pergunta depende de um texto, situação ou dados, inclua esse contexto na própria pergunta, de forma resumida;
- ter uma única resposta correta, curta e objetiva;
- não contradizer o gabarito da questão base;
- não citar a questão base, o texto base nem a letra de nenhuma alternativa (nada de "A)", "B)" etc.).
As 3 questões devem cobrar aspectos diferentes do conteúdo e ter respostas diferentes entre si. Não reescreva a mesma pergunta com outras palavras.
Responda somente com um array JSON, sem texto antes ou depois, no formato:
[{"pergunta": "...", "resposta": "..."}, {"pergunta": "...", "resposta": "..."}, {"pergunta": "...", "resposta": "..."}]`

// Instructions returns the generation instructions.
func Instructions() string { return instructions }

// Document renders the base question, its alternatives, and its answer key.
func Document(q enem.Question) (string, error) {
	correct, err := q.CorrectAlternative()
	if err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Questão base (ENEM %d, %s):\n%s\n\nAlternativas:\n", q.Year, q.Area, strings.TrimSpace(q.Stem))
	for i, alternative := range q.Alternatives {
		fmt.Fprintf(&b, "%s) %s\n", enem.AlternativeLetters[i], strings.TrimSpace(alternative))
	}
	fmt.Fprintf(&b, "\nGabarito: %s) %s\n", q.AnswerKey, strings.TrimSpace(correct))
	return b.String(), nil
}
