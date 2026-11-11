# Trilha de ML

Tudo de ML do Logbook fica neste repositório. A regra é simples: **Go em tudo, Python só onde Go não dá.**

| Parte | Linguagem | Onde | Por quê |
| --- | --- | --- | --- |
| Questões derivadas, rotulagem, kappa, classificador ENEM, avaliações com e sem cada modelo, RAG, benchmark | Go | `ml/cmd/logbook-ml` (a linha de comando), `internal/ml/` (o código que o app também usa) | Usa o mesmo código do app. O classificador ENEM roda dentro do app, e o treino calcula os atributos exatamente como o app calcula. |
| Uso dos modelos no app (filtro ENEM, modo socrático, download dos modelos) | Go + TypeScript | `internal/ml/`, `app_ml.go`, `frontend/src/ml/` | É o app. |
| Treino do modelo socrático | Python | `ml/training/socratic/` | É um ajuste fino (QLoRA) de um modelo de linguagem, e as ferramentas para isso (PyTorch, Transformers, PEFT) só existem em Python. |
| Registro, versões e deploy dos modelos (MLflow) | Python | `ml/mlflow/`, `ml/notebooks/` | O MLflow é em Python; ele lê os relatórios JSON que os comandos já escrevem. |
| Dashboard das métricas | Python | `ml/dashboard/` | Gráficos e planilhas com Streamlit e Plotly, em Docker; não faz parte do app. |
| Instalação do Ollama, modelos e dataset | shell | `ml/install.sh`, `ml/serve.sh` | Prepara a máquina para rodar a trilha. |

O que tem nesta pasta:

- [`docs/requisitos.md`](docs/requisitos.md): os requisitos do grupo e os da disciplina, as decisões sobre as diferenças e o que já atende e o que falta.
- [`docs/`](docs/README.md): a proposta revisada da SR1 ([`Logbook_Revisao_SR1.pdf`](docs/Logbook_Revisao_SR1.pdf)), o guia de cada passo ([`docs/README.md`](docs/README.md)), o plano ([`docs/plan.md`](docs/plan.md)), o RAG ([`docs/rag/`](docs/rag/README.md)), o ensaio da SR2 e as decisões.
- `cmd/logbook-ml/`: a linha de comando em Go de todos os passos offline (`go run ./ml/cmd/logbook-ml` lista os comandos). O código que o app também usa fica em `internal/ml/`, porque o Go só deixa importar pacotes `internal` a partir da raiz do projeto e o app precisa dele.
- [`training/`](training/): o treino dos dois modelos, `enem/` (chama os comandos Go) e `socratic/` (Python).
- [`dashboard/`](dashboard/README.md): o dashboard das métricas.
- `mlflow/` e `notebooks/`: registro dos treinos e avaliações, Model Registry e o notebook de versionamento e deploy.
- [`experiments/`](experiments/README.md): os dados e resultados (planilhas de rotulagem, dataset rotulado, relatórios, rodadas congeladas). Downloads e modelos ficam fora do git.
- `install.sh` e `serve.sh`: preparam a máquina.

O contrato das métricas, que o código do app segue, continua junto das outras specs em [`specs/features/ml-track.md`](../specs/features/ml-track.md).

Os dois modelos preditivos que o app baixa são o **modelo ENEM** (classificador `questao_valida` com as questões) e o **modelo socrático** (Qwen3-1.7B ajustado). Os arquivos treinados não entram no git: são publicados no Hugging Face e o app baixa de lá.

## Preparar a máquina

```bash
ml/install.sh     # instala o Ollama, baixa os modelos para ml/experiments/model/ e o dataset do ENEM para ml/experiments/enem
ml/serve.sh       # sobe o Ollama na porta padrão usando ml/experiments/model/ollama (deixe rodando)
```

O `install.sh` pode rodar de novo: o que já foi baixado é pulado. Ele baixa `qwen3:4b`, `qwen3:1.7b` e `nomic-embed-text` (troque com `MODELS="..." ml/install.sh`) e, quando publicados, os modelos ENEM e socrático. Se a máquina já tiver os modelos na pasta padrão do Ollama, copia em vez de baixar de novo. Os comandos sempre usam o Ollama em `127.0.0.1:11434`: use o `serve.sh` ou o Ollama do sistema, não os dois (para usar o `serve.sh`, pare antes o serviço com `sudo systemctl stop ollama`). Com o dataset em `ml/experiments/enem` (o caminho padrão), a importação do RF01 é só `go run ./ml/cmd/logbook-ml enem-import`.

## Treinar

### Modelo ENEM (Go)

Com o Ollama rodando e `labelled.jsonl`, `base-questions.jsonl` e `enem/` prontos em `ml/experiments/`:

```bash
ml/training/enem/train.sh
```

Gera os atributos, treina (CV agrupada em 2022–2023, teste único em 2024), empacota `ml/experiments/enem-model.json.gz`, roda a avaliação com e sem o modelo e congela os resultados em `ml/experiments/evals/enem/<data>-train/`. Para publicar, siga "Publishing the predictive models" em `ml/docs/README.md`.

### Modelo socrático (Python)

Precisa de GPU NVIDIA: `pip install -r ml/training/socratic/requirements.txt`. Da raiz do repositório:

```bash
python3 ml/training/socratic/prepare.py        # baixa o facat/Socratic, inverte os papéis, filtra, split 90/5/5
# preencha a coluna "plausivel" (1/0) de ml/experiments/labeling/socratic-plausibility.csv
python3 ml/training/socratic/plausibility.py   # meta ≥ 60%; o treino não roda sem isso
python3 ml/training/socratic/train.py          # QLoRA no Qwen3-1.7B
ml/training/socratic/export.sh                 # GGUF Q4_K_M + registra no Ollama
ml/training/socratic/export.sh --publish       # envia para hf.co/julsales/logbook-socratic-qwen3-1.7b
```

O treino usa a mesma instrução do modo socrático do app como system prompt e calcula a perda só nas perguntas do tutor. Os hiperparâmetros padrão estão em `train.py` e vão para `ml/experiments/socratic-train.json`. Depois de publicar, rode `go run ./ml/cmd/logbook-ml socratic-eval` para a comparação com e sem, e mude `socratic.Published` para `true`. A proposta fala em 4.214 conversas "após os filtros" sem dizer quais; os filtros usados estão em `socratic_data.py` e a contagem real sai em `ml/experiments/socratic-data-stats.json`.

Testes: `cd ml/training/socratic && python3 -m unittest`.

## Dashboard

```bash
cd ml/dashboard && docker compose up --build    # http://localhost:8501
```

Mostra em gráficos e planilhas as métricas offline prometidas em `specs/features/ml-track.md` (geração, rotulagem, classificador, modelos ENEM e socrático, RAG e desempenho), com a meta e a situação. As métricas de uso real do aluno (FSRS, retenção e acerto no quiz por área, RF12) saem do próprio app e não aparecem aqui. Enquanto não houver resultados, dá para ver o formato com dados fictícios, sempre marcados como EXEMPLO. Detalhes em [`ml/dashboard/README.md`](dashboard/README.md).

## MLflow: registro, versões e deploy dos modelos

Segue o formato da atividade 05 da disciplina (versionamento e deploy de modelos): MLflow local com banco SQLite, Model Registry com regra de promoção e estágios Staging e Production, e um notebook com o roteiro.

```bash
ml/mlflow/setup.sh && source ml/.venv/bin/activate   # MLflow + Jupyter em ml/.venv
ml/mlflow/ui.sh                                      # interface em http://127.0.0.1:5000
```

O banco fica em `ml/experiments/mlflow/mlflow.db` e os artefatos em `ml/experiments/mlflow/artifacts`, os dois fora do git.

**Registro.** Os treinos registram sozinhos quando o MLflow está instalado:

- `ml/training/enem/train.sh` registra os relatórios e o modelo.
- O `train.py` do socrático registra as curvas de perda, o adaptador e o modelo.

As avaliações são registradas com `python3 ml/mlflow/log_run.py <tipo>`. Os tipos são `derive`, `labels`, `enem-eval`, `socratic-eval`, `rag` e `bench`. Em cada rodada, números viram métricas, textos viram parâmetros e o JSON vai como artefato. A rodada leva também o commit do Logbook e a marca de dado real ou sintético.

**Modelos.** Os dois modelos são registrados como pyfunc (`ml/mlflow/models.py`):

- O ENEM refaz em Python a mesma conta do classificador do app. `test_models.py` confere essa conta contra previsões geradas pelo código Go.
- O socrático responde pelo Ollama local com o modelo publicado.

**Registry.** O `registry.py` tem os comandos `melhor`, `registrar`, `promover`, `versoes` e `prever`. A promoção só acontece se a versão passar na regra, que vem das metas da spec:

| Modelo | Staging | Production |
| --- | --- | --- |
| ENEM | supera os baselines no teste 2024 e recall da classe inválida ≥ 0,80 | além disso, o quiz recebe menos questões inválidas com o modelo do que sem |
| Socrático | plausibilidade ≥ 0,60 | além disso, McNemar p < 0,05 a favor do modelo na avaliação com e sem |

```bash
python3 ml/mlflow/registry.py registrar enem
python3 ml/mlflow/registry.py promover enem 1 Production
mlflow models serve -m "models:/logbook-enem-validade/Production" -p 5001 --env-manager local
```

**Notebook.** [`notebooks/registro-de-modelos.ipynb`](notebooks/registro-de-modelos.ipynb) segue as questões Q1 a Q8 da atividade. Enquanto não há treino real, ele roda em modo EXEMPLO, com um banco separado e dados fictícios. O CI (`.github/workflows/ml-python.yml`) executa o notebook e os testes Python.

**Do Registry para a release.** O app baixa os modelos do Hugging Face, sempre fixado numa tag (`v1`, `v2`, ...). O que vira release é sempre a versão em Production:

```bash
python3 ml/mlflow/registry.py release enem
```

O comando pega o modelo da versão em Production e grava `ml/experiments/releases/enem-<tag>/release.json`, que é versionado no git. O arquivo junta a tag, o sha256, a versão do Registry, a rodada do MLflow e o commit do Logbook. O comando também marca a versão no Registry com a tag. Ele **não envia nada**: só imprime os comandos `huggingface-cli upload` e `huggingface-cli tag`, para você rodar com a sua conta, e a linha a mudar em `internal/ml/enemmodel/enemmodel.go`, onde ficam `HFRevision` e o sha256. Uma tag já preparada não é refeita. Para o socrático, o mesmo comando registra a versão e indica o `export.sh --publish`. O MLflow guarda o histórico e as versões. O dashboard continua mostrando as métricas offline contra a meta da proposta e as planilhas de rotulagem.

Testes: `cd ml/mlflow && python3 -m unittest`.
