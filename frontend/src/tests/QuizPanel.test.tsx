import '@testing-library/jest-dom/vitest';
import {cleanup, render, screen, waitFor} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {afterEach, describe, expect, it, vi} from 'vitest';
import {QuizPanel} from '../components/QuizPanel';

const mocks = vi.hoisted(() => ({
  startQuiz: vi.fn(),
  submitQuizAnswer: vi.fn(),
  completeQuiz: vi.fn(),
}));

vi.mock('../../wailsjs/go/main/App', () => ({
  CompleteQuiz: mocks.completeQuiz,
  StartQuiz: mocks.startQuiz,
  SubmitQuizAnswer: mocks.submitQuizAnswer,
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
});

const note1Start = {
  attempt: {id: 10, noteId: 1, score: 0, total: 1},
  questions: [{id: 101, attemptId: 10, prompt: 'Question from note 1', answer: 'A', sortOrder: 0}],
};

describe('QuizPanel', () => {
  it('starts a quiz and shows the first question', async () => {
    mocks.startQuiz.mockResolvedValue(note1Start);
    const user = userEvent.setup();

    render(<QuizPanel noteId={1} />);
    await user.click(screen.getByRole('button', {name: 'Start quiz'}));

    expect(await screen.findByText('Question from note 1')).toBeInTheDocument();
    expect(mocks.startQuiz).toHaveBeenCalledWith(1);
  });

  it('drops an in-progress attempt when the selected note changes', async () => {
    mocks.startQuiz.mockResolvedValue(note1Start);
    mocks.submitQuizAnswer.mockResolvedValue({id: 101, attemptId: 10, prompt: 'Question from note 1', correct: true});
    const user = userEvent.setup();

    const {rerender} = render(<QuizPanel noteId={1} />);
    await user.click(screen.getByRole('button', {name: 'Start quiz'}));
    await screen.findByText('Question from note 1');

    rerender(<QuizPanel noteId={2} />);

    expect(screen.queryByText('Question from note 1')).not.toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Start quiz'})).toBeInTheDocument();
    expect(screen.queryByLabelText('Your answer')).not.toBeInTheDocument();
  });

  it('does not submit answers against the previous note after the note changes', async () => {
    mocks.startQuiz.mockResolvedValue(note1Start);
    mocks.submitQuizAnswer.mockResolvedValue({id: 101, attemptId: 10, prompt: 'Question from note 1', correct: true});
    const user = userEvent.setup();

    const {rerender} = render(<QuizPanel noteId={1} />);
    await user.click(screen.getByRole('button', {name: 'Start quiz'}));
    await screen.findByText('Question from note 1');

    rerender(<QuizPanel noteId={2} />);
    expect(await screen.findByRole('button', {name: 'Start quiz'})).toBeInTheDocument();

    expect(mocks.submitQuizAnswer).not.toHaveBeenCalled();
  });

  it('ignores a quiz start that finishes after the note changes', async () => {
    const pending = deferred<typeof note1Start>();
    mocks.startQuiz.mockReturnValueOnce(pending.promise);
    const user = userEvent.setup();

    const {rerender} = render(<QuizPanel noteId={1} />);
    await user.click(screen.getByRole('button', {name: 'Start quiz'}));
    expect(screen.getByRole('button', {name: 'Starting...'})).toBeDisabled();

    rerender(<QuizPanel noteId={2} />);
    pending.resolve(note1Start);

    await waitFor(() => {
      expect(screen.queryByText('Question from note 1')).not.toBeInTheDocument();
    });
    expect(screen.getByRole('button', {name: 'Start quiz'})).toBeInTheDocument();
  });

  it('uses an already started quiz without calling StartQuiz', async () => {
    render(
      <QuizPanel
        noteId={1}
        initialStart={{
          attempt: {id: 77, noteId: 1, score: 0, total: 1, completedAt: ''},
          questions: [{id: 201, attemptId: 77, prompt: 'Seeded chat quiz question', answer: 'A', userAnswer: '', correct: false, sortOrder: 0}],
        }}
      />,
    );

    expect(await screen.findByText('Seeded chat quiz question')).toBeInTheDocument();
    expect(mocks.startQuiz).not.toHaveBeenCalled();
  });
});
