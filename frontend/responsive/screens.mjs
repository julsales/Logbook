/**
 * Every redesigned screen, as the steps that reach it from a fresh launch
 * and the controls a person must be able to see there.
 *
 * A step or a control is `[role, accessible name]`; a string name matches
 * exactly, and the role `text` finds a message by what it says. A step with
 * a third item types that text into the control, and `['key', 'Enter']`
 * presses a key.
 *
 * A screen with `pinned` is also checked at every window size in SIZES, in
 * both themes: those controls (a toast, a selection bar, the actions of a
 * dialog) must be on screen without scrolling.
 *
 * @typedef {[string, string | RegExp, string?]} Target
 * @typedef {{name: string, scenario?: {firstRun?: boolean, empty?: boolean, ai?: boolean, quizzes?: boolean}, steps: Target[], visible: Target[], pinned?: Target[]}} Screen
 */

const SETUP = [
  ['button', 'Next'],
  ['button', 'Create new workspace'],
];
const NOTE = [['button', /^Keep writing/]];
const REVIEW = [
  ['button', 'Study'],
  ['button', 'Start review'],
];
const QUIZ_TAB = [...NOTE, ['tab', 'Quiz']];
const QUIZ_EDITOR = [...QUIZ_TAB, ['button', /^Edit quiz: Cell respiration/]];
const QUIZ = [...QUIZ_TAB, ['button', /^Start quiz: Cell respiration/]];
/** The first question answered wrong, then on to the blank. */
const QUIZ_CHECKED = [...QUIZ, ['radio', /^B:/], ['button', 'Check answer']];
const QUIZ_BLANK = [...QUIZ_CHECKED, ['button', 'Next question']];
const QUIZ_BLANK_CHECKED = [...QUIZ_BLANK, ['textbox', 'Missing word', 'matrix'], ['key', 'Enter']];
const QUIZ_TYPED = [...QUIZ_BLANK_CHECKED, ['button', 'Next question']];
const QUIZ_TYPED_CHECKED = [...QUIZ_TYPED, ['textbox', 'Your answer', 'It pumps protons'], ['key', 'Enter']];
const NOTEBOOK = [['button', 'Biology']];
const TRASH = [['button', 'Trash']];
const MOVE_NOTE = [...NOTE, ['button', 'More actions'], ['menuitem', 'Move to…']];
const SELECT_TWO = [...NOTEBOOK, ['checkbox', 'Select Photosynthesis'], ['checkbox', 'Select Mitochondria']];
const UNDO_TOAST = [
  ['button', 'Undo'],
  ['button', 'Dismiss notification'],
];
const RATE = [
  ['button', /^Show answer/],
  ['radio', /^Good/],
  ['button', /^(Next card|Finish)/],
];

/** @type {Screen[]} */
export const SCREENS = [
  {
    name: 'welcome',
    scenario: {firstRun: true},
    steps: [],
    visible: [
      ['heading', 'Welcome to Logbook'],
      ['button', 'Next'],
    ],
  },
  {
    name: 'setup-start',
    scenario: {firstRun: true},
    steps: [SETUP[0]],
    visible: [
      ['button', 'Create new workspace'],
      ['button', 'Open existing workspace'],
      ['button', 'Import notes'],
      ['button', 'Switch theme'],
    ],
  },
  {
    name: 'setup-workspace',
    scenario: {firstRun: true},
    steps: SETUP,
    visible: [
      ['heading', 'Create new workspace'],
      ['button', 'Choose folder'],
      ['button', 'Continue'],
      ['button', 'Back'],
    ],
  },
  {
    name: 'setup-notes',
    scenario: {firstRun: true},
    steps: [...SETUP, ['button', 'Continue']],
    visible: [
      ['heading', 'Bring your notes'],
      ['button', 'Continue'],
      ['button', 'Back'],
    ],
  },
  {
    name: 'setup-import',
    scenario: {firstRun: true},
    steps: [SETUP[0], ['button', 'Import notes']],
    visible: [
      ['heading', 'Import your notes'],
      ['button', 'Choose folder'],
      ['button', 'Continue'],
      ['button', 'Back'],
    ],
  },
  {
    name: 'setup-ai',
    scenario: {firstRun: true},
    steps: [...SETUP, ['button', 'Continue'], ['button', 'Continue']],
    visible: [
      ['heading', 'Set up local AI'],
      ['button', 'Continue'],
      ['button', 'Back'],
    ],
  },
  {
    name: 'setup-appearance',
    scenario: {firstRun: true},
    steps: [...SETUP, ['button', 'Continue'], ['button', 'Continue'], ['button', 'Continue']],
    visible: [
      ['heading', 'Choose how it looks'],
      ['radio', /Light paper/],
      ['radio', /Dark desk/],
      ['radio', 'Small'],
      ['radio', 'Large'],
      ['button', 'Continue'],
      ['button', 'Back'],
    ],
  },
  {
    name: 'setup-ready',
    scenario: {firstRun: true},
    steps: [...SETUP, ['button', 'Continue'], ['button', 'Continue'], ['button', 'Continue'], ['button', 'Continue']],
    visible: [
      ['heading', 'Your workspace is ready'],
      ['button', 'Open workspace'],
      ['button', 'Back'],
    ],
  },
  {
    name: 'today',
    steps: [],
    visible: [
      ['heading', 'Today'],
      ['button', 'New note'],
      ['button', /^Keep writing/],
      ['button', /^Review/],
      ['button', 'All notebooks'],
      ['button', 'Settings'],
      ['button', 'Switch theme'],
    ],
  },
  {
    name: 'today-empty',
    scenario: {empty: true},
    steps: [],
    visible: [
      ['button', 'New note'],
      ['button', 'Settings'],
    ],
  },
  {
    name: 'rail-expanded',
    steps: [['button', 'Expand menu']],
    visible: [
      ['button', 'Collapse menu'],
      ['heading', 'Today'],
      ['button', 'New note'],
    ],
  },
  {
    name: 'notes-drawer',
    steps: [['button', 'Notes']],
    visible: [
      ['searchbox', /./],
      ['button', 'Filter by source'],
      ['button', 'Close notes panel'],
      ['button', 'New notebook'],
    ],
  },
  {
    name: 'notebooks',
    steps: [['button', 'All notebooks']],
    visible: [
      ['heading', 'Notebooks'],
      ['button', 'New notebook'],
      ['button', 'Favorite Biology'],
    ],
  },
  {
    name: 'notebook-new',
    steps: [
      ['button', 'All notebooks'],
      ['button', 'New notebook'],
    ],
    visible: [
      ['dialog', 'New notebook'],
      ['radio', 'Petrol'],
      ['radio', 'Slate'],
      ['button', 'Create notebook'],
      ['button', 'Cancel'],
    ],
  },
  {
    name: 'notebook',
    steps: [['button', 'Biology']],
    visible: [
      ['heading', 'Biology'],
      ['button', 'All notebooks'],
      ['button', 'New note'],
      ['button', 'More actions'],
      ['tab', 'Plants'],
      ['button', 'New section'],
    ],
  },
  {
    name: 'import',
    steps: [['button', 'Import']],
    visible: [
      ['dialog', 'Import'],
      ['button', /^Obsidian vault or folder/],
      ['button', /^PDF/],
      ['button', 'Close'],
    ],
  },
  {
    name: 'note',
    steps: NOTE,
    visible: [
      ['tab', 'Note'],
      ['tab', 'Summaries'],
      ['tab', 'Flashcards'],
      ['tab', 'Quiz'],
      ['button', 'Study with AI'],
      ['button', 'More actions'],
      ['textbox', 'Note title'],
      ['textbox', 'Markdown note editor'],
    ],
  },
  {
    name: 'note-menu',
    steps: [...NOTE, ['button', 'More actions']],
    visible: [
      ['menuitem', 'Move to…'],
      ['menuitem', 'Share or export'],
      ['menuitem', 'Delete note'],
    ],
  },
  {
    name: 'note-ai',
    steps: [...NOTE, ['button', 'Study with AI']],
    visible: [
      ['button', 'Close AI panel'],
      ['button', 'Summarize note'],
      ['button', 'Generate flashcards'],
      ['textbox', 'Chat message'],
      ['button', 'Send'],
      ['textbox', 'Note title'],
    ],
  },
  {
    name: 'note-ai-chat',
    steps: [...NOTE, ['button', 'Study with AI'], ['tab', 'Chat']],
    visible: [
      ['button', 'Close AI panel'],
      ['textbox', 'Chat message'],
      ['button', 'Send'],
    ],
  },
  {
    name: 'note-summaries',
    steps: [...NOTE, ['tab', 'Summaries']],
    visible: [
      ['heading', 'Summaries'],
      ['button', 'Generate'],
      ['button', 'Edit summary'],
      ['button', 'Delete summary'],
    ],
  },
  {
    name: 'note-flashcards',
    steps: [...NOTE, ['tab', 'Flashcards']],
    visible: [
      ['heading', 'Flashcards'],
      ['button', 'Generate'],
      ['button', 'Review due'],
      ['checkbox', 'Include this note in review'],
      ['button', 'Add flashcard'],
    ],
  },
  {
    name: 'note-flashcard-edit',
    steps: [...NOTE, ['tab', 'Flashcards'], ['button', 'Add flashcard']],
    visible: [['dialog', /./]],
  },
  {
    name: 'note-quiz',
    steps: QUIZ_TAB,
    visible: [
      ['heading', 'Quiz'],
      ['button', 'Create quiz'],
      ['button', 'Create ENEM quiz'],
      ['button', 'New quiz'],
      ['button', /^Start quiz: Cell respiration/],
      ['button', /^Edit quiz: Cell respiration/],
      ['button', /^Delete quiz: Cell respiration/],
      ['button', 'Start quiz: ENEM: Cell respiration'],
      ['button', 'Quick quiz: fill in the blanks'],
      ['heading', 'Past attempts'],
      ['button', /^2 out of 3/],
    ],
  },
  {
    name: 'note-quiz-empty',
    scenario: {quizzes: false},
    steps: QUIZ_TAB,
    visible: [
      ['heading', 'Quiz'],
      ['button', 'Create quiz'],
      ['button', 'Create ENEM quiz'],
      ['button', 'New quiz'],
      ['button', 'Quick quiz: fill in the blanks'],
    ],
  },
  {
    name: 'note-quiz-enem-dialog',
    steps: [...QUIZ_TAB, ['button', 'Create ENEM quiz']],
    visible: [
      ['dialog', 'Download the ENEM model first'],
      ['button', 'Download ENEM model'],
      ['button', 'Cancel'],
      ['button', 'Close'],
    ],
  },
  {
    name: 'note-quiz-new',
    steps: [...QUIZ_TAB, ['button', 'New quiz']],
    visible: [
      ['dialog', 'New quiz'],
      ['textbox', 'Title'],
      ['button', 'Create quiz'],
      ['button', 'Cancel'],
    ],
  },
  {
    name: 'note-quiz-generate-dialog',
    steps: [...QUIZ_TAB, ['button', 'Create quiz']],
    visible: [
      ['dialog', 'Create quiz'],
      ['radio', 'Multiple choice'],
      ['radio', 'Open answer'],
      ['button', 'Cancel'],
    ],
  },
  {
    name: 'note-quiz-delete',
    steps: [...QUIZ_TAB, ['button', /^Delete quiz: Cell respiration/]],
    visible: [
      ['dialog', 'Delete this quiz?'],
      ['button', 'Delete quiz'],
      ['button', 'Cancel'],
    ],
  },
  {
    name: 'note-quiz-editor',
    steps: QUIZ_EDITOR,
    visible: [
      ['button', 'All quizzes'],
      ['textbox', 'Quiz title'],
      ['button', 'Start quiz'],
      ['button', 'Delete quiz'],
      ['button', 'Move question 1 down'],
      ['button', /^Edit question 1:/],
      ['button', /^Delete question 3:/],
      ['button', 'Add question'],
    ],
  },
  {
    name: 'note-quiz-question-choice',
    steps: [...QUIZ_EDITOR, ['button', /^Edit question 1:/]],
    visible: [
      ['dialog', 'Question 1 of 3'],
      ['radio', 'Multiple choice'],
      ['radio', 'Typed answer'],
      ['textbox', 'Question'],
      ['radio', 'A is the correct alternative'],
      ['textbox', 'Alternative D'],
      ['button', 'Remove alternative D'],
      ['button', 'Add alternative'],
      ['textbox', 'Explanation (optional)'],
      ['button', 'Save'],
      ['button', 'Cancel'],
      ['button', 'Delete question'],
    ],
  },
  {
    name: 'note-quiz-question-invalid',
    steps: [...QUIZ_EDITOR, ['button', 'Add question'], ['button', 'Save']],
    visible: [
      ['dialog', 'New question'],
      ['text', 'Write the question.'],
      ['text', /^Fill in every alternative/],
      ['button', 'Save'],
    ],
  },
  {
    name: 'note-quiz-question-typed',
    steps: [...QUIZ_EDITOR, ['button', /^Edit question 3:/]],
    visible: [
      ['dialog', 'Question 3 of 3'],
      ['textbox', 'Question'],
      ['textbox', 'Answer'],
      ['button', 'Move question up'],
      ['button', 'Save'],
    ],
  },
  {
    name: 'note-ai-quiz',
    // The second Create quiz is the one of the dialog that asks the type.
    steps: [...QUIZ_TAB, ['button', 'Create quiz'], ['key', 'Enter']],
    visible: [
      ['button', 'Close AI panel'],
      ['button', 'Generate quiz'],
      ['heading', 'Suggested quiz'],
      ['button', 'Dismiss'],
      ['button', 'Start quiz'],
      ['textbox', 'Chat message'],
    ],
  },
  {
    name: 'quiz-question',
    steps: QUIZ,
    visible: [
      ['button', 'Exit'],
      ['radio', /^A:/],
      ['radio', /^D:/],
      ['button', 'Check answer'],
    ],
  },
  {
    name: 'quiz-feedback',
    steps: QUIZ_CHECKED,
    visible: [
      ['button', 'Exit'],
      ['list', 'Answers'],
      ['button', 'See it in the note'],
      ['button', 'Next question'],
    ],
  },
  {
    name: 'quiz-blank',
    steps: QUIZ_BLANK,
    visible: [
      ['button', 'Exit'],
      ['textbox', 'Missing word'],
      ['button', 'Check answer'],
    ],
  },
  {
    name: 'quiz-blank-feedback',
    steps: QUIZ_BLANK_CHECKED,
    visible: [
      ['button', 'Exit'],
      ['button', 'See it in the note'],
      ['button', 'Next question'],
    ],
  },
  {
    name: 'quiz-typed',
    steps: QUIZ_TYPED,
    visible: [
      ['button', 'Exit'],
      ['textbox', 'Your answer'],
      ['button', 'Check answer'],
    ],
  },
  {
    name: 'quiz-result',
    steps: [...QUIZ_TYPED_CHECKED, ['button', 'See result']],
    visible: [
      ['heading', 'Quiz complete'],
      ['list', 'Questions'],
      ['button', 'Retake'],
      ['button', 'Done'],
    ],
  },
  {
    name: 'quiz-past-result',
    steps: [...QUIZ_TAB, ['button', /^2 out of 3/]],
    visible: [
      ['heading', 'Quiz result'],
      ['button', 'Retake'],
      ['button', 'Done'],
    ],
  },
  {
    name: 'study',
    steps: [['button', 'Study']],
    visible: [
      ['heading', 'Study'],
      ['button', 'New flashcards'],
      ['button', 'Manage flashcards'],
      ['button', 'Start review'],
    ],
  },
  {
    name: 'study-metrics',
    steps: [
      ['button', 'Study'],
      ['tab', 'General metrics'],
    ],
    visible: [
      ['heading', 'General metrics'],
      ['tab', 'Review'],
    ],
  },
  {
    name: 'study-enem',
    scenario: {enem: true},
    steps: [
      ['button', 'Study'],
      ['tab', 'ENEM'],
    ],
    visible: [
      ['heading', 'ENEM metrics'],
      ['columnheader', 'Quiz accuracy'],
    ],
  },
  {
    name: 'note-flashcards-enem-menu',
    scenario: {enem: true},
    steps: [...NOTE, ['tab', 'Flashcards'], ['button', 'More flashcard actions']],
    visible: [
      ['menuitem', /^From ENEM questions/],
      ['button', 'Review due'],
    ],
  },
  {
    name: 'study-all-cards',
    steps: [
      ['button', 'Study'],
      ['button', /^Show 2 more cards/],
    ],
    visible: [['button', 'Show fewer']],
  },
  {
    name: 'study-choose',
    steps: [
      ['button', 'Study'],
      ['button', 'Show the notes of Biology'],
    ],
    visible: [
      ['heading', 'What to review'],
      ['checkbox', 'Biology'],
      ['checkbox', /^Cell respiration/],
    ],
  },
  {
    name: 'review-front',
    steps: [
      ['button', 'Study'],
      ['button', 'Start review'],
    ],
    visible: [
      ['button', 'Exit'],
      ['button', /^Show answer/],
    ],
  },
  {
    name: 'review-back',
    steps: [
      ['button', 'Study'],
      ['button', 'Start review'],
      ['button', /^Show answer/],
    ],
    visible: [
      ['button', 'Exit'],
      ['button', /^Again/],
      ['radio', /^Hard/],
      ['radio', /^Good/],
      ['radio', /^Easy/],
      ['button', 'Next card'],
    ],
  },
  {
    name: 'chat',
    steps: [['button', 'Chat']],
    visible: [
      ['textbox', /./],
      ['button', 'Send'],
    ],
  },
  {
    name: 'chat-empty',
    scenario: {empty: true},
    steps: [['button', 'Chat']],
    visible: [
      ['textbox', /./],
      ['button', 'Send'],
    ],
  },
  {
    name: 'settings',
    steps: [['button', 'Settings']],
    visible: [
      ['heading', 'Settings'],
      ['button', 'Personalization'],
      ['button', 'AI and Chat'],
      ['button', 'Account'],
      ['button', 'Toggle theme'],
      ['radio', 'Large'],
    ],
  },
  {
    name: 'settings-ai',
    steps: [
      ['button', 'Settings'],
      ['button', 'AI and Chat'],
    ],
    visible: [
      ['button', 'Account'],
      ['button', 'Remove gemma3:4b'],
      ['button', /^More models/],
    ],
  },
  {
    name: 'drawer-filter',
    steps: [
      ['button', 'Notes'],
      ['button', 'Filter by source'],
    ],
    visible: [['menuitemradio', /./]],
  },
  {
    // The model is chosen in a chat, never in the title bar.
    name: 'model-picker',
    steps: [
      ['button', 'Chat'],
      ['button', /^Chat model/],
    ],
    visible: [
      ['option', /^gemma3:4b/],
      ['option', /^qwen3:14b/],
    ],
  },
  {
    name: 'model-picker-ai-panel',
    scenario: {ai: true},
    steps: [...NOTE, ['button', 'Study with AI'], ['button', /^Chat model/]],
    visible: [
      ['option', /^gemma3:4b/],
      ['option', /^qwen3:14b/],
    ],
  },
  {
    name: 'notebook-menu',
    steps: [
      ['button', 'Biology'],
      ['button', 'More actions'],
    ],
    visible: [['menuitem', /./]],
  },
  {
    name: 'import-folder',
    steps: [
      ['button', 'Import'],
      ['button', /^Obsidian vault or folder/],
    ],
    visible: [
      ['dialog', /./],
      ['button', 'Close'],
      ['radio', 'One notebook'],
      ['button', /^Import \d+ notes/],
      ['button', 'Back'],
    ],
  },
  {
    name: 'import-running',
    steps: [
      ['button', 'Import'],
      ['button', /^Obsidian vault or folder/],
      ['button', /^Import \d+ notes/],
    ],
    visible: [['dialog', /./]],
  },
  {
    name: 'note-move',
    steps: MOVE_NOTE,
    visible: [
      ['dialog', 'Move note'],
      ['radio', /^Cells/],
      ['radio', 'Loose notes'],
      ['button', 'New notebook'],
      ['button', 'Close'],
    ],
    pinned: [
      ['button', 'Move'],
      ['button', 'Cancel'],
    ],
  },
  {
    name: 'move-new-notebook',
    steps: [...MOVE_NOTE, ['button', 'New notebook'], ['textbox', 'Notebook name', 'Physics and astronomy']],
    visible: [
      ['textbox', 'Notebook name'],
      ['button', 'Create'],
      ['button', 'Cancel new notebook'],
    ],
    pinned: [['button', 'Move']],
  },
  {
    name: 'move-selection',
    steps: [...SELECT_TWO, ['button', 'Move to…']],
    visible: [
      ['dialog', 'Move 2 notes'],
      ['radio', 'History of the modern world'],
    ],
    pinned: [
      ['button', 'Move'],
      ['button', 'Cancel'],
    ],
  },
  {
    name: 'toast-moved',
    steps: [...MOVE_NOTE, ['radio', 'Loose notes'], ['button', 'Move']],
    visible: [['text', 'Moved to Loose notes']],
    pinned: [['text', 'Moved to Loose notes'], ...UNDO_TOAST],
  },
  {
    name: 'note-export',
    steps: [...NOTE, ['button', 'More actions'], ['menuitem', 'Share or export']],
    visible: [['dialog', /./]],
  },
  {
    name: 'toast-note-deleted',
    steps: [...NOTE, ['button', 'More actions'], ['menuitem', 'Delete note']],
    visible: [['heading', 'Today']],
    pinned: [['text', 'Note moved to trash'], ...UNDO_TOAST],
  },
  {
    name: 'toast-notebook-deleted',
    steps: [...NOTEBOOK, ['button', 'More actions'], ['menuitem', 'Delete notebook']],
    visible: [['heading', 'Notebooks']],
    pinned: [['text', 'Notebook moved to trash'], ...UNDO_TOAST],
  },
  {
    name: 'toast-notes-deleted',
    steps: [...SELECT_TWO, ['button', 'Delete']],
    visible: [['heading', 'Biology']],
    pinned: [['text', '2 notes moved to trash'], ...UNDO_TOAST],
  },
  {
    name: 'notebook-note-menu',
    steps: [...NOTEBOOK, ['button', 'Note actions']],
    visible: [
      ['menuitem', 'Move to…'],
      ['menuitem', 'Delete'],
    ],
  },
  {
    name: 'notebook-selection',
    steps: SELECT_TWO,
    visible: [
      ['checkbox', 'Select Photosynthesis'],
      ['button', 'Note actions'],
    ],
    pinned: [
      ['toolbar', 'Selection'],
      ['text', '2 selected'],
      ['button', 'Clear selection'],
      ['button', 'Select all'],
      ['button', 'Move to…'],
      ['button', 'Delete'],
    ],
  },
  {
    name: 'loose-notes-selection',
    steps: [
      ['button', 'All notebooks'],
      ['button', /^Loose notes/],
      ['checkbox', 'Select Reading list'],
    ],
    visible: [['heading', 'Loose notes']],
    pinned: [
      ['text', '1 selected'],
      ['button', 'Move to…'],
      ['button', 'Delete'],
    ],
  },
  {
    name: 'drawer-note-menu',
    steps: [
      ['button', 'Notes'],
      ['button', 'Note actions'],
    ],
    visible: [
      ['menuitem', 'Move to…'],
      ['menuitem', 'Delete'],
    ],
  },
  {
    name: 'drawer-selection',
    steps: [
      ['button', 'Notes'],
      ['checkbox', 'Select Mitochondria'],
      ['checkbox', 'Select Photosynthesis'],
    ],
    visible: [['button', 'Close notes panel']],
    pinned: [
      ['text', '2 selected'],
      ['button', 'Clear selection'],
      ['button', 'Move to…'],
      ['button', 'Delete'],
      ['button', 'All notebooks'],
    ],
  },
  {
    name: 'today-note-menu',
    steps: [['button', 'Note actions']],
    visible: [
      ['menuitem', 'Move to…'],
      ['menuitem', 'Delete'],
    ],
  },
  {
    name: 'trash',
    steps: TRASH,
    visible: [
      ['heading', 'Trash'],
      ['button', 'Empty trash'],
      ['checkbox', 'Select Organic chemistry'],
      ['button', 'Restore Organic chemistry'],
      ['button', 'Delete Organic chemistry forever'],
      ['button', /^Restore Shopping list/],
      ['button', /^Delete Shopping list .* forever$/],
      ['text', /Deleted forever in 1 day/],
    ],
    pinned: [
      ['heading', 'Trash'],
      ['button', 'Empty trash'],
      ['button', 'Restore Organic chemistry'],
    ],
  },
  {
    name: 'trash-empty',
    scenario: {empty: true},
    steps: TRASH,
    visible: [
      ['heading', 'Trash'],
      ['text', 'Trash is empty'],
    ],
    pinned: [['text', 'Trash is empty']],
  },
  {
    name: 'trash-selection',
    steps: [...TRASH, ['checkbox', 'Select Organic chemistry'], ['checkbox', 'Select Krebs cycle']],
    visible: [['heading', 'Trash']],
    pinned: [
      ['text', '2 selected'],
      ['button', 'Select all'],
      ['button', 'Restore'],
      ['button', 'Delete forever'],
    ],
  },
  {
    name: 'trash-delete-forever',
    steps: [...TRASH, ['button', /^Delete Shopping list .* forever$/]],
    visible: [['dialog', /^Delete Shopping list/]],
    pinned: [
      ['button', 'Delete forever'],
      ['button', 'Cancel'],
    ],
  },
  {
    name: 'trash-empty-confirm',
    steps: [...TRASH, ['button', 'Empty trash']],
    visible: [['dialog', 'Empty trash?']],
    pinned: [['button', 'Cancel']],
  },
  {
    name: 'trash-restored',
    steps: [...TRASH, ['button', 'Restore Organic chemistry']],
    visible: [['heading', 'Trash']],
    pinned: [
      ['text', 'Restored Organic chemistry, renamed to Organic chemistry 2'],
      ['button', 'Dismiss notification'],
    ],
  },
  {
    name: 'note-ai-generating',
    steps: [
      ...NOTE,
      ['button', 'Study with AI'],
      ['tab', 'Chat'],
      ['textbox', 'Chat message', 'What is ATP?'],
      ['key', 'Enter'],
    ],
    visible: [
      ['button', 'Stop generating'],
      ['button', 'Close AI panel'],
    ],
  },
  {
    name: 'note-summaries-ai',
    steps: [...NOTE, ['tab', 'Summaries'], ['button', 'Study with AI']],
    visible: [
      ['button', 'Close AI panel'],
      ['button', 'Generate'],
      ['button', 'Edit summary'],
    ],
  },
  {
    name: 'note-flashcards-ai',
    steps: [...NOTE, ['tab', 'Flashcards'], ['button', 'Study with AI']],
    visible: [
      ['button', 'Close AI panel'],
      ['button', 'Generate'],
      ['button', 'Add flashcard'],
    ],
  },
  {
    name: 'review-done',
    steps: [...REVIEW, ...RATE, ...RATE, ...RATE, ...RATE],
    visible: [['heading', /./]],
  },
  {
    name: 'chat-generating',
    steps: [
      ['button', 'Chat'],
      ['textbox', 'General chat message', 'Where does glycolysis happen?'],
      ['key', 'Enter'],
    ],
    visible: [
      ['button', 'Stop generating'],
      ['textbox', 'General chat message'],
    ],
  },
  {
    name: 'chat-mode',
    steps: [
      ['button', 'Chat'],
      ['button', /^Chat mode:/],
    ],
    visible: [['menuitemradio', /./]],
  },
  {
    name: 'chat-history',
    steps: [
      ['button', 'Chat'],
      ['button', 'History'],
    ],
    visible: [['button', /^French Revolution causes/]],
  },
  {
    name: 'chat-all-conversations',
    steps: [
      ['button', 'Chat'],
      ['button', 'History'],
      ['button', 'All conversations'],
    ],
    visible: [
      ['searchbox', 'Search conversations'],
      ['button', /^French Revolution causes/],
      ['button', 'Back to chat'],
    ],
  },
  {
    name: 'settings-workspace',
    steps: [
      ['button', 'Settings'],
      ['button', 'Workspace'],
    ],
    visible: [['heading', 'Workspace']],
  },
];

export const WIDTHS = [800, 1024, 1280, 1440];

/**
 * Window sizes for the checks on height: the size the app was reported at
 * (1236x830), common laptop and desktop sizes, and the smallest supported.
 * @type {[number, number][]}
 */
export const SIZES = [
  [1236, 830],
  [1280, 720],
  [1366, 768],
  [1440, 900],
  [1920, 1080],
  [800, 600],
];

/**
 * First-run steps whose content is taller than the smallest window: there
 * the step scrolls inside itself, under a title bar and actions that stay.
 * Everywhere else a step must fit without scrolling.
 */
export const SCROLLS_INSIDE = {
  'setup-notes': ['800x600'],
  'setup-import': ['800x600'],
};

/** The three Text size choices and the size of note text each one sets. */
export const TEXT_SIZES = [
  ['Small', 16],
  ['Medium', 18],
  ['Large', 21],
];
export const THEMES = ['light', 'dark'];
