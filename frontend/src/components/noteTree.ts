import type {NoteSummary} from './types';

// Imported vault notes are stored under imports/<kind>/<vault namespace>/<vault-relative path>
// by internal/ingest. The namespace keeps vaults apart on disk but means nothing to the reader,
// so the note list only ever shows the vault-relative part.
const MANAGED_IMPORT_PREFIX = /^imports\/[^/]+\/[0-9a-f]{16}\//;

export type NoteTreeRow =
  | {kind: 'folder'; key: string; name: string; depth: number; noteCount: number}
  | {kind: 'note'; key: string; depth: number; note: NoteSummary};

type FolderNode = {
  name: string;
  path: string;
  folders: Map<string, FolderNode>;
  notes: NoteSummary[];
};

export function vaultRelativePath(sourcePath: string): string {
  const normalized = sourcePath.replace(/\\/g, '/').replace(/^\/+/, '');
  return normalized.replace(MANAGED_IMPORT_PREFIX, '');
}

export function folderLabel(sourcePath: string): string {
  return folderSegments(sourcePath).join(' / ');
}

/** Rows to render for a collapsible folder tree, in top-to-bottom display order. */
export function visibleNoteTreeRows(notes: NoteSummary[], expandedFolders: ReadonlySet<string>): NoteTreeRow[] {
  return flattenFolder(buildFolderTree(notes), expandedFolders, 0);
}

/** Rows to render without any folder grouping, so no note is hidden behind a collapsed folder. */
export function flatNoteRows(notes: NoteSummary[]): NoteTreeRow[] {
  return notes.map((note) => noteRowOf(note, 0));
}

function folderSegments(sourcePath: string): string[] {
  const segments = vaultRelativePath(sourcePath).split('/');
  return segments.slice(0, -1).filter((segment) => segment !== '');
}

function buildFolderTree(notes: NoteSummary[]): FolderNode {
  const root = newFolder('', '');
  for (const note of notes) {
    let folder = root;
    for (const segment of folderSegments(note.sourcePath)) {
      const path = folder.path === '' ? segment : `${folder.path}/${segment}`;
      let child = folder.folders.get(segment);
      if (!child) {
        child = newFolder(segment, path);
        folder.folders.set(segment, child);
      }
      folder = child;
    }
    folder.notes.push(note);
  }
  return root;
}

function newFolder(name: string, path: string): FolderNode {
  return {name, path, folders: new Map(), notes: []};
}

function flattenFolder(folder: FolderNode, expandedFolders: ReadonlySet<string>, depth: number): NoteTreeRow[] {
  const rows: NoteTreeRow[] = [];
  for (const child of sortedFolders(folder)) {
    rows.push({kind: 'folder', key: child.path, name: child.name, depth, noteCount: countNotes(child)});
    if (expandedFolders.has(child.path)) {
      rows.push(...flattenFolder(child, expandedFolders, depth + 1));
    }
  }
  for (const note of folder.notes) {
    rows.push(noteRowOf(note, depth));
  }
  return rows;
}

function noteRowOf(note: NoteSummary, depth: number): NoteTreeRow {
  return {kind: 'note', key: `note-${note.id}`, depth, note};
}

function sortedFolders(folder: FolderNode): FolderNode[] {
  return [...folder.folders.values()].sort((left, right) => left.name.localeCompare(right.name));
}

function countNotes(folder: FolderNode): number {
  let total = folder.notes.length;
  for (const child of folder.folders.values()) {
    total += countNotes(child);
  }
  return total;
}
