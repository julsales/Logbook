import '@testing-library/jest-dom/vitest';
import {act, cleanup, render, screen, waitFor, within} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {afterEach, beforeEach, describe, expect, it, vi} from 'vitest';
import {QuizSuggestion} from '../components/quiz/QuizSuggestion';
import {resetQuizGeneration, startQuizGeneration} from '../components/quiz/quizGeneration';
import {emitWailsEvent, resetWailsEventMock} from './wailsEventMock';

const mocks = vi.hoisted(() => ({
  cancelOperation: vi.fn(),
  confirmQuizDraft: vi.fn(),
  dismissQuizDraft: vi.fn(),
  dismissQuizDraftItem: vi.fn(),
  keepQuizDraftItem: vi.fn(),
  selectedChatModel: vi.fn(),
  startQuizAttempt: vi.fn(),
  startQuizGeneration: vi.fn(),
}));

vi.mock('../lib/wailsEvents', async () => {
  const mock = await import('./wailsEventMock');
  return {onWailsEvent: mock.onWailsEvent};
});

vi.mock('../../wailsjs/go/main/App', () => ({
  CancelOperation: mocks.cancelOperation,
  ConfirmQuizDraft: mocks.confirmQuizDraft,
  DismissQuizDraft: mocks.dismissQuizDraft,
  DismissQuizDraftItem: mocks.dismissQuizDraftItem,
  KeepQuizDraftItem: mocks.keepQuizDraftItem,
  ENEMModelStatus: vi.fn(),
  ListENEMDerivedQuestions: vi.fn(),
  SelectedChatModel: mocks.selectedChatModel,
  StartQuizAttempt: mocks.startQuizAttempt,
  StartQuizGeneration: mocks.startQuizGeneration,
}));

// What the app sends: the draft never carries an answer. The extra fields
// stand for a payload that did, to prove the preview would not print them.
const DRAFT = {
  quizId: 77,
  noteId: 41,
  title: 'Cell respiration',
  kind: 'general',
  items: [
    {
      type: 'multiple_choice',
      prompt: 'Why does the electron transport chain need oxygen?',
      alternatives: ['To accept electrons', 'To split glucose'],
      answer: 'SECRET-ANSWER',
      explanation: 'SECRET-EXPLANATION',
    },
    {type: 'typed', prompt: 'The Krebs cycle happens in the ____ of the mitochondria.', alternatives: []},
    {type: 'typed', prompt: 'What does ATP synthase do?', alternatives: []},
  ],
};

async function generate(rejected = 0, kind: 'general' | 'enem' = 'general') {
  await act(async () => {
    await startQuizGeneration(41, kind);
  });
  act(() => emitWailsEvent('quiz:generation:done', {jobId: 'job-quiz', noteId: 41, kind, draft: DRAFT, rejected}));
}

beforeEach(() => {
  mocks.selectedChatModel.mockResolvedValue('gemma3:4b');
  mocks.startQuizGeneration.mockResolvedValue('job-quiz');
  mocks.confirmQuizDraft.mockResolvedValue({id: 77, noteId: 41, title: 'Cell respiration', kind: 'general'});
  mocks.dismissQuizDraft.mockResolvedValue(undefined);
  mocks.dismissQuizDraftItem.mockResolvedValue(undefined);
  mocks.keepQuizDraftItem.mockResolvedValue({id: 88, noteId: 41, title: 'Cell respiration', kind: 'general'});
  mocks.startQuizAttempt.mockResolvedValue({attempt: {id: 9, quizId: 77}, questions: [{id: 1, prompt: 'Q'}]});
});

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
  resetWailsEventMock();
  resetQuizGeneration();
});

describe('QuizSuggestion', () => {
  it('shows nothing until a quiz is being written', () => {
    const {container} = render(<QuizSuggestion noteId={41} />);
    expect(container).toBeEmptyDOMElement();
  });

  it('asks the model with the selected model and says it is writing', async () => {
    render(<QuizSuggestion noteId={41} />);
    await act(async () => {
      await startQuizGeneration(41, 'general');
    });

    expect(mocks.startQuizGeneration).toHaveBeenCalledWith(
      expect.objectContaining({noteId: 41, modelId: 'gemma3:4b', kind: 'general'}),
    );
    const working = screen.getByTestId('quiz-suggestion-working');
    expect(within(working).getByRole('status')).toHaveTextContent('Writing a quiz…');
    expect(working.querySelector('.lb-dots')).toHaveAttribute('aria-hidden', 'true');
    expect(working.querySelector('.lb-sk')).toHaveAttribute('aria-hidden', 'true');
    expect(working.querySelectorAll('.lb-skl')).toHaveLength(4);
    expect(working.querySelector('.lb-spin')).toBeNull();
    // Only ENEM quizzes show the stage progress bar and time estimate.
    expect(screen.queryByTestId('enem-quiz-progress')).not.toBeInTheDocument();

    await userEvent.setup().click(screen.getByRole('button', {name: 'Stop'}));
    expect(mocks.cancelOperation).toHaveBeenCalledWith('job-quiz');
    expect(screen.queryByText('Writing a quiz…')).not.toBeInTheDocument();
  });

  it('previews the questions and their types, never the answers', async () => {
    render(<QuizSuggestion noteId={41} />);
    await generate();

    const preview = screen.getByRole('region', {name: 'Suggested quiz'});
    expect(within(preview).getByText('Not started yet')).toBeInTheDocument();
    expect(within(preview).getByText(/^3 questions from this note\. Answers stay hidden/)).toBeInTheDocument();
    const rows = within(preview).getAllByRole('listitem');
    expect(rows.map((row) => row.textContent)).toEqual([
      'Why does the electron transport chain need oxygen?Multiple choice',
      'The Krebs cycle happens in the ____ of the mitochondria.Fill the blank',
      'What does ATP synthase do?Typed answer',
    ]);
    expect(preview).not.toHaveTextContent(/SECRET/);
    expect(mocks.confirmQuizDraft).not.toHaveBeenCalled();
  });

  it('says how many questions were rejected', async () => {
    render(<QuizSuggestion noteId={41} />);
    await generate(2);
    expect(
      screen.getByText('2 questions the model wrote were left out: they did not pass the check.'),
    ).toBeInTheDocument();
  });

  it('says nothing about rejected questions when there were none', async () => {
    render(<QuizSuggestion noteId={41} />);
    await generate(0);
    expect(screen.queryByText(/left out/)).not.toBeInTheDocument();
  });

  it('saves the draft and starts the attempt on Start quiz', async () => {
    const onStarted = vi.fn();
    const onSaved = vi.fn();
    const user = userEvent.setup();
    render(<QuizSuggestion noteId={41} onStarted={onStarted} onSaved={onSaved} />);
    await generate();

    await user.click(screen.getByRole('button', {name: 'Start quiz'}));

    await waitFor(() => expect(mocks.confirmQuizDraft).toHaveBeenCalledWith(77));
    await waitFor(() => expect(mocks.startQuizAttempt).toHaveBeenCalledWith(77));
    expect(onSaved).toHaveBeenCalled();
    expect(onStarted).toHaveBeenCalledWith({attempt: {id: 9, quizId: 77}, questions: [{id: 1, prompt: 'Q'}]});
    expect(screen.queryByRole('region', {name: 'Suggested quiz'})).not.toBeInTheDocument();
  });

  it('deletes the draft on Dismiss', async () => {
    const user = userEvent.setup();
    render(<QuizSuggestion noteId={41} />);
    await generate();

    await user.click(screen.getByRole('button', {name: 'Dismiss'}));

    await waitFor(() => expect(mocks.dismissQuizDraft).toHaveBeenCalledWith(77));
    expect(mocks.confirmQuizDraft).not.toHaveBeenCalled();
    await waitFor(() => expect(screen.queryByRole('region', {name: 'Suggested quiz'})).not.toBeInTheDocument());
  });

  it('keeps the draft while the panel is closed and opened again', async () => {
    const {unmount} = render(<QuizSuggestion noteId={41} />);
    await act(async () => {
      await startQuizGeneration(41, 'enem');
    });
    expect(screen.getByText('Writing an ENEM quiz…')).toBeInTheDocument();
    unmount();

    act(() => emitWailsEvent('quiz:generation:done', {jobId: 'job-quiz', noteId: 41, kind: 'enem', draft: DRAFT}));
    render(<QuizSuggestion noteId={41} />);
    expect(screen.getByRole('button', {name: 'Start quiz'})).toBeInTheDocument();
  });

  it('shows the reason when the model could not write a quiz', async () => {
    render(<QuizSuggestion noteId={41} />);
    await act(async () => {
      await startQuizGeneration(41, 'general');
    });
    act(() =>
      emitWailsEvent('quiz:generation:error', {
        jobId: 'job-quiz',
        noteId: 41,
        message: 'the model returned no valid question',
      }),
    );

    expect(screen.getByRole('alert')).toHaveTextContent('the model returned no valid question');
    expect(screen.queryByText('Writing a quiz…')).not.toBeInTheDocument();
  });

  it('ignores the events of another note', async () => {
    render(<QuizSuggestion noteId={41} />);
    await act(async () => {
      await startQuizGeneration(41, 'general');
    });
    act(() => emitWailsEvent('quiz:generation:done', {jobId: 'other', noteId: 42, draft: DRAFT}));
    expect(screen.getByText('Writing a quiz…')).toBeInTheDocument();
    expect(screen.queryByRole('button', {name: 'Start quiz'})).not.toBeInTheDocument();
  });

  it('labels each ENEM draft question as Original ENEM or Generated', async () => {
    render(<QuizSuggestion noteId={41} />);
    await act(async () => {
      await startQuizGeneration(41, 'enem');
    });
    act(() =>
      emitWailsEvent('quiz:generation:done', {
        jobId: 'job-quiz',
        noteId: 41,
        kind: 'enem',
        draft: {
          quizId: 78,
          noteId: 41,
          title: 'ENEM: Fotossíntese',
          kind: 'enem',
          items: [
            {
              type: 'multiple_choice',
              prompt: 'Qual processo libera O2?',
              alternatives: ['A', 'B', 'C', 'D', 'E'],
              area: 'natureza',
              origin: 'enem',
            },
            {
              type: 'multiple_choice',
              prompt: 'Onde ocorre a fotossíntese?',
              alternatives: ['A', 'B', 'C', 'D', 'E'],
              area: 'natureza',
              origin: 'generated',
            },
          ],
        },
      }),
    );

    const rows = within(screen.getByRole('region', {name: 'Suggested quiz'})).getAllByRole('listitem');
    expect(within(rows[0]).getByText('Original ENEM')).toBeInTheDocument();
    expect(within(rows[1]).getByText('Generated')).toBeInTheDocument();
  });

  it('accepts and saves the quiz without starting it on Accept all', async () => {
    const onStarted = vi.fn();
    const onSaved = vi.fn();
    const user = userEvent.setup();
    render(<QuizSuggestion noteId={41} onStarted={onStarted} onSaved={onSaved} />);
    await generate();

    await user.click(screen.getByRole('button', {name: 'Accept all'}));

    await waitFor(() => expect(mocks.confirmQuizDraft).toHaveBeenCalledWith(77));
    expect(onSaved).toHaveBeenCalled();
    expect(mocks.startQuizAttempt).not.toHaveBeenCalled();
    expect(onStarted).not.toHaveBeenCalled();
    expect(screen.queryByRole('region', {name: 'Suggested quiz'})).not.toBeInTheDocument();
  });

  it('shows stage progress and a time estimate while an ENEM quiz is being written', async () => {
    let now = 10_000;
    const nowSpy = vi.spyOn(Date, 'now').mockImplementation(() => now);
    try {
      const {unmount} = render(<QuizSuggestion noteId={41} />);
      await act(async () => {
        await startQuizGeneration(41, 'enem');
      });

      const working = screen.getByTestId('quiz-suggestion-working');
      const progress = screen.getByTestId('enem-quiz-progress');
      expect(within(progress).getByRole('progressbar')).toHaveClass('ind');
      expect(progress).toHaveTextContent('May take a few minutes');
      // ENEM generation already has a progress bar, so no redundant skeleton loader is shown.
      expect(working.querySelector('.lb-sk')).toBeNull();

      // Deriving phase updates the bar into 0-20% and keeps the honest message.
      now += 6_000;
      act(() =>
        emitWailsEvent('operation:progress', {
          JobID: 'job-quiz',
          Current: 2,
          Total: 4,
          DisplayLabel: 'deriving ENEM questions',
        }),
      );
      expect(within(progress).getByRole('progressbar')).toHaveAttribute('aria-valuenow', '10');
      expect(progress).toHaveTextContent('Generating questions (2 of 4)');
      expect(progress).toHaveTextContent('May take a few minutes');

      // Checking phase starts at 0/12 (loading judge), before pace is measured.
      now += 6_000;
      act(() =>
        emitWailsEvent('operation:progress', {
          JobID: 'job-quiz',
          Current: 0,
          Total: 12,
          DisplayLabel: 'checking ENEM questions',
        }),
      );
      expect(within(progress).getByRole('progressbar')).toHaveAttribute('aria-valuenow', '20');
      expect(progress).toHaveTextContent('Checking questions (0 of 12)');
      expect(progress).toHaveTextContent('Estimating time left…');

      // Candidate 1 finishes after 15s (includes judge model load) -> ~3 min left (15s * 11 = 165s).
      now += 15_000;
      act(() =>
        emitWailsEvent('operation:progress', {
          JobID: 'job-quiz',
          Current: 1,
          Total: 12,
          DisplayLabel: 'checking ENEM questions',
        }),
      );
      expect(progress).toHaveTextContent('Checking questions (1 of 12)');
      expect(progress).toHaveTextContent('~3 min left');

      // Steady-state pace: 2 more items in 10s (5s each) -> 9 left * 5s = 45s.
      now += 10_000;
      act(() =>
        emitWailsEvent('operation:progress', {
          JobID: 'job-quiz',
          Current: 3,
          Total: 12,
          DisplayLabel: 'checking ENEM questions',
        }),
      );
      expect(progress).toHaveTextContent('Checking questions (3 of 12)');
      expect(progress).toHaveTextContent('~45 s left');

      // Progress survives closing and reopening the AI panel.
      unmount();
      render(<QuizSuggestion noteId={41} />);
      expect(screen.getByTestId('enem-quiz-progress')).toHaveTextContent('Checking questions (3 of 12)');
      expect(screen.getByTestId('enem-quiz-progress')).toHaveTextContent('~45 s left');

      // Final item -> Almost done…
      now += 45_000;
      act(() =>
        emitWailsEvent('operation:progress', {
          JobID: 'job-quiz',
          Current: 12,
          Total: 12,
          DisplayLabel: 'checking ENEM questions',
        }),
      );
      expect(screen.getByTestId('enem-quiz-progress')).toHaveTextContent('Almost done…');
    } finally {
      nowSpy.mockRestore();
    }
  });

  it('lets the student keep or dismiss individual suggested questions and merge the rest', async () => {
    const onSaved = vi.fn();
    const user = userEvent.setup();
    render(<QuizSuggestion noteId={41} onSaved={onSaved} />);
    await act(async () => {
      await startQuizGeneration(41, 'enem');
    });
    act(() =>
      emitWailsEvent('quiz:generation:done', {
        jobId: 'job-quiz',
        noteId: 41,
        kind: 'enem',
        draft: {
          quizId: 77,
          noteId: 41,
          title: 'ENEM: Bio',
          kind: 'enem',
          items: [
            {id: 101, type: 'multiple_choice', prompt: 'Question 1', alternatives: ['A', 'B']},
            {id: 102, type: 'multiple_choice', prompt: 'Question 2', alternatives: ['A', 'B']},
            {id: 103, type: 'multiple_choice', prompt: 'Question 3', alternatives: ['A', 'B']},
          ],
        },
      }),
    );

    // Per-question controls are icon-only (no visible text clutter), with accessible labels.
    const dismissTwo = screen.getByRole('button', {name: 'Dismiss question 2'});
    const keepOne = screen.getByRole('button', {name: 'Keep question 1'});
    expect(dismissTwo).toHaveTextContent('');
    expect(keepOne).toHaveTextContent('');

    // Dismiss question 2 on its own.
    await user.click(dismissTwo);
    await waitFor(() => expect(mocks.dismissQuizDraftItem).toHaveBeenCalledWith(77, 102));
    expect(screen.queryByText('Question 2')).not.toBeInTheDocument();

    // Keep question 1 on its own (creates saved quiz 88).
    await user.click(keepOne);
    await waitFor(() => expect(mocks.keepQuizDraftItem).toHaveBeenCalledWith(77, 101, 0));
    expect(onSaved).toHaveBeenCalledTimes(1);
    expect(screen.queryByText('Question 1')).not.toBeInTheDocument();
    expect(screen.getByText('Question 3')).toBeInTheDocument();

    // Accept all merges the remaining question 3 into the same saved quiz 88.
    await user.click(screen.getByRole('button', {name: 'Accept all'}));
    await waitFor(() => expect(mocks.keepQuizDraftItem).toHaveBeenCalledWith(77, 103, 88));
    expect(mocks.confirmQuizDraft).not.toHaveBeenCalled();
    expect(screen.queryByRole('region', {name: 'Suggested quiz'})).not.toBeInTheDocument();
  });
});
