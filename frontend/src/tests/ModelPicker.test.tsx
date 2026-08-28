import '@testing-library/jest-dom/vitest';
import {cleanup, render, screen, waitFor} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {afterEach, describe, expect, it, vi} from 'vitest';
import {ModelPicker} from '../components/ModelPicker';
import {Settings} from '../components/Settings';
import {CHAT_MODEL_EVENT} from '../lib/chatModel';

const mocks = vi.hoisted(() => ({
  listChatModelChoices: vi.fn(),
  selectedChatModel: vi.fn(),
  setSelectedChatModel: vi.fn(),
}));

vi.mock('../../wailsjs/go/main/App', () => ({
  ListChatModelChoices: mocks.listChatModelChoices,
  SelectedChatModel: mocks.selectedChatModel,
  SetSelectedChatModel: mocks.setSelectedChatModel,
}));

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
  mocks.selectedChatModel.mockResolvedValue('qwen3:8b');
  mocks.listChatModelChoices.mockResolvedValue([
    {id: 'qwen3:8b', compatible: true, recommended: true},
    {id: 'qwen3:4b', compatible: true, recommended: false},
    {id: 'qwen3:14b', compatible: false, recommended: false},
  ]);
  mocks.setSelectedChatModel.mockResolvedValue(undefined);
});

mocks.selectedChatModel.mockResolvedValue('qwen3:8b');
mocks.listChatModelChoices.mockResolvedValue([
  {id: 'qwen3:8b', compatible: true, recommended: true},
  {id: 'qwen3:4b', compatible: true, recommended: false},
  {id: 'qwen3:14b', compatible: false, recommended: false},
]);

describe('ModelPicker', () => {
  it('lists catalog models with the recommended choice selected', async () => {
    render(<ModelPicker />);
    expect(await screen.findByRole('radio', {name: /qwen3:8b/i})).toHaveAttribute('aria-checked', 'true');
    expect(screen.getByText('Recommended')).toBeInTheDocument();
    expect(screen.getByText('Fits this machine')).toBeInTheDocument();
    expect(screen.getByText('May not fit')).toBeInTheDocument();
  });

  it('normalizes Wails Go-style choice fields', async () => {
    mocks.listChatModelChoices.mockResolvedValue([
      {ID: 'qwen3:8b', Compatible: true, Recommended: true},
      {ID: 'qwen3:4b', Compatible: true, Recommended: false},
    ]);
    render(<ModelPicker />);
    expect(await screen.findByRole('radio', {name: /qwen3:8b/i})).toBeInTheDocument();
    expect(screen.getByText('Recommended')).toBeInTheDocument();
  });

  it('lets the user pick a catalog model', async () => {
    const user = userEvent.setup();
    const seen: string[] = [];
    const onChanged = (event: Event) => {
      seen.push(String((event as CustomEvent<string>).detail ?? ''));
    };
    window.addEventListener(CHAT_MODEL_EVENT, onChanged);
    render(<ModelPicker />);

    await user.click(await screen.findByRole('radio', {name: /qwen3:4b/i}));
    await waitFor(() => {
      expect(mocks.setSelectedChatModel).toHaveBeenCalledWith('qwen3:4b');
    });
    expect(seen).toEqual(['qwen3:4b']);
    expect(screen.getByRole('radio', {name: /qwen3:4b/i})).toHaveAttribute('aria-checked', 'true');
    window.removeEventListener(CHAT_MODEL_EVENT, onChanged);
  });
});

describe('Settings', () => {
  it('shows local AI status and the catalog on a dedicated page', async () => {
    render(<Settings ollamaReady={false} />);
    expect(screen.getByRole('heading', {name: 'Settings'})).toBeInTheDocument();
    expect(screen.getByText(/ollama is not ready/i)).toBeInTheDocument();
    expect(await screen.findByRole('radio', {name: /qwen3:8b/i})).toBeInTheDocument();
  });
});
