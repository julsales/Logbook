/** The languages the interface is translated into. */
export type Language = 'en' | 'pt-BR';

/** What the person picks: a language, or Auto to follow the system language. */
export type LanguagePreference = 'auto' | Language;

/**
 * Declares the messages of one area of the interface in both languages, side
 * by side. The types make a missing or extra key in Brazilian Portuguese a
 * compile error.
 *
 * Messages may hold `{name}` placeholders. A message with two forms separated
 * by `|` is a plural: the first form is used for one, the second otherwise
 * (the count comes from the `count` parameter).
 */
export function defineMessages<const English extends Record<string, string>>(messages: {
  en: English;
  'pt-BR': {[Key in keyof English]: string};
}) {
  return messages;
}
