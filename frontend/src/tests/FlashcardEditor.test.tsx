import '@testing-library/jest-dom/vitest';
import {cleanup, render, screen, waitFor, within} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {afterEach, describe, expect, it, vi} from 'vitest';
import {FlashcardEditor} from '../components/FlashcardEditor';

const mocks = vi.hoisted(() => ({
  confirmENEMFlashcards: vi.fn(),
  listENEMDerivedQuestions: vi.fn(),
  enemModelStatus: vi.fn(),
  listFlashcards: vi.fn(),
  listDueCards: vi.fn(),
  listDueCardsForNotes: vi.fn(),
  listReviewHistory: vi.fn(),
  createFlashcard: vi.fn(),
  updateFlashcard: vi.fn(),
  deleteFlashcard: vi.fn(),
  reorderFlashcards: vi.fn(),
  noteReviewChoice: vi.fn(),
  setNoteInReview: vi.fn(),
}));

vi.mock('../../wailsjs/go/main/App', () => ({
  ConfirmENEMFlashcards: mocks.confirmENEMFlashcards,
  ListENEMDerivedQuestions: mocks.listENEMDerivedQuestions,
  ENEMModelStatus: mocks.enemModelStatus,
  CreateFlashcard: mocks.createFlashcard,
  DeleteFlashcard: mocks.deleteFlashcard,
  ListFlashcards: mocks.listFlashcards,
  ListDueCards: mocks.listDueCards,
  ListDueCardsForNotes: mocks.listDueCardsForNotes,
  ListReviewHistory: mocks.listReviewHistory,
  ReorderFlashcards: mocks.reorderFlashcards,
  UpdateFlashcard: mocks.updateFlashcard,
  NoteReviewChoice: mocks.noteReviewChoice,
  SetNoteInReview: mocks.setNoteInReview,
}));

function deferred<T>() {
  let resolve!: (value: T) => void;
  const promise = new Promise<T>((res) => {
    resolve = res;
  });
  return {promise, resolve};
}

afterEach(() => {
  cleanup();
  vi.resetAllMocks();
  mocks.listFlashcards.mockResolvedValue([]);
  mocks.listDueCards.mockResolvedValue([]);
  mocks.listDueCardsForNotes.mockResolvedValue([]);
  mocks.listReviewHistory.mockResolvedValue([]);
  mocks.listENEMDerivedQuestions.mockResolvedValue([]);
  mocks.enemModelStatus.mockResolvedValue({
    published: true,
    installed: true,
    questions: 393,
    classifier: 'logistic C=1',
  });
  mocks.confirmENEMFlashcards.mockResolvedValue([]);
});

mocks.listFlashcards.mockResolvedValue([]);
mocks.listDueCards.mockResolvedValue([]);
mocks.listDueCardsForNotes.mockResolvedValue([]);
mocks.listReviewHistory.mockResolvedValue([]);
mocks.listENEMDerivedQuestions.mockResolvedValue([]);
mocks.enemModelStatus.mockResolvedValue({published: true, installed: true, questions: 393, classifier: 'logistic C=1'});
mocks.confirmENEMFlashcards.mockResolvedValue([]);

describe('FlashcardEditor', () => {
  const oneCard = [{id: 1, noteId: 7, front: 'What is a chloroplast?', back: 'Organelle', sortOrder: 0}];

  it('leaves the note out of review and puts it back', async () => {
    const user = userEvent.setup();
    mocks.listFlashcards.mockResolvedValue(oneCard);
    mocks.noteReviewChoice.mockResolvedValue({inReview: true, notebookInReview: true});
    mocks.setNoteInReview.mockResolvedValue(undefined);
    render(<FlashcardEditor noteId={7} />);

    const box = await screen.findByRole('checkbox', {name: 'Include this note in review'});
    expect(box).toBeChecked();
    await user.click(box);
    expect(mocks.setNoteInReview).toHaveBeenCalledWith(7, false);
    await waitFor(() => expect(box).not.toBeChecked());
    await user.click(box);
    expect(mocks.setNoteInReview).toHaveBeenLastCalledWith(7, true);
  });

  it('holds the choice of a note whose notebook is out of review, and says why', async () => {
    mocks.listFlashcards.mockResolvedValue(oneCard);
    mocks.noteReviewChoice.mockResolvedValue({inReview: true, notebookInReview: false});
    render(<FlashcardEditor noteId={7} />);

    const box = await screen.findByRole('checkbox', {name: 'Include this note in review'});
    expect(box).not.toBeChecked();
    expect(box).toBeDisabled();
    expect(screen.getByText(/Its notebook is out of review\./)).toBeInTheDocument();
  });

  it('shows each card as an index card with only its front', async () => {
    mocks.listFlashcards.mockResolvedValue([
      {id: 1, noteId: 7, front: 'What is a chloroplast?', back: 'Organelle', sortOrder: 0},
    ]);

    render(<FlashcardEditor noteId={7} placementLabel="Biology · Cells" />);

    const deck = await screen.findByRole('list', {name: 'Flashcard deck'});
    const card = within(deck).getByRole('button', {name: 'Edit card: What is a chloroplast?'});
    expect(card).toHaveClass('lb-idx');
    expect(card).toHaveTextContent('Front');
    expect(card).toHaveTextContent('Biology · Cells');
    expect(screen.queryByText('Organelle')).not.toBeInTheDocument();
    expect(mocks.listFlashcards).toHaveBeenCalledWith(7);
  });

  it('counts the cards and the ones due for this note', async () => {
    mocks.listFlashcards.mockResolvedValue([
      {id: 1, noteId: 7, front: 'Q1', back: 'A1', sortOrder: 0},
      {id: 2, noteId: 7, front: 'Q2', back: 'A2', sortOrder: 1},
    ]);
    mocks.listDueCardsForNotes.mockResolvedValue([{reviewItemId: 1, flashcardId: 1, noteId: 7}]);

    render(<FlashcardEditor noteId={7} placementLabel="Biology · Cells" />);

    expect(await screen.findByText('2 cards, 1 due')).toBeInTheDocument();
    expect(screen.getByText('Biology · Cells', {selector: '.lb-fctag span'})).toBeInTheDocument();
    expect(mocks.listDueCardsForNotes).toHaveBeenCalledWith([7], 500);
  });

  it('counts the due cards of this note when other notes already fill the workspace list', async () => {
    mocks.listFlashcards.mockResolvedValue([
      {id: 1, noteId: 7, front: 'Q1', back: 'A1', sortOrder: 0},
      {id: 2, noteId: 7, front: 'Q2', back: 'A2', sortOrder: 1},
    ]);
    // Older cards of another note fill the 500 the workspace list is capped at.
    mocks.listDueCards.mockImplementation(async (limit: number) =>
      Array.from({length: limit}, (_, index) => ({reviewItemId: 1000 + index, flashcardId: 1000 + index, noteId: 99})),
    );
    mocks.listDueCardsForNotes.mockImplementation(async (noteIds: number[]) =>
      noteIds.includes(7) ? [{reviewItemId: 1, flashcardId: 1, noteId: 7}] : [],
    );

    render(<FlashcardEditor noteId={7} placementLabel="Biology · Cells" />);

    expect(await screen.findByText('2 cards, 1 due')).toBeInTheDocument();
  });

  it('opens a card in a front and back dialog and saves the edit', async () => {
    mocks.listFlashcards.mockResolvedValue([{id: 1, noteId: 7, front: 'Q', back: 'A', sortOrder: 0}]);
    mocks.updateFlashcard.mockResolvedValue({id: 1});
    const user = userEvent.setup();

    render(<FlashcardEditor noteId={7} />);
    await user.click(await screen.findByRole('button', {name: 'Edit card: Q'}));

    const dialog = screen.getByRole('dialog', {name: 'Card 1 of 1'});
    const front = within(dialog).getByLabelText('Front');
    expect(front).toHaveValue('Q');
    expect(front).toHaveFocus();
    expect(within(dialog).getByLabelText('Back')).toHaveValue('A');

    await user.clear(front);
    await user.type(front, 'Better Q');
    await user.click(within(dialog).getByRole('button', {name: 'Save'}));

    await waitFor(() => expect(mocks.updateFlashcard).toHaveBeenCalledWith(1, 'Better Q', 'A'));
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
  });

  it('closes the dialog with Esc without saving and returns focus to the card', async () => {
    mocks.listFlashcards.mockResolvedValue([{id: 1, noteId: 7, front: 'Q', back: 'A', sortOrder: 0}]);
    const user = userEvent.setup();

    render(<FlashcardEditor noteId={7} />);
    const card = await screen.findByRole('button', {name: 'Edit card: Q'});
    card.focus();
    await user.keyboard('{Enter}');
    await user.type(screen.getByLabelText('Front'), ' changed');
    await user.keyboard('{Escape}');

    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(mocks.updateFlashcard).not.toHaveBeenCalled();
    expect(card).toHaveFocus();
  });

  it('creates a flashcard from the add tile', async () => {
    mocks.createFlashcard.mockResolvedValue({id: 2, noteId: 7, front: 'New Q', back: 'New A', sortOrder: 0});
    mocks.listFlashcards
      .mockResolvedValueOnce([])
      .mockResolvedValueOnce([{id: 2, noteId: 7, front: 'New Q', back: 'New A', sortOrder: 0}]);
    const user = userEvent.setup();

    render(<FlashcardEditor noteId={7} />);
    await screen.findByText(/No flashcards yet/i);

    await user.click(screen.getByRole('button', {name: 'Add flashcard'}));
    const dialog = screen.getByRole('dialog', {name: 'New card'});
    expect(within(dialog).queryByRole('button', {name: 'Move card up'})).not.toBeInTheDocument();
    expect(within(dialog).getByRole('button', {name: 'Save'})).toBeDisabled();

    await user.type(within(dialog).getByLabelText('Front'), 'New Q');
    await user.type(within(dialog).getByLabelText('Back'), 'New A');
    await user.click(within(dialog).getByRole('button', {name: 'Save'}));

    await waitFor(() => expect(mocks.createFlashcard).toHaveBeenCalledWith(7, 'New Q', 'New A'));
    expect(await screen.findByRole('button', {name: 'Edit card: New Q'})).toBeInTheDocument();
  });

  it('keeps the dialog open and says why when a card cannot be saved', async () => {
    mocks.createFlashcard.mockRejectedValue(new Error('The workspace is read-only.'));
    const user = userEvent.setup();

    render(<FlashcardEditor noteId={7} />);
    await user.click(await screen.findByRole('button', {name: 'Add flashcard'}));
    await user.type(screen.getByLabelText('Front'), 'Q');
    await user.type(screen.getByLabelText('Back'), 'A');
    await user.click(screen.getByRole('button', {name: 'Save'}));

    expect(await screen.findByRole('alert')).toHaveTextContent('The workspace is read-only.');
    expect(screen.getByRole('dialog', {name: 'New card'})).toBeInTheDocument();
  });

  it('moves the open card up and down in the deck', async () => {
    mocks.listFlashcards.mockResolvedValue([
      {id: 1, noteId: 7, front: 'First', back: 'A', sortOrder: 0},
      {id: 2, noteId: 7, front: 'Second', back: 'B', sortOrder: 1},
    ]);
    mocks.reorderFlashcards.mockResolvedValue(undefined);
    const user = userEvent.setup();

    render(<FlashcardEditor noteId={7} />);
    await user.click(await screen.findByRole('button', {name: 'Edit card: Second'}));

    const dialog = screen.getByRole('dialog', {name: 'Card 2 of 2'});
    expect(within(dialog).getByRole('button', {name: 'Move card down'})).toBeDisabled();
    await user.click(within(dialog).getByRole('button', {name: 'Move card up'}));

    await waitFor(() => expect(mocks.reorderFlashcards).toHaveBeenCalledWith(7, [2, 1]));
    expect(await screen.findByRole('dialog', {name: 'Card 1 of 2'})).toBeInTheDocument();
    expect(screen.getByLabelText('Front')).toHaveValue('Second');
  });

  it('deletes a card from its trash button, which the keyboard reaches', async () => {
    mocks.listFlashcards
      .mockResolvedValueOnce([{id: 1, noteId: 7, front: 'What is a chloroplast?', back: 'Organelle', sortOrder: 0}])
      .mockResolvedValue([]);
    mocks.deleteFlashcard.mockResolvedValue(undefined);
    const user = userEvent.setup();

    render(<FlashcardEditor noteId={7} />);
    const card = await screen.findByRole('button', {name: 'Edit card: What is a chloroplast?'});

    const deleteBtn = screen.getByRole('button', {name: 'Delete card: What is a chloroplast?'});
    expect(deleteBtn.querySelector('svg')).toBeInTheDocument();
    expect(deleteBtn).toHaveClass('lb-fcx');

    card.focus();
    await user.tab();
    expect(deleteBtn).toHaveFocus();
    await user.keyboard('{Enter}');

    await waitFor(() => expect(mocks.deleteFlashcard).toHaveBeenCalledWith(1));
    await waitFor(() => expect(screen.queryByRole('button', {name: /Edit card/})).not.toBeInTheDocument());
  });

  it('deletes the open card from the dialog', async () => {
    mocks.listFlashcards
      .mockResolvedValueOnce([{id: 1, noteId: 7, front: 'Q', back: 'A', sortOrder: 0}])
      .mockResolvedValue([]);
    mocks.deleteFlashcard.mockResolvedValue(undefined);
    const user = userEvent.setup();

    render(<FlashcardEditor noteId={7} />);
    await user.click(await screen.findByRole('button', {name: 'Edit card: Q'}));
    await user.click(screen.getByRole('button', {name: 'Delete card'}));

    await waitFor(() => expect(mocks.deleteFlashcard).toHaveBeenCalledWith(1));
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
  });

  it('offers Generate when the deck is empty and Review due once it has cards', async () => {
    const onStartReview = vi.fn();
    const onGenerate = vi.fn();
    const user = userEvent.setup();
    mocks.listFlashcards.mockResolvedValueOnce([]);

    const {rerender} = render(
      <FlashcardEditor noteId={7} refreshKey={0} onStartReview={onStartReview} onGenerate={onGenerate} />,
    );
    await screen.findByText('No flashcards yet. Add one, or generate some from this note.');
    expect(screen.queryByRole('button', {name: 'Review due'})).not.toBeInTheDocument();
    await user.click(screen.getByRole('button', {name: 'Generate'}));
    expect(onGenerate).toHaveBeenCalledTimes(1);

    // The AI panel kept a card: the deck reads the cards again.
    mocks.listFlashcards.mockResolvedValue([{id: 1, noteId: 7, front: 'Kept', back: 'A', sortOrder: 0}]);
    rerender(<FlashcardEditor noteId={7} refreshKey={1} onStartReview={onStartReview} onGenerate={onGenerate} />);

    expect(await screen.findByRole('button', {name: 'Edit card: Kept'})).toBeInTheDocument();
    await user.click(screen.getByRole('button', {name: 'Review due'}));
    expect(onStartReview).toHaveBeenCalledTimes(1);
  });

  it('ignores flashcard loads that finish after the selected note changes', async () => {
    const firstLoad = deferred<{cards: unknown[]; history: unknown[]}>();
    mocks.listFlashcards.mockImplementation((id: number) => {
      if (id === 1) return firstLoad.promise.then((value) => value.cards);
      return Promise.resolve([{id: 2, noteId: 2, front: 'New front', back: 'New back', sortOrder: 0}]);
    });
    mocks.listReviewHistory.mockImplementation((id: number) => {
      if (id === 1) return firstLoad.promise.then((value) => value.history);
      return Promise.resolve([{id: 20, flashcardId: 2, front: 'New history', result: 'good'}]);
    });

    const {rerender} = render(<FlashcardEditor noteId={1} />);
    expect(await screen.findByText('Loading flashcards…')).toBeInTheDocument();

    rerender(<FlashcardEditor noteId={2} />);
    expect(await screen.findByText('New front')).toBeInTheDocument();

    firstLoad.resolve({
      cards: [{id: 1, noteId: 1, front: 'Old front', back: 'Old back', sortOrder: 0}],
      history: [{id: 10, flashcardId: 1, front: 'Old history', result: 'again'}],
    });
    await firstLoad.promise;
    await waitFor(() => {
      expect(screen.getByText('New front')).toBeInTheDocument();
    });

    expect(screen.queryByText('Old front')).not.toBeInTheDocument();
    expect(screen.queryByText('Old back')).not.toBeInTheDocument();
    expect(screen.queryByText('Old history')).not.toBeInTheDocument();
    expect(screen.queryByText('again')).not.toBeInTheDocument();
  });

  it('renders review history as a collapsed-by-default native details disclosure showing entry count', async () => {
    mocks.listFlashcards.mockResolvedValue([]);
    mocks.listReviewHistory.mockResolvedValue([
      {id: 1, reviewItemId: 10, flashcardId: 100, front: 'Card 1', result: 'good', reviewedAt: '2026-09-18T10:00:00Z'},
      {id: 2, reviewItemId: 10, flashcardId: 100, front: 'Card 2', result: 'again', reviewedAt: '2026-09-18T10:05:00Z'},
    ]);

    render(<FlashcardEditor noteId={7} />);

    const details = await screen.findByRole('group', {name: 'Review history'});
    expect(details.tagName.toLowerCase()).toBe('details');
    expect(details).not.toHaveAttribute('open');

    const summary = details.querySelector('summary');
    expect(summary).toBeInTheDocument();
    expect(summary).toHaveTextContent(/Review history \(2\)/i);
  });

  it('tags review history entries with their ENEM area', async () => {
    mocks.listReviewHistory.mockResolvedValue([
      {
        id: 1,
        reviewItemId: 10,
        flashcardId: 100,
        front: 'Card 1',
        result: 'good',
        reviewedAt: '2026-09-18T10:00:00Z',
        area: 'natureza',
      },
      {id: 2, reviewItemId: 11, flashcardId: 101, front: 'Card 2', result: 'again', reviewedAt: '2026-09-18T10:05:00Z'},
    ]);

    render(<FlashcardEditor noteId={7} />);

    const details = await screen.findByRole('group', {name: 'Review history'});
    expect(details).toHaveTextContent('ENEM Natureza');
    expect(details.textContent?.match(/ENEM/g)).toHaveLength(1);
  });

  it('creates ENEM flashcards only after the user confirms the chosen questions', async () => {
    const user = userEvent.setup();
    mocks.listENEMDerivedQuestions.mockResolvedValue([
      {
        id: 1,
        noteId: 7,
        area: 'natureza',
        question: 'Qual processo produz O2?',
        answer: 'Fotossíntese',
        filterDecision: 'approved',
      },
      {
        id: 2,
        noteId: 7,
        area: 'natureza',
        question: 'Onde ocorre?',
        answer: 'Cloroplasto',
        filterDecision: 'unfiltered',
      },
      {
        id: 3,
        noteId: 7,
        area: 'natureza',
        question: 'Já é cartão',
        answer: 'Sim',
        filterDecision: 'approved',
        flashcardId: 55,
      },
    ]);

    render(<FlashcardEditor noteId={7} />);

    await user.click(await screen.findByRole('button', {name: 'More flashcard actions'}));
    await user.click(screen.getByRole('menuitem', {name: 'From ENEM questions (2)'}));
    const dialog = screen.getByRole('dialog', {name: 'Create flashcards from ENEM questions'});
    expect(dialog).toHaveTextContent('Qual processo produz O2?');
    expect(dialog).not.toHaveTextContent('Já é cartão');
    expect(mocks.confirmENEMFlashcards).not.toHaveBeenCalled();

    await user.click(screen.getByRole('checkbox', {name: /Onde ocorre\?/}));
    await user.click(screen.getByRole('button', {name: 'Create 1 flashcard'}));

    await waitFor(() => {
      expect(mocks.confirmENEMFlashcards).toHaveBeenCalledWith(7, [1]);
    });
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });
});

describe('FlashcardEditor ENEM model gate', () => {
  it('hides ENEM flashcards when the ENEM model is not downloaded', async () => {
    mocks.enemModelStatus.mockResolvedValue({published: true, installed: false, questions: 0, classifier: ''});
    mocks.listENEMDerivedQuestions.mockResolvedValue([
      {
        id: 1,
        noteId: 7,
        baseQuestionId: '2023-100',
        area: 'natureza',
        model: 'qwen3:1.7b',
        question: 'Q1?',
        answer: 'A1',
        filterDecision: 'approved',
        flashcardId: 0,
      },
    ]);
    render(<FlashcardEditor noteId={7} />);
    await waitFor(() => {
      expect(mocks.enemModelStatus).toHaveBeenCalled();
    });
    expect(screen.queryByRole('button', {name: 'More flashcard actions'})).not.toBeInTheDocument();
  });
});
