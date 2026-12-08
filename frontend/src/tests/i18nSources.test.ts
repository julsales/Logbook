import {describe, expect, it} from 'vitest';
import ts from 'typescript';

/**
 * Fails when text meant for a person is written straight into a component
 * instead of going through the message catalog, so a screen cannot ship in
 * only one language. Text that is a name or a symbol is allowed below.
 */

/** Attributes whose string value a person reads or a screen reader says. */
const TEXT_ATTRIBUTES = new Set([
  'aria-label',
  'aria-description',
  'title',
  'placeholder',
  'alt',
  'label',
  'description',
  'hint',
  'lead',
  'copy',
  'confirmLabel',
  'action',
]);

/** Text that is a name, a key cap or a symbol, in any language. */
const ALLOWED_TEXT = new Set([
  'Logbook',
  'Markdown',
  'ENEM',
  'ML',
  'PDF',
  'TXT',
  'JSON',
  'Enter',
  'AI',
  'Ollama',
  'tokens',
]);

/** A sentence in a string literal: a capital, a lower-case word, then a space and more words. */
const SENTENCE = /^[A-Z][a-z]+(?:'[a-z]+)? [A-Za-z]/;

/** Every source file of the app, as text, except the tests, the message catalog and the generated files. */
const SOURCES = import.meta.glob(
  ['../**/*.{ts,tsx}', '!../**/*.test.{ts,tsx}', '!../**/*.d.ts', '!../tests/**', '!../i18n/**', '!../assets/**'],
  {query: '?raw', import: 'default', eager: true},
) as Record<string, string>;

function hasWords(text: string): boolean {
  return /[A-Za-z]{2,}/.test(text) && !ALLOWED_TEXT.has(text.trim());
}

function scan(path: string, code: string): string[] {
  const source = ts.createSourceFile(path, code, ts.ScriptTarget.Latest, true, ts.ScriptKind.TSX);
  const found: string[] = [];
  const where = (node: ts.Node) =>
    `${path.replace('../', '')}:${source.getLineAndCharacterOfPosition(node.getStart()).line + 1}`;

  function visit(node: ts.Node) {
    if (ts.isJsxText(node)) {
      const text = node.getText().replace(/\s+/g, ' ').trim();
      if (text && hasWords(text)) found.push(`${where(node)} text "${text}"`);
    } else if (ts.isJsxAttribute(node) && node.initializer && ts.isStringLiteral(node.initializer)) {
      const name = node.name.getText();
      if (TEXT_ATTRIBUTES.has(name) && hasWords(node.initializer.text)) {
        found.push(`${where(node)} ${name}="${node.initializer.text}"`);
      }
    } else if (ts.isStringLiteral(node) || ts.isNoSubstitutionTemplateLiteral(node) || ts.isTemplateHead(node)) {
      const parent = node.parent;
      const inAttribute = ts.isJsxAttribute(parent);
      const isImport = ts.isImportDeclaration(parent) || ts.isExportDeclaration(parent);
      if (!inAttribute && !isImport && SENTENCE.test(node.text.trim()) && !ts.isLiteralTypeNode(parent)) {
        found.push(`${where(node)} string "${node.text.trim().slice(0, 60)}"`);
      }
    }
    ts.forEachChild(node, visit);
  }
  visit(source);
  return found;
}

describe('text in the components', () => {
  const files = Object.keys(SOURCES);

  it('looks at the components of the app', () => {
    expect(files.length).toBeGreaterThan(40);
    expect(files.some((file) => file.endsWith('/App.tsx'))).toBe(true);
    expect(files.some((file) => file.includes('/i18n/') || file.includes('/tests/'))).toBe(false);
  });

  it('is never written straight into a component, always taken from the message catalog', () => {
    const found = files.flatMap((file) => scan(file, SOURCES[file]));
    expect(found).toEqual([]);
  });
});
