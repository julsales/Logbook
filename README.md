<p align="center">
  <img src="docs/logo.png" alt="" width="180">
</p>
<h1 align="center">Logbook</h1>

<p align="center"><strong>Português (Brasil)</strong> · <a href="./README.en.md">English</a></p>

Seu caderno de estudos com cara de papel. Importe suas anotações, continue editando tudo em Markdown e transforme o conteúdo em revisões, flashcards e quizzes que rodam no seu computador.

**Baixar:** a versão mais recente para Linux (AppImage) e Windows (instalador) está em [Releases](https://github.com/julsales/Logbook/releases/latest).

O Logbook é um app de desktop feito com **Wails v2**, com backend em **Go**, frontend em **React/TypeScript** e **SQLite**. O texto das notas fica em arquivos Markdown; o SQLite guarda o resto: índices, tags, importações, flashcards, histórico de revisão, caches de IA, dados de recuperação e configurações.

## O que fica em cada repositório

O Logbook está dividido em dois repositórios: **Logbook** (este repositório) e **[Logbook-ML](https://github.com/julsales/Logbook-ML)**.

| | **Logbook** (este repositório) | **[Logbook-ML](https://github.com/julsales/Logbook-ML)** |
| --- | --- | --- |
| O que é | O app e tudo o que o app executa | O treinamento dos dois modelos baixáveis |
| Linguagem | Go e TypeScript | Python |
| Contém | O app de desktop. As funcionalidades de ML dentro dele: download de modelos, inferência do classificador (`internal/ml/validity`), estudo do ENEM, modo socrático e as telas de ML (`frontend/src/ml/`). O gerador de questões do próprio app (`internal/ml/derived`). `cmd/logbook-ml`, os comandos offline que precisam do código do app (`enem-import`, `classify-features`, `enem-model-pack`, `rag-index`, `rag-queries`, `rag-eval`, `bench`). | Dados e rotulagem, com o app de rotulagem. Geração em lote do dataset de treino, que é a fonte dos prompts de questões. Os comandos que só leem arquivos de resultado: pontuação das folhas de resposta do RAG e o pacote do plano B da demo. Treinamento do classificador do ENEM e do modelo socrático. A avaliação dos modelos em si. MLflow e o Model Registry. O dashboard. As DAGs do Airflow e a API de inferência que a disciplina exige. Notebooks e o relatório da disciplina. Docker Compose. |
| Nunca contém | Código de treinamento, dados de treino, MLflow, dependências de ML em Python | Código do Logbook: não importa nem depende dele |

Regra prática: se o código roda dentro do app, ou precisa do código do app para rodar, ele pertence ao Logbook. Se treina um modelo, mede um modelo isoladamente ou só lê arquivos de resultado, pertence ao Logbook-ML.

Os dois repositórios se encontram em arquivos, não em código. O Logbook-ML treina o classificador e o exporta (`validity-model.json`). O Logbook o empacota com as questões do ENEM (`enem-model-pack`), o modelo é publicado no Hugging Face e o app o baixa. Os comandos de `cmd/logbook-ml` gravam seus resultados na pasta `data/` do Logbook-ML. [`docs/ml.md`](./docs/ml.md) tem uma tabela de exemplos, o fluxo de release e onde fica cada avaliação.

## Funcionalidades atuais

- Workspaces locais: criar, editar e apagar notas em Markdown, com tags, reconciliação e recuperação.
- Cadernos: cada pasta dentro da pasta de Markdown do workspace vira um caderno, e as subpastas viram seções. Há cores, favoritos e uma tela Hoje.
- Importação de Obsidian/Markdown, TXT e PDF com texto selecionável; uma pasta importada vira cadernos.
- Exportação para TXT, PDF e TSV do Anki, além de `.apkg` de verdade.
- Flashcards editáveis com revisão espaçada (FSRS) e histórico; você escolhe quais cadernos e notas entram na revisão.
- Quizzes salvos por nota, de múltipla escolha ou resposta digitada. Você escreve à mão ou pede ao modelo local um rascunho, que só é salvo depois de você confirmar.
- Gerenciamento dos modelos locais do Ollama, com sugestão de modelo de acordo com o seu hardware.
- Resumos de notas e ações de estudo com IA dentro de cada nota.
- Chat de cada nota nos modos Perguntar, Explicar e Socrático.
- Chat RAG sobre todas as notas, com citações e documentos extras de base de conhecimento.
- Dois modelos opcionais para baixar (trilha de ML): o modelo ENEM, que traz quizzes e flashcards a partir de questões do ENEM, e o modelo socrático, usado pelo modo Socrático quando instalado. Sem ele, o modo usa o modelo de chat escolhido com a instrução socrática.
- Pacotes AppImage para Linux e instalador NSIS para Windows, publicados como GitHub Releases a cada tag de versão.

## Onde encontrar as regras

Regras do repositório: [`AGENTS.md`](./AGENTS.md). Mapa da documentação: [`docs/README.md`](./docs/README.md). Especificações de produto e arquitetura ficam em [`specs/`](./specs/). Tokens de design: [`docs/DESIGN.md`](./docs/DESIGN.md).

## Pré-requisitos

- Go 1.26 (veja `go.mod`)
- Node.js 20+
- Windows: runtime do WebView2 (normalmente presente nas instalações atuais do Windows)

Com CGO disponível, o Logbook usa `go-sqlite3`; com `CGO_ENABLED=0`, usa o fallback em Go puro `modernc.org/sqlite`.

## Instalar e executar

```bash
# Linux
./scripts/install.sh
```

```powershell
# Windows
.\scripts\install.ps1
```

Os dois scripts podem ser rodados várias vezes sem problema. Use `--no-run` / `-NoRun` para compilar sem abrir o app, e `--clean` / `-Clean` para remover artefatos de build antes.

## Desenvolver

```bash
cd frontend && npm ci && cd ..
go tool wails dev -nosyncgomod
```

Em ambientes Ubuntu 24.04 / WebKit2GTK 4.1, use:

```bash
go tool wails dev -nosyncgomod -tags webkit2_41
```

Para iterar só no frontend:

```bash
cd frontend
npm run dev
```

## Testar

```bash
# Go
CGO_ENABLED=0 go test ./...
CGO_ENABLED=0 go vet ./...

# Frontend
cd frontend
npm run typecheck
npm run test
npm run format:check   # Prettier; `npm run format` reescreve
npm run test:responsive   # layout em um navegador real; veja abaixo
```

`test:responsive` renderiza todas as telas com os bindings de Go simulados, em 800, 1024, 1280 e 1440px de largura nos dois temas, e falha se houver rolagem lateral ou um controle cortado ou ausente. Ele precisa de um Chromium já instalado na máquina (o gerenciado pelo Playwright, o Chrome do sistema ou o binário indicado por `LOGBOOK_CHROMIUM`) e nunca baixa um. `RESPONSIVE_ONLY=<padrão>` executa só as telas correspondentes. As telas ficam em `frontend/responsive/screens.mjs`: adicione uma tela nova ali. As telas mais apertadas são renderizadas de novo em português do Brasil, que é mais longo que o inglês (`frontend/responsive/screens.pt.mjs`).

A interface está em inglês e em português do Brasil. Texto que uma pessoa lê nunca é escrito dentro de um componente: é uma mensagem em `frontend/src/i18n/messages/<área>.ts`, com os dois idiomas lado a lado, lida com `useT()` em um componente ou `t()` em outros lugares. `npm run test` falha se faltar uma mensagem em algum dos idiomas ou se sobrar texto em um componente.

Verificações adicionais usadas pela CI e pelo empacotamento:

```bash
scripts/check-linux-packaging-sources.sh
scripts/check-windows-packaging-sources.sh
tests/ci/test-model-pull.sh
```

`tests/ci/test-model-pull.sh` usa um stub do Ollama em loopback; não baixa pesos reais de modelos.

A CI inclui testes em Go puro no Linux, cobertura de CGO/caminhos/SQLite no Linux, cobertura de caminhos/SQLite no Windows, smoke tests do empacotamento AppImage e smoke tests do NSIS no Windows.

## Compilar

```bash
# Linux / WebKit2GTK 4.1
go tool wails build -skipbindings -nosyncgomod -tags webkit2_41

# Windows
go tool wails build -skipbindings -nosyncgomod
```

Os artefatos são gravados em `build/bin/`.

### AppImage para Linux

O artefato de release para Linux é `Logbook-x86_64.AppImage`.

```bash
scripts/package-linux-appimage.sh
scripts/smoke-linux-appimage.sh
```

O AppImage é compilado com base na glibc da época do Ubuntu 22.04 e testado em Ubuntu, Debian, Fedora, Arch, openSUSE Tumbleweed atuais e em ambientes voltados ao KDE. O KDE Plasma é o desktop Linux principal; os diálogos de arquivo usam portais do desktop quando disponíveis.

O Docker está disponível para reprodutibilidade do empacotamento, não como dependência de execução para o usuário final:

```bash
docker build -f build/linux/Dockerfile.appimage -t logbook-appimage .
docker run --rm -e APPIMAGE_EXTRACT_AND_RUN=1 -v "$PWD/build/bin:/src/build/bin" logbook-appimage
```

### NSIS para Windows

```bash
go tool wails build -skipbindings -nosyncgomod -nsis
scripts/smoke-windows-exe.sh
```

O Wails gera `logbook.exe` e `logbook-amd64-installer.exe`. O instalador baixa o WebView2 quando necessário.

### Releases estáveis

Builds estáveis para download vêm dos GitHub Releases, não dos artefatos da CI. A tag de release precisa coincidir com `info.productVersion` em `wails.json`.

```bash
# depois de atualizar info.productVersion e fazer o commit
git tag v0.1.0
git push origin v0.1.0
```

O workflow de release publica artefatos versionados do AppImage para Linux e do instalador NSIS para Windows, com checksums SHA-256. Tags com sufixo, como `v0.1.0-rc.1`, são pré-releases.

## Bindings do Wails

Depois de alterar métodos exportados de `App`, regenere os bindings do frontend:

```bash
go tool wails generate module
```

A versão da CLI do Wails está fixada em `go.mod`; usar `go tool wails` evita depender de uma versão instalada globalmente. A geração de bindings atualiza `frontend/wailsjs/` para que o TypeScript continue alinhado com a API do backend. Os builds normais pulam essa geração e a sincronização dos módulos Go, para não deixar bindings gerados nem o `go.mod` alterados no seu working tree.

## Estrutura do repositório

```text
app.go, main.go, wails.json   Entrada do Wails e bindings enxutos
app_ml.go                     Métodos Wails e ligação das funcionalidades da trilha de ML
internal/                     Pacotes Go de domínio e serviço
internal/ml/                  Pacotes da trilha de ML: download de modelos, inferência, estudo do ENEM, avaliação
migrations/sqlite/            Migrations SQLite ordenadas
frontend/                     Frontend React + Vite (testes em frontend/src/tests/; telas de ML em frontend/src/ml/)
specs/                        Especificações de produto, negócio e técnicas
docs/                         Documentação para contribuidores e operação
tests/ci/                     Scripts de teste da CI (pull de modelo, limpeza de artefatos)
tests/docs/                   Verificações de consistência de documentação/specs
tests/integration/            Cobertura de integração/e2e
cmd/logbook-ml/               Comandos offline de ML que precisam do código do app (o treinamento fica no Logbook-ML)
scripts/                      Utilitários de CI, empacotamento, release e smoke tests
```

## Como a importação funciona

- **Pastas Obsidian / Markdown:** seletor de pastas nativo; só importa, sem nunca alterar o vault de origem. A pasta é copiada para cadernos novos (um por subpasta, ou um para a pasta inteira) e nunca é mesclada a um caderno existente.
- **Arquivos TXT / Markdown:** seletor de arquivos nativo; o conteúdo importado vira uma nota editável.
- **PDF:** PDFs com texto selecionável podem virar Markdown editável ou documentos complementares de IA, conforme o fluxo. PDFs só com imagem continuam sem suporte, pois não há OCR.

## Economizando memória com IA local

O chat envia uma janela de contexto dimensionada para o seu modelo e a sua GPU (Configurações, Tamanho do contexto; Automático por padrão). Se você executa o Ollama por conta própria e quer janelas maiores em uma GPU pequena, inicie-o com `OLLAMA_FLASH_ATTENTION=1` e `OLLAMA_KV_CACHE_TYPE=q8_0`: o cache KV passa a ocupar cerca de metade da memória, com perda de precisão muito pequena (veja o [FAQ do Ollama](https://docs.ollama.com/faq)). `ollama ps` mostra o contexto e se o modelo está rodando na GPU.

## Segurança

- Os dados SQLite gerenciados pelo app ficam no armazenamento de aplicativo do usuário, com permissões restritivas.
- Os logs não podem conter corpo de notas, prompts, respostas de modelos, segredos ou dados pessoais.
- Markdown e conteúdo importado são tratados como entrada não confiável e sanitizados antes da renderização.
- Operações de sistema de arquivos rejeitam path traversal e escapes por symlink.
- O Ollama gerenciado só escuta em loopback.
- Não execute o Logbook com privilégios elevados nem desative o sandbox do WebView2.

## Documentação

Comece por [`docs/README.md`](./docs/README.md) quando precisar de documentação para contribuidores ou do repositório. Não crie planos avulsos nem documentos de arquitetura duplicados; atualize o documento canônico do domínio correspondente.
