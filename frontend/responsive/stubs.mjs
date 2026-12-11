/**
 * Stands in for the Go bindings and the Wails runtime, so the real frontend
 * renders in a plain browser. It runs inside the page before the app loads,
 * so it must not use anything from outside its own body.
 *
 * @param {{theme: 'light' | 'dark', language?: 'en' | 'pt-BR', firstRun?: boolean, empty?: boolean, ai?: boolean, quizzes?: boolean}} scenario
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
        card(5, 5, 'Who wrote What Is the Third Estate?', 'Sieyès.'),
        card(6, 5, 'What was the Tennis Court Oath?', 'A vow to write a constitution.'),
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
  const conversations = () => [
    {
      id: 1,
      title: 'Which of my notes explain where cell respiration happens?',
      updatedAt: new Date().toISOString(),
      messageCount: 2,
      current: true,
      snippet: '',
    },
    {
      id: 2,
      title: 'French Revolution causes',
      updatedAt: '2026-11-01T10:00:00Z',
      messageCount: 4,
      current: false,
      snippet: '',
    },
  ];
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

  // Events the app would send; a stub emits one to move a screen along.
  const listeners = new Map();
  const emit = (name, payload) =>
    setTimeout(() => (listeners.get(name) || []).forEach((handler) => handler(payload)), 30);

  const quizQuestions = [
    {
      id: 31,
      type: 'multiple_choice',
      prompt: 'Why does the electron transport chain need oxygen?',
      alternatives: [
        {text: 'To accept electrons at the end of the chain, so the proton gradient keeps running', correct: true},
        {text: 'To split glucose into pyruvate', correct: false},
        {text: 'To store ATP in the matrix', correct: false},
        {text: 'To build the inner membrane', correct: false},
      ],
      answer: 'To accept electrons at the end of the chain, so the proton gradient keeps running',
      explanation:
        'Oxygen is the final electron acceptor. Without it the chain backs up and ATP synthase stops, so the cell falls back on fermentation.',
    },
    {
      id: 32,
      type: 'typed',
      prompt: 'Fill in the missing word: The Krebs cycle happens in the ____ of the mitochondria.',
      alternatives: [],
      answer: 'matrix',
      explanation: '',
    },
    {
      id: 33,
      type: 'typed',
      prompt: 'What does ATP synthase do?',
      alternatives: [],
      answer: 'It makes ATP from ADP using the proton gradient',
      explanation: 'The enzyme turns as protons flow back into the matrix.',
    },
  ];
  const quizItems = quizQuestions.map((question, index) => ({...question, quizId: 5, sortOrder: index}));
  const quizAnswers = new Map();
  const answered = (question) => {
    const given = quizAnswers.get(question.id);
    const chosenIndex = typeof given === 'number' ? given : -1;
    const userAnswer = typeof given === 'string' ? given : '';
    const correct =
      question.type === 'multiple_choice'
        ? Boolean(question.alternatives[chosenIndex]?.correct)
        : userAnswer.trim().toLowerCase() === question.answer.toLowerCase();
    return {...question, attemptId: 12, chosenIndex, userAnswer, correct};
  };
  const finishedAttempt = (id, completedAt) => {
    const questions = quizQuestions.map(answered);
    return {
      id,
      quizId: 5,
      noteId: 1,
      score: questions.filter((question) => question.correct).length,
      total: questions.length,
      completedAt,
      questions,
    };
  };
  const quizSummary = (id, title, kind, multipleChoiceCount, typedCount, last) => ({
    id,
    noteId: 1,
    title,
    kind,
    itemCount: multipleChoiceCount + typedCount,
    multipleChoiceCount,
    typedCount,
    attemptCount: last ? 2 : 0,
    lastScore: last ? 2 : 0,
    lastTotal: last ? 3 : 0,
    lastCompletedAt: last ? '2026-11-03T10:00:00Z' : '',
  });
  const quizList =
    scenario.quizzes === false
      ? []
      : [
          quizSummary(5, 'Cell respiration and the long road from glucose to ATP', 'general', 1, 2, true),
          quizSummary(6, 'ENEM: Cell respiration', 'enem', 5, 0, false),
          quizSummary(7, 'Written by hand', 'general', 0, 0, false),
        ];

  // The trash: one notebook, a note of a notebook and a loose note with a long
  // name, the oldest on its last day. Deleting adds to it, restoring takes away.
  const trashItem = (id, kind, name, notebookName, section, color, noteIds, daysAgo) => ({
    id,
    kind,
    name,
    notebook: notebookName,
    section,
    color,
    noteCount: noteIds.length,
    noteIds,
    trashedAt: new Date(Date.now() - daysAgo * day).toISOString(),
    purgeAt: new Date(Date.now() + (30 - daysAgo) * day).toISOString(),
  });
  let trash = empty
    ? []
    : [
        trashItem(101, 'notebook', 'Organic chemistry', 'Organic chemistry', '', 'moss', [50, 51, 52, 53], 1),
        trashItem(102, 'note', 'Krebs cycle', 'Biology', 'Cells', '', [54], 3),
        trashItem(
          103,
          'note',
          'Shopping list for the lab practical and everything else to bring on Thursday',
          '',
          '',
          '',
          [55],
          29,
        ),
      ];
  let nextTrashId = 200;
  const dropNotes = (ids) => {
    for (const id of ids) {
      const index = notes.findIndex((item) => item.ID === id);
      if (index >= 0) notes.splice(index, 1);
    }
    for (const entry of notebooks) {
      entry.noteIds = entry.noteIds.filter((id) => !ids.includes(id));
      for (const section of entry.sections) section.noteIds = section.noteIds.filter((id) => !ids.includes(id));
      entry.noteCount =
        entry.noteIds.length + entry.sections.reduce((total, section) => total + section.noteIds.length, 0);
    }
  };
  const placeOf = (id) => {
    for (const entry of notebooks) {
      if (entry.noteIds.includes(id)) return [entry.name, ''];
      const section = entry.sections.find((candidate) => candidate.noteIds.includes(id));
      if (section) return [entry.name, section.name];
    }
    return ['', ''];
  };

  const app = {
    ListTrash: async () => trash,
    TrashNotes: async (ids) => {
      const items = ids.map((id) => {
        const [notebookName, section] = placeOf(id);
        const title = notes.find((item) => item.ID === id)?.Title ?? 'Untitled';
        return trashItem(nextTrashId++, 'note', title, notebookName, section, '', [id], 0);
      });
      dropNotes(ids);
      trash = [...items, ...trash];
      return {items};
    },
    TrashNotebook: async (name) => {
      const index = notebooks.findIndex((entry) => entry.name === name && !entry.loose);
      const [entry] = notebooks.splice(index, 1);
      const ids = [...entry.noteIds, ...entry.sections.flatMap((section) => section.noteIds)];
      dropNotes(ids);
      const item = trashItem(nextTrashId++, 'notebook', name, name, '', entry.color, ids, 0);
      trash = [item, ...trash];
      return item;
    },
    RestoreFromTrash: async (ids) => {
      const restored = trash
        .filter((item) => ids.includes(item.id))
        .map((item) => ({
          itemId: item.id,
          kind: item.kind,
          name: item.name,
          notebook: item.kind === 'notebook' ? `${item.name} 2` : item.notebook,
          section: item.section,
          noteIds: item.noteIds,
          renamed: item.kind === 'notebook',
        }));
      trash = trash.filter((item) => !ids.includes(item.id));
      return restored;
    },
    DeleteFromTrashForever: async (ids) => {
      trash = trash.filter((item) => !ids.includes(item.id));
      return ids.length;
    },
    EmptyTrash: async () => {
      const count = trash.length;
      trash = [];
      return count;
    },
    MoveNotesToNotebook: async (ids, toNotebook, toSection) => ({
      moves: ids.map((noteId) => {
        const [fromNotebook, fromSection] = placeOf(noteId);
        return {noteId, fromNotebook, fromSection, toNotebook, toSection};
      }),
    }),
    UndoMoveNotes: async () => ({moves: []}),
    CreateNotebook: async (name, color) => {
      const created = notebook(name, color, false, []);
      notebooks.unshift(created);
      return created;
    },
    ListQuizzes: async () => quizList,
    ListQuizAttempts: async () =>
      quizList.length === 0
        ? []
        : [
            {id: 31, quizId: 5, noteId: 1, score: 2, total: 3, completedAt: '2026-11-03T10:00:00Z'},
            {id: 30, quizId: 5, noteId: 1, score: 1, total: 3, completedAt: '2026-10-26T10:00:00Z'},
          ],
    GetQuiz: async (id) => ({
      id,
      noteId: 1,
      title: 'Cell respiration and the long road from glucose to ATP',
      kind: 'general',
      items: quizItems,
    }),
    CreateQuiz: async (noteId, title) => ({id: 8, noteId, title, kind: 'general', items: []}),
    QuizGenerationStatus: async () => ({
      enemAvailable: false,
      enemMessage: 'download the ENEM model in Settings → AI and Chat first',
    }),
    StartQuizGeneration: async (request) => {
      emit('quiz:generation:done', {
        jobId: 'job-quiz',
        noteId: request.noteId,
        kind: request.kind,
        rejected: 2,
        draft: {
          quizId: 9,
          noteId: request.noteId,
          title: 'Cell respiration',
          kind: request.kind,
          items: quizQuestions.map((question) => ({
            type: question.type,
            prompt: question.prompt,
            alternatives: question.alternatives.map((alternative) => alternative.text),
          })),
        },
      });
      return 'job-quiz';
    },
    StartQuizAttempt: async () => {
      quizAnswers.clear();
      return {
        attempt: {id: 12, quizId: 5, noteId: 1, score: 0, total: quizQuestions.length},
        questions: quizQuestions.map((question, index) => ({
          id: question.id,
          attemptId: 12,
          type: question.type,
          prompt: question.prompt,
          alternatives: question.alternatives.map((alternative) => alternative.text),
          sortOrder: index,
        })),
      };
    },
    SubmitQuizChoice: async (attemptId, questionId, index) => {
      quizAnswers.set(questionId, index);
      return answered(quizQuestions.find((question) => question.id === questionId));
    },
    SubmitQuizAnswer: async (attemptId, questionId, text) => {
      quizAnswers.set(questionId, text);
      return answered(quizQuestions.find((question) => question.id === questionId));
    },
    CompleteQuiz: async () => finishedAttempt(12, new Date().toISOString()),
    GetQuizAttempt: async (id) => {
      quizAnswers.set(31, 1).set(32, 'matrix').set(33, 'It makes ATP from ADP using the proton gradient');
      return finishedAttempt(id, '2026-11-03T10:00:00Z');
    },
    // The largest note text, so a sheet is measured where it has the least room.
    GetPreferences: async () => ({
      setupCompleted: !firstRun,
      theme: scenario.theme,
      language: scenario.language ?? 'en',
      textSize: 'large',
    }),
    SystemInterfaceLanguage: async () => '',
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
    ListNotesOutOfReview: async () => [],
    NoteReviewChoice: async () => ({inReview: true, notebookInReview: true}),
    CountDueCardsByNote: async () =>
      due.reduce((counts, item) => ({...counts, [item.noteId]: (counts[item.noteId] || 0) + 1}), {}),
    ListENEMDerivedQuestions: async () =>
      scenario.enem ? [{id: 1, noteId: 1, area: 'natureza', question: 'Q?', answer: 'A', filterDecision: 'approved'}] : [],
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
      ID: 1,
      NoteID: 1,
      Scope: 'note',
      Markdown: 'Cells turn glucose into ATP in three stages.\n\n- Glycolysis\n- Krebs cycle',
      Stale: true,
    }),
    ListNoteSummaries: async () => [
      {
        ID: 1,
        NoteID: 1,
        Scope: 'note',
        Markdown: 'Cells turn glucose into ATP in three stages.\n\n- Glycolysis\n- Krebs cycle',
        UpdatedAt: '2026-11-03T10:00:00Z',
        Stale: true,
      },
    ],
    SaveSelectionSummary: async (noteId, markdown) => ({
      ID: 2,
      NoteID: noteId,
      Scope: 'selection',
      Markdown: markdown,
      UpdatedAt: '2026-11-03T10:00:00Z',
      Stale: false,
    }),
    UpdateSummary: async (id, markdown) => ({
      ID: id,
      NoteID: 1,
      Scope: 'note',
      Markdown: markdown,
      UpdatedAt: '2026-11-03T10:00:00Z',
      Stale: false,
    }),
    DeleteSummary: async () => undefined,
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
    ListGeneralChats: async () => conversations(),
    SearchGeneralChats: async () =>
      conversations().map((entry) =>
        entry.current ? entry : {...entry, snippet: '…the calling of the Estates General and the price of bread in 1789…'},
      ),
    GetRAGStatus: async () => ({IndexedNotes: 6, PendingSources: 0}),
    OllamaReady: async () => scenario.ai !== false,
    OllamaVersionStatus: async () => ({checked: true, version: '0.12.0', minimum: '0.9.0', outdated: false}),
    ENEMModelStatus: async () => ({
      published: true,
      installed: Boolean(scenario.enem),
      questions: 0,
      classifier: '',
    }),
    StudyMetrics: async () => ({
      cards: 128,
      reviewedCards: 96,
      reviews: 1240,
      retention: 0.87,
      meanRetrievability: 0.91,
      quizzesDone: 14,
      quizAnswered: 140,
      quizCorrect: 112,
      quizAccuracy: 0.8,
      studyDays: 42,
      streakDays: 6,
      activity: [12, 0, 8, 22, 31, 0, 4, 9, 18, 27, 14, 6, 20, 11].map((reviews, index) => ({
        date: `2026-11-${String(index + 10)}`,
        reviews,
      })),
    }),
    StudyIndicators: async () => ({
      areas: ['humanas', 'natureza'].map((area) => ({
        area,
        cards: 12,
        reviews: 30,
        retention: 0.82,
        meanRetrievability: 0.9,
        quizAnswered: 10,
        quizCorrect: 8,
        quizAccuracy: 0.8,
      })),
      fsrs: {reviews: 21, logLoss: 0.183, constantLogLoss: 0.658, real: true},
      real: true,
    }),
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
  // An event subscription is kept, so a stub can emit to it, and returns its
  // unsubscribe; every other runtime call is a no-op.
  const runtime = {
    EventsOnMultiple: (name, handler) => {
      listeners.set(name, [...(listeners.get(name) || []), handler]);
      return () =>
        listeners.set(
          name,
          (listeners.get(name) || []).filter((entry) => entry !== handler),
        );
    },
  };
  window.runtime = new Proxy(runtime, {get: (target, name) => target[name] || (() => () => {})});
}
