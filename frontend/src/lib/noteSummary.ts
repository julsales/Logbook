export type SummaryScope = 'note' | 'selection';

/** A summary saved for a note (whole note or selected passage), or an unsaved draft. */
export type SavedSummary = {
  id: number;
  scope: SummaryScope;
  markdown: string;
  /** The note changed after the summary was written. */
  stale: boolean;
  /** The note content the summary was written from. */
  sourceHash: string;
  updatedAt: string;
};

type RawSummary = {
  ID?: number;
  id?: number;
  Scope?: string;
  scope?: string;
  Markdown?: string;
  markdown?: string;
  Stale?: boolean;
  stale?: boolean;
  SourceHash?: string;
  sourceHash?: string;
  UpdatedAt?: string;
  updatedAt?: string;
};

function normalizeScope(raw: string | undefined): SummaryScope {
  return raw === 'selection' ? 'selection' : 'note';
}

export function normalizeNoteSummary(raw: RawSummary | null | undefined): SavedSummary {
  return {
    id: Number(raw?.ID ?? raw?.id ?? 0),
    scope: normalizeScope(raw?.Scope ?? raw?.scope),
    markdown: raw?.Markdown ?? raw?.markdown ?? '',
    stale: Boolean(raw?.Stale ?? raw?.stale),
    sourceHash: raw?.SourceHash ?? raw?.sourceHash ?? '',
    updatedAt: raw?.UpdatedAt ?? raw?.updatedAt ?? '',
  };
}

export function normalizeNoteSummaries(raw: unknown): SavedSummary[] {
  if (!Array.isArray(raw)) return [];
  return raw.map((entry) => normalizeNoteSummary(entry as RawSummary)).filter((entry) => entry.markdown.trim() !== '');
}
