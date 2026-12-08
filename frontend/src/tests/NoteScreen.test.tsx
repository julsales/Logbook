import '@testing-library/jest-dom/vitest';
import {cleanup, render, screen, waitFor, within} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {useState} from 'react';
import {afterEach, describe, expect, it, vi} from 'vitest';
import {NoteEditor} from '../components/NoteEditor';
import type {NoteTab} from '../components/NoteEditor';
import type {Notebook, NotePlacement} from '../lib/notebooks';

const mocks = vi.hoisted(() => ({
  startExport: vi.fn(),
  getNoteSummary: vi.fn(),
  listFlashcards: vi.fn(),
  startQuiz: vi.fn(),
}));

vi.mock('../lib/wailsEvents', async () => {
  const mock = await import('./wailsEventMock');
  return {onWailsEvent: mock.onWailsEvent};
});

vi.mock('../../wailsjs/go/main/App', () => ({
  CancelOperation: vi.fn(),
  CompleteQuiz: vi.fn(),
  ConfirmENEMFlashcards: vi.fn(),
  CreateFlashcard: vi.fn(),
  DeleteFlashcard: vi.fn(),
  DeleteNoteSummary: vi.fn(),
  ENEMModelStatus: vi.fn(async () => ({published: true, installed: false, questions: 0})),
  GetNoteSummary: mocks.getNoteSummary,
  ListDueCards: vi.fn(async () => []),
  ListDueCardsForNotes: vi.fn(async () => []),
  ListENEMDerivedQuestions: vi.fn(async () => []),
  ListFlashcards: mocks.listFlashcards,
  ListQuizAttempts: vi.fn(async () => []),
  ListQuizzes: vi.fn(async () => []),
  ListReviewHistory: vi.fn(async () => []),
  RemoveNoteFromWorkspace: vi.fn(),
  ReorderFlashcards: vi.fn(),
  RestoreCachedCopy: vi.fn(),
  SelectedChatModel: vi.fn(async () => 'gemma3:4b'),
  StartENEMGeneration: vi.fn(),
  StartENEMQuiz: vi.fn(),
  StartExport: mocks.startExport,
  StartQuiz: mocks.startQuiz,
  SubmitQuizAnswer: vi.fn(),
  UpdateFlashcard: vi.fn(),
  UpdateNoteSummary: vi.fn(),
}));

// The real editor needs a browser to report a selection; this one reports
// the text typed into it, which is all the screen around it listens to.
vi.mock('../components/BlockEditor', () => ({
  BlockEditor: ({
    markdown,
    onChange,
    onSelectionChange,
  }: {
    markdown: string;
    onChange: (markdown: string) => void;
    onSelectionChange?: (selection: string) => void;
  }) => (
    <>
      <textarea aria-label="Markdown note editor" value={markdown} onChange={(event) => onChange(event.target.value)} />
      <button type="button" onClick={() => onSelectionChange?.('ATP powers the cell.')}>
        select text
      </button>
      <button type="button" onClick={() => onSelectionChange?.('')}>
        clear selection
      </button>
    </>
  ),
}));

const note = {
  id: 1,
  title: 'Mitochondria',
  bodyMarkdown: 'ATP powers the cell.',
  source: 'manual',
  sourcePath: 'Biology/Cells/mitochondria.md',
  fileStatus: 'ok',
  contentHash: 'abc',
  createdAt: '2026-11-03T10:00:00Z',
  updatedAt: '2026-11-03T10:00:00Z',
};

const placement: NotePlacement = {
  notebook: 'Biology',
  section: 'Cells',
  title: 'Biology',
  color: 'petrol',
  loose: false,
};

const notebooks: Notebook[] = [
  {
    name: 'Biology',
    color: 'petrol',
    favorite: false,
    loose: false,
    noteCount: 1,
    noteIds: [],
    sections: [
      {name: 'Cells', noteIds: [1]},
      {name: 'Plants', noteIds: []},
    ],
  },
  {name: 'History', color: 'coral', favorite: false, loose: false, noteCount: 0, noteIds: [], sections: []},
  {name: '', color: 'neutral', favorite: false, loose: true, noteCount: 0, noteIds: [], sections: []},
];

type ScreenProps = Partial<Parameters<typeof NoteEditor>[0]>;

function renderNote(props: ScreenProps = {}) {
  return render(
    <NoteEditor
      note={note}
      tags={[]}
      saveState="saved"
      placement={placement}
      notebooks={notebooks}
      onChange={() => {}}
      onCreateTag={async () => {}}
      onDelete={() => {}}
      onRemove={() => {}}
      onDetachTag={async () => {}}
      {...props}
    />,
  );
}

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
  mocks.getNoteSummary.mockResolvedValue({NoteID: 1, Markdown: ''});
  mocks.listFlashcards.mockResolvedValue([]);
});

mocks.getNoteSummary.mockResolvedValue({NoteID: 1, Markdown: ''});
mocks.listFlashcards.mockResolvedValue([]);

describe('Note screen tabs', () => {
  it('has Note, Summaries, Flashcards and Quiz under the title bar', () => {
    renderNote();

    const tabs = within(screen.getByRole('tablist', {name: 'Note views'})).getAllByRole('tab');
    expect(tabs.map((tab) => tab.textContent)).toEqual(['Note', 'Summaries', 'Flashcards', 'Quiz']);
    expect(screen.getByRole('tab', {name: 'Note', selected: true})).toBeInTheDocument();
    expect(screen.getByRole('textbox', {name: 'Note title'})).toHaveValue('Mitochondria');
  });

  it('opens each view from its tab', async () => {
    const user = userEvent.setup();
    renderNote();

    await user.click(screen.getByRole('tab', {name: 'Summaries'}));
    expect(await screen.findByRole('heading', {name: 'Summaries'})).toBeInTheDocument();
    expect(screen.queryByRole('textbox', {name: 'Note title'})).not.toBeInTheDocument();

    await user.click(screen.getByRole('tab', {name: 'Flashcards'}));
    expect(await screen.findByRole('heading', {name: 'Flashcards'})).toBeInTheDocument();
    expect(await screen.findByRole('list', {name: 'Flashcard deck'})).toBeInTheDocument();

    await user.click(screen.getByRole('tab', {name: 'Note'}));
    expect(screen.getByRole('textbox', {name: 'Note title'})).toBeInTheDocument();
  });

  it('moves between the tabs with the arrow keys, Home and End', async () => {
    const user = userEvent.setup();
    renderNote();

    screen.getByRole('tab', {name: 'Note'}).focus();
    await user.keyboard('{ArrowRight}');
    expect(screen.getByRole('tab', {name: 'Summaries', selected: true})).toHaveFocus();

    await user.keyboard('{End}');
    expect(screen.getByRole('tab', {name: 'Quiz', selected: true})).toHaveFocus();

    await user.keyboard('{ArrowRight}');
    expect(screen.getByRole('tab', {name: 'Note', selected: true})).toHaveFocus();

    await user.keyboard('{ArrowLeft}');
    expect(screen.getByRole('tab', {name: 'Quiz', selected: true})).toHaveFocus();
    await user.keyboard('{Home}');
    expect(screen.getByRole('tab', {name: 'Note', selected: true})).toHaveFocus();
  });

  it('keeps only the open tab in the Tab order', () => {
    renderNote();

    expect(screen.getByRole('tab', {name: 'Note'})).toHaveAttribute('tabindex', '0');
    expect(screen.getByRole('tab', {name: 'Quiz'})).toHaveAttribute('tabindex', '-1');
  });

  it('follows the tab its parent asks for', async () => {
    function Host() {
      const [tab, setTab] = useState<NoteTab>('note');
      return (
        <>
          <button type="button" onClick={() => setTab('summaries')}>
            saved a summary
          </button>
          <NoteEditor
            note={note}
            tags={[]}
            saveState="saved"
            tab={tab}
            onTabChange={setTab}
            onChange={() => {}}
            onCreateTag={async () => {}}
            onDelete={() => {}}
            onRemove={() => {}}
            onDetachTag={async () => {}}
          />
        </>
      );
    }
    const user = userEvent.setup();
    render(<Host />);

    await user.click(screen.getByRole('button', {name: 'saved a summary'}));
    expect(screen.getByRole('tab', {name: 'Summaries', selected: true})).toBeInTheDocument();

    await user.click(screen.getByRole('tab', {name: 'Quiz'}));
    expect(screen.getByRole('tab', {name: 'Quiz', selected: true})).toBeInTheDocument();
  });

  it('keeps the quiz of today inside the Quiz tab', async () => {
    mocks.startQuiz.mockResolvedValue({
      attempt: {id: 11, noteId: 1, score: 0, total: 1},
      questions: [{id: 21, attemptId: 11, prompt: 'What is ATP?', answer: 'Energy', sortOrder: 0}],
    });
    const user = userEvent.setup();
    renderNote();

    await user.click(screen.getByRole('tab', {name: 'Quiz'}));
    expect(screen.getByRole('heading', {name: 'Quiz'})).toBeInTheDocument();
    await user.click(screen.getByRole('button', {name: 'Quick quiz: fill in the blanks'}));

    await waitFor(() => expect(mocks.startQuiz).toHaveBeenCalledWith(1));
    expect(await screen.findByText('What is ATP?')).toBeInTheDocument();
    expect(screen.getByLabelText('Your answer')).toBeInTheDocument();
    expect(screen.getByRole('tab', {name: 'Quiz', selected: true})).toBeInTheDocument();
  });
});

describe('Note screen views when the tab changes', () => {
  const panel = (id: string) => document.getElementById(`note-view-${id}`)!;

  it('builds a view the first time it is opened, and not before', async () => {
    const user = userEvent.setup();
    renderNote();

    expect(panel('summaries')).toBeNull();
    expect(mocks.getNoteSummary).not.toHaveBeenCalled();
    expect(mocks.listFlashcards).not.toHaveBeenCalled();

    await user.click(screen.getByRole('tab', {name: 'Summaries'}));
    expect(panel('summaries')).toHaveAttribute('data-active', 'in');
    expect(mocks.getNoteSummary).toHaveBeenCalledTimes(1);
  });

  it('keeps a view that was opened, so coming back shows it at once with nothing loading', async () => {
    mocks.getNoteSummary.mockResolvedValue({NoteID: 1, Markdown: 'ATP is made in the mitochondria.'});
    const user = userEvent.setup();
    renderNote();

    await user.click(screen.getByRole('tab', {name: 'Summaries'}));
    expect(await screen.findByText('ATP is made in the mitochondria.')).toBeInTheDocument();
    await user.click(screen.getByRole('tab', {name: 'Note'}));

    // Still built, but out of reach: hidden from a screen reader and inert.
    expect(panel('summaries')).toHaveAttribute('aria-hidden', 'true');
    expect(panel('summaries')).toHaveAttribute('inert');
    expect(panel('summaries')).not.toHaveAttribute('data-active');
    expect(screen.queryByRole('heading', {name: 'Summaries'})).not.toBeInTheDocument();

    // The answer to the second read never comes: the summary must already be there.
    mocks.getNoteSummary.mockReturnValue(new Promise(() => {}));
    await user.click(screen.getByRole('tab', {name: 'Summaries'}));
    expect(screen.getByText('ATP is made in the mitochondria.')).toBeInTheDocument();
    expect(within(panel('summaries')).queryByRole('status')).not.toBeInTheDocument();
    // It still asks again, so a change made elsewhere shows up.
    expect(mocks.getNoteSummary).toHaveBeenCalledTimes(2);
  });

  it('keeps what was typed in the note while another view shows', async () => {
    const user = userEvent.setup();
    renderNote();
    const editor = screen.getByRole('textbox', {name: 'Markdown note editor'});

    await user.click(screen.getByRole('tab', {name: 'Quiz'}));
    await user.click(screen.getByRole('tab', {name: 'Note'}));
    // The same editor, not a new one: its caret and undo history are intact.
    expect(screen.getByRole('textbox', {name: 'Markdown note editor'})).toBe(editor);
  });

  it('names each view after its tab', async () => {
    const user = userEvent.setup();
    renderNote();
    await user.click(screen.getByRole('tab', {name: 'Quiz'}));

    expect(screen.getByRole('tabpanel', {name: 'Quiz'})).toBe(panel('quiz'));
    expect(screen.getByRole('tab', {name: 'Quiz'})).toHaveAttribute('aria-controls', 'note-view-quiz');
  });

  it('starts over with the views of another note', async () => {
    const user = userEvent.setup();
    const {rerender} = renderNote();
    await user.click(screen.getByRole('tab', {name: 'Summaries'}));
    await user.click(screen.getByRole('tab', {name: 'Note'}));
    expect(panel('summaries')).not.toBeNull();

    rerender(
      <NoteEditor
        note={{...note, id: 2, title: 'Chloroplasts'}}
        tags={[]}
        saveState="saved"
        onChange={() => {}}
        onCreateTag={async () => {}}
        onDelete={() => {}}
        onRemove={() => {}}
        onDetachTag={async () => {}}
      />,
    );
    expect(panel('summaries')).toBeNull();
    expect(panel('note')).toHaveAttribute('data-active', 'true');
  });
});

describe('Note screen sheet', () => {
  it('shows the path to the note above a ruled sheet with holes', () => {
    renderNote();

    const crumb = screen.getByRole('navigation', {name: 'Notebook'});
    expect(within(crumb).getByRole('button', {name: 'Biology'})).toBeInTheDocument();
    expect(within(crumb).getByRole('button', {name: 'Cells'})).toBeInTheDocument();
    expect(within(crumb).getByText('Mitochondria')).toHaveAttribute('aria-current', 'page');

    const sheet = screen.getByRole('article', {name: 'Note content'});
    expect(sheet).toHaveClass('lb-sheet', 'holes');
    // The year is added once the note is from another year.
    expect(within(sheet).getByText(/^3 Nov/)).toHaveClass('lb-hand');
  });

  it('opens the notebook from the path', async () => {
    const onOpenNotebook = vi.fn();
    const user = userEvent.setup();
    renderNote({onOpenNotebook});

    await user.click(screen.getByRole('button', {name: 'Cells'}));

    expect(onOpenNotebook).toHaveBeenCalledWith({name: 'Biology', loose: false});
  });

  it('says Saving and Save failed next to the tabs', () => {
    const {rerender} = renderNote({saveState: 'saving'});
    expect(screen.getByRole('status')).toHaveTextContent('Saving…');

    rerender(
      <NoteEditor
        note={{...note, fileStatus: 'missing'}}
        tags={[]}
        saveState="error"
        onChange={() => {}}
        onCreateTag={async () => {}}
        onDelete={() => {}}
        onRemove={() => {}}
        onDetachTag={async () => {}}
      />,
    );
    expect(screen.getByRole('status')).toHaveTextContent('Save failed · missing');
    expect(screen.getByRole('region', {name: 'Note recovery'})).toHaveTextContent('This note is missing.');
  });

  it('removes a tag from its chip and adds one from the tag row', async () => {
    const onDetachTag = vi.fn(async () => {});
    const onCreateTag = vi.fn(async () => {});
    const user = userEvent.setup();
    renderNote({tags: [{id: 5, name: 'biology', createdAt: ''}], onDetachTag, onCreateTag});

    await user.click(screen.getByRole('button', {name: 'Remove tag biology'}));
    expect(onDetachTag).toHaveBeenCalledWith(5);

    await user.click(screen.getByRole('button', {name: 'Add tag'}));
    const input = screen.getByRole('textbox', {name: 'New tag'});
    expect(input).toHaveFocus();
    await user.type(input, 'cells{Enter}');
    expect(onCreateTag).toHaveBeenCalledWith('cells');

    await user.click(screen.getByRole('button', {name: 'Add tag'}));
    await user.keyboard('{Escape}');
    expect(screen.queryByRole('textbox', {name: 'New tag'})).not.toBeInTheDocument();
  });
});

describe('Note screen selection toolbar', () => {
  it('shows icon-only actions over a selection and hides them without one', async () => {
    const user = userEvent.setup();
    renderNote({onOpenAI: () => {}});

    expect(screen.queryByRole('toolbar', {name: 'Selection actions'})).not.toBeInTheDocument();
    await user.click(screen.getByRole('button', {name: 'select text'}));

    const toolbar = screen.getByRole('toolbar', {name: 'Selection actions'});
    const buttons = within(toolbar).getAllByRole('button');
    expect(buttons.map((button) => button.getAttribute('aria-label'))).toEqual([
      'Summarize selection',
      'Generate flashcards',
      'Ask',
    ]);
    for (const button of buttons) {
      expect(button).toHaveTextContent('');
      expect(button.querySelector('svg')).toBeInTheDocument();
      expect(button).toHaveAttribute('title');
    }

    await user.click(screen.getByRole('button', {name: 'clear selection'}));
    expect(screen.queryByRole('toolbar', {name: 'Selection actions'})).not.toBeInTheDocument();
  });

  it('hands the selection and the chosen action to the AI panel', async () => {
    const onOpenAI = vi.fn();
    const onSelectionChange = vi.fn();
    const user = userEvent.setup();
    renderNote({onOpenAI, onSelectionChange});

    await user.click(screen.getByRole('button', {name: 'select text'}));
    expect(onSelectionChange).toHaveBeenLastCalledWith('ATP powers the cell.');

    await user.click(screen.getByRole('button', {name: 'Summarize selection'}));
    await user.click(screen.getByRole('button', {name: 'Generate flashcards'}));
    await user.click(screen.getByRole('button', {name: 'Ask'}));

    expect(onOpenAI.mock.calls.map((call) => call[0])).toEqual(['summarize', 'flashcards', 'ask']);
  });

  it('opens the AI panel from Study with AI without an action', async () => {
    const onOpenAI = vi.fn();
    const user = userEvent.setup();
    renderNote({onOpenAI});

    await user.click(screen.getByRole('button', {name: 'Study with AI'}));

    expect(onOpenAI).toHaveBeenCalledWith();
  });
});

describe('Note screen three-dot menu', () => {
  it('holds Move to notebook, Share or export and Delete note', async () => {
    const user = userEvent.setup();
    renderNote({onMove: async () => {}});

    await user.click(screen.getByRole('button', {name: 'More actions'}));

    const items = within(screen.getByRole('menu', {name: 'More actions'})).getAllByRole('menuitem');
    expect(items.map((item) => item.textContent)).toEqual(['Move to notebook', 'Share or export', 'Delete note']);
  });

  it('closes with Esc and returns focus to its button', async () => {
    const user = userEvent.setup();
    renderNote();

    const more = screen.getByRole('button', {name: 'More actions'});
    await user.click(more);
    await user.keyboard('{Escape}');

    expect(screen.queryByRole('menu')).not.toBeInTheDocument();
    expect(more).toHaveFocus();
  });

  it('moves the note to the notebook and section picked in the dialog', async () => {
    const onMove = vi.fn(async () => {});
    const user = userEvent.setup();
    renderNote({onMove});

    await user.click(screen.getByRole('button', {name: 'More actions'}));
    await user.click(screen.getByRole('menuitem', {name: 'Move to notebook'}));

    const dialog = screen.getByRole('dialog', {name: 'Move note'});
    const notebook = within(dialog).getByLabelText('Notebook');
    const section = within(dialog).getByLabelText('Section');
    expect(notebook).toHaveValue('Biology');
    expect(notebook).toHaveFocus();
    expect(section).toHaveValue('Cells');
    expect(within(dialog).getByRole('button', {name: 'Move'})).toBeDisabled();
    expect(
      within(notebook)
        .getAllByRole('option')
        .map((option) => option.textContent),
    ).toEqual(['Biology', 'History', 'Loose notes']);

    await user.selectOptions(section, 'Plants');
    await user.click(within(dialog).getByRole('button', {name: 'Move'}));

    await waitFor(() => expect(onMove).toHaveBeenCalledWith('Biology', 'Plants'));
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
  });

  it('moves a note to Loose notes, which has no sections', async () => {
    const onMove = vi.fn(async () => {});
    const user = userEvent.setup();
    renderNote({onMove});

    await user.click(screen.getByRole('button', {name: 'More actions'}));
    await user.click(screen.getByRole('menuitem', {name: 'Move to notebook'}));
    const dialog = screen.getByRole('dialog', {name: 'Move note'});
    await user.selectOptions(within(dialog).getByLabelText('Notebook'), 'Loose notes');

    expect(within(dialog).getByLabelText('Section')).toBeDisabled();
    await user.click(within(dialog).getByRole('button', {name: 'Move'}));

    await waitFor(() => expect(onMove).toHaveBeenCalledWith('', ''));
  });

  it('keeps the move dialog open with the reason when the move fails, and Esc closes it', async () => {
    const onMove = vi.fn(async () => 'A note with that file name is open elsewhere.');
    const user = userEvent.setup();
    renderNote({onMove});

    await user.click(screen.getByRole('button', {name: 'More actions'}));
    await user.click(screen.getByRole('menuitem', {name: 'Move to notebook'}));
    const dialog = screen.getByRole('dialog', {name: 'Move note'});
    await user.selectOptions(within(dialog).getByLabelText('Notebook'), 'History');
    await user.click(within(dialog).getByRole('button', {name: 'Move'}));

    expect(await within(dialog).findByText('A note with that file name is open elsewhere.')).toBeInTheDocument();

    await user.keyboard('{Escape}');
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });

  it('exports in the format picked in the export dialog', async () => {
    mocks.startExport.mockResolvedValue('job');
    const user = userEvent.setup();
    renderNote();

    await user.click(screen.getByRole('button', {name: 'More actions'}));
    await user.click(screen.getByRole('menuitem', {name: 'Share or export'}));

    const dialog = screen.getByRole('dialog', {name: 'Share or export'});
    expect(within(dialog).getAllByRole('listitem')).toHaveLength(6);
    await user.click(within(dialog).getByRole('button', {name: 'Anki package (.apkg)'}));

    expect(mocks.startExport).toHaveBeenCalledWith(1, 'anki-apkg');
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });

  it('reports an export that fails', async () => {
    mocks.startExport.mockRejectedValue(new Error('Disk is full.'));
    const onError = vi.fn();
    const user = userEvent.setup();
    renderNote({onError});

    await user.click(screen.getByRole('button', {name: 'More actions'}));
    await user.click(screen.getByRole('menuitem', {name: 'Share or export'}));
    await user.click(screen.getByRole('button', {name: 'PDF (.pdf)'}));

    await waitFor(() => expect(onError).toHaveBeenCalledWith('Disk is full.'));
  });

  it('deletes only after the confirmation, and Cancel keeps the note', async () => {
    const onDelete = vi.fn();
    const user = userEvent.setup();
    renderNote({onDelete});

    await user.click(screen.getByRole('button', {name: 'More actions'}));
    await user.click(screen.getByRole('menuitem', {name: 'Delete note'}));
    const dialog = screen.getByRole('dialog', {name: 'Delete this note?'});
    expect(within(dialog).getByRole('button', {name: 'Cancel'})).toHaveFocus();
    await user.click(within(dialog).getByRole('button', {name: 'Cancel'}));
    expect(onDelete).not.toHaveBeenCalled();

    await user.click(screen.getByRole('button', {name: 'More actions'}));
    await user.click(screen.getByRole('menuitem', {name: 'Delete note'}));
    await user.click(screen.getByRole('button', {name: 'Delete note'}));

    expect(onDelete).toHaveBeenCalledTimes(1);
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });
});
