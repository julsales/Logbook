import '@testing-library/jest-dom/vitest';
import {act, cleanup, render, screen, waitFor, within} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {afterEach, beforeAll, describe, expect, it, vi} from 'vitest';
import {AIPanel} from '../components/AIPanel';
import {resetQuizGeneration} from '../components/quiz/quizGeneration';
import {resetFlashcardGeneration} from '../components/flashcardGeneration';
import {resetStudyActions} from '../lib/studyBusy';
import {Titlebar} from '../components/Titlebar';
import {emitWailsEvent, resetWailsEventMock} from './wailsEventMock';

const mocks = vi.hoisted(() => ({
  createFlashcard: vi.fn(),
  draftFlashcards: vi.fn(),
  draftNoteSummary: vi.fn(),
  saveNoteSummary: vi.fn(),
  saveSelectionSummary: vi.fn(),
  startChat: vi.fn(),
  explainSelection: vi.fn(),
  generateNoteSummary: vi.fn(),
  getNoteSummary: vi.fn(),
  listChatMessages: vi.fn(),
  ollamaReady: vi.fn(),
  recommendedChatModel: vi.fn(),
  selectedChatModel: vi.fn(),
  listChatModelChoices: vi.fn(),
  setSelectedChatModel: vi.fn(),
  summarizeSelection: vi.fn(),
  updateNoteSummary: vi.fn(),
  confirmQuizDraft: vi.fn(),
  dismissQuizDraft: vi.fn(),
  startQuizAttempt: vi.fn(),
  startQuizGeneration: vi.fn(),
  enemModelStatus: vi.fn(),
  enemJudgeStatus: vi.fn(),
  quizGenerationStatus: vi.fn(),
}));

vi.mock('../lib/wailsEvents', async () => {
  const mock = await import('./wailsEventMock');
  return {
    onWailsEvent: mock.onWailsEvent,
  };
});

vi.mock('../../wailsjs/go/main/App', () => ({
  CreateFlashcard: mocks.createFlashcard,
  DraftFlashcards: mocks.draftFlashcards,
  DraftNoteSummary: mocks.draftNoteSummary,
  SaveNoteSummary: mocks.saveNoteSummary,
  SaveSelectionSummary: mocks.saveSelectionSummary,
  StartChat: mocks.startChat,
  ExplainSelection: mocks.explainSelection,
  GenerateNoteSummary: mocks.generateNoteSummary,
  GetNoteSummary: mocks.getNoteSummary,
  ListChatMessages: mocks.listChatMessages,
  RunningChat: vi.fn(async () => ({jobId: '', message: ''})),
  RunningChatAction: vi.fn(async () => ''),
  OllamaReady: mocks.ollamaReady,
  RecommendedChatModel: mocks.recommendedChatModel,
  SelectedChatModel: mocks.selectedChatModel,
  ListChatModelChoices: mocks.listChatModelChoices,
  SetSelectedChatModel: mocks.setSelectedChatModel,
  SummarizeSelection: mocks.summarizeSelection,
  UpdateNoteSummary: mocks.updateNoteSummary,
  CancelOperation: vi.fn(),
  ConfirmQuizDraft: mocks.confirmQuizDraft,
  DismissQuizDraft: mocks.dismissQuizDraft,
  DismissQuizDraftItem: vi.fn(),
  KeepQuizDraftItem: vi.fn(),
  StartQuizAttempt: mocks.startQuizAttempt,
  StartQuizGeneration: mocks.startQuizGeneration,
  ENEMModelStatus: mocks.enemModelStatus,
  ENEMJudgeStatus: mocks.enemJudgeStatus,
  QuizGenerationStatus: mocks.quizGenerationStatus,
  StartENEMModelDownload: vi.fn(),
  CancelModelPull: vi.fn(),
  StartModelPull: vi.fn(),
}));

beforeAll(() => {
  (globalThis as {ResizeObserver?: typeof ResizeObserver}).ResizeObserver = class {
    observe() {}
    unobserve() {}
    disconnect() {}
  };
});

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
  resetWailsEventMock();
  resetQuizGeneration();
  resetFlashcardGeneration();
  resetStudyActions();
  mocks.getNoteSummary.mockResolvedValue({NoteID: 41, Markdown: '', Stale: false});
  mocks.enemModelStatus.mockResolvedValue({published: true, installed: false, questions: 0, classifier: ''});
  mocks.enemJudgeStatus.mockResolvedValue({required: false});
  mocks.quizGenerationStatus.mockResolvedValue({enemAvailable: false});
  mocks.recommendedChatModel.mockResolvedValue('gemma3:4b');
  mocks.selectedChatModel.mockResolvedValue('gemma3:4b');
  mocks.listChatModelChoices.mockResolvedValue([{id: 'gemma3:4b', compatible: true, recommended: true}]);
  mocks.setSelectedChatModel.mockResolvedValue(undefined);
  mocks.listChatMessages.mockResolvedValue([]);
  mocks.generateNoteSummary.mockResolvedValue({NoteID: 41, Markdown: 'Generated summary', Stale: false});
  mocks.updateNoteSummary.mockResolvedValue({NoteID: 41, Markdown: 'Edited summary', Stale: false});
  mocks.summarizeSelection.mockResolvedValue({ID: 1, Markdown: 'Selection summary text'});
  mocks.explainSelection.mockResolvedValue({ID: 2, Markdown: 'Explanation text'});
  mocks.draftFlashcards.mockResolvedValue({ID: 3, Markdown: 'Q: Term\nA: Definition'});
  mocks.draftNoteSummary.mockResolvedValue({NoteID: 41, Markdown: 'Draft summary', SourceHash: 'h1'});
  mocks.saveNoteSummary.mockResolvedValue({
    ID: 1,
    NoteID: 41,
    Scope: 'note',
    Markdown: 'Draft summary',
    SourceHash: 'h1',
  });
  mocks.saveSelectionSummary.mockResolvedValue({
    ID: 2,
    NoteID: 41,
    Scope: 'selection',
    Markdown: 'Selection summary text',
    SourceHash: 'h1',
  });
  mocks.createFlashcard.mockResolvedValue({id: 9});
});

mocks.getNoteSummary.mockResolvedValue({NoteID: 41, Markdown: '', Stale: false});
mocks.selectedChatModel.mockResolvedValue('gemma3:4b');
mocks.listChatModelChoices.mockResolvedValue([{id: 'gemma3:4b', compatible: true, recommended: true}]);
mocks.listChatMessages.mockResolvedValue([]);
mocks.draftNoteSummary.mockResolvedValue({NoteID: 41, Markdown: 'Draft summary', SourceHash: 'h1'});
mocks.saveNoteSummary.mockResolvedValue({
  ID: 1,
  NoteID: 41,
  Scope: 'note',
  Markdown: 'Draft summary',
  SourceHash: 'h1',
});
mocks.saveSelectionSummary.mockResolvedValue({
  ID: 2,
  NoteID: 41,
  Scope: 'selection',
  Markdown: 'Selection summary text',
  SourceHash: 'h1',
});
mocks.draftFlashcards.mockResolvedValue({ID: 3, Markdown: 'Q: Term\nA: Definition'});
mocks.summarizeSelection.mockResolvedValue({ID: 1, Markdown: 'Selection summary text'});
mocks.explainSelection.mockResolvedValue({ID: 2, Markdown: 'Explanation text'});
mocks.createFlashcard.mockResolvedValue({id: 9});

mocks.getNoteSummary.mockResolvedValue({NoteID: 41, Markdown: '', Stale: false});
mocks.recommendedChatModel.mockResolvedValue('gemma3:4b');
mocks.selectedChatModel.mockResolvedValue('gemma3:4b');
mocks.listChatModelChoices.mockResolvedValue([{id: 'gemma3:4b', compatible: true, recommended: true}]);

describe('AIPanel without local AI', () => {
  it('says local AI is not ready and disables every study action', async () => {
    render(<AIPanel noteId={41} open ollamaReady={false} selection="ATP" onClose={() => {}} />);

    expect(await screen.findByText(/local ai is not ready/i)).toBeInTheDocument();
    for (const name of [
      'Summarize note',
      'Summarize selection',
      'Explain selection',
      'Generate flashcards',
      'Generate quiz',
    ]) {
      expect(screen.getByRole('button', {name})).toBeDisabled();
    }
    expect(screen.queryByRole('button', {name: 'Send'})).not.toBeInTheDocument();
  });
});

describe('AIPanel suggested quiz', () => {
  const draft = {
    quizId: 77,
    noteId: 41,
    title: 'Cell respiration',
    kind: 'general',
    items: [
      {
        type: 'multiple_choice',
        prompt: 'Why does the chain need oxygen?',
        alternatives: ['To accept electrons', 'To split glucose'],
      },
      {type: 'typed', prompt: 'The Krebs cycle happens in the ____.', alternatives: []},
    ],
  };

  it('writes a quiz from Generate quiz and previews it without answers', async () => {
    mocks.startQuizGeneration.mockResolvedValue('job-quiz');
    mocks.confirmQuizDraft.mockResolvedValue({id: 77, noteId: 41, title: 'Cell respiration'});
    mocks.startQuizAttempt.mockResolvedValue({attempt: {id: 9, quizId: 77}, questions: [{id: 1, prompt: 'Q'}]});
    const onQuizStarted = vi.fn();
    const onQuizSaved = vi.fn();
    const user = userEvent.setup();
    render(
      <AIPanel
        noteId={41}
        open
        ollamaReady
        onClose={() => {}}
        onQuizStarted={onQuizStarted}
        onQuizSaved={onQuizSaved}
      />,
    );

    await user.click(screen.getByRole('button', {name: 'Generate quiz'}));
    await user.click(
      within(screen.getByRole('dialog', {name: 'Generate quiz'})).getByRole('button', {name: 'Generate quiz'}),
    );
    expect(await screen.findByText('Writing a quiz…')).toBeInTheDocument();
    expect(mocks.startQuizGeneration).toHaveBeenCalledWith(
      expect.objectContaining({noteId: 41, kind: 'general', multipleChoice: 8, typed: 0}),
    );
    expect(screen.getByRole('button', {name: 'Generate quiz'})).toBeDisabled();
    expect(screen.getByRole('button', {name: 'Generate flashcards'})).toBeDisabled();
    expect(screen.getByRole('button', {name: 'Summarize note'})).toBeDisabled();
    expect(screen.getByRole('button', {name: 'Summarize selection'})).toBeDisabled();
    expect(screen.getByRole('button', {name: 'Explain selection'})).toBeDisabled();

    act(() => emitWailsEvent('quiz:generation:done', {jobId: 'job-quiz', noteId: 41, draft, rejected: 1}));

    const preview = screen.getByRole('region', {name: 'Suggested quiz'});
    expect(within(preview).getAllByRole('listitem')).toHaveLength(2);
    expect(preview).toHaveTextContent('Multiple choice');
    expect(preview).toHaveTextContent('Fill the blank');
    expect(preview).toHaveTextContent('1 question the model wrote was left out');
    expect(preview).not.toHaveTextContent('To accept electrons');

    await user.click(within(preview).getByRole('button', {name: 'Start quiz'}));
    await waitFor(() =>
      expect(onQuizStarted).toHaveBeenCalledWith({attempt: {id: 9, quizId: 77}, questions: [{id: 1, prompt: 'Q'}]}),
    );
    expect(mocks.confirmQuizDraft).toHaveBeenCalledWith(77);
    expect(onQuizSaved).toHaveBeenCalled();
  });

  it('writes an ENEM quiz when the Quiz tab asks for one', async () => {
    mocks.startQuizGeneration.mockResolvedValue('job-quiz');
    render(<AIPanel noteId={41} open ollamaReady request={{action: 'enem-quiz', nonce: 7}} onClose={() => {}} />);

    expect(await screen.findByText('Writing an ENEM quiz…')).toBeInTheDocument();
    expect(mocks.startQuizGeneration).toHaveBeenCalledWith(expect.objectContaining({noteId: 41, kind: 'enem'}));
  });
});

describe('AIPanel panel', () => {
  it('is a 400px panel over the note with Study and Chat tabs separated', async () => {
    const user = userEvent.setup();
    render(<AIPanel noteId={41} open ollamaReady onClose={() => {}} />);

    const panel = screen.getByRole('complementary', {name: 'Study with AI'});
    expect(panel).toHaveClass('lb-panel');
    expect(within(panel).getByRole('tab', {name: 'Study', selected: true})).toBeInTheDocument();
    expect(within(panel).getByRole('tab', {name: 'Chat', selected: false})).toBeInTheDocument();
    // No chat composer bar on the Study tab.
    expect(within(panel).queryByLabelText('Chat message')).not.toBeInTheDocument();

    await user.click(within(panel).getByRole('tab', {name: 'Chat'}));
    await screen.findByRole('button', {name: /^Chat model/});
    expect(within(panel).getByLabelText('Chat message')).toBeInTheDocument();
    // No study action buttons on the Chat tab.
    expect(within(panel).queryByRole('button', {name: 'Generate flashcards'})).not.toBeInTheDocument();
    expect(within(panel).queryByRole('button', {name: 'Generate quiz'})).not.toBeInTheDocument();
    expect(within(panel).queryByRole('button', {name: 'Summarize selection'})).not.toBeInTheDocument();
    expect(within(panel).queryByRole('button', {name: 'Explain selection'})).not.toBeInTheDocument();
  });

  it('closes from the close button and renders nothing when closed', async () => {
    const onClose = vi.fn();
    const user = userEvent.setup();
    const {rerender} = render(<AIPanel noteId={41} open ollamaReady onClose={onClose} />);

    await user.click(screen.getByRole('button', {name: 'Close AI panel'}));
    expect(onClose).toHaveBeenCalledTimes(1);

    rerender(<AIPanel noteId={41} open={false} ollamaReady onClose={onClose} />);
    expect(screen.queryByRole('complementary', {name: 'Study with AI'})).not.toBeInTheDocument();
  });

  it('takes focus when it opens, closes with Esc and gives focus back', async () => {
    const onClose = vi.fn();
    const user = userEvent.setup();
    function Host({open}: {open: boolean}) {
      return (
        <>
          <button type="button">Study with AI</button>
          <AIPanel noteId={41} open={open} ollamaReady onClose={onClose} />
        </>
      );
    }
    const {rerender} = render(<Host open={false} />);
    const opener = screen.getByRole('button', {name: 'Study with AI'});
    opener.focus();

    rerender(<Host open />);
    await waitFor(() => expect(screen.getByRole('tab', {name: 'Study'})).toHaveFocus());

    await user.keyboard('{Escape}');
    expect(onClose).toHaveBeenCalledTimes(1);

    rerender(<Host open={false} />);
    expect(opener).toHaveFocus();
  });

  it('lets Esc close the open mode menu before the panel', async () => {
    const onClose = vi.fn();
    const user = userEvent.setup();
    render(<AIPanel noteId={41} open ollamaReady onClose={onClose} />);

    await user.click(screen.getByRole('tab', {name: 'Chat'}));
    await user.click(screen.getByRole('button', {name: 'Chat mode: Chat'}));
    await user.keyboard('{Escape}');
    expect(screen.queryByRole('menu')).not.toBeInTheDocument();
    expect(onClose).not.toHaveBeenCalled();

    await user.keyboard('{Escape}');
    expect(onClose).toHaveBeenCalledTimes(1);
  });

  it('offers the ENEM quiz right below Generate quiz, without asking the question type', async () => {
    mocks.enemModelStatus.mockResolvedValue({published: true, installed: true, questions: 180, classifier: 'logistic'});
    mocks.quizGenerationStatus.mockResolvedValue({enemAvailable: true});
    mocks.startQuizGeneration.mockResolvedValue('job-enem');
    const user = userEvent.setup();
    render(<AIPanel noteId={41} open ollamaReady onClose={() => {}} />);

    const enem = await screen.findByRole('button', {name: /^Generate ENEM quiz/});
    const actions = within(screen.getByRole('region', {name: 'Study actions'})).getAllByRole('button');
    expect(actions.indexOf(enem)).toBe(actions.indexOf(screen.getByRole('button', {name: 'Generate quiz'})) + 1);
    expect(enem).toHaveTextContent('ML');

    await user.click(enem);

    expect(screen.queryByRole('dialog', {name: 'Generate quiz'})).not.toBeInTheDocument();
    await waitFor(() =>
      expect(mocks.startQuizGeneration).toHaveBeenCalledWith(expect.objectContaining({noteId: 41, kind: 'enem'})),
    );
  });

  it('hides the ENEM quiz without the ENEM model', async () => {
    render(<AIPanel noteId={41} open ollamaReady onClose={() => {}} />);

    expect(await screen.findByRole('button', {name: 'Generate quiz'})).toBeInTheDocument();
    await waitFor(() => expect(mocks.enemModelStatus).toHaveBeenCalled());
    expect(screen.queryByRole('button', {name: /^Generate ENEM quiz/})).not.toBeInTheDocument();
  });

  it('drops the quiz type dialog when the note changes', async () => {
    const user = userEvent.setup();
    const {rerender} = render(<AIPanel noteId={41} open ollamaReady selection="ATP" onClose={() => {}} />);
    await user.click(screen.getByRole('button', {name: 'Generate quiz'}));
    expect(screen.getByRole('dialog', {name: 'Generate quiz'})).toBeInTheDocument();

    rerender(<AIPanel noteId={42} open ollamaReady selection="" onClose={() => {}} />);

    expect(screen.queryByRole('dialog', {name: 'Generate quiz'})).not.toBeInTheDocument();
    expect(mocks.startQuizGeneration).not.toHaveBeenCalled();
  });

  it('closes only the quiz type dialog on Esc', async () => {
    const onClose = vi.fn();
    const user = userEvent.setup();
    render(<AIPanel noteId={41} open ollamaReady onClose={onClose} />);

    await user.click(screen.getByRole('button', {name: 'Generate quiz'}));
    await user.keyboard('{Escape}');

    expect(screen.queryByRole('dialog', {name: 'Generate quiz'})).not.toBeInTheDocument();
    expect(onClose).not.toHaveBeenCalled();
  });

  it('moves between the tabs with the arrow keys', async () => {
    const user = userEvent.setup();
    render(<AIPanel noteId={41} open ollamaReady onClose={() => {}} />);

    screen.getByRole('tab', {name: 'Study'}).focus();
    await user.keyboard('{ArrowRight}');

    expect(screen.getByRole('tab', {name: 'Chat', selected: true})).toHaveFocus();
    expect(screen.getByLabelText('Chat messages')).toBeInTheDocument();
  });
});

describe('AIPanel summary draft', () => {
  it('keeps a generated summary as a draft until Save', async () => {
    const onSummarySaved = vi.fn();
    const user = userEvent.setup();
    render(<AIPanel noteId={41} open ollamaReady onClose={() => {}} onSummarySaved={onSummarySaved} />);

    await user.click(screen.getByRole('button', {name: 'Summarize note'}));

    const draft = await screen.findByRole('region', {name: 'Summary'});
    expect(mocks.draftNoteSummary).toHaveBeenCalledWith(41, 'gemma3:4b');
    expect(within(draft).getByText('Draft summary')).toBeInTheDocument();
    expect(within(draft).getByText('Not saved yet')).toBeInTheDocument();
    expect(mocks.saveNoteSummary).not.toHaveBeenCalled();
    expect(mocks.generateNoteSummary).not.toHaveBeenCalled();
    expect(onSummarySaved).not.toHaveBeenCalled();

    await user.click(within(draft).getByRole('button', {name: 'Save'}));

    await waitFor(() => expect(mocks.saveNoteSummary).toHaveBeenCalledWith(41, 'Draft summary', 'h1'));
    expect(onSummarySaved).toHaveBeenCalledTimes(1);
    expect(screen.queryByRole('region', {name: 'Summary'})).not.toBeInTheDocument();
    expect(screen.getByRole('status')).toHaveTextContent('Saved. It is in the Summaries tab.');
  });

  it('saves the edited text of the draft', async () => {
    const user = userEvent.setup();
    render(<AIPanel noteId={41} open ollamaReady onClose={() => {}} />);

    await user.click(screen.getByRole('button', {name: 'Summarize note'}));
    const draft = await screen.findByRole('region', {name: 'Summary'});
    await user.click(within(draft).getByRole('button', {name: 'Edit summary'}));
    const box = within(draft).getByLabelText('Summary draft');
    await user.clear(box);
    await user.type(box, 'My words');
    await user.click(within(draft).getByRole('button', {name: 'Save'}));

    await waitFor(() => expect(mocks.saveNoteSummary).toHaveBeenCalledWith(41, 'My words', 'h1'));
  });

  it('drops the draft with Dismiss and saves nothing', async () => {
    const user = userEvent.setup();
    render(<AIPanel noteId={41} open ollamaReady onClose={() => {}} />);

    await user.click(screen.getByRole('button', {name: 'Summarize note'}));
    const draft = await screen.findByRole('region', {name: 'Summary'});
    await user.click(within(draft).getByRole('button', {name: 'Dismiss'}));

    expect(screen.queryByRole('region', {name: 'Summary'})).not.toBeInTheDocument();
    expect(mocks.saveNoteSummary).not.toHaveBeenCalled();
  });

  it('saves a selection summary to the Summaries tab and supports editing it first', async () => {
    const onSummarySaved = vi.fn();
    const user = userEvent.setup();
    render(
      <AIPanel
        noteId={41}
        open
        ollamaReady
        selection="  ATP powers cells  "
        onClose={() => {}}
        onSummarySaved={onSummarySaved}
      />,
    );

    await user.click(screen.getByRole('button', {name: 'Summarize selection'}));
    const region = await screen.findByRole('region', {name: 'Selection summary'});
    expect(within(region).getByText('Not saved yet')).toBeInTheDocument();

    await user.click(within(region).getByRole('button', {name: 'Edit summary'}));
    const box = within(region).getByLabelText('Summary draft');
    await user.clear(box);
    await user.type(box, 'Edited selection summary');
    await user.click(within(region).getByRole('button', {name: 'Save'}));

    await waitFor(() => expect(mocks.saveSelectionSummary).toHaveBeenCalledWith(41, 'Edited selection summary'));
    expect(onSummarySaved).toHaveBeenCalledTimes(1);
    expect(screen.queryByRole('region', {name: 'Selection summary'})).not.toBeInTheDocument();
    expect(screen.getByRole('status')).toHaveTextContent('Saved. It is in the Summaries tab.');
  });

  it('does not carry a draft over to another note', async () => {
    const user = userEvent.setup();
    const {rerender} = render(<AIPanel noteId={41} open ollamaReady onClose={() => {}} />);

    await user.click(screen.getByRole('button', {name: 'Summarize note'}));
    await screen.findByRole('region', {name: 'Summary'});

    rerender(<AIPanel noteId={42} open ollamaReady onClose={() => {}} />);
    expect(screen.queryByRole('region', {name: 'Summary'})).not.toBeInTheDocument();
  });

  it('keeps the draft, its edits and the suggested cards while the panel is closed', async () => {
    const user = userEvent.setup();
    const props = {noteId: 41, ollamaReady: true, selection: 'Selected', onClose: () => {}};
    const {rerender} = render(<AIPanel {...props} open />);

    await user.click(screen.getByRole('button', {name: 'Summarize note'}));
    const draft = await screen.findByRole('region', {name: 'Summary'});
    await user.click(within(draft).getByRole('button', {name: 'Edit summary'}));
    const box = within(draft).getByLabelText('Summary draft');
    await user.clear(box);
    await user.type(box, 'My words');
    await user.click(screen.getByRole('button', {name: 'Generate flashcards'}));
    await screen.findByRole('group', {name: 'Suggested card: Term'});

    rerender(<AIPanel {...props} open={false} />);
    rerender(<AIPanel {...props} open />);

    expect(screen.getByLabelText('Summary draft')).toHaveValue('My words');
    expect(screen.getByRole('group', {name: 'Suggested card: Term'})).toBeInTheDocument();
  });

  it('keeps a reply that arrives while the panel is closed and does not start a second run', async () => {
    let resolve!: (value: {NoteID: number; Markdown: string; SourceHash: string}) => void;
    mocks.draftNoteSummary.mockReturnValue(new Promise((r) => (resolve = r)));
    const user = userEvent.setup();
    const props = {noteId: 41, ollamaReady: true, onClose: () => {}};
    const {rerender} = render(<AIPanel {...props} open />);

    await user.click(screen.getByRole('button', {name: 'Summarize note'}));
    rerender(<AIPanel {...props} open={false} />);
    rerender(<AIPanel {...props} open />);

    expect(screen.getByRole('button', {name: 'Summarize note'})).toBeDisabled();

    resolve({NoteID: 41, Markdown: 'Late draft', SourceHash: 'h2'});
    expect(await screen.findByText('Late draft')).toBeInTheDocument();
  });

  it('drops the reply of an earlier run once the note changed and a newer run has started', async () => {
    let resolveOld!: (value: {NoteID: number; Markdown: string; SourceHash: string}) => void;
    mocks.draftNoteSummary
      .mockReturnValueOnce(new Promise((r) => (resolveOld = r)))
      .mockResolvedValueOnce({NoteID: 41, Markdown: 'New draft', SourceHash: 'h2'});
    const user = userEvent.setup();
    const props = {ollamaReady: true, onClose: () => {}};
    const {rerender} = render(<AIPanel {...props} noteId={41} open />);

    await user.click(screen.getByRole('button', {name: 'Summarize note'}));
    rerender(<AIPanel {...props} noteId={42} open />);
    rerender(<AIPanel {...props} noteId={41} open />);
    await user.click(screen.getByRole('button', {name: 'Summarize note'}));
    expect(await screen.findByText('New draft')).toBeInTheDocument();

    resolveOld({NoteID: 41, Markdown: 'Old draft', SourceHash: 'h1'});
    await waitFor(() => expect(mocks.draftNoteSummary).toHaveBeenCalledTimes(2));
    await Promise.resolve();

    expect(screen.getByText('New draft')).toBeInTheDocument();
    expect(screen.queryByText('Old draft')).not.toBeInTheDocument();
  });

  it('shows the error when the summary cannot be written', async () => {
    mocks.draftNoteSummary.mockRejectedValue(new Error('Model is not installed.'));
    const user = userEvent.setup();
    render(<AIPanel noteId={41} open ollamaReady onClose={() => {}} />);

    await user.click(screen.getByRole('button', {name: 'Summarize note'}));

    expect(await screen.findByRole('alert')).toHaveTextContent('Model is not installed.');
    expect(screen.getByRole('button', {name: 'Summarize note'})).toBeEnabled();
  });

  it('shows a friendly timeout message instead of raw context deadline exceeded', async () => {
    mocks.draftNoteSummary.mockRejectedValueOnce('context deadline exceeded');
    const user = userEvent.setup();
    render(<AIPanel noteId={41} open ollamaReady onClose={() => {}} />);

    await user.click(screen.getByRole('button', {name: 'Summarize note'}));

    const alert = await screen.findByRole('alert');
    expect(alert).toHaveTextContent('Generation took too long and timed out. Try again or choose a smaller model.');
    expect(alert).not.toHaveTextContent(/context deadline exceeded/i);
  });
});

describe('AIPanel selection actions', () => {
  it('summarizes and explains the selected text', async () => {
    const user = userEvent.setup();
    render(<AIPanel noteId={41} open ollamaReady selection="  ATP powers cells  " onClose={() => {}} />);

    await user.click(screen.getByRole('button', {name: 'Summarize selection'}));
    await waitFor(() => expect(mocks.summarizeSelection).toHaveBeenCalledWith(41, 'gemma3:4b', 'ATP powers cells'));
    expect(await screen.findByRole('region', {name: 'Selection summary'})).toHaveTextContent('Selection summary text');

    await user.click(screen.getByRole('button', {name: 'Explain selection'}));
    await waitFor(() => expect(mocks.explainSelection).toHaveBeenCalledWith(41, 'gemma3:4b', 'ATP powers cells'));
    const explanation = await screen.findByRole('region', {name: 'Explanation'});
    expect(explanation).toHaveTextContent('Explanation text');

    await user.click(within(explanation).getByRole('button', {name: 'Dismiss'}));
    expect(screen.queryByRole('region', {name: 'Explanation'})).not.toBeInTheDocument();
  });

  it('asks for a selection instead of calling the model without one', async () => {
    const user = userEvent.setup();
    render(<AIPanel noteId={41} open ollamaReady selection="   " onClose={() => {}} />);

    await user.click(screen.getByRole('button', {name: 'Summarize selection'}));

    expect(await screen.findByText(/select text in the note/i)).toBeInTheDocument();
    expect(mocks.summarizeSelection).not.toHaveBeenCalled();
  });

  it('runs what the selection toolbar asked for as it opens', async () => {
    render(
      <AIPanel
        noteId={41}
        open
        ollamaReady
        selection="ATP powers cells"
        request={{action: 'summarize-selection', nonce: 1}}
        onClose={() => {}}
      />,
    );

    await waitFor(() => expect(mocks.summarizeSelection).toHaveBeenCalledWith(41, 'gemma3:4b', 'ATP powers cells'));
    expect(mocks.summarizeSelection).toHaveBeenCalledTimes(1);
  });

  it.each([
    ['summarize-selection', () => mocks.summarizeSelection],
    ['flashcards', () => mocks.draftFlashcards],
  ] as const)('waits for the saved model before a first-open %s request', async (action, target) => {
    let resolveModel!: (model: string) => void;
    mocks.selectedChatModel.mockReturnValue(new Promise<string>((r) => (resolveModel = r)));
    render(
      <AIPanel
        noteId={41}
        open
        ollamaReady
        selection="ATP powers cells"
        request={{action, nonce: 1}}
        onClose={() => {}}
      />,
    );

    await waitFor(() => expect(mocks.selectedChatModel).toHaveBeenCalled());
    expect(target()).not.toHaveBeenCalled();

    resolveModel('qwen3:8b');

    await waitFor(() => expect(target()).toHaveBeenCalledWith(41, 'qwen3:8b', 'ATP powers cells'));
    expect(target()).toHaveBeenCalledTimes(1);
  });

  it('opens on the chat tab, with focus on it, when the toolbar asks to chat', async () => {
    render(<AIPanel noteId={41} open ollamaReady request={{action: 'chat', nonce: 2}} onClose={() => {}} />);

    await waitFor(() => expect(screen.getByRole('tab', {name: 'Chat', selected: true})).toHaveFocus());
  });
});

describe('AIPanel suggested flashcards', () => {
  function pendingDraft() {
    let resolve!: (value: {ID: number; Markdown: string}) => void;
    mocks.draftFlashcards.mockReturnValue(new Promise((r) => (resolve = r)));
    return (markdown: string) => act(() => resolve({ID: 3, Markdown: markdown}));
  }

  it('keeps suggesting cards when another note opens and back, and shows them only on their note', async () => {
    const finish = pendingDraft();
    const user = userEvent.setup();
    const {rerender} = render(<AIPanel noteId={41} open ollamaReady selection="Selected" onClose={() => {}} />);
    await user.click(screen.getByRole('button', {name: 'Generate flashcards'}));
    expect(await screen.findByText('Suggesting flashcards…')).toBeInTheDocument();

    rerender(<AIPanel noteId={42} open ollamaReady selection="" onClose={() => {}} />);
    expect(screen.queryByText('Suggesting flashcards…')).not.toBeInTheDocument();

    rerender(<AIPanel noteId={41} open ollamaReady selection="" onClose={() => {}} />);
    expect(screen.getByText('Suggesting flashcards…')).toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Generate flashcards'})).toBeDisabled();

    await finish('Q: Term\nA: Definition');
    expect(await screen.findByRole('group', {name: 'Suggested card: Term'})).toBeInTheDocument();
    expect(screen.queryByText('Suggesting flashcards…')).not.toBeInTheDocument();

    rerender(<AIPanel noteId={42} open ollamaReady selection="" onClose={() => {}} />);
    expect(screen.queryByRole('group', {name: 'Suggested card: Term'})).not.toBeInTheDocument();
  });

  it('shows the suggested cards that arrived while the note screen was closed', async () => {
    const finish = pendingDraft();
    const user = userEvent.setup();
    const first = render(<AIPanel noteId={41} open ollamaReady selection="Selected" onClose={() => {}} />);
    await user.click(screen.getByRole('button', {name: 'Generate flashcards'}));
    expect(await screen.findByText('Suggesting flashcards…')).toBeInTheDocument();
    first.unmount();

    await finish('Q: Term\nA: Definition');
    render(<AIPanel noteId={41} open ollamaReady selection="" onClose={() => {}} />);

    expect(await screen.findByRole('group', {name: 'Suggested card: Term'})).toBeInTheDocument();
  });

  it('shows a failure that happened while another note was open', async () => {
    let reject!: (err: Error) => void;
    mocks.draftFlashcards.mockReturnValue(new Promise((_, r) => (reject = r)));
    const user = userEvent.setup();
    const {rerender} = render(<AIPanel noteId={41} open ollamaReady selection="Selected" onClose={() => {}} />);
    await user.click(screen.getByRole('button', {name: 'Generate flashcards'}));
    rerender(<AIPanel noteId={42} open ollamaReady selection="" onClose={() => {}} />);
    await act(async () => reject(new Error('model crashed')));

    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    rerender(<AIPanel noteId={41} open ollamaReady selection="" onClose={() => {}} />);
    expect(screen.getByRole('alert')).toHaveTextContent('model crashed');
  });

  it('suggests cards that become flashcards only after Keep', async () => {
    mocks.draftFlashcards.mockResolvedValue({ID: 3, Markdown: 'Q: Term\nA: Definition\nQ: Second\nA: Other'});
    const onFlashcardKept = vi.fn();
    const user = userEvent.setup();
    render(
      <AIPanel
        noteId={41}
        open
        ollamaReady
        selection="Selected concept"
        onClose={() => {}}
        onFlashcardKept={onFlashcardKept}
      />,
    );

    await user.click(screen.getByRole('button', {name: 'Generate flashcards'}));

    const first = await screen.findByRole('group', {name: 'Suggested card: Term'});
    expect(mocks.draftFlashcards).toHaveBeenCalledWith(41, 'gemma3:4b', 'Selected concept');
    expect(first).toHaveTextContent('Definition');
    expect(screen.getByRole('group', {name: 'Suggested card: Second'})).toBeInTheDocument();
    expect(mocks.createFlashcard).not.toHaveBeenCalled();

    await user.click(within(first).getByRole('button', {name: 'Keep'}));

    await waitFor(() => expect(mocks.createFlashcard).toHaveBeenCalledWith(41, 'Term', 'Definition'));
    expect(mocks.createFlashcard).toHaveBeenCalledTimes(1);
    expect(onFlashcardKept).toHaveBeenCalledTimes(1);
    expect(screen.queryByRole('group', {name: 'Suggested card: Term'})).not.toBeInTheDocument();
    expect(screen.getByRole('group', {name: 'Suggested card: Second'})).toBeInTheDocument();
  });

  it('drops a suggestion with Dismiss without creating a card', async () => {
    const user = userEvent.setup();
    render(<AIPanel noteId={41} open ollamaReady selection="Selected" onClose={() => {}} />);

    await user.click(screen.getByRole('button', {name: 'Generate flashcards'}));
    const card = await screen.findByRole('group', {name: 'Suggested card: Term'});
    await user.click(within(card).getByRole('button', {name: 'Dismiss'}));

    expect(screen.queryByRole('region', {name: 'Suggested flashcards'})).not.toBeInTheDocument();
    expect(mocks.createFlashcard).not.toHaveBeenCalled();
  });

  it('suggests cards from the note body when nothing is selected', async () => {
    const user = userEvent.setup();
    render(<AIPanel noteId={41} open ollamaReady selection="" noteBody="  Body text for cards  " onClose={() => {}} />);

    await user.click(screen.getByRole('button', {name: 'Generate flashcards'}));

    await waitFor(() => expect(mocks.draftFlashcards).toHaveBeenCalledWith(41, 'gemma3:4b', 'Body text for cards'));
  });

  it('shows what the model wrote when it cannot be read as cards', async () => {
    mocks.draftFlashcards.mockResolvedValue({ID: 3, Markdown: 'Here are some ideas to study.'});
    const user = userEvent.setup();
    render(<AIPanel noteId={41} open ollamaReady selection="Selected" onClose={() => {}} />);

    await user.click(screen.getByRole('button', {name: 'Generate flashcards'}));

    const section = await screen.findByRole('region', {name: 'Suggested flashcards'});
    expect(section).toHaveTextContent('Here are some ideas to study.');
    expect(within(section).queryByRole('button', {name: 'Keep'})).not.toBeInTheDocument();
  });

  it('accepts all suggested flashcards from the bottom button', async () => {
    mocks.draftFlashcards.mockResolvedValue({ID: 3, Markdown: 'Q: Term\nA: Definition\nQ: Second\nA: Other'});
    const onFlashcardKept = vi.fn();
    const user = userEvent.setup();
    render(
      <AIPanel
        noteId={41}
        open
        ollamaReady
        selection="Selected concept"
        onClose={() => {}}
        onFlashcardKept={onFlashcardKept}
      />,
    );

    await user.click(screen.getByRole('button', {name: 'Generate flashcards'}));
    const section = await screen.findByRole('region', {name: 'Suggested flashcards'});

    await user.click(within(section).getByRole('button', {name: 'Accept all'}));

    await waitFor(() => expect(mocks.createFlashcard).toHaveBeenCalledTimes(2));
    expect(mocks.createFlashcard).toHaveBeenNthCalledWith(1, 41, 'Term', 'Definition');
    expect(mocks.createFlashcard).toHaveBeenNthCalledWith(2, 41, 'Second', 'Other');
    expect(onFlashcardKept).toHaveBeenCalled();
    expect(screen.queryByRole('region', {name: 'Suggested flashcards'})).not.toBeInTheDocument();
  });

  it('disables quiz and ENEM quiz buttons while another study action is running', async () => {
    mocks.enemModelStatus.mockResolvedValue({published: true, installed: true, questions: 180, classifier: 'lr'});
    let resolve!: (value: {ID: number; Markdown: string}) => void;
    mocks.draftFlashcards.mockReturnValue(new Promise((r) => (resolve = r)));
    const user = userEvent.setup();
    render(<AIPanel noteId={41} open ollamaReady selection="ATP" onClose={() => {}} />);

    await screen.findByRole('button', {name: /^Generate ENEM quiz/});
    await user.click(screen.getByRole('button', {name: 'Generate flashcards'}));

    expect(screen.getByRole('button', {name: 'Generate quiz'})).toBeDisabled();
    expect(screen.getByRole('button', {name: /^Generate ENEM quiz/})).toBeDisabled();

    resolve({ID: 3, Markdown: 'Q: Term\nA: Definition'});
    await waitFor(() => expect(screen.getByRole('button', {name: 'Generate quiz'})).toBeEnabled());
  });
});

describe('AIPanel progress', () => {
  it('shows progress text from ai:progress events without blocking the panel', async () => {
    render(<AIPanel noteId={41} open ollamaReady onClose={() => {}} />);
    await screen.findByRole('button', {name: 'Summarize note'});

    emitWailsEvent('ai:progress', {phase: 'generate_summary', status: 'started'});
    expect(await screen.findByText('Writing a summary…')).toBeInTheDocument();
    expect(screen.getByRole('button', {name: 'Close AI panel'})).toBeEnabled();

    emitWailsEvent('ai:progress', {phase: 'generate_summary', status: 'done'});
    await waitFor(() => expect(screen.queryByText('Writing a summary…')).not.toBeInTheDocument());
  });

  it('shows typing dots and a text placeholder while the model writes, announced once', async () => {
    let resolve!: (value: {NoteID: number; Markdown: string; SourceHash: string}) => void;
    mocks.draftNoteSummary.mockReturnValue(new Promise((r) => (resolve = r)));
    const user = userEvent.setup();
    render(<AIPanel noteId={41} open ollamaReady onClose={() => {}} />);

    await user.click(await screen.findByRole('button', {name: 'Summarize note'}));

    const working = await screen.findByTestId('ai-panel-working');
    const actions = screen.getByRole('region', {name: 'Study actions'});
    expect(actions.compareDocumentPosition(working) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    const status = within(working).getByRole('status');
    expect(status).toHaveTextContent('Writing a summary…');
    expect(working.querySelector('.lb-dots')).toHaveAttribute('aria-hidden', 'true');
    expect(working.querySelector('.lb-sk')).toHaveAttribute('aria-hidden', 'true');
    expect(working.querySelectorAll('.lb-skl')).toHaveLength(4);

    resolve({NoteID: 41, Markdown: 'Draft summary', SourceHash: 'h1'});

    expect(await screen.findByText('Draft summary')).toBeInTheDocument();
    expect(screen.queryByTestId('ai-panel-working')).not.toBeInTheDocument();
  });
});

describe('AIPanel untrusted markdown', () => {
  it('does not produce a navigable javascript href from a summary draft', async () => {
    mocks.draftNoteSummary.mockResolvedValue({NoteID: 41, Markdown: '[pwn](javascript:alert(1))', SourceHash: 'h'});
    const user = userEvent.setup();
    render(<AIPanel noteId={41} open ollamaReady onClose={() => {}} />);

    await user.click(screen.getByRole('button', {name: 'Summarize note'}));
    await screen.findByText(/pwn/);

    const panel = screen.getByRole('complementary', {name: 'Study with AI'});
    expect(panel.querySelector('a[href^="javascript:"]')).toBeNull();
    expect(panel.innerHTML).not.toMatch(/javascript:/i);
  });
});

describe('Titlebar', () => {
  // Models are switched in the chats and in Settings, and Settings says
  // whether local AI is running: the title bar carries neither.
  it('has no chat model picker and no local AI status', async () => {
    render(
      <Titlebar openTabs={[]} onCloseTab={() => {}} theme="dark" onSelectTab={() => {}} onToggleTheme={() => {}} />,
    );

    expect(screen.getByRole('button', {name: 'Switch theme'})).toBeInTheDocument();
    expect(screen.queryByRole('button', {name: /^Chat model/})).not.toBeInTheDocument();
    expect(screen.queryByLabelText(/^Local AI/)).not.toBeInTheDocument();
    expect(mocks.listChatModelChoices).not.toHaveBeenCalled();
  });
});
