/**
 * Stands in for the Go bindings and the Wails runtime, so the real frontend
 * renders in a plain browser. It runs inside the page before the app loads,
 * so it must not use anything from outside its own body.
 *
 * @param {{theme: 'light' | 'dark', firstRun?: boolean, empty?: boolean, ai?: boolean}} scenario
 */
export function installStubs(scenario) {
  const firstRun = Boolean(scenario.firstRun);
  const empty = Boolean(scenario.empty);
  let hasWorkspace = !firstRun;
  const day = 86400000;

  try {
    window.localStorage.setItem('logbook.theme', scenario.theme);
  } catch {
    // The saved preference below still sets the theme.
  }

  const note = (ID, Title, Preview, dayOfMonth, Source = 'manual') => ({
    ID,
    Title,
    Preview,
    UpdatedAt: `2026-11-${dayOfMonth}T12:00:00Z`,
    Source,
    SourcePath: `${ID}.md`,
    FileStatus: 'ok',
  });
  const notes = [
    note(1, 'Cell respiration and the long road from glucose to ATP', 'ATP powers the cell.', '03'),
    note(5, 'French Revolution', 'Estates General, 1789.', '01', 'obsidian'),
    note(7, 'Vectors and matrices', 'Linear maps.', '02'),
    note(9, 'Reading list', 'Books.', '02', 'markdown'),
    note(2, 'Photosynthesis', 'Light reactions.', '01'),
    note(3, 'Mitochondria', 'Powerhouse.', '01'),
  ];
  const notebook = (name, color, favorite, noteIds, sections = [], loose = false) => ({
    name,
    color,
    favorite,
    loose,
    noteIds,
    sections,
    noteCount: noteIds.length + sections.reduce((total, section) => total + section.noteIds.length, 0),
  });
  const notebooks = [
    notebook(
      'Biology',
      'petrol',
      true,
      [],
      [
        {name: 'Cells', noteIds: [1, 3]},
        {name: 'Plants', noteIds: [2]},
      ],
    ),
    notebook('History of the modern world', 'coral', true, [5]),
    notebook('Chemistry', 'moss', false, []),
    notebook('Math', 'plum', false, [7]),
    notebook('University', 'kraft', false, []),
    notebook('', 'neutral', false, [9], [], true),
  ];
  const card = (id, noteId, front, back) => ({
    reviewItemId: id,
    flashcardId: id,
    noteId,
    front,
    back,
    dueAt: '2026-11-01T10:00:00Z',
    state: 'review',
  });
  let due = empty
    ? []
    : [
        card(1, 1, 'What does the Krebs cycle produce?', 'NADH, FADH2, ATP and carbon dioxide.'),
        card(2, 1, 'Where does glycolysis happen?', 'In the cytoplasm.'),
        card(
          3,
          3,
          'Why does the electron transport chain need oxygen?',
          'Oxygen is the final electron acceptor. Without it the chain backs up, the proton gradient collapses and ATP synthase stops, so the cell falls back on fermentation, which yields far less ATP per glucose.',
        ),
        card(4, 5, 'When did the Estates General meet?', 'May 1789.'),
      ];
  const body = [
    '# Glycolysis',
    '',
    'Glucose splits into two pyruvate molecules in the cytoplasm. ==This is highlighted== and **bold**.',
    '',
    '## Krebs cycle',
    '',
    'Acetyl-CoA enters the cycle in the mitochondrial matrix.',
    '',
    '- NADH',
    '- FADH2',
    '',
    '> A quote on the page.',
    '',
    '`code` and a [link](https://example.com).',
  ].join('\n');
  const models = [
    {
      id: 'gemma3:4b',
      installed: true,
      compatible: true,
      recommended: true,
      embed: false,
      weightGB: 3.3,
      summary: 'Balanced',
    },
    {
      id: 'qwen3:4b',
      installed: true,
      compatible: true,
      recommended: false,
      embed: false,
      weightGB: 2.5,
      summary: 'Quick answers',
    },
    {
      id: 'qwen3:14b',
      installed: false,
      compatible: false,
      recommended: false,
      embed: false,
      weightGB: 9.3,
      summary: 'Strong reasoning on a roomy machine',
    },
    {
      id: 'nomic-embed-text',
      installed: false,
      compatible: true,
      recommended: false,
      embed: true,
      weightGB: 0.27,
      summary: 'Indexes notes',
    },
  ];

  const app = {
    // The largest note text, so a sheet is measured where it has the least room.
    GetPreferences: async () => ({setupCompleted: !firstRun, theme: scenario.theme, language: 'en', textSize: 'large'}),
    OpenDefaultWorkspace: async () => {
      if (!hasWorkspace) throw new Error('workspace is not open');
      return {Name: 'My study notes'};
    },
    CreateDefaultWorkspace: async (name) => {
      hasWorkspace = true;
      return {Name: name};
    },
    ListNotes: async () => {
      if (!hasWorkspace) throw new Error('workspace is not open');
      return empty ? [] : notes;
    },
    ListNotebooks: async () => (empty ? [] : notebooks),
    AvailableNotebookName: async (name) => name,
    GetNote: async (id) => ({
      ...notes.find((item) => item.ID === id),
      BodyMarkdown: body,
      ContentHash: 'hash',
      FileStatus: 'ok',
    }),
    ListTagsForNote: async () => [{id: 1, name: 'biology'}],
    ListDueCards: async () => due,
    ListDueCardsForNotes: async (ids) => due.filter((item) => ids.includes(item.noteId)),
    RateCard: async (id, rating) => {
      if (rating !== 'again') due = due.filter((item) => item.reviewItemId !== id);
      return {};
    },
    PreviewCardRatings: async () => [
      {rating: 'again', dueAt: new Date(Date.now() + 50000).toISOString()},
      {rating: 'hard', dueAt: new Date(Date.now() + 600000).toISOString()},
      {rating: 'good', dueAt: new Date(Date.now() + day).toISOString()},
      {rating: 'easy', dueAt: new Date(Date.now() + 4 * day).toISOString()},
    ],
    ListFlashcards: async (id) =>
      due
        .filter((item) => item.noteId === id)
        .map((item, index) => ({
          id: item.flashcardId,
          noteId: id,
          front: item.front,
          back: item.back,
          sortOrder: index,
        })),
    ListReviewHistory: async () => [
      {
        id: 1,
        reviewItemId: 1,
        flashcardId: 1,
        front: 'What does the Krebs cycle produce?',
        result: 'good',
        reviewedAt: '2026-11-01T10:00:00Z',
      },
    ],
    GetNoteSummary: async () => ({
      NoteID: 1,
      Markdown: 'Cells turn glucose into ATP in three stages.\n\n- Glycolysis\n- Krebs cycle',
      Stale: true,
    }),
    ListChatMessages: async () => [
      {id: 1, role: 'user', body: 'What is glycolysis?'},
      {id: 2, role: 'assistant', body: 'Glycolysis splits glucose into two pyruvate molecules.'},
    ],
    ListGeneralChatMessages: async () =>
      empty
        ? []
        : [
            {id: 1, role: 'user', body: 'Which of my notes explain where cell respiration happens?'},
            {
              id: 2,
              role: 'assistant',
              body: 'Two of your notes cover it.\n\n- **Cell respiration** says glycolysis runs in the cytoplasm.\n- **Reading list** points to the chapter on mitochondria.',
              citations: [
                {title: 'Cell respiration and the long road from glucose to ATP', sourceKind: 'note', sourceId: 1},
                {title: 'Reading list', sourceKind: 'note', sourceId: 9},
                {title: 'Cell biology.pdf', sourceKind: 'source_document', sourceId: 3},
              ],
            },
          ],
    ListGeneralChats: async () => [
      {
        id: 1,
        title: 'Which of my notes explain where cell respiration happens?',
        updatedAt: '2026-11-03T10:00:00Z',
        current: true,
      },
      {id: 2, title: 'French Revolution causes', updatedAt: '2026-11-01T10:00:00Z', current: false},
    ],
    GetRAGStatus: async () => ({IndexedNotes: 6, PendingSources: 0}),
    OllamaReady: async () => scenario.ai !== false,
    OllamaVersionStatus: async () => ({checked: true, version: '0.12.0', minimum: '0.9.0', outdated: false}),
    ENEMModelStatus: async () => ({published: true, installed: false, questions: 0, classifier: ''}),
    SocraticModelStatus: async () => ({id: 'socratic', published: true, installed: false, weightGB: 2}),
    MachineSummary: async () => ({ramGB: 15.6, vramGB: 8}),
    ListDownloadableModels: async () =>
      models.map((model) =>
        model.embed ? model : {...model, needsGB: model.weightGB * 1.1 + 0.2, budgetGB: 8, budgetSource: 'gpu'},
      ),
    // What the app adds to each choice: why it fits this machine's 8 GB card.
    ListChatModelChoices: async () =>
      models
        .filter((model) => !model.embed)
        .map((model) => ({...model, needsGB: model.weightGB * 1.1 + 0.2, budgetGB: 8, budgetSource: 'gpu'})),
    SelectedChatModel: async () => 'gemma3:4b',
    RecommendedChatModel: async () => 'gemma3:4b',
    StartModelPull: async () => 'job',
    LogFilePath: async () => '/home/user/.config/Logbook/logs/logbook.jsonl',
    GetAILanguage: async () => ({
      selected: '',
      resolved: 'en',
      options: [
        {code: '', name: 'Auto (system language)'},
        {code: 'en', name: 'English'},
      ],
    }),
    GetAIContext: async () => ({selected: 0, resolved: 8192, options: [0, 8192, 16384]}),
    GetChatPreprompt: async () => '',
    // A started job never ends here, so the screen stays in its working state.
    StartGeneralChat: async () => 'job-general',
    StartChat: async () => 'job-note',
    ProposeChatAction: async () => 'job-action',
    PickObsidianImportFolder: async () => '/home/user/Documents/Obsidian/Biology vault',
    ScanImportFolder: async () => ({
      name: 'Biology vault',
      notes: 42,
      folders: 3,
      looseNotes: 4,
      single: {folder: '', name: 'Biology vault'},
      perFolder: [
        {folder: 'Cells', name: 'Cells'},
        {folder: 'Plants and photosynthesis', name: 'Plants and photosynthesis'},
        {folder: 'Genetics', name: 'Genetics'},
      ],
    }),
    StartFolderImport: async () => 'job-import',
    PickTXTImportFile: async () => '/home/user/Documents/lecture notes week 12.md',
  };

  window.__stubMisses = [];
  window.go = {
    main: {
      App: new Proxy(app, {
        get: (target, name) =>
          target[name] ||
          (async () => {
            window.__stubMisses.push(String(name));
            return undefined;
          }),
      }),
    },
  };
  // Every runtime call is a no-op; an event subscription returns its unsubscribe.
  window.runtime = new Proxy({}, {get: () => () => () => {}});
}
