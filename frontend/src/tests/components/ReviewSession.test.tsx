import '@testing-library/jest-dom/vitest';
import {act, cleanup, render, screen, waitFor} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {afterEach, beforeEach, describe, expect, it, vi} from 'vitest';
import {formatIntervalLabel, ReviewSession} from '../../components/ReviewSession';

const mocks = vi.hoisted(() => ({
  listDueCards: vi.fn(),
  listDueCardsForNotes: vi.fn(),
  rateCard: vi.fn(),
  previewCardRatings: vi.fn(),
}));

vi.mock('../../../wailsjs/go/main/App', () => ({
  ListDueCards: mocks.listDueCards,
  ListDueCardsForNotes: mocks.listDueCardsForNotes,
  RateCard: mocks.rateCard,
  PreviewCardRatings: mocks.previewCardRatings,
}));

const firstCard = {
  reviewItemId: 5,
  flashcardId: 1,
  noteId: 41,
  front: 'What is ATP?',
  back: 'Adenosine triphosphate',
  dueAt: '2026-08-22T10:00:00Z',
  state: 'review',
};
const secondCard = {...firstCard, reviewItemId: 6, flashcardId: 2, front: 'Second question', back: 'Second answer'};

beforeEach(() => {
  mocks.listDueCards.mockResolvedValue([]);
  mocks.listDueCardsForNotes.mockResolvedValue([]);
  mocks.rateCard.mockResolvedValue({});
  mocks.previewCardRatings.mockResolvedValue([
    {rating: 'again', dueAt: new Date(Date.now() + 30_000).toISOString()},
    {rating: 'hard', dueAt: new Date(Date.now() + 600_000).toISOString()},
    {rating: 'good', dueAt: new Date(Date.now() + 86_400_000).toISOString()},
    {rating: 'easy', dueAt: new Date(Date.now() + 4 * 86_400_000).toISOString()},
  ]);
});

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
});

function press(key: string) {
  act(() => {
    window.dispatchEvent(new KeyboardEvent('keydown', {key, bubbles: true, cancelable: true}));
  });
}

async function flip(user: ReturnType<typeof userEvent.setup>) {
  await user.click(screen.getByRole('button', {name: /Show answer/}));
}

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
  it('says so when no card is due, and goes back', async () => {
    const onExit = vi.fn();
    const user = userEvent.setup();
    render(<ReviewSession onExit={onExit} />);

    expect(await screen.findByRole('heading', {name: /No cards due right now/})).toBeInTheDocument();
    await user.click(screen.getByRole('button', {name: 'Back to Study'}));
    expect(onExit).toHaveBeenCalledWith({reviewed: 0, remaining: 0, queue: []});
  });

  it('reads only the cards of the notes under review', async () => {
    mocks.listDueCardsForNotes.mockResolvedValue([firstCard]);
    render(<ReviewSession scope={{label: 'Biology', noteIds: [41, 42]}} />);

    expect(await screen.findByText('What is ATP?')).toBeInTheDocument();
    expect(mocks.listDueCardsForNotes).toHaveBeenCalledWith([41, 42], 500);
    expect(mocks.listDueCards).not.toHaveBeenCalled();
    expect(screen.getByRole('heading', {name: 'Review: Biology'})).toBeInTheDocument();
  });

  it('opens with the card the reader picked', async () => {
    mocks.listDueCards.mockResolvedValue([firstCard, secondCard]);
    render(<ReviewSession firstReviewItemId={6} />);

    expect(await screen.findByRole('region', {name: 'Front of the card'})).toHaveTextContent('Second question');
  });

  it('starts on the front, with no ratings yet', async () => {
    mocks.listDueCards.mockResolvedValue([firstCard, secondCard]);
    render(<ReviewSession />);

    expect(await screen.findByRole('region', {name: 'Front of the card'})).toHaveTextContent('What is ATP?');
    expect(screen.queryByRole('region', {name: 'Back of the card'})).not.toBeInTheDocument();
    expect(screen.queryByRole('group', {name: 'Rate this card'})).not.toBeInTheDocument();
    expect(screen.queryByRole('button', {name: /Next card/})).not.toBeInTheDocument();
    expect(screen.getByText('0 done, 2 left')).toBeInTheDocument();
  });

  it('flips with Show answer: the back replaces the front and Good comes marked', async () => {
    mocks.listDueCards.mockResolvedValue([firstCard, secondCard]);
    const user = userEvent.setup();
    render(<ReviewSession />);
    await screen.findByText('What is ATP?');

    await flip(user);

    expect(screen.getByRole('region', {name: 'Back of the card'})).toHaveTextContent('Adenosine triphosphate');
    expect(screen.queryByRole('region', {name: 'Front of the card'})).not.toBeInTheDocument();
    expect(screen.getByRole('radio', {name: /Good/})).toBeChecked();
    expect(screen.getByRole('radio', {name: /Hard/})).not.toBeChecked();
    expect(screen.getByRole('button', {name: /Next card/})).toHaveFocus();
    expect(screen.queryByRole('button', {name: /Show answer/})).not.toBeInTheDocument();
    expect(mocks.rateCard).not.toHaveBeenCalled();
  });

  it('flips with a click on the card', async () => {
    mocks.listDueCards.mockResolvedValue([firstCard]);
    const user = userEvent.setup();
    render(<ReviewSession />);

    await user.click(await screen.findByText('What is ATP?'));

    expect(screen.getByRole('region', {name: 'Back of the card'})).toBeInTheDocument();
  });

  it('shows when each rating brings the card back', async () => {
    mocks.listDueCards.mockResolvedValue([firstCard]);
    const user = userEvent.setup();
    render(<ReviewSession />);
    await screen.findByText('What is ATP?');
    await flip(user);

    await waitFor(() => expect(screen.getByRole('button', {name: /Again/})).toHaveTextContent('<1m'));
    expect(screen.getByRole('radio', {name: /Hard.*10m/})).toBeInTheDocument();
    expect(screen.getByRole('radio', {name: /Easy.*4d/})).toBeInTheDocument();
  });

  it('only marks Hard, Good and Easy; Next saves the marked rating and moves on', async () => {
    mocks.listDueCards.mockResolvedValue([firstCard, secondCard]);
    const user = userEvent.setup();
    render(<ReviewSession />);
    await screen.findByText('What is ATP?');
    await flip(user);

    await user.click(screen.getByRole('radio', {name: /Easy/}));
    expect(mocks.rateCard).not.toHaveBeenCalled();
    expect(screen.getByRole('region', {name: 'Back of the card'})).toHaveTextContent('Adenosine triphosphate');

    await user.click(screen.getByRole('button', {name: /Next card/}));

    expect(await screen.findByRole('region', {name: 'Front of the card'})).toHaveTextContent('Second question');
    expect(mocks.rateCard).toHaveBeenCalledTimes(1);
    expect(mocks.rateCard).toHaveBeenCalledWith(5, 'easy');
    expect(screen.getByText('1 done, 1 left')).toBeInTheDocument();
    expect(screen.getByRole('button', {name: /Show answer/})).toHaveFocus();
  });

  it('saves Good when Next is pressed without changing the rating', async () => {
    mocks.listDueCards.mockResolvedValue([firstCard, secondCard]);
    const user = userEvent.setup();
    render(<ReviewSession />);
    await screen.findByText('What is ATP?');
    await flip(user);
    await user.click(screen.getByRole('button', {name: /Next card/}));

    await waitFor(() => expect(mocks.rateCard).toHaveBeenCalledWith(5, 'good'));
  });

  it('brings a card back only with Again: it turns to its front and returns after the others', async () => {
    mocks.listDueCards.mockResolvedValue([firstCard, secondCard]);
    const user = userEvent.setup();
    render(<ReviewSession />);
    await screen.findByText('What is ATP?');
    await flip(user);

    await user.click(screen.getByRole('button', {name: /Again/}));

    expect(await screen.findByRole('region', {name: 'Front of the card'})).toHaveTextContent('Second question');
    expect(mocks.rateCard).toHaveBeenCalledWith(5, 'again');
    expect(screen.getByText('0 done, 2 left')).toBeInTheDocument();

    await flip(user);
    await user.click(screen.getByRole('button', {name: /Next card/}));

    expect(await screen.findByRole('region', {name: 'Front of the card'})).toHaveTextContent('What is ATP?');
    expect(screen.getByText('1 done, 1 left')).toBeInTheDocument();
  });

  it('turns the only card back to its front on Again', async () => {
    mocks.listDueCards.mockResolvedValue([firstCard]);
    const user = userEvent.setup();
    render(<ReviewSession />);
    await screen.findByText('What is ATP?');
    await flip(user);

    await user.click(screen.getByRole('button', {name: /Again/}));

    expect(await screen.findByRole('region', {name: 'Front of the card'})).toHaveTextContent('What is ATP?');
    expect(screen.getByRole('button', {name: /Show answer/})).toBeInTheDocument();
    expect(screen.queryByRole('heading', {name: 'Session complete'})).not.toBeInTheDocument();
  });

  it('shows Finish on the last card and then the end of the session', async () => {
    mocks.listDueCards.mockResolvedValue([firstCard, secondCard]);
    const onExit = vi.fn();
    const user = userEvent.setup();
    render(<ReviewSession onExit={onExit} />);
    await screen.findByText('What is ATP?');
    await flip(user);
    expect(screen.queryByRole('button', {name: 'Finish'})).not.toBeInTheDocument();
    await user.click(screen.getByRole('button', {name: /Next card/}));
    await screen.findByText('Second question');
    await flip(user);

    await user.click(screen.getByRole('button', {name: 'Finish'}));

    expect(await screen.findByRole('heading', {name: 'Session complete'})).toBeInTheDocument();
    expect(screen.getByText('Reviewed 2 cards')).toBeInTheDocument();
    await user.click(screen.getByRole('button', {name: 'Done'}));
    expect(onExit).toHaveBeenCalledWith({reviewed: 2, remaining: 0, queue: []});
  });

  it('reports how far the session went when the reader exits midway', async () => {
    mocks.listDueCards.mockResolvedValue([firstCard, secondCard]);
    const onExit = vi.fn();
    const user = userEvent.setup();
    render(<ReviewSession initialReviewed={3} onExit={onExit} />);
    await screen.findByText('What is ATP?');
    expect(screen.getByText('3 done, 2 left')).toBeInTheDocument();
    await flip(user);
    await user.click(screen.getByRole('button', {name: /Next card/}));
    await screen.findByText('Second question');

    await user.click(screen.getByRole('button', {name: 'Exit'}));

    expect(onExit).toHaveBeenCalledWith({reviewed: 4, remaining: 1, queue: [secondCard]});
  });

  it('keeps the card and its answer when the rating cannot be saved', async () => {
    mocks.listDueCards.mockResolvedValue([firstCard, secondCard]);
    mocks.rateCard.mockRejectedValue(new Error('save failed'));
    const onError = vi.fn();
    const user = userEvent.setup();
    render(<ReviewSession onError={onError} />);
    await screen.findByText('What is ATP?');
    await flip(user);
    await user.click(screen.getByRole('button', {name: /Next card/}));

    await waitFor(() => expect(onError).toHaveBeenCalledWith('save failed'));
    expect(screen.getByRole('region', {name: 'Back of the card'})).toHaveTextContent('Adenosine triphosphate');
    expect(screen.getByText('0 done, 2 left')).toBeInTheDocument();
  });

  it('ignores a second Next while the rating is being saved', async () => {
    mocks.listDueCards.mockResolvedValue([firstCard, secondCard]);
    let resolveRate: (() => void) | undefined;
    mocks.rateCard.mockImplementation(
      () =>
        new Promise<void>((resolve) => {
          resolveRate = resolve;
        }),
    );
    const user = userEvent.setup();
    render(<ReviewSession />);
    await screen.findByText('What is ATP?');
    await flip(user);

    const next = screen.getByRole('button', {name: /Next card/});
    await user.click(next);
    press('Enter');
    press('1');

    expect(mocks.rateCard).toHaveBeenCalledTimes(1);
    expect(next).toBeDisabled();
    resolveRate?.();
    expect(await screen.findByText('Second question')).toBeInTheDocument();
    expect(mocks.rateCard).toHaveBeenCalledTimes(1);
  });
});

describe('ReviewSession keyboard', () => {
  it('flips with Space and moves on with Space again', async () => {
    mocks.listDueCards.mockResolvedValue([firstCard, secondCard]);
    render(<ReviewSession />);
    await screen.findByText('What is ATP?');

    press(' ');
    expect(screen.getByRole('region', {name: 'Back of the card'})).toBeInTheDocument();
    expect(mocks.rateCard).not.toHaveBeenCalled();

    // Focus is on Next after the flip; Space there is the button's own click.
    const user = userEvent.setup();
    await user.keyboard(' ');

    expect(await screen.findByText('Second question')).toBeInTheDocument();
    expect(mocks.rateCard).toHaveBeenCalledTimes(1);
    expect(mocks.rateCard).toHaveBeenCalledWith(5, 'good');
  });

  it('marks a rating with 2, 3 and 4 without moving on, and Enter saves it', async () => {
    mocks.listDueCards.mockResolvedValue([firstCard, secondCard]);
    render(<ReviewSession />);
    await screen.findByText('What is ATP?');
    press('Enter');

    press('2');
    expect(screen.getByRole('radio', {name: /Hard/})).toBeChecked();
    press('4');
    expect(screen.getByRole('radio', {name: /Easy/})).toBeChecked();
    expect(mocks.rateCard).not.toHaveBeenCalled();
    expect(screen.getByRole('region', {name: 'Back of the card'})).toBeInTheDocument();

    act(() => {
      (document.activeElement as HTMLElement | null)?.blur();
    });
    press('Enter');

    await waitFor(() => expect(mocks.rateCard).toHaveBeenCalledWith(5, 'easy'));
    expect(await screen.findByText('Second question')).toBeInTheDocument();
  });

  it('sends the card back with 1', async () => {
    mocks.listDueCards.mockResolvedValue([firstCard, secondCard]);
    render(<ReviewSession />);
    await screen.findByText('What is ATP?');
    press(' ');

    press('1');

    await waitFor(() => expect(mocks.rateCard).toHaveBeenCalledWith(5, 'again'));
    expect(await screen.findByRole('region', {name: 'Front of the card'})).toHaveTextContent('Second question');
  });

  it('does not rate with the number keys before the card is flipped', async () => {
    mocks.listDueCards.mockResolvedValue([firstCard]);
    render(<ReviewSession />);
    await screen.findByText('What is ATP?');

    press('1');
    press('3');

    expect(mocks.rateCard).not.toHaveBeenCalled();
    expect(screen.getByRole('region', {name: 'Front of the card'})).toBeInTheDocument();
  });

  it('leaves keys alone while the reader types in a field or holds a modifier', async () => {
    mocks.listDueCards.mockResolvedValue([firstCard]);
    render(
      <>
        <input aria-label="Elsewhere" />
        <ReviewSession />
      </>,
    );
    await screen.findByText('What is ATP?');

    const user = userEvent.setup();
    await user.type(screen.getByRole('textbox', {name: 'Elsewhere'}), ' ');
    act(() => {
      window.dispatchEvent(new KeyboardEvent('keydown', {key: ' ', ctrlKey: true, bubbles: true}));
    });

    expect(screen.getByRole('region', {name: 'Front of the card'})).toBeInTheDocument();
  });

  it('moves the selection between Hard, Good and Easy with the arrow keys', async () => {
    mocks.listDueCards.mockResolvedValue([firstCard]);
    const user = userEvent.setup();
    render(<ReviewSession />);
    await screen.findByText('What is ATP?');
    await flip(user);

    screen.getByRole('radio', {name: /Good/}).focus();
    await user.keyboard('{ArrowRight}');

    expect(screen.getByRole('radio', {name: /Easy/})).toBeChecked();
    expect(mocks.rateCard).not.toHaveBeenCalled();
  });
});
