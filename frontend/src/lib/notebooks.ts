import type {NoteSummary} from '../components/types';

export type NotebookColor = 'neutral' | 'petrol' | 'coral' | 'plum' | 'moss' | 'kraft' | 'slate';

export type NotebookSection = {
  name: string;
  noteIds: number[];
};

/** One entry of the shelf. `name` is the folder name, empty for Loose notes. */
export type Notebook = {
  name: string;
  color: NotebookColor;
  favorite: boolean;
  loose: boolean;
  noteCount: number;
  /** Notes directly in the notebook, outside any section. */
  noteIds: number[];
  sections: NotebookSection[];
};

/** Where a note lives, for labels and colours next to a note. */
export type NotePlacement = {
  notebook: string;
  section: string;
  title: string;
  color: NotebookColor;
  loose: boolean;
};

export const LOOSE_NOTES = 'Loose notes';

/** The colours a notebook can take, in complementary pairs. */
export const NOTEBOOK_COLORS: {value: NotebookColor; label: string}[] = [
  {value: 'petrol', label: 'Petrol'},
  {value: 'coral', label: 'Coral'},
  {value: 'plum', label: 'Plum'},
  {value: 'moss', label: 'Moss'},
  {value: 'kraft', label: 'Kraft'},
  {value: 'slate', label: 'Slate'},
];

const COLOR_CLASS: Record<NotebookColor, string> = {
  neutral: 'lb-n0',
  petrol: 'lb-n1',
  coral: 'lb-n2',
  plum: 'lb-n3',
  moss: 'lb-n4',
  kraft: 'lb-n5',
  slate: 'lb-n6',
};

/** The class that sets `--nbc` to a notebook colour. */
export function colorClass(color: NotebookColor): string {
  return COLOR_CLASS[color] ?? COLOR_CLASS.neutral;
}

export function notebookTitle(notebook: Pick<Notebook, 'name' | 'loose'>): string {
  return notebook.loose ? LOOSE_NOTES : notebook.name;
}

type RawSection = {name?: string; noteIds?: number[] | null};
type RawNotebook = {
  name?: string;
  color?: string;
  favorite?: boolean;
  loose?: boolean;
  noteCount?: number;
  noteIds?: number[] | null;
  sections?: RawSection[] | null;
};

export function normalizeNotebook(raw: RawNotebook): Notebook {
  const color = raw.color && raw.color in COLOR_CLASS ? (raw.color as NotebookColor) : 'neutral';
  return {
    name: raw.name ?? '',
    color,
    favorite: Boolean(raw.favorite),
    loose: Boolean(raw.loose),
    noteCount: raw.noteCount ?? 0,
    noteIds: raw.noteIds ?? [],
    sections: (raw.sections ?? []).map((section) => ({name: section.name ?? '', noteIds: section.noteIds ?? []})),
  };
}

export function placementsByNote(notebooks: Notebook[]): Map<number, NotePlacement> {
  const placements = new Map<number, NotePlacement>();
  for (const notebook of notebooks) {
    const base = {
      notebook: notebook.name,
      title: notebookTitle(notebook),
      color: notebook.color,
      loose: notebook.loose,
    };
    for (const id of notebook.noteIds) placements.set(id, {...base, section: ''});
    for (const section of notebook.sections) {
      for (const id of section.noteIds) placements.set(id, {...base, section: section.name});
    }
  }
  return placements;
}

const STRIP_SIZE = 4;

/**
 * The notebooks on Today: the first four of the shelf, which already lists
 * favourites first. Loose notes takes a place only when it holds notes or is
 * a favourite.
 */
export function todayStrip(notebooks: Notebook[]): Notebook[] {
  return notebooks
    .filter((notebook) => !notebook.loose || notebook.favorite || notebook.noteCount > 0)
    .slice(0, STRIP_SIZE);
}

/** The notes of a notebook, newest first, optionally only one section. */
export function notebookNotes(
  notebook: Notebook,
  notes: NoteSummary[],
  section?: string,
): {note: NoteSummary; section: string}[] {
  const sectionOf = new Map<number, string>();
  if (section === undefined) for (const id of notebook.noteIds) sectionOf.set(id, '');
  for (const entry of notebook.sections) {
    if (section !== undefined && entry.name !== section) continue;
    for (const id of entry.noteIds) sectionOf.set(id, entry.name);
  }
  return notes
    .filter((note) => sectionOf.has(note.id))
    .map((note) => ({note, section: sectionOf.get(note.id) ?? ''}))
    .sort((a, b) => b.note.updatedAt.localeCompare(a.note.updatedAt));
}

export function countLabel(count: number, singular: string, plural = `${singular}s`): string {
  return `${count} ${count === 1 ? singular : plural}`;
}

/** "Biology", "Biology and Math", "Biology, History and Math". */
export function joinNames(names: string[]): string {
  if (names.length <= 1) return names.join('');
  return `${names.slice(0, -1).join(', ')} and ${names[names.length - 1]}`;
}

const SHORT_DATE = new Intl.DateTimeFormat('en-GB', {day: 'numeric', month: 'short'});
const SHORT_DATE_YEAR = new Intl.DateTimeFormat('en-GB', {day: 'numeric', month: 'short', year: 'numeric'});
const WEEKDAY = new Intl.DateTimeFormat('en-GB', {weekday: 'long'});
const DAY_MONTH = new Intl.DateTimeFormat('en-GB', {day: 'numeric', month: 'long'});

/** "3 Nov", with the year when it is not the current one. Empty when unknown. */
export function shortDate(iso: string, now = new Date()): string {
  const date = new Date(iso);
  if (!iso || Number.isNaN(date.getTime())) return '';
  return date.getFullYear() === now.getFullYear() ? SHORT_DATE.format(date) : SHORT_DATE_YEAR.format(date);
}

/** "Tuesday, 3 November". */
export function longDate(date: Date): string {
  return `${WEEKDAY.format(date)}, ${DAY_MONTH.format(date)}`;
}
