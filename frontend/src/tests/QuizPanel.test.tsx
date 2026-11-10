import '@testing-library/jest-dom/vitest';
import {cleanup, render, screen, waitFor} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {afterEach, describe, expect, it, vi} from 'vitest';
import {QuizPanel} from '../components/QuizPanel';
import {emitWailsEvent, resetWailsEventMock} from './wailsEventMock';

const mocks = vi.hoisted(() => ({
  cancelOperation: vi.fn(),
  completeQuiz: vi.fn(),
  enemModelStatus: vi.fn(),
  listENEMDerivedQuestions: vi.fn(),
  selectedChatModel: vi.fn(),
  startENEMGeneration: vi.fn(),
  startENEMQuiz: vi.fn(),
  startQuiz: vi.fn(),
  submitQuizAnswer: vi.fn(),
}));

vi.mock('../lib/wailsEvents', async () => {
  const mock = await import('./wailsEventMock');
  return {
    onWailsEvent: mock.onWailsEvent,
  };
});

vi.mock('../../wailsjs/go/main/App', () => ({
  CancelOperation: mocks.cancelOperation,
  CompleteQuiz: mocks.completeQuiz,
  ENEMModelStatus: mocks.enemModelStatus,
  ListENEMDerivedQuestions: mocks.listENEMDerivedQuestions,
  SelectedChatModel: mocks.selectedChatModel,
  StartENEMGeneration: mocks.startENEMGeneration,
  StartENEMQuiz: mocks.startENEMQuiz,
  StartQuiz: mocks.startQuiz,
  SubmitQuizAnswer: mocks.submitQuizAnswer,
}));

const enemQuestion = {id: 7, noteId: 41, baseQuestionId: '2023-100', area: 'natureza', model: 'qwen3:1.7b', question: 'Qual processo produz O2?', answer: 'Fotossíntese', filterDecision: 'unfiltered', synthetic: true};

function resetENEM(dataset: number, derived: unknown[]) {
  mocks.enemModelStatus.mockResolvedValue({published: true, installed: dataset > 0, questions: dataset, classifier: 'logistic C=1'});
  mocks.listENEMDerivedQuestions.mockResolvedValue(derived);
  mocks.selectedChatModel.mockResolvedValue('qwen3:1.7b');
  mocks.startENEMGeneration.mockResolvedValue('job-enem');
  mocks.startENEMQuiz.mockResolvedValue({
    attempt: {id: 12, noteId: 41, score: 0, total: 1},
    questions: [{id: 22, attemptId: 12, prompt: 'Qual processo produz O2?', answer: 'Fotossíntese', sortOrder: 0, area: 'natureza'}],
  });
}

resetENEM(0, []);

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
  resetWailsEventMock();
  resetENEM(0, []);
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

describe('QuizPanel ENEM source', () => {
  it('shows nothing about ENEM until the ENEM model is downloaded', async () => {
    render(<QuizPanel noteId={41} />);

    expect(await screen.findByRole('button', {name: 'Start quiz'})).toBeInTheDocument();
    await waitFor(() => {
      expect(mocks.enemModelStatus).toHaveBeenCalled();
    });
    expect(screen.queryByRole('region', {name: 'Questões do ENEM'})).not.toBeInTheDocument();
    expect(screen.queryByText(/ENEM/)).not.toBeInTheDocument();
  });

  it('starts a quiz from the derived ENEM questions without touching the note quiz', async () => {
    const user = userEvent.setup();
    resetENEM(393, [enemQuestion]);
    render(<QuizPanel noteId={41} />);

    expect(await screen.findByText(/1 question derived from ENEM/)).toBeInTheDocument();
    await user.click(screen.getByRole('button', {name: 'Questões do ENEM'}));

    expect(await screen.findByText('Qual processo produz O2?')).toBeInTheDocument();
    expect(screen.getByText(/ENEM natureza/)).toBeInTheDocument();
    expect(mocks.startENEMQuiz).toHaveBeenCalledWith(41);
    expect(mocks.startQuiz).not.toHaveBeenCalled();
  });

  it('generates with the selected local model and refreshes when the job finishes', async () => {
    const user = userEvent.setup();
    resetENEM(393, []);
    render(<QuizPanel noteId={41} />);

    expect(await screen.findByText(/No ENEM-derived questions for this note yet/)).toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Questões do ENEM'})).toBeDisabled();
    await user.click(screen.getByRole('button', {name: 'Generate from ENEM questions'}));

    await waitFor(() => {
      expect(mocks.startENEMGeneration).toHaveBeenCalledWith(41, 'qwen3:1.7b');
    });
    expect(screen.getByRole('button', {name: 'Generating…'})).toBeDisabled();

    mocks.listENEMDerivedQuestions.mockResolvedValue([enemQuestion]);
    emitWailsEvent('enem:generation:done', {jobId: 'job-enem', noteId: 41, stored: 1});

    expect(await screen.findByText(/1 question derived from ENEM/)).toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Questões do ENEM'})).toBeEnabled();
  });

  it('still reports a generation failure that arrives while an ENEM quiz is running', async () => {
    const user = userEvent.setup();
    const onError = vi.fn();
    resetENEM(393, [enemQuestion]);
    render(<QuizPanel noteId={41} onError={onError} />);

    await user.click(await screen.findByRole('button', {name: 'Generate from ENEM questions'}));
    await waitFor(() => {
      expect(mocks.startENEMGeneration).toHaveBeenCalledWith(41, 'qwen3:1.7b');
    });
    await user.click(screen.getByRole('button', {name: 'Questões do ENEM'}));
    expect(await screen.findByText('Qual processo produz O2?')).toBeInTheDocument();
    expect(screen.queryByRole('region', {name: 'Questões do ENEM'})).not.toBeInTheDocument();

    emitWailsEvent('enem:generation:error', {jobId: 'job-enem', noteId: 41, message: 'model reply was not valid JSON'});
    expect(onError).toHaveBeenCalledWith('model reply was not valid JSON');
  });
});
