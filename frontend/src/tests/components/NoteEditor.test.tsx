import '@testing-library/jest-dom/vitest';
import {cleanup, render, screen} from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {afterEach, describe, expect, it, vi} from 'vitest';
import {NoteEditor} from '../../components/NoteEditor';

const mocks = vi.hoisted(() => ({
  startExport: vi.fn(async () => 'job'),
}));

vi.mock('../../../wailsjs/go/main/App', () => ({
  RemoveNoteFromWorkspace: vi.fn(),
  RestoreCachedCopy: vi.fn(),
  StartExport: mocks.startExport,
}));

const note = {
  id: 1,
  title: 'Mitochondria',
  bodyMarkdown: 'ATP powers the cell.',
  source: 'manual',
  sourcePath: '/tmp/mitochondria.md',
  fileStatus: 'ok',
  contentHash: 'abc',
  createdAt: '2026-01-01T00:00:00Z',
  updatedAt: '2026-01-01T00:00:00Z',
};

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
});

describe('NoteEditor export menu', () => {
  it('shows Anki package export option', async () => {
    const user = userEvent.setup();
    render(
      <NoteEditor
        note={note}
        tags={[]}
        saveState="saved"
        onChange={() => {}}
        onCreateTag={async () => {}}
        onDelete={() => {}}
        onRemove={() => {}}
        onDetachTag={async () => {}}
      />,
    );

    await user.click(screen.getByRole('button', {name: 'Share / Export'}));
    expect(screen.getByRole('menuitem', {name: 'Anki package (.apkg)'})).toBeInTheDocument();
  });
});
