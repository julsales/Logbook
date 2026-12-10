import '@testing-library/jest-dom/vitest';
import {cleanup, render, screen, waitFor, within} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {afterEach, beforeEach, describe, expect, it, vi} from 'vitest';
import {StudyHub} from '../components/study/StudyHub';
import {placementsByNote} from '../lib/notebooks';
import {dueByNotebook, startWith} from '../lib/review';
import {notes, shelf} from './notebookFixtures';

const mocks = vi.hoisted(() => ({
  countDueCardsByNote: vi.fn(),
  listDueCards: vi.fn(),
  listDueCardsForNotes: vi.fn(),
  studyIndicators: vi.fn(),
  enemModelStatus: vi.fn(),
  listNotesOutOfReview: vi.fn(),
  setNoteInReview: vi.fn(),
}));

vi.mock('../../wailsjs/go/main/App', () => ({
  CountDueCardsByNote: mocks.countDueCardsByNote,
  ListDueCards: mocks.listDueCards,
  ListDueCardsForNotes: mocks.listDueCardsForNotes,
  StudyIndicators: mocks.studyIndicators,
  ENEMModelStatus: mocks.enemModelStatus,
  ListNotesOutOfReview: mocks.listNotesOutOfReview,
  SetNoteInReview: mocks.setNoteInReview,
}));

function card(reviewItemId: number, noteId: number, front: string) {
  return {
    reviewItemId,
    flashcardId: reviewItemId,
    noteId,
    front,
    back: 'Back',
    dueAt: '2026-11-01T10:00:00Z',
    state: 'review',
  };
}

// Notes 1 and 3 are in Biology · Cells, 5 in History, 9 in Loose notes.
const due = [
  card(11, 1, 'What does the Krebs cycle produce?'),
  card(12, 1, 'Where does glycolysis happen?'),
  card(13, 3, 'What does ATP synthase do?'),
  card(14, 5, 'When did the Estates General meet?'),
  card(15, 9, 'Which book comes first?'),
];

/** What the count binding answers for a list of due cards. */
function countsOf(cards: {noteId: number}[]): Record<number, number> {
  const counts: Record<number, number> = {};
  for (const {noteId} of cards) counts[noteId] = (counts[noteId] ?? 0) + 1;
  return counts;
}

const placements = placementsByNote(shelf);

function renderHub(props: Partial<Parameters<typeof StudyHub>[0]> = {}) {
  const handlers = {
    onStartReview: vi.fn(),
    onContinue: vi.fn(),
    onNewFlashcards: vi.fn(),
    onManageFlashcards: vi.fn(),
    onSetInReview: vi.fn(async () => {}),
    onError: vi.fn(),
  };
  render(<StudyHub notes={notes} notebooks={shelf} placements={placements} {...handlers} {...props} />);
  return handlers;
}

beforeEach(() => {
  mocks.listNotesOutOfReview.mockResolvedValue([]);
  mocks.setNoteInReview.mockResolvedValue(undefined);
  mocks.listDueCards.mockResolvedValue(due);
  mocks.countDueCardsByNote.mockResolvedValue(countsOf(due));
  mocks.studyIndicators.mockResolvedValue({
    areas: [],
    fsrs: {reviews: 0, logLoss: 0, constantLogLoss: 0, real: true},
    real: true,
  });
  mocks.enemModelStatus.mockResolvedValue({
    published: true,
    installed: true,
    questions: 393,
    classifier: 'logistic C=1',
  });
});

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
});

describe('due cards by notebook', () => {
  it('counts the due cards of each notebook, in shelf order, and leaves out the ones with none', () => {
    expect(dueByNotebook(shelf, countsOf(due)).map((entry) => [entry.notebook.name, entry.count])).toEqual([
      ['Biology', 3],
      ['History', 1],
      ['', 1],
    ]);
  });

  it('puts the picked card first and keeps the order of the rest', () => {
    expect(startWith(due, 13).map((entry) => entry.reviewItemId)).toEqual([13, 11, 12, 14, 15]);
    expect(startWith(due, 99)).toBe(due);
  });
});

describe('StudyHub', () => {
  it('shows how many cards are due and starts a review of all of them', async () => {
    const user = userEvent.setup();
    const handlers = renderHub();

    expect(screen.getByRole('heading', {level: 1, name: 'Study'})).toBeInTheDocument();
    expect(await screen.findByLabelText('Cards due')).toHaveTextContent('5');
    expect(within(screen.getByRole('region', {name: 'To review'})).getByText('5 cards')).toBeInTheDocument();

    await user.click(screen.getByRole('button', {name: 'Start review'}));
    expect(handlers.onStartReview).toHaveBeenCalledWith(null);
  });

  it('lists the notebooks that have cards due and reviews the one that is picked', async () => {
    const user = userEvent.setup();
    const handlers = renderHub();

    const list = await screen.findByRole('list', {name: 'Notebooks available'});
    expect(
      within(list)
        .getAllByRole('button')
        .map((button) => button.getAttribute('aria-label')),
    ).toEqual(['Review Biology, 3 cards due', 'Review History, 1 card due', 'Review Loose notes, 1 card due']);

    await user.click(within(list).getByRole('button', {name: /Review Biology/}));
    // Only the notes with cards in the queue: a note left out of review stays out.
    expect(handlers.onStartReview).toHaveBeenCalledWith({label: 'Biology', noteIds: [1, 3]});
  });

  it('lists the cards to review with where each one lives, and reviews the note of the one picked', async () => {
    const user = userEvent.setup();
    const handlers = renderHub();

    const rows = within(await screen.findByRole('region', {name: 'To review'}));
    expect(await rows.findAllByRole('listitem')).toHaveLength(5);
    expect(rows.getByRole('button', {name: /What does ATP synthase do\?/})).toHaveTextContent('Biology · Cells');
    expect(rows.getByRole('button', {name: /Which book comes first\?/})).toHaveTextContent('Loose notes');

    await user.click(rows.getByRole('button', {name: /What does ATP synthase do\?/}));
    expect(handlers.onStartReview).toHaveBeenCalledWith({label: 'Mitochondria', noteIds: [3]}, 13);
  });

  it('lists the first twelve cards and counts the rest', async () => {
    const fifteen = Array.from({length: 15}, (_, index) => card(index + 1, 1, `Question ${index + 1}`));
    mocks.listDueCards.mockResolvedValue(fifteen);
    mocks.countDueCardsByNote.mockResolvedValue(countsOf(fifteen));
    renderHub();

    const rows = within(await screen.findByRole('region', {name: 'To review'}));
    expect(await rows.findAllByRole('listitem')).toHaveLength(12);
    expect(rows.getByText(/And 3 more cards\./)).toBeInTheDocument();
  });

  it('offers to continue a paused review', async () => {
    const user = userEvent.setup();
    const handlers = renderHub({
      paused: {scope: {label: 'Biology', noteIds: [1]}, reviewed: 1, remaining: 1, queue: []},
    });

    expect(await screen.findByText(/Last session \(Biology\): 1 of 2 done\./)).toBeInTheDocument();
    await user.click(screen.getByRole('button', {name: 'Continue'}));
    expect(handlers.onContinue).toHaveBeenCalled();
  });

  it('has nothing to continue when no review was paused', async () => {
    renderHub();

    expect(await screen.findByText('No session is paused.')).toBeInTheDocument();
    expect(screen.queryByRole('button', {name: 'Continue'})).not.toBeInTheDocument();
  });

  it('counts every due card and notebook when the list of cards is capped', async () => {
    // The list holds the oldest 500, all of Biology's note 1; History's note 5 is past the cap.
    const capped = Array.from({length: 500}, (_, index) => card(index + 1, 1, `Question ${index + 1}`));
    mocks.listDueCards.mockResolvedValue(capped);
    mocks.countDueCardsByNote.mockResolvedValue({1: 700, 5: 30});
    renderHub();

    expect(await screen.findByLabelText('Cards due')).toHaveTextContent('730');
    const list = await screen.findByRole('list', {name: 'Notebooks available'});
    expect(
      within(list)
        .getAllByRole('button')
        .map((button) => button.getAttribute('aria-label')),
    ).toEqual(['Review Biology, 700 cards due', 'Review History, 30 cards due']);
    expect(screen.getByText(/And 718 more cards\./)).toBeInTheDocument();
  });

  it('says so and holds Start review when nothing is due', async () => {
    mocks.listDueCards.mockResolvedValue([]);
    mocks.countDueCardsByNote.mockResolvedValue({});
    renderHub();

    expect(await screen.findByText('Nothing to review right now.')).toBeInTheDocument();
    expect(screen.getByLabelText('Cards due')).toHaveTextContent('0');
    expect(screen.getByRole('button', {name: 'Start review'})).toBeDisabled();
    expect(screen.getByText(/No card is due\./)).toBeInTheDocument();
    expect(screen.queryByRole('list', {name: 'Notebooks available'})).not.toBeInTheDocument();
  });

  it('reports a failed read and holds Start review', async () => {
    mocks.listDueCards.mockRejectedValue(new Error('workspace is not open'));
    const handlers = renderHub();

    await waitFor(() => expect(handlers.onError).toHaveBeenCalledWith('workspace is not open'));
    expect(screen.getByRole('button', {name: 'Start review'})).toBeDisabled();
  });

  it('shows what is reviewed on the page, with every notebook ticked', async () => {
    renderHub();

    const choice = within(await screen.findByRole('region', {name: 'What to review'}));
    const boxes = choice.getAllByRole('checkbox');
    expect(boxes).toHaveLength(shelf.length);
    for (const box of boxes) expect(box).toBeChecked();
    expect(choice.getByRole('checkbox', {name: 'Loose notes'})).toBeInTheDocument();
    expect(screen.queryByText(/Out of review:/)).not.toBeInTheDocument();
  });

  it('leaves a notebook out and reads the due cards again', async () => {
    const user = userEvent.setup();
    const handlers = renderHub();
    await screen.findByRole('list', {name: 'Notebooks available'});

    await user.click(screen.getByRole('checkbox', {name: 'History'}));

    expect(handlers.onSetInReview).toHaveBeenCalledWith(shelf[1], false);
    await waitFor(() => expect(mocks.countDueCardsByNote).toHaveBeenCalledTimes(2));
    expect(mocks.listDueCards).toHaveBeenCalledTimes(2);
  });

  it('opens a notebook to leave one of its notes out', async () => {
    const user = userEvent.setup();
    renderHub();
    await screen.findByRole('list', {name: 'Notebooks available'});

    const toggle = screen.getByRole('button', {name: 'Show the notes of Biology'});
    expect(toggle).toHaveAttribute('aria-expanded', 'false');
    await user.click(toggle);
    mocks.listNotesOutOfReview.mockResolvedValue([3]);
    await user.click(screen.getByRole('checkbox', {name: 'Mitochondria'}));

    expect(mocks.setNoteInReview).toHaveBeenCalledWith(3, false);
    await waitFor(() => expect(screen.getByRole('checkbox', {name: 'Mitochondria'})).not.toBeChecked());
    expect(screen.getByRole('checkbox', {name: 'Biology'})).toBePartiallyChecked();
    expect(screen.getByText('Out of review: 1 note.')).toBeInTheDocument();
    await waitFor(() => expect(mocks.countDueCardsByNote).toHaveBeenCalledTimes(2));
  });

  it('ticks every note of a partly ticked notebook in one click', async () => {
    const user = userEvent.setup();
    mocks.listNotesOutOfReview.mockResolvedValue([1, 3]);
    const handlers = renderHub();
    const box = await screen.findByRole('checkbox', {name: 'Biology'});
    await waitFor(() => expect(box).toBePartiallyChecked());

    mocks.listNotesOutOfReview.mockResolvedValue([]);
    await user.click(box);

    await waitFor(() => expect(box).not.toBePartiallyChecked());
    expect(box).toBeChecked();
    expect(mocks.setNoteInReview.mock.calls).toEqual([
      [1, true],
      [3, true],
    ]);
    expect(handlers.onSetInReview).not.toHaveBeenCalled();
  });

  it('drops the old queue when the cards cannot be read after a choice', async () => {
    const user = userEvent.setup();
    const handlers = renderHub();
    await screen.findByRole('list', {name: 'Notebooks available'});

    mocks.listDueCards.mockRejectedValue(new Error('database is locked'));
    await user.click(screen.getByRole('checkbox', {name: 'History'}));

    await waitFor(() => expect(handlers.onError).toHaveBeenCalledWith('database is locked'));
    expect(screen.getByRole('button', {name: 'Start review'})).toBeDisabled();
    expect(screen.queryByRole('list', {name: 'Notebooks available'})).not.toBeInTheDocument();
    expect(screen.queryByRole('button', {name: /When did the Estates General meet\?/})).not.toBeInTheDocument();
    expect(screen.getByLabelText('Cards due')).toHaveTextContent('–');
  });

  it('shows no tick per note, and says so, when the notes left out cannot be read', async () => {
    mocks.listNotesOutOfReview.mockRejectedValue(new Error('database is locked'));
    const handlers = renderHub();

    await waitFor(() => expect(handlers.onError).toHaveBeenCalledWith('database is locked'));
    expect(screen.getByRole('button', {name: 'Show the notes of Biology'})).toBeDisabled();
  });

  it('closes the notes of a notebook when a later read of the notes left out fails', async () => {
    const user = userEvent.setup();
    const handlers = renderHub();
    await screen.findByRole('list', {name: 'Notebooks available'});
    await user.click(screen.getByRole('button', {name: 'Show the notes of Biology'}));

    mocks.listNotesOutOfReview.mockRejectedValue(new Error('database is locked'));
    await user.click(screen.getByRole('checkbox', {name: 'Mitochondria'}));

    await waitFor(() => expect(handlers.onError).toHaveBeenCalledWith('database is locked'));
    expect(screen.queryByRole('checkbox', {name: 'Mitochondria'})).not.toBeInTheDocument();
  });

  it('says what is out of review next to the cards due, and holds the notes of a notebook that is out', async () => {
    const user = userEvent.setup();
    // Note 7 is in Math, which is out: it is not counted a second time.
    mocks.listNotesOutOfReview.mockResolvedValue([7, 3]);
    renderHub({notebooks: shelf.map((entry) => (entry.name === 'Math' ? {...entry, outOfReview: true} : entry))});

    expect(await screen.findByText('Out of review: 1 notebook, 1 note.')).toBeInTheDocument();
    expect(screen.getByRole('checkbox', {name: 'Math'})).not.toBeChecked();
    await user.click(screen.getByRole('button', {name: 'Show the notes of Math'}));
    const box = screen.getByRole('checkbox', {name: 'Vectors and matrices'});
    expect(box).toBeDisabled();
    expect(box).not.toBeChecked();
  });

  it('asks which note new cards go to, and opens it', async () => {
    const user = userEvent.setup();
    const handlers = renderHub();

    await user.click(screen.getByRole('button', {name: 'New flashcards'}));
    const dialog = screen.getByRole('dialog', {name: 'New flashcards'});
    const select = within(dialog).getByRole('combobox', {name: 'Note'});
    expect(select).toHaveFocus();
    expect(within(select).getByRole('option', {name: 'Cell respiration · Biology'})).toBeInTheDocument();
    await user.selectOptions(select, 'French Revolution · History');
    await user.click(within(dialog).getByRole('button', {name: 'Write a card'}));

    expect(handlers.onNewFlashcards).toHaveBeenCalledWith(5);
    expect(handlers.onManageFlashcards).not.toHaveBeenCalled();
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });

  it('opens the flashcards of a note to manage them, and closes the picker on Escape', async () => {
    const user = userEvent.setup();
    const handlers = renderHub();

    await user.click(screen.getByRole('button', {name: 'Manage flashcards'}));
    await user.keyboard('{Escape}');
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();

    await user.click(screen.getByRole('button', {name: 'Manage flashcards'}));
    await user.click(screen.getByRole('button', {name: 'Open flashcards'}));
    expect(handlers.onManageFlashcards).toHaveBeenCalledWith(1);
  });

  it('holds the flashcard actions while there is no note to put a card in', async () => {
    renderHub({notes: []});

    expect(screen.getByRole('button', {name: 'New flashcards'})).toBeDisabled();
    expect(screen.getByRole('button', {name: 'Manage flashcards'})).toBeDisabled();
  });

  it('shows ENEM indicators per area and the FSRS log loss when there is real study data', async () => {
    mocks.studyIndicators.mockResolvedValue({
      areas: [
        {
          area: 'natureza',
          cards: 2,
          reviews: 3,
          retention: 2 / 3,
          meanRetrievability: 0.91,
          quizAnswered: 4,
          quizCorrect: 3,
          quizAccuracy: 0.75,
        },
        {
          area: 'matematica',
          cards: 0,
          reviews: 0,
          retention: 0,
          meanRetrievability: 0,
          quizAnswered: 1,
          quizCorrect: 0,
          quizAccuracy: 0,
        },
      ],
      fsrs: {reviews: 2, logLoss: 0.31, constantLogLoss: 0.45, real: true},
      real: true,
    });
    renderHub();

    const panel = await screen.findByRole('region', {name: 'Study indicators'});
    expect(panel).toHaveTextContent('real use');
    const natureza = screen.getByRole('row', {name: /Natureza/});
    expect(natureza).toHaveTextContent('67%');
    expect(natureza).toHaveTextContent('91%');
    expect(natureza).toHaveTextContent('75%');
    const matematica = screen.getByRole('row', {name: /Matemática/});
    expect(matematica).toHaveTextContent('—');
    expect(matematica).toHaveTextContent('0%');
    expect(panel).toHaveTextContent(
      'FSRS log loss 0.310 vs constant 0.450 over 2 repeated reviews — FSRS predicts better.',
    );
  });

  it('hides the indicators when there is no study data', async () => {
    renderHub();

    await screen.findByLabelText('Cards due');
    expect(screen.queryByRole('region', {name: 'Study indicators'})).not.toBeInTheDocument();
  });
});
