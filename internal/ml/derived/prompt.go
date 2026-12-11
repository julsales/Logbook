package derived

import (
	"fmt"
	"strings"

	"logbook/internal/ml/enem"
)

// instructions are trusted task text; the base question travels separately as
// the delimited document so its content is never treated as instructions.
const instructions = `Você é um elaborador de itens do ENEM.
Leia a questão base no documento (texto-base, comando original, alternativas e gabarito) e escreva exatamente 3 NOVOS itens de múltipla escolha, em português, no estilo do ENEM.
O texto-base da questão do ENEM será mantido automaticamente acima da sua pergunta quando o estudante for responder. Por isso, escreva no campo "pergunta" APENAS o novo comando/pergunta, sem copiar o texto-base nem repetir o comando original.
Cada questão derivada deve:
- depender do texto-base apresentado e cobrar o mesmo conteúdo ou habilidade da área (interpretação e contexto do texto-base em Humanas/Linguagens; aplicação de conceito, cálculo ou relação causa-efeito sobre os dados da situação em Natureza/Matemática);
- ter um comando completo no estilo do ENEM (por exemplo: "Considerando o texto, ...", "A partir da situação descrita, ...", "De acordo com o fragmento, ..."), terminado em "?" ou ":" — nunca uma pergunta solta de decoreba desconectada do texto-base;
- ter 5 alternativas, curtas e objetivas, escritas com palavras próprias (sem copiar trechos do texto-base), todas com a mesma forma gramatical completando o comando, com uma única alternativa correta;
- ter 4 distratores plausíveis: erros comuns de quem não domina o conteúdo ou a leitura do texto, nunca absurdos nem repetidos;
- não contradizer o gabarito da questão base e não citar "a questão base" nem "a questão original".
Varie a posição da alternativa correta entre as 3 questões.
As 3 questões devem cobrar aspectos diferentes do texto-base e ter respostas diferentes entre si. Não reescreva a mesma pergunta com outras palavras.
Escreva as alternativas sem letras na frente; a letra da correta vai no campo "correta".
Responda somente com um array JSON, sem texto antes ou depois, no formato:
[{"pergunta": "...", "alternativas": ["...", "...", "...", "...", "..."], "correta": "B"}, {"pergunta": "...", "alternativas": ["...", "...", "...", "...", "..."], "correta": "E"}, {"pergunta": "...", "alternativas": ["...", "...", "...", "...", "..."], "correta": "A"}]`

// Instructions returns the generation instructions.
func Instructions() string { return instructions }

// SplitStem separates an ENEM question stem into its base text (texto-base)
// and its final command paragraph (comando), matching Logbook-ML
// src/geracao/texto.py:separar_enunciado. When stem is a single sentence with
// no separate base text, baseText is empty and command is the trimmed stem.
func SplitStem(stem string) (baseText, command string) {
	s := strings.TrimSpace(stem)
	if i := strings.LastIndex(s, "\n"); i > 0 && len([]rune(s[i+1:])) < 500 {
		return strings.TrimSpace(s[:i]), strings.TrimSpace(s[i+1:])
	}
	trimmed := strings.TrimRight(s, ". ")
	if j := strings.LastIndex(trimmed, ". "); j > 0 {
		return strings.TrimSpace(s[:j+1]), strings.TrimSpace(s[j+2:])
	}
	return "", s
}

// ComposeStem combines the ENEM base text of baseStem with a derived command
// so the student always sees the original ENEM passage/context followed by the
// new question. If baseStem has no separate base text, or command already
// begins with it, command is returned as-is.
func ComposeStem(baseStem, command string) string {
	cmd := strings.TrimSpace(command)
	baseText, _ := SplitStem(baseStem)
	if baseText == "" || cmd == "" {
		return cmd
	}
	if strings.HasPrefix(cmd, baseText) {
		return cmd
	}
	return baseText + "\n\n" + cmd
}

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
