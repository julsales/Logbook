/**
 * The same screens in Brazilian Portuguese, which runs longer than English:
 * the layout checks are repeated on the screens where text is tightest. The
 * names are what a person reads in Portuguese. A screen here is a copy of one
 * in `screens.mjs`, so keep the two in step.
 */

/** @typedef {import('./screens.mjs').Screen} Screen */

const SETUP = [
  ['button', 'Avançar'],
  ['button', 'Criar novo espaço de trabalho'],
];
const NOTE = [['button', /^Continuar escrevendo/]];
const QUIZ_TAB = [...NOTE, ['tab', 'Quiz']];
const STUDY = [['button', 'Estudar']];

const pt = {scenario: {language: 'pt-BR'}};
const ptSetup = {scenario: {language: 'pt-BR', firstRun: true}};

/** @type {Screen[]} */
export const SCREENS_PT = [
  {
    name: 'welcome',
    ...ptSetup,
    steps: [],
    visible: [
      ['heading', 'Boas-vindas ao Logbook'],
      ['button', 'Avançar'],
    ],
  },
  {
    name: 'setup-start',
    ...ptSetup,
    steps: [SETUP[0]],
    visible: [
      ['button', 'Criar novo espaço de trabalho'],
      ['button', 'Abrir espaço de trabalho existente'],
      ['button', 'Importar notas'],
      ['button', 'Trocar o tema'],
      ['combobox', 'Idioma'],
    ],
  },
  {
    name: 'setup-workspace',
    ...ptSetup,
    steps: SETUP,
    visible: [
      ['heading', 'Criar novo espaço de trabalho'],
      ['button', 'Escolher pasta'],
      ['button', 'Continuar'],
      ['button', 'Voltar'],
    ],
  },
  {
    name: 'setup-notes',
    ...ptSetup,
    steps: [...SETUP, ['button', 'Continuar']],
    visible: [
      ['heading', 'Traga suas notas'],
      ['button', 'Continuar'],
      ['button', 'Voltar'],
    ],
  },
  {
    name: 'setup-ai',
    ...ptSetup,
    steps: [...SETUP, ['button', 'Continuar'], ['button', 'Continuar']],
    visible: [
      ['heading', 'Configurar a IA local'],
      ['button', 'Continuar'],
      ['button', 'Voltar'],
    ],
  },
  {
    name: 'setup-appearance',
    ...ptSetup,
    steps: [...SETUP, ['button', 'Continuar'], ['button', 'Continuar'], ['button', 'Continuar']],
    visible: [
      ['heading', 'Escolha a aparência'],
      ['radio', /Papel claro/],
      ['radio', /Mesa escura/],
      ['radio', 'Pequeno'],
      ['radio', 'Grande'],
      ['button', 'Continuar'],
      ['button', 'Voltar'],
    ],
  },
  {
    name: 'setup-ready',
    ...ptSetup,
    steps: [
      ...SETUP,
      ['button', 'Continuar'],
      ['button', 'Continuar'],
      ['button', 'Continuar'],
      ['button', 'Continuar'],
    ],
    visible: [
      ['heading', 'Seu espaço de trabalho está pronto'],
      ['button', 'Abrir espaço de trabalho'],
      ['button', 'Voltar'],
    ],
  },
  {
    name: 'today',
    ...pt,
    steps: [],
    visible: [
      ['heading', 'Hoje'],
      ['button', 'Nova nota'],
      ['button', /^Continuar escrevendo/],
      ['button', /^Revisar/],
      ['button', 'Todos os cadernos'],
      ['button', 'Configurações'],
      ['button', 'Trocar o tema'],
    ],
  },
  {
    name: 'notes-drawer',
    ...pt,
    steps: [['button', 'Notas']],
    visible: [
      ['searchbox', /./],
      ['button', 'Filtrar por origem'],
      ['button', 'Fechar o painel de notas'],
      ['button', 'Novo caderno'],
    ],
  },
  {
    name: 'notebook',
    ...pt,
    steps: [['button', 'Biology']],
    visible: [
      ['heading', 'Biology'],
      ['button', 'Todos os cadernos'],
      ['button', 'Nova nota'],
      ['button', 'Mais ações'],
      ['tab', 'Plants'],
      ['button', 'Nova seção'],
    ],
  },
  {
    name: 'import',
    ...pt,
    steps: [['button', 'Importar']],
    visible: [
      ['dialog', 'Importar'],
      ['button', /^Cofre do Obsidian ou pasta/],
      ['button', /^PDF/],
      ['button', 'Fechar'],
    ],
  },
  {
    name: 'note',
    ...pt,
    steps: NOTE,
    visible: [
      ['tab', 'Nota'],
      ['tab', 'Resumos'],
      ['tab', 'Flashcards'],
      ['tab', 'Quiz'],
      ['button', 'Estudar com IA'],
      ['button', 'Mais ações'],
      ['textbox', 'Título da nota'],
      ['textbox', 'Editor de nota em Markdown'],
    ],
  },
  {
    name: 'note-ai',
    ...pt,
    steps: [...NOTE, ['button', 'Estudar com IA']],
    visible: [
      ['button', 'Fechar o painel de IA'],
      ['button', 'Resumir a nota'],
      ['button', 'Gerar flashcards'],
      ['textbox', 'Mensagem do chat'],
      ['button', 'Enviar'],
    ],
  },
  {
    name: 'note-flashcards',
    ...pt,
    steps: [...NOTE, ['tab', 'Flashcards']],
    visible: [
      ['heading', 'Flashcards'],
      ['button', 'Gerar'],
      ['button', 'Revisar pendentes'],
      ['button', 'Adicionar flashcard'],
    ],
  },
  {
    name: 'note-quiz',
    ...pt,
    steps: QUIZ_TAB,
    visible: [
      ['heading', 'Quiz'],
      ['button', 'Criar quiz'],
      ['button', 'Criar quiz do ENEM'],
      ['button', 'Novo quiz'],
      ['button', /^Iniciar o quiz: Cell respiration/],
      ['button', 'Quiz rápido: complete as lacunas'],
      ['heading', 'Tentativas anteriores'],
    ],
  },
  {
    name: 'study',
    ...pt,
    steps: STUDY,
    visible: [
      ['heading', 'Estudar'],
      ['button', 'Novos flashcards'],
      ['button', 'Gerenciar flashcards'],
      ['button', 'Iniciar revisão'],
    ],
  },
  {
    name: 'study-metrics',
    ...pt,
    steps: [...STUDY, ['tab', 'Métricas gerais']],
    visible: [['heading', 'Métricas gerais']],
  },
  {
    name: 'review-front',
    ...pt,
    steps: [...STUDY, ['button', 'Iniciar revisão']],
    visible: [
      ['button', 'Sair'],
      ['button', /^Mostrar a resposta/],
    ],
  },
  {
    name: 'chat',
    ...pt,
    steps: [['button', 'Chat']],
    visible: [
      ['textbox', 'Mensagem do chat geral'],
      ['button', 'Enviar'],
      ['button', 'Histórico'],
    ],
  },
  {
    name: 'chat-all-conversations',
    ...pt,
    steps: [
      ['button', 'Chat'],
      ['button', 'Histórico'],
      ['button', 'Todas as conversas'],
    ],
    visible: [
      ['searchbox', 'Buscar conversas'],
      ['button', 'Voltar ao chat'],
    ],
  },
  {
    name: 'settings',
    ...pt,
    steps: [['button', 'Configurações']],
    visible: [
      ['heading', 'Configurações'],
      ['combobox', 'Idioma'],
      ['radio', 'Pequeno'],
      ['radio', 'Grande'],
      ['button', 'Alternar o tema'],
    ],
  },
  {
    name: 'settings-ai',
    ...pt,
    steps: [
      ['button', 'Configurações'],
      ['button', 'IA e chat'],
    ],
    visible: [
      ['heading', 'IA e chat'],
      ['button', 'Adicionar um pré-prompt'],
    ],
  },
];
