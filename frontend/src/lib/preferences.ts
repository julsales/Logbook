import {GetPreferences, SetInterfaceLanguage, SetThemePreference} from '../../wailsjs/go/main/App';
import type {Theme} from '../components/types';

/** What this installation remembers between launches, outside any workspace. */
export type AppPreferences = {
  /** False only on the first launch ever: that is when the setup shows. */
  setupCompleted: boolean;
  /** Empty when the person never chose a theme. */
  theme: Theme | '';
  language: string;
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
    };
  } catch {
    return {setupCompleted: true, theme: '', language: 'en'};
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
