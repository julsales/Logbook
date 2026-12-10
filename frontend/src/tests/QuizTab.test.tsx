import '@testing-library/jest-dom/vitest';
import {act, cleanup, render, screen, waitFor, within} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {afterEach, beforeEach, describe, expect, it, vi} from 'vitest';
import {QuizTab} from '../components/quiz/QuizTab';
import {resetJudgeDownload} from '../ml/enemJudgeDownload';
import {resetENEMModelDownload} from '../ml/enemModelDownload';
import {emitWailsEvent, resetWailsEventMock} from './wailsEventMock';

const mocks = vi.hoisted(() => ({
  cancelOperation: vi.fn(),
  cancelModelPull: vi.fn(),
  createQuiz: vi.fn(),
  deleteQuiz: vi.fn(),
  enemJudgeStatus: vi.fn(),
  startModelPull: vi.fn(),
  startENEMGeneration: vi.fn(),
  enemModelStatus: vi.fn(),
  getQuiz: vi.fn(),
  listENEMDerivedQuestions: vi.fn(),
  listQuizAttempts: vi.fn(),
  listQuizzes: vi.fn(),
  quizGenerationStatus: vi.fn(),
  runningENEMGeneration: vi.fn(),
  startENEMModelDownload: vi.fn(),
}));

vi.mock('../lib/wailsEvents', async () => {
  const mock = await import('./wailsEventMock');
  return {onWailsEvent: mock.onWailsEvent};
});

vi.mock('../../wailsjs/go/main/App', () => ({
  AddQuizItem: vi.fn(),
  CancelModelPull: mocks.cancelModelPull,
  CancelOperation: mocks.cancelOperation,
  CreateQuiz: mocks.createQuiz,
  DeleteQuiz: mocks.deleteQuiz,
  DeleteQuizItem: vi.fn(),
  ENEMJudgeStatus: mocks.enemJudgeStatus,
  ENEMModelStatus: mocks.enemModelStatus,
  GetQuiz: mocks.getQuiz,
  ListENEMDerivedQuestions: mocks.listENEMDerivedQuestions,
  ListQuizAttempts: mocks.listQuizAttempts,
  ListQuizzes: mocks.listQuizzes,
  QuizGenerationStatus: mocks.quizGenerationStatus,
  RenameQuiz: vi.fn(),
  ReorderQuizItems: vi.fn(),
  RunningENEMGeneration: mocks.runningENEMGeneration,
  SelectedChatModel: vi.fn(async () => 'gemma3:4b'),
  StartENEMGeneration: mocks.startENEMGeneration,
  StartModelPull: mocks.startModelPull,
  StartENEMModelDownload: mocks.startENEMModelDownload,
  UpdateQuizItem: vi.fn(),
}));

const QUIZZES = [
  {
    id: 5,
    noteId: 41,
    title: 'Cell respiration',
    kind: 'general',
    itemCount: 5,
    multipleChoiceCount: 3,
    typedCount: 2,
    attemptCount: 2,
    lastScore: 3,
    lastTotal: 5,
    lastCompletedAt: '2026-11-03T10:00:00Z',
  },
  {
    id: 6,
    noteId: 41,
    title: 'ENEM: Cell respiration',
    kind: 'enem',
    itemCount: 4,
    multipleChoiceCount: 4,
    typedCount: 0,
    attemptCount: 0,
    lastScore: 0,
    lastTotal: 0,
    lastCompletedAt: '',
  },
  {id: 7, noteId: 41, title: 'Draft by hand', kind: 'general', itemCount: 0, multipleChoiceCount: 0, typedCount: 0},
];
const ATTEMPTS = [
  {id: 31, quizId: 5, noteId: 41, score: 3, total: 5, completedAt: '2026-11-03T10:00:00Z'},
  {id: 30, quizId: 5, noteId: 41, score: 2, total: 5, completedAt: '2026-10-26T10:00:00Z'},
  {id: 32, quizId: 6, noteId: 41, score: 0, total: 4, completedAt: ''},
];

function setENEMModel(installed: boolean) {
  mocks.enemModelStatus.mockResolvedValue({
    published: true,
    installed,
    questions: installed ? 180 : 0,
    classifier: 'logistic',
  });
}

beforeEach(() => {
  vi.useFakeTimers({now: new Date('2026-12-05T12:00:00Z'), toFake: ['Date']});
  mocks.listQuizzes.mockResolvedValue(QUIZZES);
  mocks.listQuizAttempts.mockResolvedValue(ATTEMPTS);
  mocks.listENEMDerivedQuestions.mockResolvedValue([]);
  mocks.quizGenerationStatus.mockResolvedValue({
    enemAvailable: false,
    enemMessage: 'download the ENEM model in Settings → AI and Chat first',
  });
  mocks.startENEMModelDownload.mockResolvedValue('job-enem-model');
  mocks.createQuiz.mockResolvedValue({id: 9, noteId: 41, title: 'By hand', kind: 'general', items: []});
  mocks.getQuiz.mockResolvedValue({id: 9, noteId: 41, title: 'By hand', kind: 'general', items: []});
  mocks.deleteQuiz.mockResolvedValue(undefined);
  mocks.enemJudgeStatus.mockResolvedValue({required: false});
  mocks.startModelPull.mockResolvedValue('job-judge');
  mocks.startENEMGeneration.mockResolvedValue('job-enem');
  mocks.runningENEMGeneration.mockResolvedValue('');
  setENEMModel(false);
});

afterEach(() => {
  cleanup();
  vi.useRealTimers();
  vi.clearAllMocks();
  resetWailsEventMock();
  resetENEMModelDownload();
  resetJudgeDownload();
});

function renderTab(props: Partial<Parameters<typeof QuizTab>[0]> = {}) {
  const onRun = vi.fn();
  const onGenerate = vi.fn();
  render(<QuizTab noteId={41} onRun={onRun} onGenerate={onGenerate} {...props} />);
  return {onRun, onGenerate};
}

describe('QuizTab', () => {
  it('lists the quizzes of the note with their questions and last score', async () => {
    renderTab();

    expect(screen.getByRole('heading', {name: 'Quiz'})).toBeInTheDocument();
    const list = within(await screen.findByRole('region', {name: 'Quizzes'})).getAllByRole('listitem');
    expect(mocks.listQuizzes).toHaveBeenCalledWith(41);
    expect(list[0]).toHaveTextContent('Cell respiration');
    expect(list[0]).toHaveTextContent('5 questions: 3 multiple choice, 2 typed · Last 3 / 5 on 3 Nov');
    expect(list[1]).toHaveTextContent('ENEM');
    expect(list[1]).toHaveTextContent('4 multiple-choice questions · Not taken yet');
    expect(list[2]).toHaveTextContent('No questions yet');
    expect(screen.getByRole('button', {name: 'Start quiz: Draft by hand'})).toBeDisabled();
  });

  it('starts a quiz', async () => {
    const user = userEvent.setup();
    const {onRun} = renderTab();

    await user.click(await screen.findByRole('button', {name: 'Start quiz: Cell respiration'}));
    expect(onRun).toHaveBeenCalledWith({kind: 'quiz', quizId: 5});
  });

  it('lists finished attempts with their score and opens one', async () => {
    const user = userEvent.setup();
    const {onRun} = renderTab();

    const attempts = within(await screen.findByRole('region', {name: 'Past attempts'})).getAllByRole('button');
    expect(attempts).toHaveLength(2);
    expect(attempts[0]).toHaveTextContent('3 / 5');
    expect(attempts[0]).toHaveTextContent('Cell respiration');
    expect(attempts[0]).toHaveTextContent('3 Nov');
    expect(attempts[1]).toHaveAccessibleName('2 out of 5, Cell respiration, 26 Oct');

    await user.click(attempts[1]);
    expect(onRun).toHaveBeenCalledWith({kind: 'result', attemptId: 30});
  });

  it('says so when the note has no quiz yet', async () => {
    mocks.listQuizzes.mockResolvedValue([]);
    mocks.listQuizAttempts.mockResolvedValue([]);
    renderTab();

    expect(await screen.findByText(/^No quizzes yet\./)).toBeInTheDocument();
    expect(screen.queryByRole('region', {name: 'Past attempts'})).not.toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Create quiz'})).toHaveClass('p');
  });

  it('keeps the offline fill-in-the-blank quiz one click away', async () => {
    const user = userEvent.setup();
    const {onRun} = renderTab();

    await user.click(await screen.findByRole('button', {name: 'Quick quiz: fill in the blanks'}));
    expect(onRun).toHaveBeenCalledWith({kind: 'offline'});
  });
});

describe('QuizTab ENEM generation', () => {
  it('shows a generation still running when the tab opens again', async () => {
    setENEMModel(true);
    mocks.runningENEMGeneration.mockResolvedValue('job-enem');
    renderTab();

    const generating = await screen.findByRole('button', {name: 'Generating…'});
    expect(generating).toBeDisabled();
    expect(mocks.runningENEMGeneration).toHaveBeenCalledWith(41);
    expect(screen.queryByRole('button', {name: 'Generate from ENEM questions'})).not.toBeInTheDocument();

    act(() => emitWailsEvent('enem:generation:done', {noteId: 41}));
    expect(await screen.findByRole('button', {name: 'Generate from ENEM questions'})).toBeEnabled();
  });
});

describe('QuizTab AI buttons', () => {
  it('asks the AI panel for a quiz on Create quiz', async () => {
    const user = userEvent.setup();
    const {onGenerate} = renderTab();

    await user.click(screen.getByRole('button', {name: 'Create quiz'}));
    const dialog = screen.getByRole('dialog', {name: 'Create quiz'});
    expect(within(dialog).getByRole('radio', {name: 'Multiple choice'})).toBeChecked();
    await user.click(within(dialog).getByRole('button', {name: 'Create quiz'}));

    expect(onGenerate).toHaveBeenCalledWith('general', 'multiple_choice');
    expect(mocks.quizGenerationStatus).not.toHaveBeenCalled();
  });

  it('asks for open-answer questions when that type is chosen', async () => {
    const user = userEvent.setup();
    const {onGenerate} = renderTab();

    await user.click(screen.getByRole('button', {name: 'Create quiz'}));
    const dialog = screen.getByRole('dialog', {name: 'Create quiz'});
    await user.click(within(dialog).getByRole('radio', {name: 'Open answer'}));
    await user.click(within(dialog).getByRole('button', {name: 'Create quiz'}));

    expect(onGenerate).toHaveBeenCalledWith('general', 'typed');
  });

  it('generates the ENEM quiz when the ENEM model is installed', async () => {
    mocks.quizGenerationStatus.mockResolvedValue({enemAvailable: true});
    const user = userEvent.setup();
    const {onGenerate} = renderTab();

    await user.click(screen.getByRole('button', {name: 'Create ENEM quiz'}));

    await waitFor(() => expect(onGenerate).toHaveBeenCalledWith('enem'));
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });

  it('asks for the judge model before writing ENEM questions and downloads it', async () => {
    mocks.quizGenerationStatus.mockResolvedValue({enemAvailable: true});
    mocks.enemJudgeStatus.mockResolvedValue({required: true, installed: false, model: 'llama3.1:8b', sizeGb: 4.9});
    const user = userEvent.setup();
    const {onGenerate} = renderTab();

    await user.click(screen.getByRole('button', {name: 'Create ENEM quiz'}));

    const dialog = await screen.findByRole('dialog', {name: 'Download the judge model first'});
    expect(mocks.enemJudgeStatus).toHaveBeenCalledWith('gemma3:4b');
    expect(dialog).toHaveTextContent('llama3.1:8b');
    expect(dialog).toHaveTextContent('4.9 GB');
    expect(onGenerate).not.toHaveBeenCalled();

    await user.click(within(dialog).getByRole('button', {name: 'Download llama3.1:8b'}));
    expect(mocks.startModelPull).toHaveBeenCalledWith('llama3.1:8b');
    act(() => emitWailsEvent('model:pull', {model: 'llama3.1:8b', status: 'downloading', completed: 1, total: 4}));
    expect(within(dialog).getByRole('progressbar')).toHaveAttribute('aria-valuenow', '25');

    act(() => emitWailsEvent('model:pull', {model: 'llama3.1:8b', status: 'done'}));
    const ready = await screen.findByRole('dialog', {name: 'The judge model is ready'});
    mocks.enemJudgeStatus.mockResolvedValue({required: true, installed: true, model: 'llama3.1:8b', sizeGb: 4.9});
    await user.click(within(ready).getByRole('button', {name: 'Create ENEM questions'}));

    await waitFor(() => expect(onGenerate).toHaveBeenCalledWith('enem'));
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });

  it('offers the download again when a downloaded judge was removed later', async () => {
    mocks.quizGenerationStatus.mockResolvedValue({enemAvailable: true});
    mocks.enemJudgeStatus.mockResolvedValue({required: true, installed: false, model: 'llama3.1:8b', sizeGb: 4.9});
    const user = userEvent.setup();
    renderTab();
    await user.click(screen.getByRole('button', {name: 'Create ENEM quiz'}));
    await user.click(await screen.findByRole('button', {name: 'Download llama3.1:8b'}));
    act(() => emitWailsEvent('model:pull', {model: 'llama3.1:8b', status: 'done'}));
    await user.click(await screen.findByRole('button', {name: 'Not now'}));

    // Removed in Settings since: the app reports it missing again.
    await user.click(screen.getByRole('button', {name: 'Create ENEM quiz'}));

    expect(await screen.findByRole('button', {name: 'Download llama3.1:8b'})).toBeInTheDocument();
  });

  it('downloads a second judge while the first one is still downloading', async () => {
    mocks.quizGenerationStatus.mockResolvedValue({enemAvailable: true});
    mocks.enemJudgeStatus.mockResolvedValue({required: true, installed: false, model: 'llama3.1:8b', sizeGb: 4.9});
    const user = userEvent.setup();
    renderTab();
    await user.click(screen.getByRole('button', {name: 'Create ENEM quiz'}));
    await user.click(await screen.findByRole('button', {name: 'Download llama3.1:8b'}));
    await user.click(screen.getByRole('button', {name: 'Keep downloading in the background'}));

    // The student picked another chat model, which needs another judge.
    mocks.enemJudgeStatus.mockResolvedValue({required: true, installed: false, model: 'qwen3:14b', sizeGb: 9.3});
    await user.click(screen.getByRole('button', {name: 'Create ENEM quiz'}));
    await user.click(await screen.findByRole('button', {name: 'Download qwen3:14b'}));

    expect(mocks.startModelPull).toHaveBeenLastCalledWith('qwen3:14b');
    expect(screen.getByRole('progressbar', {name: 'Downloading qwen3:14b'})).toBeInTheDocument();
  });

  it('shows and stops the same download when the dialog is opened again', async () => {
    mocks.quizGenerationStatus.mockResolvedValue({enemAvailable: true});
    mocks.enemJudgeStatus.mockResolvedValue({required: true, installed: false, model: 'llama3.1:8b', sizeGb: 4.9});
    const user = userEvent.setup();
    renderTab();
    await user.click(screen.getByRole('button', {name: 'Create ENEM quiz'}));
    await user.click(await screen.findByRole('button', {name: 'Download llama3.1:8b'}));
    await user.click(screen.getByRole('button', {name: 'Keep downloading in the background'}));

    await user.click(screen.getByRole('button', {name: 'Create ENEM quiz'}));
    const dialog = await screen.findByRole('dialog', {name: 'Download the judge model first'});
    act(() => emitWailsEvent('model:pull', {model: 'llama3.1:8b', status: 'downloading', completed: 1, total: 2}));
    expect(within(dialog).getByRole('progressbar')).toHaveAttribute('aria-valuenow', '50');
    await user.click(within(dialog).getByRole('button', {name: 'Stop download'}));

    expect(mocks.startModelPull).toHaveBeenCalledTimes(1);
    expect(mocks.cancelModelPull).toHaveBeenCalledWith('job-judge');
  });

  it('says the computer is below the minimum requirements and offers the original questions', async () => {
    mocks.quizGenerationStatus.mockResolvedValue({enemAvailable: true});
    mocks.enemJudgeStatus.mockResolvedValue({required: false, unchecked: true, belowMinimum: true});
    const user = userEvent.setup();
    const {onGenerate} = renderTab();

    await user.click(screen.getByRole('button', {name: 'Create ENEM quiz'}));

    const dialog = await screen.findByRole('dialog', {name: 'Minimum requirements not met'});
    expect(dialog).toHaveTextContent(
      'This computer does not meet the minimum requirements for the ENEM feature to work fully.',
    );
    expect(dialog).toHaveTextContent('original ENEM questions');
    expect(dialog).toHaveTextContent('The minimum is 16 GB of RAM.');
    expect(onGenerate).not.toHaveBeenCalled();
    await user.click(within(dialog).getByRole('button', {name: 'Use the original questions'}));
    expect(onGenerate).toHaveBeenCalledWith('enem');
    expect(mocks.startModelPull).not.toHaveBeenCalled();
  });

  it('names the checker that needs more memory than the computer has', async () => {
    mocks.quizGenerationStatus.mockResolvedValue({enemAvailable: true});
    mocks.enemJudgeStatus.mockResolvedValue({
      required: false,
      unchecked: true,
      belowMinimum: true,
      tooLarge: 'qwen3:14b',
      memoryGb: 10.4,
    });
    const user = userEvent.setup();
    renderTab();

    await user.click(screen.getByRole('button', {name: 'Create ENEM quiz'}));

    const dialog = await screen.findByRole('dialog', {name: 'Minimum requirements not met'});
    expect(dialog).toHaveTextContent('qwen3:14b, which needs about 10.4 GB');
  });

  it('says when the model has no checker for the selected model yet', async () => {
    mocks.quizGenerationStatus.mockResolvedValue({enemAvailable: true});
    mocks.enemJudgeStatus.mockResolvedValue({required: false, unchecked: true});
    const user = userEvent.setup();
    renderTab();

    await user.click(screen.getByRole('button', {name: 'Create ENEM quiz'}));

    const dialog = await screen.findByRole('dialog', {name: 'New questions cannot be checked here'});
    expect(dialog).toHaveTextContent('This ENEM model cannot check questions written by gemma3:4b.');
    expect(dialog).toHaveTextContent('another model family than gemma3:4b');
    expect(dialog).not.toHaveTextContent('on this computer');
    expect(dialog).not.toHaveTextContent('minimum requirements');
  });

  it('asks for the judge model before generating from ENEM questions too', async () => {
    setENEMModel(true);
    mocks.enemJudgeStatus.mockResolvedValue({required: true, installed: false, model: 'llama3.1:8b', sizeGb: 4.9});
    const user = userEvent.setup();
    renderTab();

    await user.click(await screen.findByRole('button', {name: 'Generate from ENEM questions'}));

    expect(await screen.findByRole('dialog', {name: 'Download the judge model first'})).toBeInTheDocument();
    expect(mocks.startENEMGeneration).not.toHaveBeenCalled();
  });

  it('explains the ENEM model and offers its download when it is missing', async () => {
    const user = userEvent.setup();
    const {onGenerate} = renderTab();

    await user.click(screen.getByRole('button', {name: 'Create ENEM quiz'}));

    const dialog = await screen.findByRole('dialog', {name: 'Download the ENEM model first'});
    expect(onGenerate).not.toHaveBeenCalled();
    expect(dialog).toHaveTextContent('a classifier that checks each new question');
    expect(dialog).toHaveTextContent('the set of questions');
    const download = within(dialog).getByRole('button', {name: 'Download ENEM model'});
    await waitFor(() => expect(download).toBeEnabled());
    expect(download).toHaveFocus();

    await user.click(download);
    await waitFor(() => expect(mocks.startENEMModelDownload).toHaveBeenCalled());
    const progress = await within(dialog).findByRole('progressbar', {name: 'Downloading the ENEM model'});
    expect(progress).not.toHaveAttribute('aria-valuenow');

    act(() =>
      emitWailsEvent('operation:progress', {
        JobID: 'job-enem-model',
        Current: 1,
        Total: 4,
        DisplayLabel: 'Downloading questions',
      }),
    );
    expect(progress).toHaveAttribute('aria-valuenow', '25');
    expect(within(dialog).getByText('Downloading questions')).toBeInTheDocument();

    // The download ends and the model reports itself installed.
    act(() => {
      emitWailsEvent('operation:done', {JobID: 'job-enem-model', Status: 'done'});
      emitWailsEvent('enem:model:installed', {
        published: true,
        installed: true,
        questions: 180,
        classifier: 'logistic',
      });
    });
    const ready = await screen.findByRole('dialog', {name: 'The ENEM model is ready'});
    await user.click(within(ready).getByRole('button', {name: 'Create ENEM quiz'}));
    expect(onGenerate).toHaveBeenCalledWith('enem');
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });

  it('cannot download a model that is not published', async () => {
    mocks.enemModelStatus.mockResolvedValue({published: false, installed: false, questions: 0, classifier: ''});
    const user = userEvent.setup();
    renderTab();

    await user.click(screen.getByRole('button', {name: 'Create ENEM quiz'}));
    const dialog = await screen.findByRole('dialog');
    expect(within(dialog).getByRole('button', {name: 'Download ENEM model'})).toBeDisabled();
    expect(dialog).toHaveTextContent('not published yet');
  });

  it('shows why the download failed and closes with Esc', async () => {
    mocks.startENEMModelDownload.mockRejectedValue(new Error('no internet connection'));
    const user = userEvent.setup();
    renderTab();

    await user.click(screen.getByRole('button', {name: 'Create ENEM quiz'}));
    const dialog = await screen.findByRole('dialog');
    const download = within(dialog).getByRole('button', {name: 'Download ENEM model'});
    await waitFor(() => expect(download).toBeEnabled());
    await user.click(download);
    expect(await within(dialog).findByRole('alert')).toHaveTextContent('no internet connection');

    await user.keyboard('{Escape}');
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });
});

describe('QuizTab manual quizzes', () => {
  it('creates a quiz by hand and opens its editor', async () => {
    const user = userEvent.setup();
    renderTab();

    await user.click(screen.getByRole('button', {name: 'New quiz'}));
    const dialog = screen.getByRole('dialog', {name: 'New quiz'});
    await user.click(within(dialog).getByRole('button', {name: 'Create quiz'}));
    expect(within(dialog).getByRole('textbox', {name: 'Title'})).toHaveAccessibleDescription('Give the quiz a title.');
    expect(mocks.createQuiz).not.toHaveBeenCalled();

    await user.type(within(dialog).getByRole('textbox', {name: 'Title'}), 'By hand{Enter}');
    await waitFor(() => expect(mocks.createQuiz).toHaveBeenCalledWith(41, 'By hand'));
    expect(await screen.findByRole('textbox', {name: 'Quiz title'})).toHaveValue('By hand');
    expect(mocks.getQuiz).toHaveBeenCalledWith(9);
    expect(screen.getByRole('button', {name: 'Add question'})).toBeInTheDocument();

    await user.click(screen.getByRole('button', {name: 'All quizzes'}));
    expect(await screen.findByRole('region', {name: 'Quizzes'})).toBeInTheDocument();
  });

  it('opens the editor of a saved quiz', async () => {
    const user = userEvent.setup();
    renderTab();

    await user.click(await screen.findByRole('button', {name: 'Edit quiz: Cell respiration'}));
    await waitFor(() => expect(mocks.getQuiz).toHaveBeenCalledWith(5));
  });

  it('asks before deleting a quiz and its attempts', async () => {
    const user = userEvent.setup();
    renderTab();

    await user.click(await screen.findByRole('button', {name: 'Delete quiz: Cell respiration'}));
    const dialog = screen.getByRole('dialog', {name: 'Delete this quiz?'});
    expect(dialog).toHaveTextContent('Cell respiration is deleted with its questions and every attempt made on it.');
    expect(mocks.deleteQuiz).not.toHaveBeenCalled();

    await user.click(within(dialog).getByRole('button', {name: 'Delete quiz'}));
    await waitFor(() => expect(mocks.deleteQuiz).toHaveBeenCalledWith(5));
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    expect(mocks.listQuizzes).toHaveBeenCalledTimes(2);
  });
});

describe('QuizTab ENEM questions', () => {
  it('still starts the quiz of ENEM-derived questions when the model is installed', async () => {
    setENEMModel(true);
    mocks.listENEMDerivedQuestions.mockResolvedValue([
      {id: 7, noteId: 41, question: 'Qual processo produz O2?', answer: 'Fotossíntese'},
    ]);
    const user = userEvent.setup();
    const {onRun} = renderTab();

    const enem = await screen.findByRole('region', {name: 'ENEM questions'});
    const start = within(enem).getByRole('button', {name: 'ENEM questions'});
    await waitFor(() => expect(start).toBeEnabled());
    await user.click(start);
    expect(onRun).toHaveBeenCalledWith({kind: 'enem'});
  });

  it('hides that section without the ENEM model', async () => {
    renderTab();
    await screen.findByRole('region', {name: 'Quizzes'});
    expect(screen.queryByRole('region', {name: 'ENEM questions'})).not.toBeInTheDocument();
  });
});
