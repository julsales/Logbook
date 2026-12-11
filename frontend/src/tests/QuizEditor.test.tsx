import '@testing-library/jest-dom/vitest';
import {cleanup, render, screen, waitFor, within} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {afterEach, beforeEach, describe, expect, it, vi} from 'vitest';
import {QuizEditor} from '../components/quiz/QuizEditor';
import {QuizItemDialog} from '../components/quiz/QuizItemDialog';

const mocks = vi.hoisted(() => ({
  addQuizItem: vi.fn(),
  deleteQuizItem: vi.fn(),
  getQuiz: vi.fn(),
  renameQuiz: vi.fn(),
  reorderQuizItems: vi.fn(),
  updateQuizItem: vi.fn(),
}));

vi.mock('../../wailsjs/go/main/App', () => ({
  AddQuizItem: mocks.addQuizItem,
  DeleteQuizItem: mocks.deleteQuizItem,
  GetQuiz: mocks.getQuiz,
  RenameQuiz: mocks.renameQuiz,
  ReorderQuizItems: mocks.reorderQuizItems,
  UpdateQuizItem: mocks.updateQuizItem,
}));

const CHOICE = {
  id: 1,
  quizId: 5,
  type: 'multiple_choice',
  prompt: 'Where does glycolysis happen?',
  alternatives: [
    {text: 'In the cytoplasm', correct: true},
    {text: 'In the matrix', correct: false},
  ],
  answer: 'In the cytoplasm',
  explanation: '',
};
const TYPED = {
  id: 2,
  quizId: 5,
  type: 'typed',
  prompt: 'What does ATP stand for?',
  alternatives: [],
  answer: 'Adenosine triphosphate',
  explanation: 'The energy currency of the cell.',
};

beforeEach(() => {
  mocks.getQuiz.mockResolvedValue({id: 5, noteId: 1, title: 'Cells', kind: 'general', items: [CHOICE, TYPED]});
  mocks.addQuizItem.mockResolvedValue({});
  mocks.updateQuizItem.mockResolvedValue({});
  mocks.deleteQuizItem.mockResolvedValue(undefined);
  mocks.reorderQuizItems.mockResolvedValue(undefined);
  mocks.renameQuiz.mockResolvedValue({});
});

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
});

function renderDialog(onSave = vi.fn(async (): Promise<string | void> => undefined)) {
  render(
    <QuizItemDialog index={-1} total={0} onSave={onSave} onMove={() => {}} onDelete={() => {}} onClose={() => {}} />,
  );
  return onSave;
}

describe('QuizItemDialog validation', () => {
  it('says what is missing under each field and does not save', async () => {
    const user = userEvent.setup();
    const onSave = renderDialog();

    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    await user.click(screen.getByRole('button', {name: 'Save'}));

    expect(onSave).not.toHaveBeenCalled();
    const question = screen.getByRole('textbox', {name: 'Question'});
    expect(question).toHaveAttribute('aria-invalid', 'true');
    expect(question).toHaveAccessibleDescription('Write the question.');
    expect(screen.getByText('Fill in every alternative, or remove the empty ones.')).toHaveAttribute('role', 'alert');
  });

  it('asks for exactly one correct alternative', async () => {
    const user = userEvent.setup();
    const onSave = renderDialog();

    await user.type(screen.getByRole('textbox', {name: 'Question'}), 'Where does glycolysis happen?');
    await user.type(screen.getByRole('textbox', {name: 'Alternative A'}), 'In the cytoplasm');
    await user.type(screen.getByRole('textbox', {name: 'Alternative B'}), 'In the matrix');
    await user.click(screen.getByRole('button', {name: 'Remove alternative D'}));
    await user.click(screen.getByRole('button', {name: 'Remove alternative C'}));
    await user.click(screen.getByRole('button', {name: 'Save'}));

    expect(screen.getByRole('alert')).toHaveTextContent('Mark exactly one alternative as correct.');
    expect(onSave).not.toHaveBeenCalled();

    // The message goes away as soon as the form is right.
    await user.click(screen.getByRole('radio', {name: 'A is the correct alternative'}));
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    await user.type(screen.getByRole('textbox', {name: 'Explanation (optional)'}), 'It runs outside the mitochondria.');
    await user.click(screen.getByRole('button', {name: 'Save'}));

    await waitFor(() =>
      expect(onSave).toHaveBeenCalledWith({
        type: 'multiple_choice',
        prompt: 'Where does glycolysis happen?',
        alternatives: [
          {text: 'In the cytoplasm', correct: true},
          {text: 'In the matrix', correct: false},
        ],
        answer: '',
        explanation: 'It runs outside the mitochondria.',
      }),
    );
  });

  it('keeps between 2 and 5 alternatives', async () => {
    const user = userEvent.setup();
    renderDialog();

    await user.click(screen.getByRole('button', {name: 'Add alternative'}));
    expect(screen.getByRole('textbox', {name: 'Alternative E'})).toBeInTheDocument();
    expect(screen.queryByRole('button', {name: 'Add alternative'})).not.toBeInTheDocument();

    for (const letter of ['E', 'D', 'C']) {
      await user.click(screen.getByRole('button', {name: `Remove alternative ${letter}`}));
    }
    expect(screen.getByRole('button', {name: 'Remove alternative A'})).toBeDisabled();
    expect(screen.getByRole('button', {name: 'Remove alternative B'})).toBeDisabled();
  });

  it('switches to a typed answer, which needs its answer', async () => {
    const user = userEvent.setup();
    const onSave = renderDialog();

    await user.click(screen.getByRole('radio', {name: 'Typed answer'}));
    expect(screen.queryByRole('textbox', {name: 'Alternative A'})).not.toBeInTheDocument();
    await user.type(screen.getByRole('textbox', {name: 'Question'}), 'What is ATP?');
    await user.click(screen.getByRole('button', {name: 'Save'}));
    expect(screen.getByRole('textbox', {name: 'Answer'})).toHaveAccessibleDescription('Write the answer.');

    await user.type(screen.getByRole('textbox', {name: 'Answer'}), 'Energy');
    await user.click(screen.getByRole('button', {name: 'Save'}));
    await waitFor(() =>
      expect(onSave).toHaveBeenCalledWith(expect.objectContaining({type: 'typed', answer: 'Energy'})),
    );
  });

  it('shows what the app answered when it refuses the question', async () => {
    const user = userEvent.setup();
    renderDialog(vi.fn(async () => 'alternative repeats another'));

    await user.click(screen.getByRole('radio', {name: 'Typed answer'}));
    await user.type(screen.getByRole('textbox', {name: 'Question'}), 'What is ATP?');
    await user.type(screen.getByRole('textbox', {name: 'Answer'}), 'Energy');
    await user.click(screen.getByRole('button', {name: 'Save'}));

    expect(await screen.findByRole('alert')).toHaveTextContent('alternative repeats another');
  });
});

describe('QuizEditor', () => {
  function renderEditor(props: Partial<Parameters<typeof QuizEditor>[0]> = {}) {
    return render(<QuizEditor quizId={5} onBack={() => {}} onStart={() => {}} onDelete={() => {}} {...props} />);
  }

  it('lists the questions in order with their type', async () => {
    renderEditor();

    const rows = await screen.findAllByRole('listitem');
    expect(rows[0]).toHaveTextContent('Where does glycolysis happen?');
    expect(rows[0]).toHaveTextContent('Multiple choice · 2 alternatives');
    expect(rows[1]).toHaveTextContent('Typed answer · Answer: Adenosine triphosphate');
    expect(screen.getByRole('textbox', {name: 'Quiz title'})).toHaveValue('Cells');
    expect(screen.getByRole('button', {name: 'Move question 1 up'})).toBeDisabled();
    expect(screen.getByRole('button', {name: 'Move question 2 down'})).toBeDisabled();
  });

  it('adds a question', async () => {
    const user = userEvent.setup();
    renderEditor();

    await user.click(await screen.findByRole('button', {name: 'Add question'}));
    const dialog = screen.getByRole('dialog', {name: 'New question'});
    await user.click(within(dialog).getByRole('radio', {name: 'Typed answer'}));
    await user.type(within(dialog).getByRole('textbox', {name: 'Question'}), 'What is NADH?');
    await user.type(within(dialog).getByRole('textbox', {name: 'Answer'}), 'An electron carrier');
    await user.click(within(dialog).getByRole('button', {name: 'Save'}));

    await waitFor(() =>
      expect(mocks.addQuizItem).toHaveBeenCalledWith(
        5,
        expect.objectContaining({
          type: 'typed',
          prompt: 'What is NADH?',
          answer: 'An electron carrier',
          alternatives: [],
        }),
      ),
    );
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    expect(mocks.getQuiz).toHaveBeenCalledTimes(2);
  });

  it('edits a question with its saved alternatives', async () => {
    const user = userEvent.setup();
    renderEditor();

    await user.click(await screen.findByRole('button', {name: 'Edit question 1: Where does glycolysis happen?'}));
    const dialog = screen.getByRole('dialog', {name: 'Question 1 of 2'});
    expect(within(dialog).getByRole('radio', {name: 'A is the correct alternative'})).toBeChecked();
    await user.click(within(dialog).getByRole('radio', {name: 'B is the correct alternative'}));
    await user.click(within(dialog).getByRole('button', {name: 'Save'}));

    await waitFor(() =>
      expect(mocks.updateQuizItem).toHaveBeenCalledWith(
        1,
        expect.objectContaining({
          alternatives: [
            {text: 'In the cytoplasm', correct: false},
            {text: 'In the matrix', correct: true},
          ],
        }),
      ),
    );
  });

  it('reorders and deletes questions', async () => {
    const user = userEvent.setup();
    renderEditor();

    await user.click(await screen.findByRole('button', {name: 'Move question 1 down'}));
    await waitFor(() => expect(mocks.reorderQuizItems).toHaveBeenCalledWith(5, [2, 1]));
    await waitFor(() => expect(screen.getAllByRole('listitem')[0]).toHaveTextContent('What does ATP stand for?'));

    await user.click(screen.getByRole('button', {name: 'Delete question 1: What does ATP stand for?'}));
    await waitFor(() => expect(mocks.deleteQuizItem).toHaveBeenCalledWith(2));
  });

  it('renames the quiz and refuses an empty title', async () => {
    const user = userEvent.setup();
    renderEditor();

    const title = await screen.findByRole('textbox', {name: 'Quiz title'});
    await waitFor(() => expect(title).toHaveValue('Cells'));
    await user.clear(title);
    await user.tab();
    expect(title).toHaveAccessibleDescription('Give the quiz a title.');
    expect(mocks.renameQuiz).not.toHaveBeenCalled();

    await user.type(title, 'Cell respiration{Enter}');
    await waitFor(() => expect(mocks.renameQuiz).toHaveBeenCalledWith(5, 'Cell respiration'));
    expect(title).not.toHaveAttribute('aria-invalid');
  });

  /** A call whose reply the test sends when it chooses. */
  function deferred() {
    let resolve!: () => void;
    const promise = new Promise<void>((done) => {
      resolve = done;
    });
    return {promise, resolve};
  }

  async function startRename(user: ReturnType<typeof userEvent.setup>, value: string) {
    const title = await screen.findByRole('textbox', {name: 'Quiz title'});
    await waitFor(() => expect(title).toHaveValue('Cells'));
    await user.clear(title);
    await user.type(title, `${value}{Enter}`);
    await waitFor(() => expect(mocks.renameQuiz).toHaveBeenCalledWith(5, value));
    return title;
  }

  const firstPrompts = () => screen.getAllByRole('listitem').map((row) => row.querySelector('b')?.textContent);

  it('keeps the new order when a slower rename replies after the reorder', async () => {
    const user = userEvent.setup();
    const rename = deferred();
    const reorder = deferred();
    // Moving focus to the reorder button blurs the title, which submits it again.
    mocks.renameQuiz.mockReturnValue(rename.promise);
    mocks.reorderQuizItems.mockReturnValueOnce(reorder.promise);
    renderEditor();

    const title = await startRename(user, 'Cell respiration');
    await user.click(screen.getByRole('button', {name: 'Move question 1 down'}));
    await waitFor(() => expect(mocks.reorderQuizItems).toHaveBeenCalledWith(5, [2, 1]));

    reorder.resolve();
    await waitFor(() => expect(firstPrompts()[0]).toBe('What does ATP stand for?'));
    rename.resolve();
    await waitFor(() => expect(title).toHaveValue('Cell respiration'));

    expect(firstPrompts()).toEqual(['What does ATP stand for?', 'Where does glycolysis happen?']);
  });

  it('keeps the new title when a slower reorder replies after the rename', async () => {
    const user = userEvent.setup();
    const rename = deferred();
    const reorder = deferred();
    // Moving focus to the reorder button blurs the title, which submits it again.
    mocks.renameQuiz.mockReturnValue(rename.promise);
    mocks.reorderQuizItems.mockReturnValueOnce(reorder.promise);
    renderEditor();

    await startRename(user, 'Cell respiration');
    await user.click(screen.getByRole('button', {name: 'Move question 1 down'}));
    await waitFor(() => expect(mocks.reorderQuizItems).toHaveBeenCalledWith(5, [2, 1]));

    rename.resolve();
    await waitFor(() => expect(mocks.renameQuiz).toHaveBeenCalled());
    reorder.resolve();
    await waitFor(() => expect(firstPrompts()[0]).toBe('What does ATP stand for?'));

    // The editor still knows the saved title, so leaving the field again does
    // not save it a second time.
    const saved = mocks.renameQuiz.mock.calls.length;
    const title = screen.getByRole('textbox', {name: 'Quiz title'});
    await user.click(title);
    await user.tab();
    expect(mocks.renameQuiz).toHaveBeenCalledTimes(saved);
    expect(title).toHaveValue('Cell respiration');
  });

  it('saves a second move from the order the first one left', async () => {
    const user = userEvent.setup();
    const THIRD = {...TYPED, id: 3, prompt: 'What is a ribosome?'};
    mocks.getQuiz.mockResolvedValue({id: 5, noteId: 1, title: 'Cells', kind: 'general', items: [CHOICE, TYPED, THIRD]});
    const first = deferred();
    mocks.reorderQuizItems.mockReturnValueOnce(first.promise);
    renderEditor();

    await user.click(await screen.findByRole('button', {name: 'Move question 1 down'}));
    await waitFor(() => expect(mocks.reorderQuizItems).toHaveBeenCalledWith(5, [2, 1, 3]));
    await user.click(screen.getByRole('button', {name: 'Move question 3 up'}));

    first.resolve();
    await waitFor(() => expect(mocks.reorderQuizItems).toHaveBeenCalledTimes(2));
    expect(mocks.reorderQuizItems).toHaveBeenLastCalledWith(5, [2, 3, 1]);
    await waitFor(() =>
      expect(firstPrompts()).toEqual([
        'What does ATP stand for?',
        'What is a ribosome?',
        'Where does glycolysis happen?',
      ]),
    );
  });

  it('starts the quiz only when it has questions', async () => {
    const onStart = vi.fn();
    const user = userEvent.setup();
    mocks.getQuiz.mockResolvedValue({id: 5, noteId: 1, title: 'Cells', kind: 'general', items: []});
    const {unmount} = renderEditor({onStart});
    expect(await screen.findByText('No questions yet. Add the first one.')).toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Start quiz'})).toBeDisabled();
    unmount();

    mocks.getQuiz.mockResolvedValue({id: 5, noteId: 1, title: 'Cells', kind: 'general', items: [TYPED]});
    renderEditor({onStart});
    await screen.findByText('1 question');
    await user.click(screen.getByRole('button', {name: 'Start quiz'}));
    expect(onStart).toHaveBeenCalledWith(5);
  });

  it('labels ENEM items as Original ENEM or Generated', async () => {
    mocks.getQuiz.mockResolvedValue({
      id: 5,
      noteId: 1,
      title: 'ENEM: Cells',
      kind: 'enem',
      items: [
        {...CHOICE, id: 1, area: 'natureza', origin: 'enem'},
        {...CHOICE, id: 2, prompt: 'Second question?', area: 'natureza', origin: 'generated'},
      ],
    });
    renderEditor();
    const rows = within(await screen.findByRole('region', {name: 'Questions'})).getAllByRole('listitem');
    expect(within(rows[0]).getByText('Original ENEM')).toBeInTheDocument();
    expect(within(rows[1]).getByText('Generated')).toBeInTheDocument();
  });
});
