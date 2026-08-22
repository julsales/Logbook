import '@testing-library/jest-dom/vitest';
import {cleanup, render, screen, waitFor} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {afterEach, describe, expect, it, vi} from 'vitest';
import {ReviewSession} from './ReviewSession';

const mocks = vi.hoisted(() => ({
  listDueCards: vi.fn(),
  rateCard: vi.fn(),
}));

vi.mock('../../wailsjs/go/main/App', () => ({
  ListDueCards: mocks.listDueCards,
  RateCard: mocks.rateCard,
}));

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
  mocks.listDueCards.mockResolvedValue([]);
  mocks.rateCard.mockResolvedValue({});
});

mocks.listDueCards.mockResolvedValue([]);
mocks.rateCard.mockResolvedValue({});

const sampleCard = {
  reviewItemId: 5,
  flashcardId: 1,
  noteId: 41,
  front: 'What is ATP?',
  back: 'Adenosine triphosphate',
  dueAt: '2026-08-22T10:00:00Z',
  state: 'review',
};

describe('ReviewSession', () => {
  it('shows empty state when no cards are due', async () => {
    render(<ReviewSession />);
    expect(await screen.findByText(/No cards due right now/i)).toBeInTheDocument();
  });

  it('reveals the answer and rates a card', async () => {
    mocks.listDueCards.mockResolvedValue([sampleCard]);
    const user = userEvent.setup();

    render(<ReviewSession />);
    expect(await screen.findByText('What is ATP?')).toBeInTheDocument();

    await user.click(screen.getByRole('button', {name: 'Reveal answer'}));
    expect(screen.getByText('Adenosine triphosphate')).toBeInTheDocument();

    await user.click(screen.getByRole('button', {name: 'Good'}));

    await waitFor(() => {
      expect(mocks.rateCard).toHaveBeenCalledWith(5, 'good');
    });
  });

  it('advances after the rating save succeeds', async () => {
    const secondCard = {...sampleCard, reviewItemId: 6, front: 'Second question', back: 'Second answer'};
    mocks.listDueCards
      .mockResolvedValueOnce([sampleCard, secondCard])
      .mockResolvedValueOnce([secondCard]);
    mocks.rateCard.mockImplementation(() => new Promise((resolve) => setTimeout(resolve, 50)));
    const user = userEvent.setup();

    render(<ReviewSession />);
    await screen.findByText('What is ATP?');
    await user.click(screen.getByRole('button', {name: 'Reveal answer'}));
    await user.click(screen.getByRole('button', {name: 'Good'}));

    expect(await screen.findByText('Second question')).toBeInTheDocument();
    expect(mocks.rateCard).toHaveBeenCalledWith(5, 'good');
  });

  it('keeps the current card when rating save fails', async () => {
    mocks.listDueCards.mockResolvedValue([sampleCard]);
    mocks.rateCard.mockRejectedValue(new Error('save failed'));
    const onError = vi.fn();
    const user = userEvent.setup();

    render(<ReviewSession onError={onError} />);
    await screen.findByText('What is ATP?');
    await user.click(screen.getByRole('button', {name: 'Reveal answer'}));
    await user.click(screen.getByRole('button', {name: 'Good'}));

    await waitFor(() => {
      expect(onError).toHaveBeenCalledWith('save failed');
    });
    expect(screen.getByText('Adenosine triphosphate')).toBeInTheDocument();
    expect(mocks.rateCard).toHaveBeenCalledTimes(1);
  });

  it('ignores duplicate rating clicks while save is in flight', async () => {
    mocks.listDueCards.mockResolvedValue([sampleCard]);
    let resolveRate: (() => void) | undefined;
    mocks.rateCard.mockImplementation(() => new Promise<void>((resolve) => {
      resolveRate = resolve;
    }));
    const user = userEvent.setup();

    render(<ReviewSession />);
    await screen.findByText('What is ATP?');
    await user.click(screen.getByRole('button', {name: 'Reveal answer'}));

    const goodButton = screen.getByRole('button', {name: 'Good'});
    await user.click(goodButton);
    await user.click(goodButton);

    expect(mocks.rateCard).toHaveBeenCalledTimes(1);
    resolveRate?.();
    await waitFor(() => {
      expect(mocks.rateCard).toHaveBeenCalledTimes(1);
    });
  });
});
