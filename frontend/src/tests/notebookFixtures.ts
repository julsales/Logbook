import type {NoteSummary} from '../components/types';
import type {Notebook} from '../lib/notebooks';

export function note(id: number, title: string, updatedAt: string, source = 'manual'): NoteSummary {
  return {
    id,
    title,
    preview: `About ${title}`,
    updatedAt,
    source,
    sourcePath: `${id}.md`,
    contentHash: '',
    fileStatus: 'ok',
  };
}

export function notebook(partial: Partial<Notebook> & {name: string}): Notebook {
  const noteIds = partial.noteIds ?? [];
  const sections = partial.sections ?? [];
  return {
    color: 'petrol',
    favorite: false,
    loose: false,
    noteCount: noteIds.length + sections.reduce((total, section) => total + section.noteIds.length, 0),
    ...partial,
    noteIds,
    sections,
  };
}

/** The shelf of the wireframe, in the order the backend returns it. */
export const shelf: Notebook[] = [
  notebook({
    name: 'Biology',
    color: 'petrol',
    favorite: true,
    noteIds: [4],
    sections: [
      {name: 'Cells', noteIds: [1, 3]},
      {name: 'Plants', noteIds: [2]},
    ],
  }),
  notebook({name: 'History', color: 'coral', favorite: true, noteIds: [5, 6]}),
  notebook({name: 'Chemistry', color: 'moss', noteIds: []}),
  notebook({name: 'Math', color: 'plum', noteIds: [7]}),
  notebook({name: 'University', color: 'kraft', noteIds: [8]}),
  notebook({name: '', color: 'neutral', loose: true, noteIds: [9]}),
];

export const notes: NoteSummary[] = [
  note(1, 'Cell respiration', '2026-11-03T10:00:00Z'),
  note(5, 'French Revolution', '2026-11-01T10:00:00Z', 'obsidian'),
  note(7, 'Vectors and matrices', '2026-10-30T10:00:00Z'),
  note(9, 'Reading list', '2026-10-28T10:00:00Z', 'markdown'),
  note(2, 'Photosynthesis', '2026-10-26T10:00:00Z'),
  note(3, 'Mitochondria', '2026-10-20T10:00:00Z'),
  note(6, 'Treaty of Versailles', '2026-10-10T10:00:00Z', 'obsidian'),
  note(8, 'Course plan', '2026-10-05T10:00:00Z'),
  note(4, 'Reading plan', '2026-10-02T10:00:00Z'),
];
