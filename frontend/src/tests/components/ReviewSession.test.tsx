import '@testing-library/jest-dom/vitest';
import {cleanup, render, screen, waitFor} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {afterEach, describe, expect, it, vi} from 'vitest';
import {formatIntervalLabel, ReviewSession} from '../../components/ReviewSession';

const mocks = vi.hoisted(() => ({
  listDueCards: vi.fn(),
  rateCard: vi.fn(),
  previewCardRatings: vi.fn(),
  studyIndicators: vi.fn(),
  enemModelStatus: vi.fn(),
}));

vi.mock('../../../wailsjs/go/main/App', () => ({
  ListDueCards: mocks.listDueCards,
  RateCard: mocks.rateCard,
  PreviewCardRatings: mocks.previewCardRatings,
  StudyIndicators: mocks.studyIndicators,
  ENEMModelStatus: mocks.enemModelStatus,
}));

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
  mocks.studyIndicators.mockResolvedValue({areas: [], fsrs: {reviews: 0, logLoss: 0, constantLogLoss: 0, real: true}, real: true});
  mocks.enemModelStatus.mockResolvedValue({published: true, installed: true, questions: 393, classifier: 'logistic C=1'});
  mocks.listDueCards.mockResolvedValue([]);
  mocks.rateCard.mockResolvedValue({});
  mocks.previewCardRatings.mockResolvedValue([
    {rating: 'again', dueAt: new Date(Date.now() + 60_000).toISOString()},
    {rating: 'hard', dueAt: new Date(Date.now() + 600_000).toISOString()},
    {rating: 'good', dueAt: new Date(Date.now() + 86_400_000).toISOString()},
    {rating: 'easy', dueAt: new Date(Date.now() + 4 * 86_400_000).toISOString()},
  ]);
});

mocks.enemModelStatus.mockResolvedValue({published: true, installed: true, questions: 393, classifier: 'logistic C=1'});
mocks.listDueCards.mockResolvedValue([]);
mocks.rateCard.mockResolvedValue({});
mocks.previewCardRatings.mockResolvedValue([]);
mocks.studyIndicators.mockResolvedValue({areas: [], fsrs: {reviews: 0, logLoss: 0, constantLogLoss: 0, real: true}, real: true});

const sampleCard = {
  reviewItemId: 5,
  flashcardId: 1,
  noteId: 41,
  front: 'What is ATP?',
  back: 'Adenosine triphosphate',
  dueAt: '2026-08-22T10:00:00Z',
  state: 'review',
};

describe('formatIntervalLabel', () => {
  it('formats short and long intervals like Anki', () => {
    const now = Date.parse('2026-08-23T12:00:00Z');
    expect(formatIntervalLabel('2026-08-23T12:00:30Z', now)).toBe('<1m');
    expect(formatIntervalLabel('2026-08-23T12:10:00Z', now)).toBe('10m');
    expect(formatIntervalLabel('2026-08-23T18:00:00Z', now)).toBe('6h');
    expect(formatIntervalLabel('2026-08-27T12:00:00Z', now)).toBe('4d');
  });
});

describe('ReviewSession', () => {
  it('shows empty state when no cards are due', async () => {
    render(<ReviewSession />);
    expect(await screen.findByText(/No cards due right now/i)).toBeInTheDocument();
    expect(screen.queryByRole('region', {name: 'Study indicators'})).not.toBeInTheDocument();
  });

  it('shows ENEM indicators per area and the FSRS log loss when there is real study data', async () => {
    mocks.studyIndicators.mockResolvedValue({
      areas: [
        {area: 'natureza', cards: 2, reviews: 3, retention: 2 / 3, meanRetrievability: 0.91, quizAnswered: 4, quizCorrect: 3, quizAccuracy: 0.75},
        {area: 'matematica', cards: 0, reviews: 0, retention: 0, meanRetrievability: 0, quizAnswered: 1, quizCorrect: 0, quizAccuracy: 0},
      ],
      fsrs: {reviews: 2, logLoss: 0.31, constantLogLoss: 0.45, real: true},
      real: true,
    });

    render(<ReviewSession />);

    const panel = await screen.findByRole('region', {name: 'Study indicators'});
    expect(panel).toHaveTextContent('real use');
    const natureza = screen.getByRole('row', {name: /Natureza/});
    expect(natureza).toHaveTextContent('67%');
    expect(natureza).toHaveTextContent('91%');
    expect(natureza).toHaveTextContent('75%');
    const matematica = screen.getByRole('row', {name: /Matemática/});
    expect(matematica).toHaveTextContent('—');
    expect(matematica).toHaveTextContent('0%');
    expect(panel).toHaveTextContent('FSRS log loss 0.310 vs constant 0.450 over 2 repeated reviews — FSRS predicts better.');
  });

  it('keeps the front visible and shows the back after reveal', async () => {
    mocks.listDueCards.mockResolvedValue([sampleCard]);
    const user = userEvent.setup();

    render(<ReviewSession />);
    expect(await screen.findByText('What is ATP?')).toBeInTheDocument();

    await user.click(screen.getByRole('button', {name: /Show answer/i}));
    expect(screen.getByText('What is ATP?')).toBeInTheDocument();
    expect(screen.getByText('Adenosine triphosphate')).toBeInTheDocument();
    expect(screen.getByText('Front')).toBeInTheDocument();
    expect(screen.getByText('Back')).toBeInTheDocument();
  });

  it('rates a card with Good after reveal', async () => {
    mocks.listDueCards.mockResolvedValue([sampleCard]);
    const user = userEvent.setup();

    render(<ReviewSession />);
    expect(await screen.findByText('What is ATP?')).toBeInTheDocument();

    await user.click(screen.getByRole('button', {name: /Show answer/i}));
    await user.click(screen.getByRole('button', {name: /Good/i}));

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
    await user.click(screen.getByRole('button', {name: /Show answer/i}));
    await user.click(screen.getByRole('button', {name: /Good/i}));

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
    await user.click(screen.getByRole('button', {name: /Show answer/i}));
    await user.click(screen.getByRole('button', {name: /Good/i}));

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
    await user.click(screen.getByRole('button', {name: /Show answer/i}));

    const goodButton = screen.getByRole('button', {name: /Good/i});
    await user.click(goodButton);
    await user.click(goodButton);

    expect(mocks.rateCard).toHaveBeenCalledTimes(1);
    resolveRate?.();
    await waitFor(() => {
      expect(mocks.rateCard).toHaveBeenCalledTimes(1);
    });
  });

  it('ignores a second rating key before the save lock commits', async () => {
    mocks.listDueCards.mockResolvedValue([sampleCard]);
    mocks.rateCard.mockImplementation(() => new Promise(() => {}));
    const user = userEvent.setup();

    render(<ReviewSession />);
    await screen.findByText('What is ATP?');
    await user.click(screen.getByRole('button', {name: /Show answer/i}));
    await screen.findByRole('button', {name: /Good/i});

    window.dispatchEvent(new KeyboardEvent('keydown', {key: '3', bubbles: true}));
    window.dispatchEvent(new KeyboardEvent('keydown', {key: '4', bubbles: true}));

    expect(mocks.rateCard).toHaveBeenCalledTimes(1);
    expect(mocks.rateCard).toHaveBeenCalledWith(5, 'good');
  });
});
