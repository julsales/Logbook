import type {NotebookColor} from './notebooks';
import {LOOSE_NOTES, countLabel, normalizeNotebook} from './notebooks';

/** One row of the trash: a deleted note, or a notebook with everything in it. */
export type TrashItem = {
  id: number;
  kind: 'note' | 'notebook';
  name: string;
  /** Where it was: the notebook folder, empty for Loose notes. */
  notebook: string;
  section: string;
  color: NotebookColor;
  noteCount: number;
  noteIds: number[];
  trashedAt: string;
  purgeAt: string;
};

/** Where a restored item went. */
export type RestoredItem = {
  itemId: number;
  kind: 'note' | 'notebook';
  name: string;
  notebook: string;
  section: string;
  noteIds: number[];
  /** True when a notebook came back under a numbered name. */
  renamed: boolean;
};

type RawItem = Partial<Omit<TrashItem, 'kind' | 'color' | 'noteIds'>> & {
  kind?: string;
  color?: string;
  noteIds?: number[] | null;
};
type RawRestored = Partial<Omit<RestoredItem, 'kind' | 'noteIds'>> & {kind?: string; noteIds?: number[] | null};

export function normalizeTrashItem(raw: RawItem): TrashItem {
  return {
    id: raw.id ?? 0,
    kind: raw.kind === 'notebook' ? 'notebook' : 'note',
    name: raw.name || 'Untitled',
    notebook: raw.notebook ?? '',
    section: raw.section ?? '',
    color: normalizeNotebook({color: raw.color}).color,
    noteCount: raw.noteCount ?? 0,
    noteIds: raw.noteIds ?? [],
    trashedAt: raw.trashedAt ?? '',
    purgeAt: raw.purgeAt ?? '',
  };
}

export function normalizeRestored(raw: RawRestored): RestoredItem {
  return {
    itemId: raw.itemId ?? 0,
    kind: raw.kind === 'notebook' ? 'notebook' : 'note',
    name: raw.name || 'Untitled',
    notebook: raw.notebook ?? '',
    section: raw.section ?? '',
    noteIds: raw.noteIds ?? [],
    renamed: Boolean(raw.renamed),
  };
}

/** "Biology › Cells", "Biology", or "Loose notes". */
export function placeLabel(notebook: string, section = ''): string {
  if (!notebook) return LOOSE_NOTES;
  return section ? `${notebook} › ${section}` : notebook;
}

/** What the toast says after notes went to the trash. */
export function trashedNotesLabel(count: number): string {
  return count === 1 ? 'Note moved to trash' : `${count} notes moved to trash`;
}

const DAY_MS = 86400000;

/** Whole days until the item is deleted forever; 0 on its last day. */
export function daysLeft(purgeAt: string, now = new Date()): number | undefined {
  const purge = new Date(purgeAt).getTime();
  if (!purgeAt || Number.isNaN(purge)) return undefined;
  return Math.max(0, Math.ceil((purge - now.getTime()) / DAY_MS));
}

/** "Deleted forever in 27 days", "Deleted forever today". */
export function purgeLabel(purgeAt: string, now = new Date()): string {
  const days = daysLeft(purgeAt, now);
  if (days === undefined) return '';
  return days === 0 ? 'Deleted forever today' : `Deleted forever in ${countLabel(days, 'day')}`;
}

/** Says where restored items went, and the new name of a notebook that was renamed. */
export function restoredLabel(restored: RestoredItem[]): string {
  if (restored.length === 0) return 'Nothing was restored';
  const renamed = restored
    .filter((item) => item.kind === 'notebook' && item.renamed)
    .map((item) => `${item.name} renamed to ${item.notebook}`);
  if (restored.length > 1) {
    return [`Restored ${restored.length} items`, ...renamed].join(' · ');
  }
  const [item] = restored;
  if (item.kind === 'notebook') {
    return item.renamed
      ? `Restored ${item.name}, renamed to ${item.notebook}`
      : `Restored ${item.notebook || item.name}`;
  }
  return `Restored ${item.name} to ${placeLabel(item.notebook, item.section)}`;
}
