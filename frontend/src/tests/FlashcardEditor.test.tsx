import '@testing-library/jest-dom/vitest';
import {render, screen, waitFor} from '@testing-library/react';
import {describe, expect, it, vi} from 'vitest';
import {FlashcardEditor} from '../components/FlashcardEditor';

vi.mock('../../wailsjs/go/main/App', () => ({
  CreateFlashcard: vi.fn(),
  DeleteFlashcard: vi.fn(),
  ListFlashcards: vi.fn(async () => [{id: 1, noteId: 7, front: 'Q', back: 'A', sortOrder: 0}]),
  ListReviewHistory: vi.fn(async () => []),
  ReorderFlashcards: vi.fn(),
  UpdateFlashcard: vi.fn(),
}));

describe('FlashcardEditor', () => {
  it('renders flashcards for a note', async () => {
    render(<FlashcardEditor noteId={7} />);
    await waitFor(() => {
      expect(screen.getByText('Q')).toBeInTheDocument();
      expect(screen.getByText('A')).toBeInTheDocument();
    });
  });
});
