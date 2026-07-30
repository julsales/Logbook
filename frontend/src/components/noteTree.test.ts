import {describe, expect, it} from 'vitest';
import {flatNoteRows, folderLabel, vaultRelativePath, visibleNoteTreeRows} from './noteTree';
import type {NoteSummary} from './types';

function note(id: number, title: string, sourcePath: string): NoteSummary {
  return {
    id,
    title,
    preview: `${title} preview`,
    updatedAt: '2026-07-06T12:00:00Z',
    source: 'obsidian',
    sourcePath,
    contentHash: `h${id}`,
    fileStatus: 'ok',
  };
}

const namespace = 'abcdef0123456789';

describe('vaultRelativePath', () => {
  const cases: {name: string; sourcePath: string; want: string}[] = [
    {name: 'strips managed obsidian import prefix', sourcePath: `imports/obsidian/${namespace}/Biology/cells.md`, want: 'Biology/cells.md'},
    {name: 'strips prefix for vault root notes', sourcePath: `imports/obsidian/${namespace}/inbox.md`, want: 'inbox.md'},
    {name: 'normalizes windows separators', sourcePath: `imports\\obsidian\\${namespace}\\Biology\\cells.md`, want: 'Biology/cells.md'},
    {name: 'keeps manual note filenames', sourcePath: '12-mitochondria.md', want: '12-mitochondria.md'},
    {name: 'keeps paths that are not managed imports', sourcePath: 'imports/notes/cells.md', want: 'imports/notes/cells.md'},
  ];

  for (const testCase of cases) {
    it(testCase.name, () => {
      expect(vaultRelativePath(testCase.sourcePath)).toBe(testCase.want);
    });
  }
});

describe('folderLabel', () => {
  it('joins vault-relative folders without the managed prefix', () => {
    expect(folderLabel(`imports/obsidian/${namespace}/Biology/Cells/mitochondria.md`)).toBe('Biology / Cells');
  });

  it('is empty for notes at the vault root', () => {
    expect(folderLabel(`imports/obsidian/${namespace}/inbox.md`)).toBe('');
    expect(folderLabel('12-mitochondria.md')).toBe('');
  });
});

describe('visibleNoteTreeRows', () => {
  const notes = [
    note(1, 'Inbox', `imports/obsidian/${namespace}/inbox.md`),
    note(2, 'Overview', `imports/obsidian/${namespace}/Biology/overview.md`),
    note(3, 'Mitochondria', `imports/obsidian/${namespace}/Biology/Cells/mitochondria.md`),
    note(4, 'Chords', `imports/obsidian/${namespace}/Audio/chords.md`),
  ];

  it('shows top-level folders and root notes while everything is collapsed', () => {
    const rows = visibleNoteTreeRows(notes, new Set());

    expect(rows).toEqual([
      {kind: 'folder', key: 'Audio', name: 'Audio', depth: 0, noteCount: 1},
      {kind: 'folder', key: 'Biology', name: 'Biology', depth: 0, noteCount: 2},
      {kind: 'note', key: 'note-1', depth: 0, note: notes[0]},
    ]);
  });

  it('reveals one level of children per expanded folder', () => {
    const rows = visibleNoteTreeRows(notes, new Set(['Biology']));

    expect(rows.map((row) => row.key)).toEqual(['Audio', 'Biology', 'Biology/Cells', 'note-2', 'note-1']);
  });

  it('reveals nested notes once every ancestor folder is expanded', () => {
    const rows = visibleNoteTreeRows(notes, new Set(['Biology', 'Biology/Cells']));

    expect(rows.map((row) => row.key)).toEqual(['Audio', 'Biology', 'Biology/Cells', 'note-3', 'note-2', 'note-1']);
    expect(rows[2]).toEqual({kind: 'folder', key: 'Biology/Cells', name: 'Cells', depth: 1, noteCount: 1});
    expect(rows[3]).toEqual({kind: 'note', key: 'note-3', depth: 2, note: notes[2]});
  });

  it('ignores expanded folders whose ancestors are collapsed', () => {
    const rows = visibleNoteTreeRows(notes, new Set(['Biology/Cells']));

    expect(rows.map((row) => row.key)).toEqual(['Audio', 'Biology', 'note-1']);
  });

  it('keeps the incoming note order within a folder', () => {
    const sameFolder = [
      note(1, 'Newest', `imports/obsidian/${namespace}/Biology/newest.md`),
      note(2, 'Older', `imports/obsidian/${namespace}/Biology/older.md`),
    ];

    const rows = visibleNoteTreeRows(sameFolder, new Set(['Biology']));

    expect(rows.map((row) => row.key)).toEqual(['Biology', 'note-1', 'note-2']);
  });

  it('groups notes without a folder at the root', () => {
    const rows = visibleNoteTreeRows([note(1, 'Manual', '12-manual.md')], new Set());

    expect(rows).toEqual([{kind: 'note', key: 'note-1', depth: 0, note: {...note(1, 'Manual', '12-manual.md')}}]);
  });
});

describe('flatNoteRows', () => {
  it('keeps every note at the root so no match is hidden by a collapsed folder', () => {
    const notes = [
      note(1, 'Mitochondria', `imports/obsidian/${namespace}/Biology/Cells/mitochondria.md`),
      note(2, 'Inbox', `imports/obsidian/${namespace}/inbox.md`),
    ];

    expect(flatNoteRows(notes)).toEqual([
      {kind: 'note', key: 'note-1', depth: 0, note: notes[0]},
      {kind: 'note', key: 'note-2', depth: 0, note: notes[1]},
    ]);
  });
});
