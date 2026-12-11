import '@testing-library/jest-dom/vitest';
import {cleanup, render, screen, waitFor, within} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {afterEach, beforeEach, describe, expect, it, vi} from 'vitest';
import {QuizRun} from '../components/quiz/QuizRun';
import type {QuizRunSource} from '../components/quiz/QuizRun';

const mocks = vi.hoisted(() => ({
  completeQuiz: vi.fn(),
  getQuizAttempt: vi.fn(),
  startQuiz: vi.fn(),
  startQuizAttempt: vi.fn(),
  submitQuizAnswer: vi.fn(),
  submitQuizChoice: vi.fn(),
}));

vi.mock('../../wailsjs/go/main/App', () => ({
  CompleteQuiz: mocks.completeQuiz,
  ENEMModelStatus: vi.fn(),
  GetQuizAttempt: mocks.getQuizAttempt,
  ListENEMDerivedQuestions: vi.fn(),
  StartQuiz: mocks.startQuiz,
  StartQuizAttempt: mocks.startQuizAttempt,
  SubmitQuizAnswer: mocks.submitQuizAnswer,
  SubmitQuizChoice: mocks.submitQuizChoice,
}));

const ALTERNATIVES = [
  'To accept electrons at the end of the chain',
  'To split glucose into pyruvate',
  'To store ATP in the matrix',
  'To build the inner membrane',
];
const MC_PROMPT = 'Why does the electron transport chain need oxygen?';
const BLANK_PROMPT = 'Fill in the missing word: The Krebs cycle happens in the ____ of the mitochondria.';

const SAVED: QuizRunSource = {kind: 'quiz', quizId: 5};

function checkedChoice(chosenIndex: number) {
  return {
    id: 31,
    type: 'multiple_choice',
    prompt: MC_PROMPT,
    alternatives: ALTERNATIVES.map((text, index) => ({text, correct: index === 0})),
    answer: ALTERNATIVES[0],
    explanation: 'Oxygen is the final electron acceptor.',
    chosenIndex,
    correct: chosenIndex === 0,
  };
}

function checkedBlank(userAnswer: string) {
  return {
    id: 32,
    type: 'typed',
    prompt: BLANK_PROMPT,
    alternatives: [],
    answer: 'matrix',
    userAnswer,
    chosenIndex: -1,
    correct: userAnswer.trim().toLowerCase() === 'matrix',
  };
}

beforeEach(() => {
  mocks.startQuizAttempt.mockResolvedValue({
    attempt: {id: 12, quizId: 5, noteId: 1, score: 0, total: 2},
    questions: [
      {id: 31, attemptId: 12, type: 'multiple_choice', prompt: MC_PROMPT, alternatives: ALTERNATIVES, sortOrder: 0},
      {id: 32, attemptId: 12, type: 'typed', prompt: BLANK_PROMPT, alternatives: [], sortOrder: 1},
    ],
  });
  mocks.submitQuizChoice.mockImplementation(async (_attempt: number, _question: number, index: number) =>
    checkedChoice(index),
  );
  mocks.submitQuizAnswer.mockImplementation(async (_attempt: number, _question: number, text: string) =>
    checkedBlank(text),
  );
  mocks.completeQuiz.mockResolvedValue({
    id: 12,
    quizId: 5,
    noteId: 1,
    score: 1,
    total: 2,
    completedAt: '2026-11-03T10:00:00Z',
    questions: [checkedChoice(1), checkedBlank('matrix')],
  });
});

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
});

describe('QuizRun multiple choice', () => {
  it('shows alternatives A to D and no answer until one is checked', async () => {
    render(<QuizRun noteId={1} source={SAVED} />);

    expect(await screen.findByText(MC_PROMPT)).toBeInTheDocument();
    expect(mocks.startQuizAttempt).toHaveBeenCalledWith(5);
    expect(screen.getByText('Question 1 of 2')).toBeInTheDocument();
    expect(screen.getAllByRole('radio')).toHaveLength(4);
    ALTERNATIVES.forEach((text, index) => {
      expect(screen.getByRole('radio', {name: `${'ABCD'[index]}: ${text}`})).not.toBeChecked();
    });
    expect(screen.getByRole('button', {name: 'Check answer'})).toBeDisabled();
    expect(screen.queryByText('Correct')).not.toBeInTheDocument();
    expect(screen.queryByText('Oxygen is the final electron acceptor.')).not.toBeInTheDocument();
  });

  it('picks with a letter or a number and checks with Enter', async () => {
    const user = userEvent.setup();
    render(<QuizRun noteId={1} source={SAVED} onOpenNote={() => {}} />);
    await screen.findByText(MC_PROMPT);

    await user.keyboard('b');
    expect(screen.getAllByRole('radio')[1]).toBeChecked();
    await user.keyboard('1');
    expect(screen.getAllByRole('radio')[0]).toBeChecked();
    await user.keyboard('2{Enter}');

    await waitFor(() => expect(mocks.submitQuizChoice).toHaveBeenCalledWith(12, 31, 1));
    const answers = await screen.findByRole('list', {name: 'Answers'});
    const rows = within(answers).getAllByRole('listitem');
    expect(rows[0]).toHaveClass('ok');
    expect(rows[0]).toHaveTextContent('Correct');
    expect(rows[1]).toHaveClass('no');
    expect(rows[1]).toHaveTextContent('Your answer');
    expect(rows[2]).toHaveClass('off');
    expect(screen.getByText('Not quite')).toBeInTheDocument();
    expect(screen.getByText('Oxygen is the final electron acceptor.')).toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'See it in the note'})).toBeInTheDocument();
  });

  it('announces the result and moves focus to Next question', async () => {
    const user = userEvent.setup();
    render(<QuizRun noteId={1} source={SAVED} />);
    await screen.findByText(MC_PROMPT);

    await user.click(screen.getAllByRole('radio')[0]);
    await user.click(screen.getByRole('button', {name: 'Check answer'}));

    const next = await screen.findByRole('button', {name: 'Next question'});
    expect(next).toHaveFocus();
    expect(screen.getByRole('status')).toHaveTextContent('Correct.');
    expect(screen.getByRole('status')).toHaveAttribute('aria-live', 'polite');
    expect(screen.getAllByRole('listitem')[0]).toHaveTextContent('Your answer, correct');
  });

  it('opens the note from the explanation', async () => {
    const onOpenNote = vi.fn();
    const user = userEvent.setup();
    render(<QuizRun noteId={1} source={SAVED} onOpenNote={onOpenNote} />);
    await screen.findByText(MC_PROMPT);

    await user.keyboard('a{Enter}');
    await user.click(await screen.findByRole('button', {name: 'See it in the note'}));
    expect(onOpenNote).toHaveBeenCalled();
  });
});

describe('QuizRun typed answers', () => {
  async function reachBlank(user: ReturnType<typeof userEvent.setup>) {
    await screen.findByText(MC_PROMPT);
    await user.keyboard('a{Enter}');
    await screen.findByRole('button', {name: 'Next question'});
    await user.keyboard('{Enter}');
    return screen.findByRole('textbox', {name: 'Missing word'});
  }

  it('puts the blank inside the sentence and focuses it', async () => {
    const user = userEvent.setup();
    render(<QuizRun noteId={1} source={SAVED} />);
    const blank = await reachBlank(user);

    expect(blank).toHaveFocus();
    expect(blank.closest('p')).toHaveTextContent('The Krebs cycle happens in the of the mitochondria.');
    expect(screen.queryByText(/Fill in the missing word/)).not.toBeInTheDocument();
    expect(screen.getByText('Question 2 of 2')).toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Check answer'})).toBeDisabled();
  });

  it('checks a typed answer with Enter, shows the answer, then the result', async () => {
    const onExit = vi.fn();
    const user = userEvent.setup();
    render(<QuizRun noteId={1} source={SAVED} onExit={onExit} />);
    const blank = await reachBlank(user);

    // A letter typed in the blank is text, not a choice.
    await user.type(blank, 'matrix{Enter}');
    await waitFor(() => expect(mocks.submitQuizAnswer).toHaveBeenCalledWith(12, 32, 'matrix'));
    expect(await screen.findByText('Correct')).toBeInTheDocument();
    expect(screen.getByText('matrix', {selector: 'b'})).toBeInTheDocument();

    await user.click(screen.getByRole('button', {name: 'See result'}));
    await waitFor(() => expect(mocks.completeQuiz).toHaveBeenCalledWith(12));

    const heading = await screen.findByRole('heading', {name: 'Quiz complete'});
    expect(heading).toHaveFocus();
    expect(screen.getByLabelText('1 out of 2 correct')).toHaveTextContent('1 / 2');
    const rows = within(screen.getByRole('list', {name: 'Questions'})).getAllByRole('listitem');
    expect(rows[0]).toHaveTextContent(`Incorrect: ${MC_PROMPT}`);
    expect(rows[0]).toHaveTextContent(`You answered ${ALTERNATIVES[1]}. The answer is ${ALTERNATIVES[0]}.`);
    expect(rows[1]).toHaveTextContent('Correct: The Krebs cycle happens in the matrix of the mitochondria.');

    await user.click(screen.getByRole('button', {name: 'Done'}));
    expect(onExit).toHaveBeenCalled();
  });

  it('starts the same quiz again on Retake', async () => {
    const user = userEvent.setup();
    mocks.startQuiz.mockResolvedValue({
      attempt: {id: 12, quizId: 5, noteId: 1},
      questions: [{id: 32, attemptId: 12, prompt: BLANK_PROMPT, answer: 'matrix', sortOrder: 0}],
    });
    render(<QuizRun noteId={1} source={{kind: 'offline'}} />);

    const blank = await screen.findByRole('textbox', {name: 'Missing word'});
    expect(mocks.startQuiz).toHaveBeenCalledWith(1);
    expect(screen.queryByText('matrix')).not.toBeInTheDocument();
    await user.type(blank, 'cytoplasm{Enter}');
    expect(await screen.findByText('Not quite')).toBeInTheDocument();
    expect(screen.getByText('matrix', {selector: 'b'})).toBeInTheDocument();
    await user.keyboard('{Enter}');

    await user.click(await screen.findByRole('button', {name: 'Retake'}));
    await waitFor(() => expect(mocks.startQuizAttempt).toHaveBeenCalledWith(5));
    expect(await screen.findByText(MC_PROMPT)).toBeInTheDocument();
  });

  it('gives a plain typed question a labelled field', async () => {
    const start = {
      attempt: {id: 14, quizId: 8, noteId: 1},
      questions: [
        {id: 41, attemptId: 14, prompt: 'Qual processo produz O2?', answer: 'Fotossíntese', area: 'natureza'},
      ],
    };
    render(<QuizRun noteId={1} source={{kind: 'started', start}} />);

    expect(await screen.findByLabelText('Your answer')).toHaveFocus();
    expect(screen.getByText('Question 1 of 1 · ENEM Natureza')).toBeInTheDocument();
    expect(screen.queryByText('Fotossíntese')).not.toBeInTheDocument();
  });
});

describe('QuizRun results and failures', () => {
  it('opens an old attempt as its result', async () => {
    mocks.getQuizAttempt.mockResolvedValue({
      id: 3,
      quizId: 5,
      noteId: 1,
      score: 2,
      total: 2,
      completedAt: '2026-11-03T10:00:00Z',
      questions: [checkedChoice(0), checkedBlank('matrix')],
    });
    render(<QuizRun noteId={1} source={{kind: 'result', attemptId: 3}} />);

    expect(await screen.findByRole('heading', {name: 'Quiz result'})).toBeInTheDocument();
    expect(mocks.getQuizAttempt).toHaveBeenCalledWith(3);
    expect(screen.getByLabelText('2 out of 2 correct')).toBeInTheDocument();
    expect(screen.getByText(/^Taken on 3 Nov/)).toBeInTheDocument();
    expect(mocks.startQuizAttempt).not.toHaveBeenCalled();
  });

  it('says why a quiz could not start and offers the way back', async () => {
    const onError = vi.fn();
    const onExit = vi.fn();
    mocks.startQuizAttempt.mockRejectedValue(new Error('this quiz has no questions yet'));
    const user = userEvent.setup();
    render(<QuizRun noteId={1} source={SAVED} onError={onError} onExit={onExit} />);

    expect(await screen.findByRole('alert')).toHaveTextContent('this quiz has no questions yet');
    expect(onError).toHaveBeenCalledWith('this quiz has no questions yet');
    await user.click(screen.getByRole('button', {name: 'Back to the note'}));
    expect(onExit).toHaveBeenCalled();
  });

  it('runs an attempt that was already started, without its answers', async () => {
    const start = {
      attempt: {id: 21, noteId: 1},
      questions: [{id: 51, attemptId: 21, prompt: 'What is ATP?', answer: 'Energy', sortOrder: 0}],
    };
    render(<QuizRun noteId={1} source={{kind: 'started', start}} />);

    expect(await screen.findByText('What is ATP?')).toBeInTheDocument();
    expect(screen.queryByText('Energy')).not.toBeInTheDocument();
    expect(mocks.startQuizAttempt).not.toHaveBeenCalled();
  });

  it('labels ENEM questions as Original ENEM or Generated while answering and in results', async () => {
    const user = userEvent.setup();
    mocks.startQuizAttempt.mockResolvedValue({
      attempt: {id: 30, quizId: 9, noteId: 1, score: 0, total: 2},
      questions: [
        {
          id: 61,
          attemptId: 30,
          type: 'multiple_choice',
          prompt: 'Qual processo libera O2?',
          alternatives: ALTERNATIVES,
          area: 'natureza',
          origin: 'enem',
          sortOrder: 0,
        },
        {
          id: 62,
          attemptId: 30,
          type: 'multiple_choice',
          prompt: 'Onde ocorre a fotossíntese?',
          alternatives: ALTERNATIVES,
          area: 'natureza',
          origin: 'generated',
          sortOrder: 1,
        },
      ],
    });
    mocks.completeQuiz.mockResolvedValue({
      id: 30,
      quizId: 9,
      noteId: 1,
      score: 2,
      total: 2,
      completedAt: '2026-11-03T10:00:00Z',
      questions: [
        {...checkedChoice(0), id: 61, prompt: 'Qual processo libera O2?', area: 'natureza', origin: 'enem'},
        {...checkedChoice(0), id: 62, prompt: 'Onde ocorre a fotossíntese?', area: 'natureza', origin: 'generated'},
      ],
    });

    render(<QuizRun noteId={1} source={{kind: 'quiz', quizId: 9}} />);
    expect(await screen.findByText('Qual processo libera O2?')).toBeInTheDocument();
    expect(screen.getByText('Original ENEM')).toBeInTheDocument();

    await user.keyboard('a{Enter}');
    await screen.findByRole('button', {name: 'Next question'});
    await user.keyboard('{Enter}');

    expect(await screen.findByText('Onde ocorre a fotossíntese?')).toBeInTheDocument();
    expect(screen.getByText('Generated')).toBeInTheDocument();

    await user.keyboard('a{Enter}');
    await user.click(await screen.findByRole('button', {name: 'See result'}));
    const rows = within(await screen.findByRole('list', {name: 'Questions'})).getAllByRole('listitem');
    expect(within(rows[0]).getByText('Original ENEM')).toBeInTheDocument();
    expect(within(rows[1]).getByText('Generated')).toBeInTheDocument();
  });
});
