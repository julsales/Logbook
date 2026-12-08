import CodeMirror from '@uiw/react-codemirror';
import {useMemo} from 'react';
import {useLanguage, useT} from '../i18n';
import {markdown, markdownLanguage} from '@codemirror/lang-markdown';
import {languages} from '@codemirror/language-data';
import {Prec, type Range} from '@codemirror/state';
import {syntaxHighlighting, HighlightStyle} from '@codemirror/language';
import {Decoration, EditorView, keymap, ViewPlugin, type DecorationSet, type ViewUpdate} from '@codemirror/view';
import {tags} from '@lezer/highlight';

type BlockEditorProps = {
  markdown: string;
  onChange: (markdown: string) => void;
  onSelectionChange?: (selection: string) => void;
};

const hiddenSyntax = Decoration.mark({class: 'cm-md-hidden-syntax'});
const strongText = Decoration.mark({class: 'cm-md-strong'});
const emphasisText = Decoration.mark({class: 'cm-md-emphasis'});
const inlineCodeText = Decoration.mark({class: 'cm-md-inline-code'});
const linkText = Decoration.mark({class: 'cm-md-link-text'});
const imageText = Decoration.mark({class: 'cm-md-image'});
const strikethroughText = Decoration.mark({class: 'cm-md-strikethrough'});
const highlightText = Decoration.mark({class: 'cm-md-highlight'});
const wikilinkText = Decoration.mark({class: 'cm-md-wikilink'});
const embedText = Decoration.mark({class: 'cm-md-embed'});

const codeFenceLine = Decoration.line({class: 'cm-md-code-fence'});
const codeBlockLine = Decoration.line({class: 'cm-md-code-block'});
const unorderedListLines = [
  Decoration.line({class: 'cm-md-list cm-md-unordered-list cm-md-list-level-0'}),
  Decoration.line({class: 'cm-md-list cm-md-unordered-list cm-md-list-level-1'}),
  Decoration.line({class: 'cm-md-list cm-md-unordered-list cm-md-list-level-2'}),
];
const orderedListLines = [
  Decoration.line({class: 'cm-md-list cm-md-ordered-list cm-md-list-level-0'}),
  Decoration.line({class: 'cm-md-list cm-md-ordered-list cm-md-list-level-1'}),
  Decoration.line({class: 'cm-md-list cm-md-ordered-list cm-md-list-level-2'}),
];
const taskListLines = [
  Decoration.line({class: 'cm-md-list cm-md-task cm-md-list-level-0'}),
  Decoration.line({class: 'cm-md-list cm-md-task cm-md-list-level-1'}),
  Decoration.line({class: 'cm-md-list cm-md-task cm-md-list-level-2'}),
];
const blockquoteLine = Decoration.line({class: 'cm-md-blockquote'});
const calloutLine = Decoration.line({class: 'cm-md-blockquote cm-md-callout'});
const horizontalRuleLine = Decoration.line({class: 'cm-md-hr'});
const tableLine = Decoration.line({class: 'cm-md-table'});
const tableDividerLine = Decoration.line({class: 'cm-md-table cm-md-table-divider'});

const MAX_LIST_INDENT_COLUMNS = 4;
const LIST_INDENT_STEP = 2;

function listNestLevel(indentColumns: number): 0 | 1 | 2 {
  return Math.min(2, Math.floor(indentColumns / LIST_INDENT_STEP)) as 0 | 1 | 2;
}

function leadingIndentColumns(indent: string): number {
  return indent.replaceAll('\t', '    ').length;
}

const headingLines = [
  Decoration.line({class: 'cm-md-heading cm-md-heading-1'}),
  Decoration.line({class: 'cm-md-heading cm-md-heading-2'}),
  Decoration.line({class: 'cm-md-heading cm-md-heading-3'}),
  Decoration.line({class: 'cm-md-heading cm-md-heading-4'}),
  Decoration.line({class: 'cm-md-heading cm-md-heading-5'}),
  Decoration.line({class: 'cm-md-heading cm-md-heading-6'}),
];

const markdownHighlight = HighlightStyle.define([
  {tag: tags.heading, color: 'var(--text)', fontWeight: '600'},
  {tag: tags.strong, fontWeight: '700'},
  {tag: tags.emphasis, fontStyle: 'italic'},
  {tag: tags.link, color: 'var(--info)'},
  {tag: tags.monospace, fontFamily: 'JetBrains Mono, ui-monospace, monospace'},
]);

const livePreviewTheme = EditorView.theme({
  '.cm-md-heading': {
    color: 'var(--text)',
    fontFamily: "'IBM Plex Serif', Georgia, 'Times New Roman', serif",
    fontWeight: '600',
  },
  '.cm-md-heading-1': {
    fontSize: '2rem',
    letterSpacing: '-0.02em',
    lineHeight: '1.25',
  },
  '.cm-md-heading-2': {
    fontSize: '1.5rem',
    lineHeight: '1.3',
  },
  '.cm-md-heading-3': {
    fontSize: '1.125rem',
    lineHeight: '1.35',
  },
});

const livePreview = ViewPlugin.fromClass(
  class {
    decorations: DecorationSet;

    constructor(view: EditorView) {
      this.decorations = buildLivePreviewDecorations(view);
    }

    update(update: ViewUpdate) {
      // Focus counts too: the line under the caret shows its Markdown only
      // while the editor is being written in.
      if (update.docChanged || update.selectionSet || update.viewportChanged || update.focusChanged) {
        this.decorations = buildLivePreviewDecorations(update.view);
      }
    }
  },
  {decorations: (plugin) => plugin.decorations},
);

/**
 * A press anywhere outside the text (the empty sheet under it, the margins,
 * the rest of the window) leaves the line being edited, so it is rendered.
 * Not every such place takes the focus by itself in a WebView, so the editor
 * gives it up. A control that keeps the selection on purpose (it cancels the
 * press) is left alone.
 */
const leaveOnOutsidePress = ViewPlugin.fromClass(
  class {
    private readonly view: EditorView;
    private readonly root: Document;

    constructor(view: EditorView) {
      this.view = view;
      this.root = view.dom.ownerDocument;
      this.root.addEventListener('mousedown', this.onPress);
    }

    private onPress = (event: MouseEvent) => {
      if (event.defaultPrevented || !this.view.hasFocus) return;
      if (event.target instanceof Node && this.view.contentDOM.contains(event.target)) return;
      this.view.contentDOM.blur();
    };

    destroy() {
      this.root.removeEventListener('mousedown', this.onPress);
    }
  },
);

const listIndentKeymap = Prec.highest(
  keymap.of([
    {key: 'Tab', run: indentListItem},
    {key: 'Shift-Tab', run: outdentListItem},
  ]),
);

function editorExtensions(label: string) {
  return [
    markdown({base: markdownLanguage, codeLanguages: languages}),
    syntaxHighlighting(markdownHighlight),
    livePreviewTheme,
    EditorView.lineWrapping,
    EditorView.contentAttributes.of({'aria-label': label}),
    // Highest precedence so list Tab runs before other maps and claims the key
    // while the caret is on a list line (browser/WebView otherwise moves focus).
    listIndentKeymap,
    livePreview,
    leaveOnOutsidePress,
  ];
}

export function BlockEditor({markdown, onChange, onSelectionChange}: BlockEditorProps) {
  const t = useT();
  const language = useLanguage();
  // The extensions only change with the language, so the editor is not rebuilt while typing.
  // eslint-disable-next-line react-hooks/exhaustive-deps
  const extensions = useMemo(() => editorExtensions(t('note.markdownEditor')), [language]);
  return (
    <div className="live-markdown-editor" data-testid="live-markdown-editor">
      <CodeMirror
        basicSetup={false}
        extensions={extensions}
        height="auto"
        indentWithTab={false}
        theme="none"
        value={markdown}
        onChange={onChange}
        onUpdate={(update) => {
          if (!onSelectionChange) return;
          if (!update.selectionSet && !update.docChanged) return;
          const {from, to} = update.state.selection.main;
          onSelectionChange(from === to ? '' : update.state.sliceDoc(from, to));
        }}
      />
    </div>
  );
}

const unorderedListMarker = /^(\s*)([-*+]\s+)/;
const orderedListMarker = /^(\s*)(\d+)([.)]\s+)/;

function indentListItem(view: EditorView): boolean {
  const line = view.state.doc.lineAt(view.state.selection.main.head);
  const unordered = line.text.match(unorderedListMarker);
  if (unordered) {
    const indentation = leadingIndentColumns(unordered[1]);
    if (indentation >= MAX_LIST_INDENT_COLUMNS) return true;
    const nextLevel = Math.min(
      MAX_LIST_INDENT_COLUMNS,
      (Math.floor(indentation / LIST_INDENT_STEP) + 1) * LIST_INDENT_STEP,
    );
    view.dispatch({
      changes: {from: line.from, insert: ' '.repeat(nextLevel - indentation)},
      userEvent: 'input.indent',
    });
    return true;
  }

  const ordered = line.text.match(orderedListMarker);
  if (!ordered) return false;

  const indentation = leadingIndentColumns(ordered[1]);
  if (indentation >= MAX_LIST_INDENT_COLUMNS) return true;
  const nextLevel = Math.min(
    MAX_LIST_INDENT_COLUMNS,
    (Math.floor(indentation / LIST_INDENT_STEP) + 1) * LIST_INDENT_STEP,
  );
  // Entering a deeper nest always restarts at 1; keep "." or ")" delimiter.
  const nextPrefix = `${' '.repeat(nextLevel)}1${ordered[3]}`;
  view.dispatch({
    changes: {from: line.from, to: line.from + ordered[0].length, insert: nextPrefix},
    userEvent: 'input.indent',
  });
  return true;
}

function outdentListItem(view: EditorView): boolean {
  const line = view.state.doc.lineAt(view.state.selection.main.head);
  const unordered = line.text.match(unorderedListMarker);
  const ordered = line.text.match(orderedListMarker);
  const indent = unordered?.[1] ?? ordered?.[1];
  if (indent === undefined) return false;
  if (!indent) return true;

  const remove = indent.startsWith('\t') ? 1 : Math.min(LIST_INDENT_STEP, indent.length);
  view.dispatch({
    changes: {from: line.from, to: line.from + remove},
    userEvent: 'delete.dedent',
  });
  return true;
}

function buildLivePreviewDecorations(view: EditorView): DecorationSet {
  const ranges: Range<Decoration>[] = [];
  const activeBlocks = activePreviewBlocks(view);
  const tableLines = tableLineNumbers(view.state.doc);
  let inFence = false;

  for (let lineNo = 1; lineNo <= view.state.doc.lines; lineNo++) {
    const line = view.state.doc.line(lineNo);
    const fenceLine = /^\s*```/.test(line.text);
    const codeLine = inFence || fenceLine;
    if (isVisible(view, line.from, line.to)) {
      decoratePreviewLine(ranges, line.from, line.text, {
        codeLine,
        fenceLine,
        hideSyntax: !insideAnyBlock(activeBlocks, line.from, line.to),
        table: tableLines.get(lineNo),
      });
    }
    if (fenceLine) inFence = !inFence;
  }

  return Decoration.set(ranges, true);
}

function isVisible(view: EditorView, from: number, to: number): boolean {
  return view.visibleRanges.some((range) => range.from <= to && range.to >= from);
}

function activePreviewBlocks(view: EditorView): Array<{from: number; to: number}> {
  const blocks: Array<{from: number; to: number}> = [];
  // Nothing is being edited while the editor is not focused: a note that was
  // just opened, or one the person clicked out of, is fully rendered.
  if (!view.hasFocus) return blocks;
  for (const range of view.state.selection.ranges) {
    const headLine = view.state.doc.lineAt(range.head);
    blocks.push({from: headLine.from, to: headLine.to});
    const fenced = fencedBlockAt(view, headLine.number);
    if (fenced) blocks.push(fenced);
    const table = tableBlockAt(view, headLine.number);
    if (table) blocks.push(table);
    const quoted = quotedBlockAt(view, headLine.number);
    if (quoted) blocks.push(quoted);
    if (!range.empty) blocks.push({from: range.from, to: range.to});
  }
  return blocks;
}

function insideAnyBlock(blocks: Array<{from: number; to: number}>, from: number, to: number): boolean {
  return blocks.some((block) => block.from <= to && block.to >= from);
}

function fencedBlockAt(view: EditorView, lineNo: number): {from: number; to: number} | null {
  let start = 0;
  for (let current = lineNo; current >= 1; current--) {
    if (/^\s*```/.test(view.state.doc.line(current).text)) {
      start = current;
      break;
    }
  }
  if (!start) return null;
  for (let current = start + 1; current <= view.state.doc.lines; current++) {
    if (/^\s*```/.test(view.state.doc.line(current).text)) {
      if (lineNo <= current) return {from: view.state.doc.line(start).from, to: view.state.doc.line(current).to};
      return null;
    }
  }
  return null;
}

function tableLineNumbers(doc: EditorView['state']['doc']): Map<number, 'row' | 'divider'> {
  const lines = new Map<number, 'row' | 'divider'>();
  for (let lineNo = 1; lineNo < doc.lines; lineNo++) {
    const current = doc.line(lineNo).text;
    const next = doc.line(lineNo + 1).text;
    if (looksLikeTableRow(current) && looksLikeTableDivider(next)) {
      let row = lineNo;
      while (row <= doc.lines && looksLikeTableRow(doc.line(row).text)) {
        lines.set(row, looksLikeTableDivider(doc.line(row).text) ? 'divider' : 'row');
        row++;
      }
    }
  }
  return lines;
}

function tableBlockAt(view: EditorView, lineNo: number): {from: number; to: number} | null {
  const tableLines = tableLineNumbers(view.state.doc);
  if (!tableLines.has(lineNo)) return null;
  let start = lineNo;
  let end = lineNo;
  while (start > 1 && tableLines.has(start - 1)) start--;
  while (end < view.state.doc.lines && tableLines.has(end + 1)) end++;
  return {from: view.state.doc.line(start).from, to: view.state.doc.line(end).to};
}

function quotedBlockAt(view: EditorView, lineNo: number): {from: number; to: number} | null {
  if (!/^\s*>/.test(view.state.doc.line(lineNo).text)) return null;
  let start = lineNo;
  let end = lineNo;
  while (start > 1 && /^\s*>/.test(view.state.doc.line(start - 1).text)) start--;
  while (end < view.state.doc.lines && /^\s*>/.test(view.state.doc.line(end + 1).text)) end++;
  return {from: view.state.doc.line(start).from, to: view.state.doc.line(end).to};
}

function looksLikeTableRow(text: string): boolean {
  return /^\s*\|?.+\|.+\|?\s*$/.test(text);
}

function looksLikeTableDivider(text: string): boolean {
  return /^\s*\|?\s*:?-{3,}:?\s*(\|\s*:?-{3,}:?\s*)+\|?\s*$/.test(text);
}

function decoratePreviewLine(
  ranges: Range<Decoration>[],
  lineStart: number,
  text: string,
  context: {codeLine: boolean; fenceLine: boolean; hideSyntax: boolean; table?: 'row' | 'divider'},
) {
  if (context.fenceLine) {
    addLine(ranges, lineStart, codeFenceLine);
    if (context.hideSyntax) addHidden(ranges, lineStart, lineStart + text.length);
    return;
  }
  if (context.codeLine) {
    addLine(ranges, lineStart, codeBlockLine);
    return;
  }

  if (context.table) {
    addLine(ranges, lineStart, context.table === 'divider' ? tableDividerLine : tableLine);
  }

  const heading = text.match(/^(#{1,6})\s+/);
  if (heading) {
    addLine(ranges, lineStart, headingLines[Math.min(heading[1].length, 6) - 1]);
    if (context.hideSyntax) addHidden(ranges, lineStart, lineStart + heading[0].length);
  }

  decorateBlockSyntax(ranges, lineStart, text, context.hideSyntax);
  decoratePairs(ranges, lineStart, text, /\*\*([^*]+)\*\*/g, 2, strongText, context.hideSyntax);
  decoratePairs(ranges, lineStart, text, /__([^_]+)__/g, 2, strongText, context.hideSyntax);
  decoratePairs(ranges, lineStart, text, /~~([^~]+)~~/g, 2, strikethroughText, context.hideSyntax);
  decoratePairs(ranges, lineStart, text, /==([^=]+)==/g, 2, highlightText, context.hideSyntax);
  decoratePairs(ranges, lineStart, text, /`([^`]+)`/g, 1, inlineCodeText, context.hideSyntax);
  decoratePairs(ranges, lineStart, text, /(?<!\*)\*([^*]+)\*(?!\*)/g, 1, emphasisText, context.hideSyntax);
  decorateLinksAndImages(ranges, lineStart, text, context.hideSyntax);
  decorateObsidianSyntax(ranges, lineStart, text, context.hideSyntax);
}

function decorateBlockSyntax(ranges: Range<Decoration>[], lineStart: number, text: string, hideSyntax: boolean) {
  const task = text.match(/^(\s*)([-*+]\s+\[(?: |x|X)]\s+)/);
  if (task) {
    const level = listNestLevel(leadingIndentColumns(task[1]));
    addLine(ranges, lineStart, taskListLines[level]);
    // Hide the marker only — keep leading indent so nest depth stays visible.
    if (hideSyntax) {
      const markerStart = lineStart + task[1].length;
      addHidden(ranges, markerStart, markerStart + task[2].length);
    }
    return;
  }
  const unordered = text.match(unorderedListMarker);
  if (unordered) {
    const level = listNestLevel(leadingIndentColumns(unordered[1]));
    addLine(ranges, lineStart, unorderedListLines[level]);
    // Always hide the Markdown marker under the CSS bullet — including the
    // active caret line — so hyphen and bullet never coexist visually.
    const markerStart = lineStart + unordered[1].length;
    addHidden(ranges, markerStart, markerStart + unordered[2].length);
  }
  const ordered = text.match(orderedListMarker);
  if (ordered) {
    const level = listNestLevel(leadingIndentColumns(ordered[1]));
    addLine(ranges, lineStart, orderedListLines[level]);
  }
  const callout = text.match(/^\s*>\s*\[![^\]]+]\s*/);
  if (callout) {
    addLine(ranges, lineStart, calloutLine);
    if (hideSyntax) addHidden(ranges, lineStart, lineStart + callout[0].length);
    return;
  }
  const quote = text.match(/^\s*>\s?/);
  if (quote) {
    addLine(ranges, lineStart, blockquoteLine);
    if (hideSyntax) addHidden(ranges, lineStart, lineStart + quote[0].length);
  }
  if (/^\s{0,3}([-*_])(?:\s*\1){2,}\s*$/.test(text)) {
    addLine(ranges, lineStart, horizontalRuleLine);
    if (hideSyntax) addHidden(ranges, lineStart, lineStart + text.length);
  }
}

function decoratePairs(
  ranges: Range<Decoration>[],
  lineStart: number,
  text: string,
  pattern: RegExp,
  markerLength: number,
  contentDecoration: Decoration,
  hideSyntax: boolean,
  prefixLength = 0,
) {
  for (const match of text.matchAll(pattern)) {
    if (match.index === undefined) continue;
    const start = lineStart + match.index + prefixLength;
    const contentStart = start + markerLength;
    const contentEnd = start + match[0].length - markerLength - prefixLength;
    const end = start + match[0].length - prefixLength;
    if (contentEnd <= contentStart) continue;
    if (hideSyntax) addHidden(ranges, start, contentStart);
    ranges.push(contentDecoration.range(contentStart, contentEnd));
    if (hideSyntax) addHidden(ranges, contentEnd, end);
  }
}

function decorateLinksAndImages(ranges: Range<Decoration>[], lineStart: number, text: string, hideSyntax: boolean) {
  const pattern = /(!?)\[([^\]]+)]\(([^)]+)\)/g;
  for (const match of text.matchAll(pattern)) {
    if (match.index === undefined) continue;
    const start = lineStart + match.index;
    const labelStart = start + match[1].length + 1;
    const labelEnd = labelStart + match[2].length;
    const end = start + match[0].length;
    if (hideSyntax) addHidden(ranges, start, labelStart);
    ranges.push((match[1] ? imageText : linkText).range(labelStart, labelEnd));
    if (hideSyntax) addHidden(ranges, labelEnd, end);
  }
}

function decorateObsidianSyntax(ranges: Range<Decoration>[], lineStart: number, text: string, hideSyntax: boolean) {
  for (const match of text.matchAll(/(!?)\[\[([^\]]+)]]/g)) {
    if (match.index === undefined) continue;
    const start = lineStart + match.index;
    const contentStart = start + match[1].length + 2;
    const contentEnd = contentStart + match[2].length;
    const end = start + match[0].length;
    if (hideSyntax) addHidden(ranges, start, contentStart);
    ranges.push((match[1] ? embedText : wikilinkText).range(contentStart, contentEnd));
    if (hideSyntax) addHidden(ranges, contentEnd, end);
  }
}

function addLine(ranges: Range<Decoration>[], lineStart: number, decoration: Decoration) {
  ranges.push(decoration.range(lineStart));
}

function addHidden(ranges: Range<Decoration>[], from: number, to: number) {
  if (to > from) ranges.push(hiddenSyntax.range(from, to));
}
