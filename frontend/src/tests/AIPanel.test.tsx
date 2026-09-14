import '@testing-library/jest-dom/vitest';
import {cleanup, render, screen, waitFor} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {afterEach, beforeAll, describe, expect, it, vi} from 'vitest';
import {AIPanel} from '../components/AIPanel';
import {Titlebar} from '../components/Titlebar';
import {resetChatSession} from '../components/sideChatModel';
import {emitWailsEvent, resetWailsEventMock} from './wailsEventMock';

const mocks = vi.hoisted(() => ({
  draftFlashcards: vi.fn(),
  explainSelection: vi.fn(),
  generateNoteSummary: vi.fn(),
  getNoteSummary: vi.fn(),
  listChatMessages: vi.fn(),
  ollamaReady: vi.fn(),
  recommendedChatModel: vi.fn(),
  summarizeSelection: vi.fn(),
  updateNoteSummary: vi.fn(),
}));

vi.mock('../lib/wailsEvents', async () => {
  const mock = await import('./wailsEventMock');
  return {
    onWailsEvent: mock.onWailsEvent,
  };
});

vi.mock('../../wailsjs/go/main/App', () => ({
  ConfirmChatFlashcards: vi.fn(),
  DraftFlashcards: mocks.draftFlashcards,
  ExplainSelection: mocks.explainSelection,
  GenerateNoteSummary: mocks.generateNoteSummary,
  GetNoteSummary: mocks.getNoteSummary,
  ListChatMessages: mocks.listChatMessages,
  OllamaReady: mocks.ollamaReady,
  ProposeChatAction: vi.fn(async () => 'job-1'),
  RecommendedChatModel: mocks.recommendedChatModel,
  StartChat: vi.fn(async () => 'job-1'),
  SummarizeSelection: mocks.summarizeSelection,
  UpdateNoteSummary: mocks.updateNoteSummary,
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
  resetChatSession();
  mocks.getNoteSummary.mockResolvedValue({NoteID: 41, Markdown: '', Stale: false});
  mocks.recommendedChatModel.mockResolvedValue('gemma3:4b');
  mocks.listChatMessages.mockResolvedValue([]);
  mocks.generateNoteSummary.mockResolvedValue({NoteID: 41, Markdown: 'Generated summary', Stale: false});
  mocks.updateNoteSummary.mockResolvedValue({NoteID: 41, Markdown: 'Edited summary', Stale: false});
  mocks.summarizeSelection.mockResolvedValue({ID: 1, Markdown: 'Selection summary'});
  mocks.explainSelection.mockResolvedValue({ID: 2, Markdown: 'Explanation'});
  mocks.draftFlashcards.mockResolvedValue({ID: 3, Markdown: 'Q: Term\nA: Definition'});
});

mocks.getNoteSummary.mockResolvedValue({NoteID: 41, Markdown: '', Stale: false});
mocks.recommendedChatModel.mockResolvedValue('gemma3:4b');

describe('AIPanel disabled state', () => {
  it('shows disabled message and disables study actions when Ollama is not ready', async () => {
    render(<AIPanel noteId={41} open ollamaReady={false} onClose={() => {}} selection="selected text" />);

    const disabledCopy = await screen.findAllByText(/local ai is not ready/i);
    expect(disabledCopy.length).toBeGreaterThan(0);
    expect(screen.getByRole('button', {name: /generate summary/i})).toBeDisabled();
    expect(screen.getByRole('button', {name: /summarize selection/i})).toBeDisabled();
    expect(screen.getByRole('button', {name: /explain selection/i})).toBeDisabled();
    expect(screen.getByRole('button', {name: /draft flashcards/i})).toBeDisabled();
    expect(screen.getByRole('complementary', {name: 'AI study panel'})).toBeInTheDocument();
    for (const node of disabledCopy) {
      expect(node.textContent).not.toMatch(/settings/i);
    }
  });

  it('still lets the user edit a cached summary when Ollama is not ready', async () => {
    mocks.getNoteSummary.mockResolvedValue({NoteID: 41, Markdown: 'Cached summary', Stale: false});
    const user = userEvent.setup();
    render(<AIPanel noteId={41} open ollamaReady={false} onClose={() => {}} />);

    expect(await screen.findByText('Cached summary')).toBeInTheDocument();
    await user.click(screen.getByRole('button', {name: /edit summary/i}));
    const textarea = screen.getByRole('textbox', {name: 'Edit summary'});
    await user.clear(textarea);
    await user.type(textarea, 'Hand-edited summary');
    await user.click(screen.getByRole('button', {name: 'Save summary'}));

    await waitFor(() => {
      expect(mocks.updateNoteSummary).toHaveBeenCalledWith(41, 'Hand-edited summary');
    });
  });
});

describe('AIPanel drawer', () => {
  it('renders when open and hides when close is clicked', async () => {
    const onClose = vi.fn();
    const user = userEvent.setup();

    const {rerender} = render(<AIPanel noteId={41} open={false} ollamaReady={false} onClose={onClose} />);
    expect(screen.queryByRole('complementary', {name: 'AI study panel'})).not.toBeInTheDocument();

    rerender(<AIPanel noteId={41} open ollamaReady={false} onClose={onClose} />);
    expect(screen.getByRole('complementary', {name: 'AI study panel'})).toBeInTheDocument();

    await user.click(screen.getByRole('button', {name: 'Close AI panel'}));
    expect(onClose).toHaveBeenCalledTimes(1);
  });
});

describe('AIPanel study actions when ready', () => {
  it.each([
    ['Generate summary', mocks.generateNoteSummary],
    ['Summarize selection', mocks.summarizeSelection],
    ['Explain selection', mocks.explainSelection],
    ['Draft flashcards', mocks.draftFlashcards],
  ] as const)('re-enables actions when %s rejects after timeout or cancellation', async (label, binding) => {
    let rejectRequest!: (reason: string) => void;
    binding.mockImplementationOnce(() => new Promise((_resolve, reject) => { rejectRequest = reject; }));
    const user = userEvent.setup();
    render(<AIPanel noteId={41} open ollamaReady selection="private selection" onClose={() => {}} />);
    const action = await screen.findByRole('button', {name: new RegExp(label, 'i')});
    await waitFor(() => expect(action).toBeEnabled());
    await user.click(action);
    expect(action).toBeDisabled();
    rejectRequest('context deadline exceeded');
    expect(await screen.findByRole('alert')).toBeInTheDocument();
    for (const name of ['Generate summary', 'Summarize selection', 'Explain selection', 'Draft flashcards']) {
      expect(screen.getByRole('button', {name: new RegExp(name, 'i')})).toBeEnabled();
    }
  });

  it('calls GenerateNoteSummary when generating a note summary', async () => {
    const user = userEvent.setup();
    render(<AIPanel noteId={41} open ollamaReady selection="mitochondria" onClose={() => {}} />);

    await user.click(await screen.findByRole('button', {name: /generate summary/i}));

    await waitFor(() => {
      expect(mocks.generateNoteSummary).toHaveBeenCalledWith(41, 'gemma3:4b');
    });
    expect(await screen.findByText('Generated summary')).toBeInTheDocument();
  });

  it('calls selection study actions when selection is provided', async () => {
    const user = userEvent.setup();
    render(<AIPanel noteId={41} open ollamaReady selection="ATP stores energy" onClose={() => {}} />);

    await user.click(await screen.findByRole('button', {name: /summarize selection/i}));
    await waitFor(() => {
      expect(mocks.summarizeSelection).toHaveBeenCalledWith(41, 'gemma3:4b', 'ATP stores energy');
    });

    await user.click(screen.getByRole('button', {name: /explain selection/i}));
    await waitFor(() => {
      expect(mocks.explainSelection).toHaveBeenCalledWith(41, 'gemma3:4b', 'ATP stores energy');
    });

    await user.click(screen.getByRole('button', {name: /draft flashcards/i}));
    await waitFor(() => {
      expect(mocks.draftFlashcards).toHaveBeenCalledWith(41, 'gemma3:4b', 'ATP stores energy');
    });
  });

  it('shows a message instead of calling bindings when selection is empty', async () => {
    const user = userEvent.setup();
    render(<AIPanel noteId={41} open ollamaReady selection="" onClose={() => {}} />);

    await user.click(await screen.findByRole('button', {name: /summarize selection/i}));
    expect(mocks.summarizeSelection).not.toHaveBeenCalled();
    expect(screen.getByText(/select text in the note/i)).toBeInTheDocument();
  });

  it('drafts flashcards from the note body when selection is empty', async () => {
    const user = userEvent.setup();
    render(
      <AIPanel
        noteId={41}
        open
        ollamaReady
        selection=""
        noteBody="Mitochondria produce ATP."
        onClose={() => {}}
      />,
    );

    await user.click(await screen.findByRole('button', {name: /draft flashcards/i}));
    await waitFor(() => {
      expect(mocks.draftFlashcards).toHaveBeenCalledWith(41, 'gemma3:4b', 'Mitochondria produce ATP.');
    });
  });

  it('calls UpdateNoteSummary when saving an edited summary', async () => {
    mocks.getNoteSummary.mockResolvedValue({NoteID: 41, Markdown: 'Original summary', Stale: false});
    const user = userEvent.setup();
    render(<AIPanel noteId={41} open ollamaReady onClose={() => {}} />);

    expect(await screen.findByText('Original summary')).toBeInTheDocument();
    await user.click(screen.getByRole('button', {name: /edit summary/i}));
    const textarea = screen.getByRole('textbox', {name: 'Edit summary'});
    await user.clear(textarea);
    await user.type(textarea, 'Edited summary');
    await user.click(screen.getByRole('button', {name: 'Save summary'}));

    await waitFor(() => {
      expect(mocks.updateNoteSummary).toHaveBeenCalledWith(41, 'Edited summary');
    });
  });

  it('shows progress text from ai:progress events without blocking the panel', async () => {
    mocks.generateNoteSummary.mockImplementation(() => new Promise((resolve) => {
      setTimeout(() => resolve({NoteID: 41, Markdown: 'Done', Stale: false}), 50);
    }));
    const user = userEvent.setup();
    render(<AIPanel noteId={41} open ollamaReady onClose={() => {}} />);

    await user.click(await screen.findByRole('button', {name: /generate summary/i}));
    emitWailsEvent('ai:progress', {phase: 'generate_summary', status: 'started'});
    expect(await screen.findByText(/generating summary/i)).toBeInTheDocument();

    await waitFor(() => {
      expect(screen.getByText('Done')).toBeInTheDocument();
    });
    expect(screen.getByRole('complementary', {name: 'AI study panel'})).toBeInTheDocument();
  });
});

describe('AIPanel untrusted markdown', () => {
  it('does not produce a navigable javascript href from summary markdown', async () => {
    mocks.getNoteSummary.mockResolvedValue({
      NoteID: 41,
      Markdown: '[pwn](javascript:alert(1))',
      Stale: false,
    });

    render(<AIPanel noteId={41} open ollamaReady={false} onClose={() => {}} />);

    expect(await screen.findByText(/pwn/)).toBeInTheDocument();
    const panel = screen.getByRole('complementary', {name: 'AI study panel'});
    expect(panel.querySelector('a[href^="javascript:"]')).toBeNull();
    expect(panel.innerHTML).not.toMatch(/javascript:/i);
  });
});

describe('Titlebar Ollama status', () => {
  it('shows offline status when Ollama is not ready', () => {
    render(
      <Titlebar
        openTabs={[]}
        onCloseTab={() => {}}
        theme="dark"
        onSelectTab={() => {}}
        onToggleTheme={() => {}}
        ollamaReady={false}
      />,
    );

    const status = screen.getByLabelText('Ollama not ready');
    expect(status).toBeInTheDocument();
    expect(status.parentElement?.className ?? '').not.toMatch(/\bhidden\b/);
  });

  it('shows online status when Ollama is ready', () => {
    render(
      <Titlebar
        openTabs={[]}
        onCloseTab={() => {}}
        theme="dark"
        onSelectTab={() => {}}
        onToggleTheme={() => {}}
        ollamaReady
      />,
    );

    expect(screen.getByLabelText('Ollama ready')).toBeInTheDocument();
  });
});
