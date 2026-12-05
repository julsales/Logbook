import '@testing-library/jest-dom/vitest';
import {cleanup, render, screen, waitFor} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {afterEach, describe, expect, it, vi} from 'vitest';
import {OllamaUpdateDialog} from '../components/OllamaUpdateDialog';
import {emitWailsEvent, resetWailsEventMock} from './wailsEventMock';

const mocks = vi.hoisted(() => ({
  ollamaVersionStatus: vi.fn(),
  browserOpenURL: vi.fn(),
}));

vi.mock('../lib/wailsEvents', async () => ({onWailsEvent: (await import('./wailsEventMock')).onWailsEvent}));
vi.mock('../../wailsjs/go/main/App', () => ({OllamaVersionStatus: mocks.ollamaVersionStatus}));
vi.mock('../../wailsjs/runtime/runtime', () => ({BrowserOpenURL: mocks.browserOpenURL}));

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
  resetWailsEventMock();
});

describe('OllamaUpdateDialog', () => {
  it('asks to update an outdated system Ollama and opens the download page', async () => {
    mocks.ollamaVersionStatus.mockResolvedValue({checked: true, outdated: true, version: '0.5.7', minimum: '0.6.7'});
    const user = userEvent.setup();
    render(<OllamaUpdateDialog />);

    const dialog = await screen.findByRole('dialog', {name: 'Update Ollama'});
    expect(dialog).toHaveTextContent('version 0.5.7');
    expect(dialog).toHaveTextContent('version 0.6.7 or newer');

    await user.click(screen.getByRole('button', {name: 'Update Ollama'}));
    expect(mocks.browserOpenURL).toHaveBeenCalledWith('https://ollama.com/download');
  });

  it('can be dismissed', async () => {
    mocks.ollamaVersionStatus.mockResolvedValue({checked: true, outdated: true, version: '0.5.7', minimum: '0.6.7'});
    const user = userEvent.setup();
    render(<OllamaUpdateDialog />);

    await user.click(await screen.findByRole('button', {name: 'Not now'}));
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });

  it('shows nothing when the version is fine or unknown', async () => {
    mocks.ollamaVersionStatus.mockResolvedValue({checked: false, outdated: false, version: '', minimum: '0.6.7'});
    render(<OllamaUpdateDialog />);
    await waitFor(() => expect(mocks.ollamaVersionStatus).toHaveBeenCalled());
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });

  it('opens when the startup check reports an outdated Ollama later', async () => {
    mocks.ollamaVersionStatus.mockResolvedValue({checked: false, outdated: false});
    render(<OllamaUpdateDialog />);
    await waitFor(() => expect(mocks.ollamaVersionStatus).toHaveBeenCalled());

    emitWailsEvent('ollama:version', {checked: true, outdated: true, version: '0.6.2', minimum: '0.6.7'});
    expect(await screen.findByRole('dialog', {name: 'Update Ollama'})).toHaveTextContent('version 0.6.2');
  });

  it('keeps the warning when the startup reply arrives after the event', async () => {
    let reply: (value: unknown) => void = () => {};
    mocks.ollamaVersionStatus.mockReturnValue(new Promise((resolve) => { reply = resolve; }));
    render(<OllamaUpdateDialog />);

    emitWailsEvent('ollama:version', {checked: true, outdated: true, version: '0.5.7', minimum: '0.6.7'});
    expect(await screen.findByRole('dialog', {name: 'Update Ollama'})).toBeInTheDocument();

    reply({checked: false, outdated: false, version: '', minimum: '0.6.7'});
    await new Promise((resolve) => setTimeout(resolve, 0));
    expect(screen.getByRole('dialog', {name: 'Update Ollama'})).toHaveTextContent('version 0.5.7');
  });
});
