/**
 * Every redesigned screen, as the steps that reach it from a fresh launch
 * and the controls a person must be able to see there.
 *
 * A step or a control is `[role, accessible name]`; a string name matches
 * exactly. A step with a third item types that text into the control, and
 * `['key', 'Enter']` presses a key.
 *
 * @typedef {[string, string | RegExp, string?]} Target
 * @typedef {{name: string, scenario?: {firstRun?: boolean, empty?: boolean, ai?: boolean}, steps: Target[], visible: Target[]}} Screen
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
      ['menuitem', 'Move to notebook'],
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
      ['button', 'Add flashcard'],
    ],
  },
  {
    name: 'note-flashcard-edit',
    steps: [...NOTE, ['tab', 'Flashcards'], ['button', 'Add flashcard']],
    visible: [['dialog', /./]],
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
    steps: [...NOTE, ['button', 'More actions'], ['menuitem', 'Move to notebook']],
    visible: [['dialog', /./]],
  },
  {
    name: 'note-export',
    steps: [...NOTE, ['button', 'More actions'], ['menuitem', 'Share or export']],
    visible: [['dialog', /./]],
  },
  {
    name: 'note-delete',
    steps: [...NOTE, ['button', 'More actions'], ['menuitem', 'Delete note']],
    visible: [['dialog', /./]],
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
