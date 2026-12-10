import type {NoteSummary} from '../components/types';
import {dateLocale, t} from '../i18n';
import type {MessageKey} from '../i18n';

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
  /** The general review skips the notes of this notebook. */
  outOfReview?: boolean;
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

/** The name of the notebook that holds the notes with no notebook, in the language of the app. */
export function looseNotes(): string {
  return t('common.looseNotes');
}

/** The colours a notebook can take, in complementary pairs. */
export const NOTEBOOK_COLORS: {value: NotebookColor; label: MessageKey}[] = [
  {value: 'petrol', label: 'common.colorPetrol'},
  {value: 'coral', label: 'common.colorCoral'},
  {value: 'plum', label: 'common.colorPlum'},
  {value: 'moss', label: 'common.colorMoss'},
  {value: 'kraft', label: 'common.colorKraft'},
  {value: 'slate', label: 'common.colorSlate'},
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
  return notebook.loose ? looseNotes() : notebook.name;
}

type RawSection = {name?: string; noteIds?: number[] | null};
type RawNotebook = {
  name?: string;
  color?: string;
  favorite?: boolean;
  loose?: boolean;
  outOfReview?: boolean;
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
    outOfReview: raw.outOfReview || undefined,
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

/** "Biology", "Biology and Math", "Biology, History and Math". */
export function joinNames(names: string[]): string {
  if (names.length <= 1) return names.join('');
  return t('common.joinAnd', {list: names.slice(0, -1).join(', '), last: names[names.length - 1]});
}

// The formats follow the language of the app, so they are made when used.
const SHORT_DATE: Intl.DateTimeFormatOptions = {day: 'numeric', month: 'short'};
const SHORT_DATE_YEAR: Intl.DateTimeFormatOptions = {day: 'numeric', month: 'short', year: 'numeric'};
const WEEKDAY: Intl.DateTimeFormatOptions = {weekday: 'long'};
const DAY_MONTH: Intl.DateTimeFormatOptions = {day: 'numeric', month: 'long'};

function format(date: Date, options: Intl.DateTimeFormatOptions): string {
  return new Intl.DateTimeFormat(dateLocale(), options).format(date);
}

/** "3 Nov", with the year when it is not the current one. Empty when unknown. */
export function shortDate(iso: string, now = new Date()): string {
  const date = new Date(iso);
  if (!iso || Number.isNaN(date.getTime())) return '';
  return format(date, date.getFullYear() === now.getFullYear() ? SHORT_DATE : SHORT_DATE_YEAR);
}

/** "Tuesday, 3 November". */
export function longDate(date: Date): string {
  return `${format(date, WEEKDAY)}, ${format(date, DAY_MONTH)}`;
}
