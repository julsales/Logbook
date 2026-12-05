import {afterEach, describe, expect, it, vi} from 'vitest';
import {initialTheme, loadPreferences} from '../lib/preferences';

const mocks = vi.hoisted(() => ({getPreferences: vi.fn()}));

vi.mock('../../wailsjs/go/main/App', () => ({
  GetPreferences: mocks.getPreferences,
  SetInterfaceLanguage: vi.fn(),
  SetThemePreference: vi.fn(),
}));

afterEach(() => vi.clearAllMocks());

describe('installation preferences', () => {
  it('reports the first launch only when the saved flag says so', async () => {
    mocks.getPreferences.mockResolvedValue({setupCompleted: false, theme: '', language: ''});
    expect(await loadPreferences()).toEqual({setupCompleted: false, theme: '', language: 'en'});

    mocks.getPreferences.mockResolvedValue({setupCompleted: true, theme: 'light', language: 'pt-BR'});
    expect(await loadPreferences()).toEqual({setupCompleted: true, theme: 'light', language: 'pt-BR'});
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
    expect(initialTheme({setupCompleted: false, theme: '', language: 'en'})).toBe('light');
    expect(initialTheme({setupCompleted: true, theme: '', language: 'en'})).toBe('dark');
    expect(initialTheme({setupCompleted: true, theme: 'light', language: 'en'})).toBe('light');
  });
});
