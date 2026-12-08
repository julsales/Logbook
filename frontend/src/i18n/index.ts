import {Fragment, createElement, useSyncExternalStore} from 'react';
import type {ReactNode} from 'react';
import {catalog, type MessageKey} from './catalog';
import type {Language, LanguagePreference} from './define';

export type {Language, LanguagePreference} from './define';
export type {MessageKey} from './catalog';

/** The choices of the interface language selector. Auto comes first. */
export const LANGUAGE_CHOICES: {code: LanguagePreference; name: string}[] = [
  {code: 'auto', name: 'Auto'},
  {code: 'en', name: 'English'},
  {code: 'pt-BR', name: 'Português (Brasil)'},
];

export type Params = Record<string, string | number>;

let current: Language = 'en';
const listeners = new Set<() => void>();

export function getLanguage(): Language {
  return current;
}

/** Switches the whole interface, at once, to another language. */
export function setLanguage(language: Language) {
  if (language === current) return;
  current = language;
  if (typeof document !== 'undefined') document.documentElement.lang = language;
  for (const listener of listeners) listener();
}

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => listeners.delete(listener);
}

/** Portuguese anywhere reads as Brazilian Portuguese; everything else as English. */
export function languageOfLocale(locale: string | undefined | null): Language {
  return /^pt([-_]|$)/i.test(locale ?? '') ? 'pt-BR' : 'en';
}

/**
 * The language a preference means. Auto follows the system language the app
 * reports, then the window's own, and falls back to English.
 */
export function resolveLanguage(preference: string, systemLocale?: string | null): Language {
  if (preference === 'en' || preference === 'pt-BR') return preference;
  return languageOfLocale(systemLocale || (typeof navigator === 'undefined' ? '' : navigator.language));
}

/** The locale for dates and numbers in the current language. */
export function dateLocale(): string {
  return current === 'pt-BR' ? 'pt-BR' : 'en-GB';
}

function fill(text: string, params?: Params): string {
  if (!params) return text;
  return text.replace(/\{(\w+)\}/g, (match, name: string) => (name in params ? String(params[name]) : match));
}

function pick(text: string, params?: Params): string {
  if (typeof params?.count !== 'number' || !text.includes('|')) return text;
  const [one, other] = text.split('|');
  return params.count === 1 ? one : other;
}

/**
 * Translates a message into the current language. It can be called anywhere,
 * but only components that call `useT` redraw when the language changes.
 */
export function t(key: MessageKey, params?: Params): string {
  const text = catalog[current][key] ?? catalog.en[key] ?? key;
  return fill(pick(text, params), params);
}

/**
 * A message with elements in it: each `{name}` is replaced by the element of
 * that name, for text that has a link or a key cap in the middle of it.
 */
export function tRich(key: MessageKey, nodes: Record<string, ReactNode>): ReactNode {
  const text = catalog[current][key] ?? catalog.en[key] ?? key;
  return text.split(/(\{\w+\})/).map((part, index) => {
    const name = /^\{(\w+)\}$/.exec(part)?.[1];
    return createElement(Fragment, {key: index}, name && name in nodes ? nodes[name] : part);
  });
}

/** `t` for components: they redraw when the language changes. */
export function useT(): typeof t {
  useSyncExternalStore(subscribe, getLanguage);
  return t;
}

/** The current language, for components that format dates or numbers. */
export function useLanguage(): Language {
  return useSyncExternalStore(subscribe, getLanguage);
}

/** A file status from the app, such as `unreadable`, in words the person reads. */
export function fileStatusLabel(status: string): string {
  const key = `common.status_${status}`;
  return key in catalog.en ? t(key as MessageKey) : status.replaceAll('_', ' ');
}
