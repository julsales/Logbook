package derived

import (
	"strings"

	"logbook/internal/ml/enem"
)

// areaProfile is the part of the generator prompts that depends on the ENEM
// area of the base question, so exact-science items keep the skill of their
// area (calculation, modeling, applying a concept) instead of drifting toward
// text interpretation.
type areaProfile struct {
	label       string
	command     string // how the command is written
	skills      string // what the "habilidade" field may be
	quote       string // rule for the "trecho" field
	distractors string // typical wrong answers for this area
	example     string // an invented example, never from an exam
	// quoteRequired is true when "trecho" must be quoted from the support text.
	quoteRequired bool
}

var areaProfiles = map[enem.Area]areaProfile{
	enem.AreaMatematica: {
		label:       "Matemática",
		command:     `pede um cálculo, uma modelagem ou a aplicação de um conceito aos dados da situação (proporcionalidade, modelagem algébrica, dados de tabela ou gráfico, estatística, probabilidade, geometria); o aluno precisa resolver, não apenas ler o enunciado`,
		skills:      `outra grandeza da mesma situação, outro conceito matemático aplicado aos mesmos dados, ou outra etapa da resolução`,
		quote:       `Em "trecho", traga os dados da situação que o item usa (pode ficar vazio). Quando a resposta for numérica, preencha "expressao" com a conta e "unidade" com a unidade; o código faz a conta.`,
		distractors: `erros de cálculo (deslize aritmético, sinal trocado, arredondamento errado, etapa esquecida, erro de unidade) e a fórmula ou regra errada aplicada (área no lugar do perímetro, proporção invertida ou regra de três errada, juros simples no lugar de compostos)`,
		example:     `situação inventada: "Uma receita rende 12 porções com 3 xícaras de farinha; quantas xícaras rendem 20 porções?" vira um comando de proporcionalidade, com expressao "3 * 20 / 12"; os distratores seriam, por exemplo, o resultado da proporção invertida e o de uma soma no lugar da multiplicação.`,
	},
	enem.AreaNatureza: {
		label:       "Ciências da Natureza",
		command:     `pede para aplicar uma lei ou um conceito, relacionar causa e efeito ou interpretar dados de uma tabela ou gráfico da situação; o aluno precisa mobilizar o conhecimento da disciplina, não apenas ler o enunciado`,
		skills:      `outra lei ou conceito aplicável à mesma situação, relação de causa e efeito, leitura de dados, ou outra grandeza da situação`,
		quote:       `Em "trecho", traga os dados ou a informação da situação que o item usa (pode ficar vazio). Se a resposta for um número calculado, preencha "expressao" com a conta e "unidade" com a unidade.`,
		distractors: `conceito confundido com outro, causa e efeito invertidos, grandeza ou unidade errada, aplicação de uma lei fora do seu domínio; em Química, também elementos ou substâncias confundidos entre si (símbolos ou nomes parecidos, mesmo grupo da tabela periódica, íon no lugar de átomo) e conceitos trocados (massa e mol, soluto e solvente, exotérmico e endotérmico)`,
		example:     `situação inventada: "Um carrinho desce uma rampa sem atrito" vira um comando sobre a conversão de energia potencial em cinética, sem repetir a frase do enunciado; outro exemplo, de Química: numa solução de sal em água, os distratores trocam soluto por solvente ou massa por quantidade de matéria.`,
	},
	enem.AreaHumanas: {
		label:         "Ciências Humanas",
		command:       `só pode ser respondido interpretando o texto-base e o contexto (por exemplo: "No texto, o autor...", "O trecho X revela...", "Considerando o contexto histórico, o texto...")`,
		skills:        `comparar pontos de vista, função de um trecho, contexto histórico, social ou cultural brasileiro, inferência, relação entre processos, tema ou argumento do texto`,
		quote:         `Em "trecho", copie EXATAMENTE, palavra por palavra, a passagem do texto-base (de 3 a 30 palavras) que justifica a resposta correta.`,
		distractors:   `leituras equivocadas típicas do texto: extrapolação, generalização, inversão do ponto de vista, informação verdadeira que não responde ao comando, confusão com outro conceito`,
		example:       `texto inventado sobre a abolição vira o comando "O texto, ao tratar do pós-abolição, evidencia que..." com alternativas em frases próprias.`,
		quoteRequired: true,
	},
	enem.AreaLinguagens: {
		label:         "Linguagens",
		command:       `só pode ser respondido interpretando o texto-base (por exemplo: "No texto, o autor...", "O trecho X revela...", "O recurso usado no segundo parágrafo...")`,
		skills:        `intenção ou ponto de vista do autor, recurso linguístico ou argumentativo, função de um trecho, inferência, tema, norma-padrão ou variação linguística, relação entre textos`,
		quote:         `Em "trecho", copie EXATAMENTE, palavra por palavra, a passagem do texto-base (de 3 a 30 palavras) que justifica a resposta correta.`,
		distractors:   `leituras equivocadas típicas do texto: extrapolação, generalização, inversão do ponto de vista, informação verdadeira que não responde ao comando, confusão com outro recurso`,
		example:       `poema inventado sobre o mar vira o comando "A repetição do verbo no último verso contribui para..." com alternativas em frases próprias.`,
		quoteRequired: true,
	},
}

// profileFor falls back to Humanas, the reading profile, for an unknown area.
func profileFor(area enem.Area) areaProfile {
	if p, ok := areaProfiles[area]; ok {
		return p
	}
	return areaProfiles[enem.AreaHumanas]
}

// quoteRequired reports whether items of the area must cite a passage that
// exists in the support text.
func quoteRequired(area enem.Area) bool { return profileFor(area).quoteRequired }

// areaLabel is the Portuguese name of an area as stored in Generation.Area.
func areaLabel(area string) string { return profileFor(enem.Area(area)).label }

// questionInstructions are the trusted instructions of the question stage for
// the area; the base question travels separately as the delimited document.
func questionInstructions(area enem.Area) string {
	p := profileFor(area)
	return strings.Join([]string{
		`Você é um elaborador de itens do ENEM de ` + p.label + `. O documento traz uma questão do ENEM: o texto-base ou a situação-problema, o comando, as alternativas e o gabarito.`,
		`Escreva exatamente 3 NOVOS itens sobre a MESMA situação, como questões irmãs que poderiam estar na mesma prova. Cada item:`,
		`- tem um comando novo, no estilo do ENEM, que ` + p.command + `;`,
		`- tem um comando completo: uma pergunta, ou uma frase terminada em ":" ou "..."; nunca corte o comando no meio da frase (sem terminar em artigo, preposição ou conjunção como "a", "de", "que");`,
		`- cobra uma habilidade diferente dos outros dois e do comando original, entre: ` + p.skills + `;`,
		`- tem uma resposta correta escrita como alternativa do ENEM: uma frase que completa ou responde o comando, com 5 a 25 palavras;`,
		`- tem a resposta correta e os distratores com a MESMA forma gramatical, de modo que cada alternativa complete o comando sem nenhum ajuste (se o comando pergunta a intenção do autor, todas as alternativas começam com verbo no infinitivo; se termina em ":", todas começam com o mesmo tipo de sintagma);`,
		`- usa palavras próprias: nenhuma alternativa repete trechos do texto-base nem do enunciado (parafraseie; nunca ` + `8 palavras seguidas iguais);`,
		`- não copia o comando nem o gabarito da questão original;`,
		`- é coerente com o gabarito original e com o enunciado.`,
		p.quote,
		`Você não faz contas de cabeça: se a resposta for um número calculado, preencha "expressao" só com números e + - * / ( ) usando ponto decimal (ex.: "(a + b) * c", trocando as letras pelos números do texto), e "unidade" com a unidade da resposta; senão deixe os dois vazios.`,
		`Exemplo de estilo (` + p.example + ` Não repita as palavras do exemplo.)`,
		`Responda só com o JSON pedido.`,
	}, "\n")
}

// distractorInstructions are the trusted instructions of the distractor stage
// for the area.
func distractorInstructions(area enem.Area) string {
	p := profileFor(area)
	return strings.Join([]string{
		`Você é um elaborador de itens do ENEM de ` + p.label + ` e escreve os distratores (alternativas erradas).`,
		`O documento traz o texto-base ou a situação e 3 itens, cada um com o comando e a resposta correta.`,
		`Para cada item escreva exatamente 4 alternativas erradas no estilo do ENEM, que:`,
		`- representam ` + p.distractors + `;`,
		`- estão claramente erradas para quem domina o assunto: nenhuma pode ser também correta;`,
		`- têm tamanho, registro e estrutura parecidos com a resposta correta (frases do mesmo tipo);`,
		`- começam com o mesmo tipo de expressão da resposta correta (se ela começa com verbo no infinitivo, todos começam; se começa com substantivo, todos começam) e completam o comando do item sem nenhum ajuste gramatical;`,
		`- usam palavras próprias: nenhuma repete trechos do texto-base;`,
		`- são diferentes entre si e das alternativas dos outros itens.`,
		`Escreva as alternativas sem letras na frente.`,
		`Responda só com o JSON pedido, na mesma ordem dos itens.`,
	}, "\n")
}
