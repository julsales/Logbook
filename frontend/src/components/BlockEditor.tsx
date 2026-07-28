import CodeMirror from '@uiw/react-codemirror';
import {markdown, markdownLanguage} from '@codemirror/lang-markdown';
import {languages} from '@codemirror/language-data';
import type {Range} from '@codemirror/state';
import {syntaxHighlighting, HighlightStyle} from '@codemirror/language';
import {Decoration, EditorView, ViewPlugin, type DecorationSet, type ViewUpdate} from '@codemirror/view';
import {tags} from '@lezer/highlight';

type BlockEditorProps = {
  markdown: string;
  onChange: (markdown: string) => void;
};

const hiddenSyntax = Decoration.mark({class: 'cm-md-hidden-syntax'});
const strongText = Decoration.mark({class: 'cm-md-strong'});
const emphasisText = Decoration.mark({class: 'cm-md-emphasis'});
const inlineCodeText = Decoration.mark({class: 'cm-md-inline-code'});
const linkText = Decoration.mark({class: 'cm-md-link-text'});
const imageText = Decoration.mark({class: 'cm-md-image'});
const strikethroughText = Decoration.mark({class: 'cm-md-strikethrough'});
const wikilinkText = Decoration.mark({class: 'cm-md-wikilink'});
const embedText = Decoration.mark({class: 'cm-md-embed'});

const codeFenceLine = Decoration.line({class: 'cm-md-code-fence'});
const codeBlockLine = Decoration.line({class: 'cm-md-code-block'});
const unorderedListLine = Decoration.line({class: 'cm-md-list cm-md-unordered-list'});
const orderedListLine = Decoration.line({class: 'cm-md-list cm-md-ordered-list'});
const taskListLine = Decoration.line({class: 'cm-md-list cm-md-task'});
const blockquoteLine = Decoration.line({class: 'cm-md-blockquote'});
const calloutLine = Decoration.line({class: 'cm-md-blockquote cm-md-callout'});
const horizontalRuleLine = Decoration.line({class: 'cm-md-hr'});
const tableLine = Decoration.line({class: 'cm-md-table'});
const tableDividerLine = Decoration.line({class: 'cm-md-table cm-md-table-divider'});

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

const livePreview = ViewPlugin.fromClass(class {
  decorations: DecorationSet;

  constructor(view: EditorView) {
    this.decorations = buildLivePreviewDecorations(view);
  }

  update(update: ViewUpdate) {
    if (update.docChanged || update.selectionSet || update.viewportChanged) {
      this.decorations = buildLivePreviewDecorations(update.view);
    }
  }
}, {decorations: (plugin) => plugin.decorations});

const editorExtensions = [
  markdown({base: markdownLanguage, codeLanguages: languages}),
  syntaxHighlighting(markdownHighlight),
  livePreviewTheme,
  EditorView.lineWrapping,
  EditorView.contentAttributes.of({'aria-label': 'Markdown note editor'}),
  livePreview,
];

export function BlockEditor({markdown, onChange}: BlockEditorProps) {
  return (
    <div className="live-markdown-editor" data-testid="live-markdown-editor">
      <CodeMirror
        basicSetup={false}
        extensions={editorExtensions}
        height="auto"
        indentWithTab={false}
        theme="none"
        value={markdown}
        onChange={onChange}
      />
    </div>
  );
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

function decoratePreviewLine(ranges: Range<Decoration>[], lineStart: number, text: string, context: {codeLine: boolean; fenceLine: boolean; hideSyntax: boolean; table?: 'row' | 'divider'}) {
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
  decoratePairs(ranges, lineStart, text, /`([^`]+)`/g, 1, inlineCodeText, context.hideSyntax);
  decoratePairs(ranges, lineStart, text, /(?<!\*)\*([^*]+)\*(?!\*)/g, 1, emphasisText, context.hideSyntax);
  decorateLinksAndImages(ranges, lineStart, text, context.hideSyntax);
  decorateObsidianSyntax(ranges, lineStart, text, context.hideSyntax);
}

function decorateBlockSyntax(ranges: Range<Decoration>[], lineStart: number, text: string, hideSyntax: boolean) {
  const task = text.match(/^\s*([-*+]\s+\[(?: |x|X)]\s+)/);
  if (task) {
    addLine(ranges, lineStart, taskListLine);
    if (hideSyntax) addHidden(ranges, lineStart, lineStart + task[0].length);
    return;
  }
  const unordered = text.match(/^\s*([-*+]\s+)/);
  if (unordered) {
    addLine(ranges, lineStart, unorderedListLine);
    if (hideSyntax) addHidden(ranges, lineStart, lineStart + unordered[0].length);
  }
  const ordered = text.match(/^\s*(\d+[.)]\s+)/);
  if (ordered) addLine(ranges, lineStart, orderedListLine);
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

function decoratePairs(ranges: Range<Decoration>[], lineStart: number, text: string, pattern: RegExp, markerLength: number, contentDecoration: Decoration, hideSyntax: boolean, prefixLength = 0) {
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
