import {afterEach, describe, expect, it, vi} from 'vitest';
import {applyTextSize, initialTheme, loadPreferences, saveTextSize} from '../lib/preferences';

const mocks = vi.hoisted(() => ({getPreferences: vi.fn(), setTextSize: vi.fn()}));

vi.mock('../../wailsjs/go/main/App', () => ({
  GetPreferences: mocks.getPreferences,
  SetInterfaceLanguage: vi.fn(),
  SetTextSizePreference: mocks.setTextSize,
  SetThemePreference: vi.fn(),
}));

afterEach(() => vi.clearAllMocks());

describe('installation preferences', () => {
  it('reports the first launch only when the saved flag says so', async () => {
    mocks.getPreferences.mockResolvedValue({setupCompleted: false, theme: '', language: ''});
    expect(await loadPreferences()).toEqual({setupCompleted: false, theme: '', language: 'en', textSize: 'medium'});

    mocks.getPreferences.mockResolvedValue({
      setupCompleted: true,
      theme: 'light',
      language: 'pt-BR',
      textSize: 'large',
    });
    expect(await loadPreferences()).toEqual({
      setupCompleted: true,
      theme: 'light',
      language: 'pt-BR',
      textSize: 'large',
    });
  });

  it('treats unreadable preferences as an existing install, never as a first launch', async () => {
    mocks.getPreferences.mockRejectedValue(new Error('disk error'));
    expect((await loadPreferences()).setupCompleted).toBe(true);
  });

  it('ignores a theme it does not know', async () => {
    mocks.getPreferences.mockResolvedValue({setupCompleted: true, theme: 'sepia', language: 'en'});
    expect((await loadPreferences()).theme).toBe('');
  });

  it('opens the first run on Light paper and keeps Dark desk for installs from before themes were saved', () => {
    expect(initialTheme({setupCompleted: false, theme: '', language: 'en', textSize: 'medium'})).toBe('light');
    expect(initialTheme({setupCompleted: true, theme: '', language: 'en', textSize: 'medium'})).toBe('dark');
    expect(initialTheme({setupCompleted: true, theme: 'light', language: 'en', textSize: 'medium'})).toBe('light');
  });

  it('reads an unknown or missing text size as medium', async () => {
    mocks.getPreferences.mockResolvedValue({setupCompleted: true, theme: 'dark', language: 'en', textSize: 'huge'});
    expect((await loadPreferences()).textSize).toBe('medium');

    mocks.getPreferences.mockRejectedValue(new Error('disk error'));
    expect((await loadPreferences()).textSize).toBe('medium');
  });

  it('applies the text size to the whole window and saves it', async () => {
    applyTextSize('large');
    expect(document.documentElement.dataset.textSize).toBe('large');

    saveTextSize('small');
    await vi.waitFor(() => expect(mocks.setTextSize).toHaveBeenCalledWith('small'));
  });
});
