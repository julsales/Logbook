import '@testing-library/jest-dom/vitest';
import {act, cleanup, render, screen, waitFor} from '@testing-library/react';
import {EditorView} from '@codemirror/view';
import {useState} from 'react';
import {afterEach, describe, expect, it} from 'vitest';
import {BlockEditor} from '../../components/BlockEditor';

afterEach(cleanup);

function EditorHarness({initialMarkdown}: {initialMarkdown: string}) {
  const [markdown, setMarkdown] = useState(initialMarkdown);
  return (
    <>
      <BlockEditor markdown={markdown} onChange={setMarkdown} />
      <output data-testid="markdown-value">{markdown}</output>
    </>
  );
}

function getView(): EditorView {
  const host = screen.getByTestId('live-markdown-editor');
  const view = EditorView.findFromDOM(host);
  if (!view) throw new Error('EditorView not found');
  return view;
}

/** Dispatches Tab on CodeMirror contentDOM — closer to Wails/WebView than userEvent.keyboard. */
function pressTabOnContent(view: EditorView, shift = false): boolean {
  view.focus();
  const event = new KeyboardEvent('keydown', {
    key: 'Tab',
    code: 'Tab',
    keyCode: 9,
    which: 9,
    bubbles: true,
    cancelable: true,
    shiftKey: shift,
  });
  view.contentDOM.dispatchEvent(event);
  return event.defaultPrevented;
}

describe('BlockEditor list indentation', () => {
  it('indents a dash list item one level when Tab reaches contentDOM with focus and selection', async () => {
    render(<EditorHarness initialMarkdown="- child" />);
    const view = getView();

    await act(async () => {
      view.focus();
      view.dispatch({selection: {anchor: 2}});
      expect(document.activeElement).toBe(view.contentDOM);
      expect(pressTabOnContent(view)).toBe(true);
    });

    expect(view.state.doc.toString()).toBe('  - child');
    await waitFor(() => {
      expect(screen.getByTestId('markdown-value').textContent).toBe('  - child');
    });
  });

  it('limits dash list indentation to two nested levels', async () => {
    render(<EditorHarness initialMarkdown="- item" />);
    const view = getView();

    await act(async () => {
      view.focus();
      view.dispatch({selection: {anchor: 2}});
      expect(pressTabOnContent(view)).toBe(true);
      expect(pressTabOnContent(view)).toBe(true);
      expect(pressTabOnContent(view)).toBe(true);
    });

    expect(view.state.doc.toString()).toBe('    - item');
    await waitFor(() => {
      expect(screen.getByTestId('markdown-value').textContent).toBe('    - item');
    });
  });

  it('moves a nested dash list item back one level with Shift+Tab on contentDOM', async () => {
    render(<EditorHarness initialMarkdown="    - nested item" />);
    const view = getView();

    await act(async () => {
      view.focus();
      view.dispatch({selection: {anchor: 6}});
      expect(pressTabOnContent(view, true)).toBe(true);
    });

    expect(view.state.doc.toString()).toBe('  - nested item');
    await waitFor(() => {
      expect(screen.getByTestId('markdown-value').textContent).toBe('  - nested item');
    });
  });

  it('marks unordered list preview lines with distinct level classes 0/1/2', async () => {
    render(<EditorHarness initialMarkdown={['- a', '  - b', '    - c'].join('\n')} />);
    const view = getView();

    await act(async () => {
      // Park caret on line 1 so other lines use preview decorations.
      view.focus();
      view.dispatch({selection: {anchor: 1}});
    });

    const host = screen.getByTestId('live-markdown-editor');
    expect(host.querySelector('.cm-md-list-level-0')).toBeInTheDocument();
    expect(host.querySelector('.cm-md-list-level-1')).toBeInTheDocument();
    expect(host.querySelector('.cm-md-list-level-2')).toBeInTheDocument();
  });

  it('keeps leading indent out of hidden syntax so nest hierarchy stays visible in preview', async () => {
    render(<EditorHarness initialMarkdown={['plain', '  - nested'].join('\n')} />);
    const view = getView();

    await act(async () => {
      view.focus();
      view.dispatch({selection: {anchor: 0}});
    });

    const host = screen.getByTestId('live-markdown-editor');
    const nestedLine = Array.from(host.querySelectorAll('.cm-line')).find((line) =>
      line.textContent?.includes('nested'),
    );
    expect(nestedLine).toBeTruthy();
    expect(nestedLine).toHaveClass('cm-md-list-level-1');

    const hidden = nestedLine!.querySelectorAll('.cm-md-hidden-syntax');
    const hiddenText = Array.from(hidden)
      .map((node) => node.textContent)
      .join('');
    // Marker may hide, but leading spaces that encode nest depth must remain visible.
    expect(hiddenText).not.toMatch(/^\s+/);
    expect(nestedLine!.textContent?.startsWith('  ')).toBe(true);
  });

  it('indents an ordered list item with Tab and resets the marker to 1 keeping the dot delimiter', async () => {
    render(<EditorHarness initialMarkdown="2. child" />);
    const view = getView();

    await act(async () => {
      view.focus();
      view.dispatch({selection: {anchor: 3}});
      expect(document.activeElement).toBe(view.contentDOM);
      expect(pressTabOnContent(view)).toBe(true);
    });

    expect(view.state.doc.toString()).toBe('  1. child');
    await waitFor(() => {
      expect(screen.getByTestId('markdown-value').textContent).toBe('  1. child');
    });
  });

  it('preserves parenthesis delimiter when Tab nests an ordered item and resets to 1', async () => {
    render(<EditorHarness initialMarkdown="3) nested" />);
    const view = getView();

    await act(async () => {
      view.focus();
      view.dispatch({selection: {anchor: 3}});
      expect(pressTabOnContent(view)).toBe(true);
    });

    expect(view.state.doc.toString()).toBe('  1) nested');
  });

  it('limits ordered list indentation to two nested levels', async () => {
    render(<EditorHarness initialMarkdown="1. item" />);
    const view = getView();

    await act(async () => {
      view.focus();
      view.dispatch({selection: {anchor: 3}});
      expect(pressTabOnContent(view)).toBe(true);
      expect(pressTabOnContent(view)).toBe(true);
      expect(pressTabOnContent(view)).toBe(true);
    });

    expect(view.state.doc.toString()).toBe('    1. item');
    await waitFor(() => {
      expect(screen.getByTestId('markdown-value').textContent).toBe('    1. item');
    });
  });

  it('moves a nested ordered list item back one level with Shift+Tab on contentDOM', async () => {
    render(<EditorHarness initialMarkdown="    1. nested item" />);
    const view = getView();

    await act(async () => {
      view.focus();
      view.dispatch({selection: {anchor: 8}});
      expect(pressTabOnContent(view, true)).toBe(true);
    });

    expect(view.state.doc.toString()).toBe('  1. nested item');
  });

  it('marks ordered list preview lines with distinct level classes 0/1/2', async () => {
    render(<EditorHarness initialMarkdown={['1. a', '  1. b', '    1. c'].join('\n')} />);
    const view = getView();

    await act(async () => {
      view.focus();
      view.dispatch({selection: {anchor: 1}});
    });

    const host = screen.getByTestId('live-markdown-editor');
    expect(host.querySelector('.cm-md-ordered-list.cm-md-list-level-0')).toBeInTheDocument();
    expect(host.querySelector('.cm-md-ordered-list.cm-md-list-level-1')).toBeInTheDocument();
    expect(host.querySelector('.cm-md-ordered-list.cm-md-list-level-2')).toBeInTheDocument();
  });

  it('shows only the visual bullet on the active unordered line — never bullet and hyphen together', async () => {
    render(<EditorHarness initialMarkdown="- active item" />);
    const view = getView();

    await act(async () => {
      view.focus();
      // Caret on the item body so this line stays the active preview block.
      view.dispatch({selection: {anchor: 4}});
    });

    const host = screen.getByTestId('live-markdown-editor');
    const line = host.querySelector('.cm-line.cm-md-unordered-list');
    expect(line).toBeTruthy();
    // CSS ::before on this class supplies the visual bullet (jsdom cannot resolve pseudo content).
    expect(line).toHaveClass('cm-md-unordered-list', 'cm-md-list-level-0');

    const hiddenMarkers = Array.from(line!.querySelectorAll('.cm-md-hidden-syntax'));
    const hiddenMarkerText = hiddenMarkers.map((node) => node.textContent).join('');
    expect(hiddenMarkerText).toMatch(/^[-*+]\s/);

    // Visible DOM text must not still expose the Markdown hyphen beside the bullet class.
    const visibleText = Array.from(line!.childNodes)
      .filter((node) => !(node instanceof Element && node.classList.contains('cm-md-hidden-syntax')))
      .map((node) => node.textContent ?? '')
      .join('');
    expect(visibleText).not.toMatch(/^[-*+]\s/);
    expect(visibleText).toContain('active item');

    for (const marker of hiddenMarkers) {
      if (!/^[-*+]\s/.test(marker.textContent ?? '')) continue;
      expect(marker).toHaveClass('cm-md-hidden-syntax');
    }

    // Underlying Markdown stays editable in the document.
    expect(view.state.doc.toString()).toBe('- active item');
  });
});

describe('BlockEditor selection', () => {
  it('reports the selected document text through onSelectionChange', async () => {
    const seen: string[] = [];
    render(
      <BlockEditor
        markdown="Mitochondria produce ATP."
        onChange={() => {}}
        onSelectionChange={(text) => {
          seen.push(text);
        }}
      />,
    );
    const view = getView();

    await act(async () => {
      view.dispatch({selection: {anchor: 0, head: 12}});
    });

    expect(seen.at(-1)).toBe('Mitochondria');
  });
});

/** The text a person sees on each line: what is not hidden Markdown syntax. */
function visibleLines(): string[] {
  const host = screen.getByTestId('live-markdown-editor');
  return Array.from(host.querySelectorAll('.cm-line')).map((line) => {
    const copy = line.cloneNode(true) as Element;
    copy.querySelectorAll('.cm-md-hidden-syntax').forEach((node) => node.remove());
    return copy.textContent ?? '';
  });
}

/** Types text at the end of the document, as the keyboard does. */
async function typeAtEnd(view: EditorView, text: string) {
  await act(async () => {
    view.focus();
    for (const char of text) {
      const at = view.state.doc.length;
      view.dispatch({changes: {from: at, insert: char}, selection: {anchor: at + 1}, userEvent: 'input.type'});
    }
  });
}

describe('BlockEditor live preview', () => {
  it('renders a note that was just opened, with no raw Markdown on any line', () => {
    render(<EditorHarness initialMarkdown={'# Glycolysis\n\nGlucose ==splits== in **two**.'} />);
    expect(visibleLines()).toEqual(['Glycolysis', '', 'Glucose splits in two.']);
  });

  it('turns "## " into a heading as it is typed', async () => {
    render(<EditorHarness initialMarkdown="" />);
    const view = getView();
    await typeAtEnd(view, '## Krebs');
    const host = screen.getByTestId('live-markdown-editor');
    expect(host.querySelector('.cm-line')).toHaveClass('cm-md-heading', 'cm-md-heading-2');
  });

  it.each([
    ['# One', 'cm-md-heading-1'],
    ['### Three', 'cm-md-heading-3'],
    ['- item', 'cm-md-unordered-list'],
    ['1. item', 'cm-md-ordered-list'],
    ['- [ ] task', 'cm-md-task'],
    ['> quote', 'cm-md-blockquote'],
    ['> [!note] callout', 'cm-md-callout'],
    ['---', 'cm-md-hr'],
    ['```', 'cm-md-code-fence'],
  ])('marks the line of %j as it is typed (%s)', async (text, className) => {
    render(<EditorHarness initialMarkdown="" />);
    await typeAtEnd(getView(), text);
    expect(screen.getByTestId('live-markdown-editor').querySelector('.cm-line')).toHaveClass(className);
  });

  it.each([
    ['**bold**', 'cm-md-strong', 'bold'],
    ['__bold__', 'cm-md-strong', 'bold'],
    ['*slanted*', 'cm-md-emphasis', 'slanted'],
    ['~~gone~~', 'cm-md-strikethrough', 'gone'],
    ['==marked==', 'cm-md-highlight', 'marked'],
    ['`code`', 'cm-md-inline-code', 'code'],
    ['[link](https://example.com)', 'cm-md-link-text', 'link'],
    ['[[Other note]]', 'cm-md-wikilink', 'Other note'],
  ])('styles %j as it is typed and hides its marks on the next line', async (text, className, shown) => {
    render(<EditorHarness initialMarkdown="" />);
    const view = getView();
    await typeAtEnd(view, `a ${text} b`);
    const host = screen.getByTestId('live-markdown-editor');
    // Styled at once, with the marks still there to edit.
    expect(host.querySelector(`.${className}`)).toHaveTextContent(shown);
    expect(visibleLines()[0]).toBe(`a ${text} b`);

    await typeAtEnd(view, '\nnext');
    expect(visibleLines()[0]).toBe(`a ${shown} b`);
  });

  it('shows the Markdown of the line being written, and only that line', async () => {
    render(<EditorHarness initialMarkdown={'# Title\n\n## Part'} />);
    const view = getView();
    await act(async () => {
      view.focus();
      view.dispatch({selection: {anchor: view.state.doc.length}});
    });
    expect(visibleLines()).toEqual(['Title', '', '## Part']);
  });

  it('renders the line again when the editor loses the focus', async () => {
    render(<EditorHarness initialMarkdown="## Part" />);
    const view = getView();
    await act(async () => {
      view.focus();
      view.dispatch({selection: {anchor: 4}});
    });
    expect(visibleLines()).toEqual(['## Part']);

    await act(async () => {
      view.contentDOM.blur();
    });
    await waitFor(() => expect(visibleLines()).toEqual(['Part']));
  });

  it('leaves the line when the person presses anywhere outside the text', async () => {
    render(
      <div data-testid="sheet">
        <EditorHarness initialMarkdown="**bold** line" />
      </div>,
    );
    const view = getView();
    await act(async () => {
      view.focus();
      view.dispatch({selection: {anchor: 3}});
    });
    expect(visibleLines()).toEqual(['**bold** line']);

    // The empty sheet around the text is not focusable: the editor must let go by itself.
    await act(async () => {
      screen.getByTestId('sheet').dispatchEvent(new MouseEvent('mousedown', {bubbles: true, cancelable: true}));
    });
    expect(view.hasFocus).toBe(false);
    await waitFor(() => expect(visibleLines()).toEqual(['bold line']));
  });

  it('keeps the line open for a press inside the text', async () => {
    render(<EditorHarness initialMarkdown="**bold** line" />);
    const view = getView();
    await act(async () => {
      view.focus();
      view.dispatch({selection: {anchor: 3}});
      view.contentDOM.dispatchEvent(new MouseEvent('mousedown', {bubbles: true, cancelable: true}));
    });
    expect(view.hasFocus).toBe(true);
  });

  it('keeps the selection for a control that cancels the press, like the selection toolbar', async () => {
    render(
      <>
        <EditorHarness initialMarkdown="**bold** line" />
        <button type="button" onMouseDown={(event) => event.preventDefault()}>
          Summarize selection
        </button>
      </>,
    );
    const view = getView();
    await act(async () => {
      view.focus();
      view.dispatch({selection: {anchor: 0, head: 8}});
      screen
        .getByRole('button', {name: 'Summarize selection'})
        .dispatchEvent(new MouseEvent('mousedown', {bubbles: true, cancelable: true}));
    });
    expect(view.hasFocus).toBe(true);
  });
});
