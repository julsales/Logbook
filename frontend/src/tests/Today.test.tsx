import '@testing-library/jest-dom/vitest';
import {cleanup, render, screen, within} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {afterEach, describe, expect, it, vi} from 'vitest';
import {Today} from '../components/today/Today';
import {placementsByNote} from '../lib/notebooks';
import {notebook, notes, shelf} from './notebookFixtures';

afterEach(cleanup);

function renderToday(overrides: Partial<Parameters<typeof Today>[0]> = {}) {
  const handlers = {
    onNewNote: vi.fn(),
    onImport: vi.fn(),
    onOpenNote: vi.fn(),
    onReview: vi.fn(),
    onOpenNotebook: vi.fn(),
    onAllNotebooks: vi.fn(),
    onToggleFavorite: vi.fn(),
  };
  render(
    <Today
      notes={notes}
      notebooks={shelf}
      placements={placementsByNote(shelf)}
      dueCount={12}
      today={new Date(2026, 10, 3)}
      {...handlers}
      {...overrides}
    />,
  );
  return handlers;
}

describe('Today', () => {
  it('shows text placeholders while the library is read, never the empty state', () => {
    renderToday({loading: true, notes: [], notebooks: []});

    expect(screen.getByRole('heading', {level: 1, name: 'Today'})).toBeInTheDocument();
    const status = screen.getByRole('status');
    expect(status).toHaveTextContent('Loading your notes…');
    expect(status.querySelectorAll('.lb-skl').length).toBeGreaterThan(4);
    expect(screen.queryByRole('heading', {name: 'What are you studying?'})).not.toBeInTheDocument();
    expect(screen.queryByText('Recent notes')).not.toBeInTheDocument();
  });

  it('shows the date, the last note to keep writing and the cards due', async () => {
    const user = userEvent.setup();
    const handlers = renderToday();

    expect(screen.getByRole('heading', {level: 1, name: 'Today'})).toBeInTheDocument();
    expect(screen.getByText('Tuesday, 3 November')).toBeInTheDocument();

    await user.click(screen.getByRole('button', {name: 'Keep writing Cell respiration'}));
    expect(handlers.onOpenNote).toHaveBeenCalledWith(1);
    await user.click(screen.getByRole('button', {name: 'Review 12 cards due Start'}));
    expect(handlers.onReview).toHaveBeenCalled();
    await user.click(screen.getByRole('button', {name: 'New note'}));
    expect(handlers.onNewNote).toHaveBeenCalled();
  });

  it('shows at most four notebooks, favourites first, and All notebooks as the fifth button', async () => {
    const user = userEvent.setup();
    const handlers = renderToday();
    const strip = screen.getByRole('region', {name: 'Notebooks'});

    const names = within(strip)
      .getAllByRole('button')
      .filter((button) => !button.hasAttribute('aria-pressed'))
      .map((button) => button.textContent);
    expect(names).toEqual(['Biology', 'History', 'Chemistry', 'Math', 'All notebooks']);
    expect(within(strip).queryByRole('button', {name: 'University'})).not.toBeInTheDocument();

    expect(within(strip).getByRole('button', {name: 'Favorite Biology'})).toHaveAttribute('aria-pressed', 'true');
    const mathStar = within(strip).getByRole('button', {name: 'Favorite Math'});
    expect(mathStar).toHaveAttribute('aria-pressed', 'false');
    await user.click(mathStar);
    expect(handlers.onToggleFavorite).toHaveBeenCalledWith(shelf[3]);

    await user.click(within(strip).getByRole('button', {name: 'History'}));
    expect(handlers.onOpenNotebook).toHaveBeenCalledWith(shelf[1]);
    await user.click(within(strip).getByRole('button', {name: 'All notebooks'}));
    expect(handlers.onAllNotebooks).toHaveBeenCalled();
  });

  it('gives Loose notes a place in the strip only when it has room and notes', () => {
    renderToday({notebooks: [shelf[0], shelf[5]]});
    const strip = screen.getByRole('region', {name: 'Notebooks'});
    expect(within(strip).getByRole('button', {name: 'Loose notes'})).toBeInTheDocument();
    cleanup();

    renderToday({notebooks: [shelf[0], notebook({name: '', loose: true, color: 'neutral'})]});
    expect(
      within(screen.getByRole('region', {name: 'Notebooks'})).queryByRole('button', {name: 'Loose notes'}),
    ).not.toBeInTheDocument();
  });

  it('lists the four most recent notes with their notebook and date', async () => {
    const user = userEvent.setup();
    const handlers = renderToday();
    const recent = screen.getByRole('region', {name: 'Recent notes'});

    const cards = within(recent)
      .getAllByRole('listitem')
      .map((item) => within(item).getAllByRole('button')[0]);
    expect(cards.map((card) => within(card).getByText(/./, {selector: 'b'}).textContent)).toEqual([
      'Cell respiration',
      'French Revolution',
      'Vectors and matrices',
      'Reading list',
    ]);
    expect(cards[1]).toHaveAccessibleName('French Revolution Notebook: History · edited 1 Nov');
    expect(cards[3]).toHaveAccessibleName('Reading list Notebook: Loose notes · edited 28 Oct');
    // The band takes the notebook's colour; a loose note is neutral.
    expect(cards[1]).toHaveClass('lb-n2');
    expect(cards[3]).toHaveClass('lb-n0');

    await user.click(cards[2]);
    expect(handlers.onOpenNote).toHaveBeenCalledWith(7);
  });

  it('says so when no card is due, and stays quiet while the count is unknown', () => {
    renderToday({dueCount: 0});
    expect(screen.getByRole('button', {name: 'Review No cards due Start'})).toBeInTheDocument();
    cleanup();
    renderToday({dueCount: undefined});
    expect(screen.getByRole('button', {name: 'Review Flashcards Start'})).toBeInTheDocument();
  });

  it('asks what to study when there are no notes and no notebooks', async () => {
    const user = userEvent.setup();
    const handlers = renderToday({notes: [], notebooks: [notebook({name: '', loose: true, color: 'neutral'})]});

    expect(screen.getByRole('heading', {level: 1, name: 'What are you studying?'})).toBeInTheDocument();
    expect(screen.queryByRole('heading', {name: 'Today'})).not.toBeInTheDocument();
    expect(screen.queryByRole('progressbar')).not.toBeInTheDocument();
    await user.click(screen.getByRole('button', {name: 'New note'}));
    await user.click(screen.getByRole('button', {name: 'Import'}));
    expect(handlers.onNewNote).toHaveBeenCalledTimes(1);
    expect(handlers.onImport).toHaveBeenCalledTimes(1);
  });

  it('shows a model download running in the background on the empty screen', () => {
    renderToday({notes: [], notebooks: [], modelDownload: {model: 'gemma3:4b', percent: 40}});

    expect(screen.getByText('gemma3:4b')).toBeInTheDocument();
    expect(screen.getByRole('progressbar', {name: 'Model download'})).toHaveAttribute('aria-valuenow', '40');
  });

  it('keeps the regular screen for a workspace that has notebooks but no notes yet', () => {
    renderToday({notes: [], notebooks: [notebook({name: 'Biology'})]});

    expect(screen.getByRole('heading', {level: 1, name: 'Today'})).toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Start writing A new note'})).toBeInTheDocument();
    expect(screen.queryByRole('region', {name: 'Recent notes'})).not.toBeInTheDocument();
  });
});
