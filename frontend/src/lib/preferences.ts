import {
  GetPreferences,
  SetInterfaceLanguage,
  SetTextSizePreference,
  SetThemePreference,
  SystemInterfaceLanguage,
} from '../../wailsjs/go/main/App';
import type {Theme} from '../components/types';
import {resolveLanguage, setLanguage} from '../i18n';
import type {Language, LanguagePreference, MessageKey} from '../i18n';

/** The size of note text. Medium is the size the sheet was drawn for. */
export type TextSize = 'small' | 'medium' | 'large';

export const TEXT_SIZES: {id: TextSize; label: MessageKey}[] = [
  {id: 'small', label: 'shell.textSizeSmall'},
  {id: 'medium', label: 'shell.textSizeMedium'},
  {id: 'large', label: 'shell.textSizeLarge'},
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
  /** What the person picked. Auto, the default, follows the system language. */
  language: LanguagePreference;
  /** The language this computer reports, or empty when it does not say. */
  systemLanguage: string;
  /** Medium when the person never chose a size. */
  textSize: TextSize;
};

const THEME_CACHE_KEY = 'logbook.theme';
const LANGUAGE_CACHE_KEY = 'logbook.language';

function asLanguagePreference(value: unknown): LanguagePreference {
  return value === 'en' || value === 'pt-BR' ? value : 'auto';
}

async function readSystemLanguage(): Promise<string> {
  try {
    return (await SystemInterfaceLanguage()) || '';
  } catch {
    return '';
  }
}

/**
 * Reads the saved preferences. When they cannot be read the app behaves as an
 * existing install, so a failure can never push someone back into the setup.
 */
export async function loadPreferences(): Promise<AppPreferences> {
  try {
    const raw = await GetPreferences();
    const systemLanguage = await readSystemLanguage();
    return {
      setupCompleted: Boolean(raw?.setupCompleted),
      theme: raw?.theme === 'light' || raw?.theme === 'dark' ? raw.theme : '',
      language: asLanguagePreference(raw?.language),
      systemLanguage,
      textSize: asTextSize(raw?.textSize),
    };
  } catch {
    return {setupCompleted: true, theme: '', language: 'auto', systemLanguage: '', textSize: 'medium'};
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

export function saveLanguage(code: LanguagePreference) {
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

/**
 * The language of the last launch, so the window does not flash English while
 * preferences load. A person on Auto with no saved language gets the window's own.
 */
export function cachedLanguage(): Language {
  try {
    const saved = window.localStorage.getItem(LANGUAGE_CACHE_KEY);
    if (saved === 'en' || saved === 'pt-BR') return saved;
  } catch {
    // Fall through to the window's own language.
  }
  return resolveLanguage('auto', '');
}

/**
 * Switches the whole interface to what the preference means (Auto follows the
 * system language) and remembers it for the next launch.
 */
export function applyLanguagePreference(preference: LanguagePreference, systemLanguage: string): Language {
  const language = resolveLanguage(preference, systemLanguage);
  setLanguage(language);
  cacheLanguage(language);
  return language;
}

function cacheLanguage(language: Language) {
  try {
    window.localStorage.setItem(LANGUAGE_CACHE_KEY, language);
  } catch {
    // The cache is a convenience; the saved preference is the source of truth.
  }
}

function cacheTheme(theme: Theme) {
  try {
    window.localStorage.setItem(THEME_CACHE_KEY, theme);
  } catch {
    // The cache is a convenience; the saved preference is the source of truth.
  }
}
