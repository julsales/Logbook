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
});
