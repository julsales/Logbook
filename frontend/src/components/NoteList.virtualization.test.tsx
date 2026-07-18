import '@testing-library/jest-dom/vitest';
import {render} from '@testing-library/react';
import {beforeAll, describe, expect, it, vi} from 'vitest';
import {NoteList} from './NoteList';

beforeAll(() => {
  (globalThis as any).ResizeObserver = class {
    observe() {}
    unobserve() {}
    disconnect() {}
  };
});

describe('NoteList virtualization', () => {
  it('does not mount every note row for large lists', () => {
    const notes = Array.from({length: 2000}, (_, i) => ({
      id: i + 1,
      title: `Note ${i + 1}`,
      preview: 'preview',
      updatedAt: '2026-01-01T00:00:00Z',
      source: 'manual',
      sourcePath: `${i + 1}.md`,
      contentHash: 'h',
      fileStatus: 'ok',
    }));
    const {container} = render(
      <div style={{height: 400, width: 320}}>
        <NoteList
          notes={notes}
          open={true}
          searchText=""
          selectedNoteID={null}
          sourceFilter="all"
          onClose={() => {}}
          onCreateNote={() => {}}
          onOpenNote={() => {}}
          onSearchChange={() => {}}
          onSourceFilterChange={() => {}}
        />
      </div>,
    );
    const buttons = container.querySelectorAll('button');
    // Bound mounted interactive controls far below full list size.
    expect(buttons.length).toBeLessThan(400);
    expect(buttons.length).toBeGreaterThan(0);
    vi.clearAllMocks();
  });
});
