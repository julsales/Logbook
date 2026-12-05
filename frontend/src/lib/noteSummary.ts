/** The summary a note has saved, or a draft that is not saved yet. */
export type SavedSummary = {
  markdown: string;
  /** The note changed after the summary was written. */
  stale: boolean;
  /** The note content the summary was written from. */
  sourceHash: string;
  updatedAt: string;
};

type RawSummary = {
  Markdown?: string;
  markdown?: string;
  Stale?: boolean;
  stale?: boolean;
  SourceHash?: string;
  sourceHash?: string;
  UpdatedAt?: string;
  updatedAt?: string;
};

export function normalizeNoteSummary(raw: RawSummary | null | undefined): SavedSummary {
  return {
    markdown: raw?.Markdown ?? raw?.markdown ?? '',
    stale: Boolean(raw?.Stale ?? raw?.stale),
    sourceHash: raw?.SourceHash ?? raw?.sourceHash ?? '',
    updatedAt: raw?.UpdatedAt ?? raw?.updatedAt ?? '',
  };
}
