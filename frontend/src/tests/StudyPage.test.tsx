import '@testing-library/jest-dom/vitest';
import {cleanup, render, screen, waitFor, within} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {afterEach, beforeEach, describe, expect, it, vi} from 'vitest';
import {StudyPage} from '../components/study/StudyPage';
import {Titlebar} from '../components/Titlebar';
import {placementsByNote} from '../lib/notebooks';
import type {NotePlacement} from '../lib/notebooks';
import css from '../styles/ui.css?raw';
import {notes, shelf} from './notebookFixtures';

const mocks = vi.hoisted(() => ({
  studyIndicators: vi.fn(),
  studyMetrics: vi.fn(),
  enemModelStatus: vi.fn(),
}));

vi.mock('../../wailsjs/go/main/App', () => ({
  CountDueCardsByNote: vi.fn(async () => ({})),
  ListDueCards: vi.fn(async () => []),
  ListDueCardsForNotes: vi.fn(async () => []),
  ListNotesOutOfReview: vi.fn(async () => []),
  SetNoteInReview: vi.fn(),
  StudyIndicators: mocks.studyIndicators,
  StudyMetrics: mocks.studyMetrics,
  ENEMModelStatus: mocks.enemModelStatus,
}));

const fsrs = {reviews: 2, logLoss: 0.31, constantLogLoss: 0.45, real: true};
const area = {
  area: 'natureza',
  cards: 2,
  reviews: 3,
  retention: 2 / 3,
  meanRetrievability: 0.91,
  quizAnswered: 4,
  quizCorrect: 3,
  quizAccuracy: 0.75,
};
const empty = {
  ...area,
  area: 'matematica',
  cards: 0,
  reviews: 0,
  retention: 0,
  meanRetrievability: 0,
  quizAnswered: 1,
  quizCorrect: 0,
  quizAccuracy: 0,
};

function renderPage() {
  const onError = vi.fn();
  render(
    <StudyPage
      notes={notes}
      notebooks={shelf}
      placements={placementsByNote(shelf)}
      onStartReview={vi.fn()}
      onNewFlashcards={vi.fn()}
      onManageFlashcards={vi.fn()}
      onSetInReview={vi.fn(async () => {})}
      onError={onError}
    />,
  );
  return onError;
}

beforeEach(() => {
  mocks.enemModelStatus.mockResolvedValue({published: true, installed: true, questions: 393, classifier: 'x'});
  mocks.studyIndicators.mockResolvedValue({areas: [area, empty], fsrs, real: true});
  mocks.studyMetrics.mockResolvedValue({
    cards: 12,
    reviewedCards: 5,
    reviews: 10,
    retention: 0.8,
    meanRetrievability: 0.9,
    quizzesDone: 2,
    quizAnswered: 0,
    quizCorrect: 0,
    quizAccuracy: 0,
    studyDays: 4,
    streakDays: 3,
    activity: [
      {date: '2026-12-09', reviews: 1},
      {date: '2026-12-10', reviews: 4},
    ],
  });
});

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
});

describe('StudyPage', () => {
  it('opens on the review, with the metrics in pages of their own', async () => {
    renderPage();
    expect(await screen.findByRole('tab', {name: 'ENEM'})).toBeInTheDocument();
    expect(screen.getByRole('tab', {name: 'Review'})).toHaveAttribute('aria-selected', 'true');
    expect(screen.getByRole('heading', {level: 1, name: 'Study'})).toBeInTheDocument();
    expect(screen.queryByRole('region', {name: 'Study indicators'})).not.toBeInTheDocument();
  });

  it('shows the general metrics, with a dash where nothing was counted', async () => {
    const user = userEvent.setup();
    renderPage();
    await user.click(screen.getByRole('tab', {name: 'General metrics'}));
    expect(await screen.findByRole('group', {name: 'Streak'})).toHaveTextContent('3 days');
    expect(screen.getByRole('group', {name: 'Retention'})).toHaveTextContent('80%');
    expect(screen.getByRole('group', {name: 'Quiz accuracy'})).toHaveTextContent('—');
    const days = within(screen.getByRole('region', {name: 'Reviews in the last 14 days'})).getAllByRole('listitem');
    expect(days.map((day) => day.textContent)).toEqual([
      expect.stringMatching(/9.*: 1 review$/),
      expect.stringMatching(/10.*: 4 reviews$/),
    ]);
  });

  it('shows the ENEM metrics in total and per area', async () => {
    const user = userEvent.setup();
    renderPage();
    await user.click(await screen.findByRole('tab', {name: 'ENEM'}));
    expect(await screen.findByRole('group', {name: 'Quiz accuracy'})).toHaveTextContent('60%');
    const natureza = screen.getByRole('row', {name: /Natureza/});
    for (const value of ['67%', '91%', '75%']) expect(natureza).toHaveTextContent(value);
    expect(screen.getByRole('row', {name: /Matemática/})).toHaveTextContent('—');
    expect(screen.getByText(/FSRS log loss 0.310 vs constant 0.450/)).toBeInTheDocument();
  });

  it('says so when there is no ENEM study data', async () => {
    mocks.studyIndicators.mockResolvedValue({areas: [], fsrs: {...fsrs, reviews: 0}, real: true});
    const user = userEvent.setup();
    renderPage();
    await user.click(await screen.findByRole('tab', {name: 'ENEM'}));
    expect(await screen.findByText(/Nothing here yet\./)).toBeInTheDocument();
  });

  it('has no ENEM page while the ENEM model is not installed', async () => {
    mocks.enemModelStatus.mockResolvedValue({published: true, installed: false, questions: 0, classifier: ''});
    renderPage();
    await waitFor(() => expect(mocks.enemModelStatus).toHaveBeenCalled());
    expect(screen.queryByRole('tab', {name: 'ENEM'})).not.toBeInTheDocument();
  });

  it('reports metrics that cannot be read', async () => {
    mocks.studyMetrics.mockRejectedValue(new Error('database is locked'));
    const user = userEvent.setup();
    const onError = renderPage();
    await user.click(screen.getByRole('tab', {name: 'General metrics'}));
    await waitFor(() => expect(onError).toHaveBeenCalledWith('database is locked'));
  });

  it('moves between pages with the arrow keys', async () => {
    const user = userEvent.setup();
    renderPage();
    screen.getByRole('tab', {name: 'Review'}).focus();
    await user.keyboard('{ArrowRight}');
    expect(screen.getByRole('tab', {name: 'General metrics'})).toHaveFocus();
    expect(await screen.findByRole('heading', {level: 1, name: 'General metrics'})).toBeInTheDocument();
  });
});

describe('the title bar tabs', () => {
  beforeEach(() => {
    vi.stubGlobal(
      'ResizeObserver',
      class {
        observe() {}
        disconnect() {}
      },
    );
  });
  afterEach(() => vi.unstubAllGlobals());

  it('take the colour of the notebook only when it has one', () => {
    const place = (color: NotePlacement['color']): NotePlacement => ({
      notebook: 'A',
      section: '',
      title: 'A',
      color,
      loose: false,
    });
    render(
      <Titlebar
        activeNoteID={1}
        openTabs={[1, 2].map((id) => ({id, title: `Note ${id}`}))}
        placements={
          new Map([
            [1, place('coral')],
            [2, place('neutral')],
          ])
        }
        onCloseTab={() => {}}
        theme="dark"
        onSelectTab={() => {}}
        onToggleTheme={() => {}}
      />,
    );
    const tab = (name: string) => screen.getByRole('tab', {name}).parentElement!;
    expect(tab('Note 1')).toHaveClass('lb-n2');
    expect(tab('Note 2').className).not.toMatch(/lb-n\d/);
    expect(css).toMatch(/\.lb-tab\.on \{[^}]*var\(--nbc, transparent\)/);
  });
});

it('draws the checkbox instead of leaving it to the webview', () => {
  expect(css).toMatch(/:where\(input\[type='checkbox'\]\) \{\s*appearance: none;/);
});
