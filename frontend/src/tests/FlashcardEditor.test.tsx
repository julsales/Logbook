import '@testing-library/jest-dom/vitest';
import {cleanup, render, screen, waitFor} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {afterEach, describe, expect, it, vi} from 'vitest';
import {FlashcardEditor, previewFontSize} from '../components/FlashcardEditor';

const mocks = vi.hoisted(() => ({
  listFlashcards: vi.fn(),
  listReviewHistory: vi.fn(),
  createFlashcard: vi.fn(),
  updateFlashcard: vi.fn(),
  deleteFlashcard: vi.fn(),
  reorderFlashcards: vi.fn(),
}));

vi.mock('../../wailsjs/go/main/App', () => ({
  CreateFlashcard: mocks.createFlashcard,
  DeleteFlashcard: mocks.deleteFlashcard,
  ListFlashcards: mocks.listFlashcards,
  ListReviewHistory: mocks.listReviewHistory,
  ReorderFlashcards: mocks.reorderFlashcards,
  UpdateFlashcard: mocks.updateFlashcard,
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
  vi.clearAllMocks();
  mocks.listFlashcards.mockResolvedValue([]);
  mocks.listReviewHistory.mockResolvedValue([]);
});

mocks.listFlashcards.mockResolvedValue([]);
mocks.listReviewHistory.mockResolvedValue([]);

describe('FlashcardEditor', () => {
  it('renders card previews in the deck grid', async () => {
    mocks.listFlashcards.mockResolvedValue([
      {id: 1, noteId: 7, front: 'What is a chloroplast?', back: 'Organelle', sortOrder: 0},
    ]);

    render(<FlashcardEditor noteId={7} />);

    await waitFor(() => {
      expect(screen.getByText('What is a chloroplast?')).toBeInTheDocument();
    });
    expect(screen.queryByText('Organelle')).not.toBeInTheDocument();
    expect(mocks.listFlashcards).toHaveBeenCalledWith(7);
  });

  it('opens the edit panel from a card corner Edit button', async () => {
    mocks.listFlashcards.mockResolvedValue([
      {id: 1, noteId: 7, front: 'Q', back: 'A', sortOrder: 0},
    ]);
    const user = userEvent.setup();

    render(<FlashcardEditor noteId={7} />);
    await screen.findByText('Q');

    await user.click(screen.getByRole('button', {name: 'Edit Q'}));

    expect(screen.getByRole('region', {name: 'Edit flashcards'})).toBeInTheDocument();
    expect(screen.getByLabelText('Flashcard front')).toHaveValue('Q');
  });

  it('opens the edit panel from Edit cards', async () => {
    mocks.listFlashcards.mockResolvedValue([
      {id: 1, noteId: 7, front: 'Q', back: 'A', sortOrder: 0},
    ]);
    const user = userEvent.setup();

    render(<FlashcardEditor noteId={7} />);
    await screen.findByText('Q');

    await user.click(screen.getByRole('button', {name: 'Edit cards'}));

    expect(screen.getByRole('region', {name: 'Edit flashcards'})).toBeInTheDocument();
    expect(screen.getByLabelText('Flashcard front')).toHaveValue('Q');
    expect(screen.getByLabelText('Flashcard back')).toHaveValue('A');
  });

  it('creates a flashcard from the add tile and edit panel', async () => {
    mocks.listFlashcards.mockResolvedValue([]);
    mocks.createFlashcard.mockResolvedValue({id: 2, noteId: 7, front: 'New Q', back: 'New A', sortOrder: 0});
    mocks.listFlashcards
      .mockResolvedValueOnce([])
      .mockResolvedValueOnce([{id: 2, noteId: 7, front: 'New Q', back: 'New A', sortOrder: 0}]);
    const user = userEvent.setup();

    render(<FlashcardEditor noteId={7} />);
    await screen.findByText(/No flashcards yet/i);

    await user.click(screen.getByRole('button', {name: 'Add flashcard'}));
    expect(screen.getByRole('region', {name: 'Edit flashcards'})).toBeInTheDocument();

    await user.type(screen.getByLabelText('Flashcard front'), 'New Q');
    await user.type(screen.getByLabelText('Flashcard back'), 'New A');
    await user.click(screen.getByRole('button', {name: 'Add'}));

    await waitFor(() => {
      expect(mocks.createFlashcard).toHaveBeenCalledWith(7, 'New Q', 'New A');
    });
  });

  it('shows study action buttons when callbacks are provided', async () => {
    mocks.listFlashcards.mockResolvedValue([]);
    const onStartReview = vi.fn();
    const onStartQuiz = vi.fn();
    const user = userEvent.setup();

    render(<FlashcardEditor noteId={7} onStartReview={onStartReview} onStartQuiz={onStartQuiz} />);
    await screen.findByRole('button', {name: 'Review due'});

    await user.click(screen.getByRole('button', {name: 'Review due'}));
    await user.click(screen.getByRole('button', {name: 'Start quiz'}));

    expect(onStartReview).toHaveBeenCalled();
    expect(onStartQuiz).toHaveBeenCalled();
  });

  it('scales preview type down as the front gets longer', () => {
    expect(previewFontSize('ATP')).toBe('1.375rem');
    expect(previewFontSize('What is a chloroplast?')).toBe('1.375rem');
    expect(previewFontSize('A'.repeat(40))).toBe('1.125rem');
    expect(previewFontSize('A'.repeat(80))).toBe('0.9375rem');
    expect(previewFontSize('A'.repeat(200))).toBe('0.6875rem');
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
    expect(await screen.findByText('Loading flashcards...')).toBeInTheDocument();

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

  it('renders an accessible inline trash icon for card deletion', async () => {
    mocks.listFlashcards.mockResolvedValue([
      {id: 1, noteId: 7, front: 'What is a chloroplast?', back: 'Organelle', sortOrder: 0},
    ]);

    render(<FlashcardEditor noteId={7} />);
    await screen.findByText('What is a chloroplast?');

    const deleteBtn = screen.getByRole('button', {name: 'Delete What is a chloroplast?'});
    expect(deleteBtn).toBeInTheDocument();
    expect(deleteBtn.querySelector('svg')).toBeInTheDocument();
    expect(deleteBtn).not.toHaveTextContent('Del');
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
});
