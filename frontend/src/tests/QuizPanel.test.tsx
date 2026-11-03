import '@testing-library/jest-dom/vitest';
import {cleanup, render, screen, waitFor} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {afterEach, describe, expect, it, vi} from 'vitest';
import {QuizPanel} from '../components/QuizPanel';

const mocks = vi.hoisted(() => ({
  completeQuiz: vi.fn(),
  startQuiz: vi.fn(),
  submitQuizAnswer: vi.fn(),
}));

vi.mock('../../wailsjs/go/main/App', () => ({
  CompleteQuiz: mocks.completeQuiz,
  StartQuiz: mocks.startQuiz,
  SubmitQuizAnswer: mocks.submitQuizAnswer,
}));

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
  mocks.startQuiz.mockResolvedValue({
    attempt: {id: 11, noteId: 41, score: 0, total: 1},
    questions: [{id: 21, attemptId: 11, prompt: 'What is ATP?', answer: 'Energy', sortOrder: 0}],
  });
});

mocks.startQuiz.mockResolvedValue({
  attempt: {id: 11, noteId: 41, score: 0, total: 1},
  questions: [{id: 21, attemptId: 11, prompt: 'What is ATP?', answer: 'Energy', sortOrder: 0}],
});

describe('QuizPanel note switches', () => {
  it('clears an in-progress attempt when noteId changes', async () => {
    const user = userEvent.setup();
    const {rerender} = render(<QuizPanel noteId={41} />);

    expect(screen.getByText('Generate a quick practice quiz from this note.')).toBeInTheDocument();
    expect(screen.queryByText(/flashcards/i)).not.toBeInTheDocument();
    await user.click(await screen.findByRole('button', {name: 'Start quiz'}));
    expect(await screen.findByText('What is ATP?')).toBeInTheDocument();

    rerender(<QuizPanel noteId={42} />);

    expect(await screen.findByRole('button', {name: 'Start quiz'})).toBeInTheDocument();
    expect(screen.queryByText('What is ATP?')).not.toBeInTheDocument();
    await waitFor(() => {
      expect(mocks.startQuiz).toHaveBeenCalledTimes(1);
    });
  });

  it('uses a chat-started quiz without calling StartQuiz again', async () => {
    render(
      <QuizPanel
        noteId={41}
        initialQuiz={{
          kind: 'start_quiz',
          quiz: {
            attempt: {id: 11, noteId: 41, score: 0, total: 1},
            questions: [{id: 21, attemptId: 11, prompt: 'What is ATP?', answer: 'Energy', sortOrder: 0}],
          },
        }}
      />,
    );

    expect(await screen.findByText('What is ATP?')).toBeInTheDocument();
    expect(mocks.startQuiz).not.toHaveBeenCalled();
    expect(screen.queryByRole('button', {name: 'Start quiz'})).not.toBeInTheDocument();
  });
});
