# Trilha de ML — memória do projeto

Contexto acumulado para quem (pessoa ou agente) continuar a trilha de ML sem precisar perguntar de novo. Decisões de produto duráveis ficam no `CONTEXT.md`; este arquivo guarda o estado do trabalho e as convenções combinadas. Atualizado em 2026-11-08.

## Projeto
- Logbook: app desktop local-first (Wails v2, Go, React/TS, SQLite, Ollama local). Dona: Julia (GitHub `julsales`). Grupo 5 – Projeto 6, CESAR School.
- A revisão SR1 (`docs/proposal/Logbook_Revisao_SR1.pdf`) define a trilha de ML: Frente A (questões derivadas do ENEM + classificador `questao_valida` + quiz/flashcards FSRS) e Frente B (modelo socrático QLoRA). Contrato: `specs/features/ml-track.md`.

## Decisões da Julia (2026-10-20)
- Um PR por tarefa; o PDF não ganha PR próprio (entrou junto com o RF01).
- Implementar até a tarefa 4 (RF01–RF04); da 5 à 12 só planejamento (`docs/ml/plan.md`) e issues no Linear e no GitHub.
- PRs e issues precisam aparecer no Linear.

## Estado
- Mesclados: #112 RF01 e #113 RF02 em 2026-10-28 (Linear LOG-13 e LOG-14, GitHub #116 e #117).
- Em review, como rascunhos: #114 RF03, com base em `main`, e #115 RF04, empilhado sobre #114 (Linear LOG-15 e LOG-16, GitHub #118 e #119). Mesclar #114 antes de redirecionar #115 para `main`. O código disponível não comprova, por si só, as metas experimentais de rotulagem e classificação.
- Planejados: LOG-17 a LOG-24 (GitHub #120 a #127), detalhados em `docs/ml/plan.md`.
- Fora deste trabalho: issues #104 (idioma), #93 (proteção da nota contra injeção), #92 (steer mode), ainda abertas. O pré-requisito de desacoplamento do quiz (#109) foi mesclado em 2026-10-23.

## Convenções
- Linear: workspace `logbook-g5`, projeto Logbook (P-LOG-1), time Engineering (`LOG`). O sync de issues é Linear → GitHub: criar a issue **só no Linear** (criar nos dois duplica). Um PR só aparece no Linear se citar a chave; todo PR leva `Closes LOG-n · Closes #gh` no corpo.
- Experimentos offline rodam por `go run ./cmd/logbook-ml <comando>` num workspace separado (`ml-experiments/`, fora do git), nunca no workspace real do aluno. Passo a passo em `docs/ml/README.md`.
- Todo resultado indica se o dado é real ou sintético; 2024 é a única janela de teste e é usada uma vez; CV agrupada por questão base.
- A questão base vai ao modelo como documento delimitado, nunca nas instruções (proteção contra injeção).
- Classe positiva do classificador é "inválida" (o app usa para descartar).

## Limitações conhecidas
- A contagem real (393 questões), as 888 rotulagens humanas, as métricas reais e o treino precisam ser executados e registrados pelo grupo. Testes automatizados com dados sintéticos não comprovam essas metas.
- A revisão de 2026-11-08 encontrou os 12 checks de CI aprovados em cada PR aberto da trilha (#114, #115 e #128), nas execuções de 2026-11-03. A falha anterior por cota de artefatos é histórica; conferir as novas execuções após cada push.
