import {
  GetPreferences,
  SetInterfaceLanguage,
  SetTextSizePreference,
  SetThemePreference,
} from '../../wailsjs/go/main/App';
import type {Theme} from '../components/types';

/** The size of note text. Medium is the size the sheet was drawn for. */
export type TextSize = 'small' | 'medium' | 'large';

export const TEXT_SIZES: {id: TextSize; label: string}[] = [
  {id: 'small', label: 'Small'},
  {id: 'medium', label: 'Medium'},
  {id: 'large', label: 'Large'},
];

function asTextSize(value: unknown): TextSize {
  return value === 'small' || value === 'large' ? value : 'medium';
}

/** What this installation remembers between launches, outside any workspace. */
export type AppPreferences = {
  /** False only on the first launch ever: that is when the setup shows. */
  setupCompleted: boolean;
  /** Empty when the person never chose a theme. */
  theme: Theme | '';
  language: string;
  /** Medium when the person never chose a size. */
  textSize: TextSize;
};

const THEME_CACHE_KEY = 'logbook.theme';

/**
 * Reads the saved preferences. When they cannot be read the app behaves as an
 * existing install, so a failure can never push someone back into the setup.
 */
export async function loadPreferences(): Promise<AppPreferences> {
  try {
    const raw = await GetPreferences();
    return {
      setupCompleted: Boolean(raw?.setupCompleted),
      theme: raw?.theme === 'light' || raw?.theme === 'dark' ? raw.theme : '',
      language: raw?.language || 'en',
      textSize: asTextSize(raw?.textSize),
    };
  } catch {
    return {setupCompleted: true, theme: '', language: 'en', textSize: 'medium'};
  }
}

/** The first run opens on Light paper; an install from before themes were saved keeps Dark desk. */
export function initialTheme(preferences: AppPreferences): Theme {
  if (preferences.theme) return preferences.theme;
  return preferences.setupCompleted ? 'dark' : 'light';
}

export function saveTheme(theme: Theme) {
  cacheTheme(theme);
  void Promise.resolve()
    .then(() => SetThemePreference(theme))
    .catch(() => undefined);
}

export function saveLanguage(code: string) {
  void Promise.resolve()
    .then(() => SetInterfaceLanguage(code))
    .catch(() => undefined);
}

/**
 * Sets the size of note text for the whole window: the sheet reads it from
 * `--note-size`, which `data-text-size` on <html> selects.
 */
export function applyTextSize(size: TextSize) {
  document.documentElement.dataset.textSize = size;
}

export function saveTextSize(size: TextSize) {
  void Promise.resolve()
    .then(() => SetTextSizePreference(size))
    .catch(() => undefined);
}

/** The theme of the last launch, so the window does not flash the other theme while preferences load. */
export function cachedTheme(): Theme {
  try {
    return window.localStorage.getItem(THEME_CACHE_KEY) === 'light' ? 'light' : 'dark';
  } catch {
    return 'dark';
  }
}

function cacheTheme(theme: Theme) {
  try {
    window.localStorage.setItem(THEME_CACHE_KEY, theme);
  } catch {
    // The cache is a convenience; the saved preference is the source of truth.
  }
}
