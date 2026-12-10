# RF08 — executar a avaliação do RAG

Os comandos reutilizam os serviços reais do app. A recuperação (Hit@8 e MRR) é medida de forma automática: cada consulta é gerada por um modelo local a partir de um item conhecido do corpus, e esse item é o relevante por construção ([ADR 0063](../decisions/0063-rag-retrieval-is-measured-with-queries-derived-from-their-source.md)). Fidelidade, precisão das citações e relevância das respostas são julgadas por duas pessoas (passos 4 e 5). Os testes usam um servidor Ollama simulado e dados **sintéticos**; seus números não demonstram as metas acadêmicas.

Contrato e fórmulas: [`specs/technical/rag-evaluation.md`](../../specs/technical/rag-evaluation.md). Dependência: a importação do ENEM do RF01 (`enem-import`). Não precisa esperar RF02, classificador ou benchmark de latência.

## 1. Preparar os corpora em um workspace de experimento

Rode os comandos na raiz do Logbook. Os resultados vão para a pasta `data/` do clone do Logbook-ML (`LOGBOOK_ML_DATA`, por padrão `../Logbook-ML/data`), de onde o Logbook-ML só os lê para o MLflow, o dashboard e o relatório. O workspace do experimento é `data/workspace.sqlite3` de lá, nunca o workspace real do aluno. É preciso o Ollama local com o modelo de embedding e o `qwen3:1.7b` já instalados; nada é baixado.

```bash
go run ./cmd/logbook-ml enem-import -dir ../Logbook-ML/data/enem
```

```bash
go run ./cmd/logbook-ml rag-index -dir /caminho/da/pasta-de-notas
```

O corpus do chat é uma pasta de anotações em Markdown que a equipe tenha o direito de usar. Para reproduzir a rodada de 2026-12-08, use as três notas versionadas no Logbook-ML (`reports/relatorio-sbc/rag-corpus/`) e as consultas de `reports/relatorio-sbc/consultas-rag/`, que trazem o passo a passo: mantenha o nome da pasta `rag-corpus`, porque o nome da pasta importada entra na identidade dos trechos. Uma pasta própria precisa render pelo menos 20 trechos distintos de 120 caracteres ou mais. `rag-index` reutiliza a importação com proteção de caminhos e o indexador/embedding do app. Sem `-dir`, reindexa as notas já presentes no experimento. Fontes KB já aprovadas e indexadas nesse workspace também entram na avaliação. O ENEM fica separado.

Confira o total importado/embutido, a origem e a versão do dataset. O avaliador registra o total real; não altera a seleção para fabricar uma contagem esperada. Registre também a versão do Ollama, o digest dos modelos e a configuração de geração junto aos artefatos da execução; a CLI registra os ids dos modelos.

## 2. Gerar as 40 + 20 consultas

```bash
go run ./cmd/logbook-ml rag-queries -out ../Logbook-ML/data/rag-queries
```

Sorteia 10 questões do ENEM por área e 20 trechos das notas (`-seed`, padrão 1, fixa o sorteio) e pede ao modelo (`-model`, padrão `qwen3:1.7b`) uma consulta para cada um, sem copiar frases da fonte. Grava `enem-queries.jsonl` e `chat-queries.jsonl` com `relevance_basis: derived-from-source`, `data_kind: synthetic` e o id da fonte em `relevant_ids`. O texto gerado pode variar entre execuções: o arquivo gravado é o conjunto congelado da rodada.

Mudou o corpus, caminho relativo, título ou texto de uma fonte? Gere as consultas de novo. A identidade de um trecho inclui tipo de fonte, caminho relativo persistido, posição da ocorrência e conteúdo: arquivos diferentes e parágrafos repetidos não colidem. Complete os embeddings antes de gerar. Os arquivos de saída precisam ter nomes novos: a ferramenta nunca substitui evidência anterior.

**Rótulos humanos (opcional).** Para consultas escritas ou julgadas pela equipe, `rag-eval -prepare -out ../Logbook-ML/data/rag-annotation` exporta o inventário (`enem-corpus.jsonl`, `chat-corpus.jsonl`, fingerprints e cópias dos templates), sem chamar o modelo. Sem consultar o ranking, a equipe preenche `relevant_ids`, `judged_by` e `reviewed: true`, com `relevance_basis` vazio. Mantenha `data_kind: synthetic` quando a consulta continuar derivada do template.

## 3. Medir a recuperação

```bash
go run ./cmd/logbook-ml rag-eval -retrieval-only -enem-queries ../Logbook-ML/data/rag-queries/enem-queries.jsonl -chat-queries ../Logbook-ML/data/rag-queries/chat-queries.jsonl -revision "$(git rev-parse HEAD)" -corpus-kind real -out ../Logbook-ML/data/rag-run-01
```

Use `-corpus-kind synthetic` ou `mixed` se essa for a origem das fontes. Essa classificação é separada da origem das consultas. O comando recusa consultas sem rótulo, fingerprints antigos e conjuntos com contagem diferente de 40/20. Hit@8 e MRR são reportados por recuperador. MRR usa o ranking elegível completo, sem truncá-lo no limite da interface.

Para o dashboard, a partir de um clone do Logbook-ML:

```bash
python3 src/rag/relatorio.py --run data/rag-run-01/run.json
```

Grava `data/rag-report.json` com as métricas de recuperação e o julgamento humano pendente.

**Sem a pasta de notas ainda.** `rag-queries -enem-only` e `rag-eval -enem-only -retrieval-only` medem só o recuperador do ENEM; o chat fica pendente no relatório. Quando as notas existirem, `rag-queries -chat-only` gera só o conjunto do chat (o do ENEM já medido continua o mesmo) e o `rag-eval` roda com os dois, sem `-enem-only`.

**Respostas para o julgamento humano.** Sem `-retrieval-only` (com `-model` para escolher o modelo do chat), a mesma rodada gera também as 20 respostas: `run.json` guarda os contextos efetivamente usados, e `rater-a.csv` e `rater-b.csv` são planilhas independentes. Tudo permanece local e ignorado pelo Git. Não publique notas privadas ou respostas brutas. Após integrar mudanças de idioma/guard/geração, gere uma nova execução da versão final antes de avaliar o produto.

## 4. Dois humanos preenchem as planilhas

Cada pessoa lê as mesmas 20 perguntas, respostas e fontes em `run.json`, sem ver os julgamentos da outra. Não use um modelo para dar notas.

- Linha `answer`: preencha `faithful` com `true/false`, `1/0` ou `sim/não` e `relevance` com inteiro de 1 a 5. Fidelidade exige que as afirmações sejam apoiadas pelo contexto; relevância mede quanto a resposta atende à pergunta.
- Linha `citation`: preencha `supported` no mesmo formato booleano. Para apoio positivo, copie em `sentence` a afirmação exata da resposta e em `source_excerpt` o trecho literal da fonte capturada que a sustenta. O sistema verifica que cada trecho pertence ao texto correto; a decisão semântica continua sendo humana. Uma referência sem associação justificável recebe `false`.
- Preserve os ids e o identificador do avaliador de cada planilha. O app hoje exibe fontes por turno: esse procedimento avalia apoio dessas referências mediante alinhamento humano, não marcadores inline emitidos pelo modelo.

O protocolo `turn-reference-human-alignment-v2` distingue contexto recuperado, referências exibidas e alinhamentos humanos. A precisão usa apenas as referências exibidas, com os julgamentos dos dois avaliadores; não mede cobertura das afirmações nem precisão de citações inline produzidas pelo modelo. Referências duplicadas com o mesmo id e fontes ausentes do contexto são recusadas. Gere uma nova execução e novas planilhas para essa versão; não reaproveite as planilhas antigas como se já atendessem à exigência de evidência textual.

## 5. Agregar e verificar as metas

A correção das planilhas só lê arquivos de resultado, então roda no Logbook-ML (ADR 0034), a partir de um clone dele:

```bash
python3 src/rag/pontuar.py --run data/rag-run-01/run.json --a data/rag-run-01/rater-a.csv --b data/rag-run-01/rater-b.csv --saida data/rag-report-01.json
```

O dashboard lê `data/rag-report.json`: renomeie o relatório só de recuperação e grave este no lugar.

O agregador recusa planilhas incompletas, ids repetidos, avaliador duplicado, campos fora da escala, julgamentos de outra execução e evidência alterada. Exige julgamento de toda referência exibida. Fidelidade é conservadora: ambos precisam concordar com o apoio ao conteúdo. Relevância e precisão das referências usam os dois avaliadores; divergências de fidelidade aparecem no relatório.

O avaliador usa o mesmo construtor de idioma do app, congela a preferência por execução e registra o código em `output_language`. Execuções antigas, de antes da configuração de idioma, têm esse campo vazio.

As metas são Hit@8 >= 0,80 e MRR >= 0,50 **em cada recuperador**, fidelidade >= 0,80, precisão das referências >= 0,80 e relevância média >= 4/5. O relatório agregado contém métricas, hashes, ids e procedência, sem conteúdo das notas ou respostas. Resultados abaixo da meta são resultados válidos: registre-os e investigue as falhas sem modificar gabaritos para melhorar a pontuação.

**Estado:** ferramenta e fixtures testáveis; corpus do chat, execução local e os dois julgamentos humanos pendentes. Nenhum resultado acadêmico é reivindicado ainda.
