import {t} from '../i18n';

/** The message of a failed call, or `fallback` when it carries none. */
export function errorMessage(err: unknown, fallback: string): string {
  if (err instanceof Error && err.message.trim()) return err.message;
  if (typeof err === 'string' && err.trim()) return err;
  return fallback;
}

/**
 * Turns a failed AI call into a readable message, translating raw Go context
 * errors like "context deadline exceeded" instead of showing them verbatim.
 */
export function aiErrorMessage(err: unknown, fallback: string): string {
  const raw = errorMessage(err, '');
  if (!raw) return fallback;
  if (/context deadline exceeded/i.test(raw)) return t('chat.generationTimedOut');
  if (/context canceled/i.test(raw)) return t('chat.generationCanceled');
  return raw;
}
