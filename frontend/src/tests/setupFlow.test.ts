import {describe, expect, it} from 'vitest';
import {
  INITIAL_SETUP,
  aiSummary,
  baseName,
  canContinueFromNotes,
  graphicsLabel,
  memoryLabel,
  needsImport,
  notesSummary,
  previousScreen,
  stepLabel,
  stepStatus,
  workspaceNameOrDefault,
} from '../components/firstrun/setupFlow';

describe('first-run setup flow', () => {
  it('numbers only the four steps, not the welcome or the summary', () => {
    expect(stepLabel('start')).toBe('');
    expect(stepLabel('workspace')).toBe('Step 1 of 4');
    expect(stepLabel('notes')).toBe('Step 2 of 4');
    expect(stepLabel('source')).toBe('Step 2 of 4');
    expect(stepLabel('ai')).toBe('Step 3 of 4');
    expect(stepLabel('appearance')).toBe('Step 4 of 4');
    expect(stepLabel('ready')).toBe('');
  });

  it('marks earlier steps done and later steps still to do', () => {
    const state = {...INITIAL_SETUP, screen: 'ai' as const};
    expect([0, 1, 2, 3].map((index) => stepStatus(state, index))).toEqual(['done', 'done', 'current', 'todo']);
    const ready = {...INITIAL_SETUP, screen: 'ready' as const};
    expect([0, 1, 2, 3].map((index) => stepStatus(ready, index))).toEqual(['done', 'done', 'done', 'done']);
  });

  it('holds Continue until a marked source has a folder or file', () => {
    expect(canContinueFromNotes(INITIAL_SETUP)).toBe(true);
    expect(canContinueFromNotes({...INITIAL_SETUP, source: 'pdf'})).toBe(false);
    expect(canContinueFromNotes({...INITIAL_SETUP, source: 'pdf', sourcePath: '/tmp/a.pdf'})).toBe(true);
  });

  it('imports a chosen source once, and again only when it changes', () => {
    const chosen = {...INITIAL_SETUP, source: 'folder' as const, sourcePath: '/vault'};
    expect(needsImport(INITIAL_SETUP)).toBe(false);
    expect(needsImport(chosen)).toBe(true);
    expect(needsImport({...chosen, importedPath: '/vault'})).toBe(false);
    expect(needsImport({...chosen, importedPath: '/other'})).toBe(true);
  });

  it('goes back to the welcome from Notes when the setup started with Import notes', () => {
    expect(previousScreen({...INITIAL_SETUP, screen: 'notes'})).toBe('workspace');
    expect(previousScreen({...INITIAL_SETUP, screen: 'notes', entry: 'import'})).toBe('start');
    expect(previousScreen({...INITIAL_SETUP, screen: 'source'})).toBe('notes');
    expect(previousScreen({...INITIAL_SETUP, screen: 'ready'})).toBe('appearance');
  });

  it('falls back to the default workspace name for a blank field', () => {
    expect(workspaceNameOrDefault({...INITIAL_SETUP, workspaceName: '   '})).toBe('My study notes');
    expect(workspaceNameOrDefault({...INITIAL_SETUP, workspaceName: ' Biology '})).toBe('Biology');
  });

  it('summarises the choices for the last screen', () => {
    expect(notesSummary(INITIAL_SETUP)).toBe('Start empty');
    expect(notesSummary({...INITIAL_SETUP, source: 'file', sourcePath: 'C:\\notes\\Reading list.md'})).toBe(
      'Reading list.md',
    );
    expect(
      notesSummary({
        ...INITIAL_SETUP,
        source: 'folder',
        sourcePath: '/home/a/University',
        importedPath: '/home/a/University',
      }),
    ).toBe('University, importing');
    expect(
      notesSummary({...INITIAL_SETUP, source: 'pdf', sourcePath: '/a/Cells.pdf', importedPath: '/a/Cells.pdf'}),
    ).toBe('Cells.pdf, imported');
    expect(aiSummary({...INITIAL_SETUP, aiChoice: 'download'})).toBe('downloading');
    expect(aiSummary(INITIAL_SETUP)).toMatch(/later in Settings/);
  });

  it('describes the machine without inventing numbers', () => {
    expect(memoryLabel(15.6)).toBe('16 GB');
    expect(memoryLabel(7.6)).toBe('7.6 GB');
    expect(memoryLabel(0)).toBe('Not detected');
    expect(graphicsLabel(8)).toBe('8 GB of video memory');
    expect(graphicsLabel(0)).toBe('No dedicated graphics memory detected');
    expect(baseName('/a/b/')).toBe('b');
  });
});
