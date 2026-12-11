import {describe, expect, it} from 'vitest';
import css from '../styles/note.css?raw';

// jsdom does not lay anything out, so the narrow window is checked on the
// stylesheet itself, as in libraryLayout.test.ts.

/** The window's width minus the 72px rail. */
const NARROW_MAIN = 800 - 72;

function rulesIn(source: string): {selector: string; body: string}[] {
  return Array.from(source.matchAll(/([^{}]+)\{([^{}]*)\}/g)).map((match) => ({
    selector: match[1].trim().split('\n').pop()!.trim(),
    body: match[2],
  }));
}

function rule(selector: string): string {
  const found = rulesIn(css).find((entry) => entry.selector === selector);
  expect(found, `${selector} is missing`).toBeDefined();
  return found!.body;
}

function mediaBlock(query: string): string {
  const start = css.indexOf(`@media (${query})`);
  expect(start, `@media (${query}) is missing`).toBeGreaterThan(-1);
  let depth = 0;
  for (let index = css.indexOf('{', start); index < css.length; index += 1) {
    if (css[index] === '{') depth += 1;
    if (css[index] === '}') depth -= 1;
    if (depth === 0) return css.slice(start, index + 1);
  }
  return '';
}

describe('Note screen at a narrow window', () => {
  it('never fixes a width wider than the narrow main area', () => {
    const tooWide: string[] = [];
    for (const {selector, body} of rulesIn(css)) {
      for (const match of body.matchAll(/(?:^|[;\s])(min-width|width|flex-basis):\s*(\d+)px/g)) {
        if (Number(match[2]) > NARROW_MAIN) tooWide.push(`${selector} { ${match[1]}: ${match[2]}px }`);
      }
    }
    expect(tooWide).toEqual([]);
  });

  it('builds every grid from columns that can shrink', () => {
    const columns = Array.from(css.matchAll(/grid-template-columns:\s*([^;]+);/g)).map((match) => match[1].trim());
    expect(columns.length).toBeGreaterThan(0);
    for (const value of columns) expect(value, value).toMatch(/minmax\((0|min\(100%, \d+px\)), 1fr\)/);
  });

  it('lays the AI panel at 400px, shifts the note clear of it, and uses the whole view when narrow', () => {
    const panel = rule('.lb-panel');
    expect(panel).toMatch(/position: absolute/);
    expect(panel).toMatch(/width: 400px/);
    expect(panel).toMatch(/max-width: 100%/);
    expect(mediaBlock('min-width: 641px')).toMatch(/\.lb-main:has\(> \.lb-panel\) \.lb-nb\s*\{\s*padding-right: 432px/);
    expect(mediaBlock('max-width: 640px')).toMatch(/\.lb-panel\s*\{\s*width: 100%/);
  });

  it('wraps the note header and keeps the tabs on their own row when narrow', () => {
    expect(rule('.lb-nh')).toMatch(/flex-wrap: wrap/);
    expect(mediaBlock('max-width: 640px')).toMatch(/\.lb-vt\s*\{[^}]*flex-basis: 100%/);
    // Study with AI keeps its name for screen readers when its text is hidden.
    expect(mediaBlock('max-width: 980px')).toMatch(/\.lb-nh \.lb-btn > span\s*\{\s*display: none/);
  });

  it('rules the sheet every 36px with a margin line, and drops the holes and the margin date when narrow', () => {
    const sheet = rule('.lb-sheet');
    expect(sheet).toMatch(/--line: 36px/);
    expect(sheet).toMatch(/var\(--margin\)/);
    expect(sheet).toMatch(/var\(--rule\)/);
    expect(sheet).toMatch(/max-width: 1040px/);
    expect(css).toMatch(/\.lb-sheet \.live-markdown-editor \.cm-line \{\s*line-height: 36px/);
    const small = mediaBlock('max-width: 640px');
    expect(small).toMatch(/\.lb-sheet\.holes::before,\s*\.lb-mline\s*\{\s*display: none/);
    expect(small).toMatch(/--mx: 24px/);
  });

  it('keeps the trash of a card reachable without hover: on focus, on touch and when narrow', () => {
    expect(rule('.lb-fcx')).toMatch(/opacity: 0/);
    expect(css).toMatch(/\.lb-fc:hover \.lb-fcx,\s*\.lb-fcx:focus-visible\s*\{\s*opacity: 1/);
    expect(mediaBlock('hover: none')).toMatch(/\.lb-fcx\s*\{\s*opacity: 1/);
    expect(mediaBlock('max-width: 640px')).toMatch(/\.lb-fcx\s*\{\s*opacity: 1/);
  });

  it('lets long names shrink instead of pushing the layout', () => {
    for (const selector of ['.lb-t > span', '.lb-fcs', '.lb-fctag > span:last-child']) {
      expect(rule(selector), selector).toMatch(/text-overflow: ellipsis/);
    }
    for (const selector of ['.lb-fcq', '.lb-scq', '.lb-sumbody']) {
      expect(rule(selector), selector).toMatch(/overflow-wrap: anywhere/);
    }
  });

  it('keeps the mode menu inside the window', () => {
    expect(rule('.lb-cm .lb-menup')).toMatch(/max-width: calc\(100vw - 32px\)/);
  });

  it('fades a view in over the last one, with nothing moving', () => {
    // All views share one cell, so a change of view cannot shift the layout.
    expect(rule('.lb-nviews')).toMatch(/display: grid/);
    expect(rule('.lb-nview')).toMatch(/grid-area: 1 \/ 1/);
    // The open view is on top; the last one stays drawn under it until the fade ends.
    expect(rule(".lb-nview[data-active='in']")).toMatch(/animation: lb-nview-in var\(--t-view\) var\(--ease-out\)/);
    expect(rule('.lb-nview:not([data-active])')).toMatch(/transition: visibility 0s linear var\(--t-view\)/);
    expect(rule('.lb-nview')).toMatch(/background: var\(--bg\)/);
    expect(css).toMatch(/@keyframes lb-nview-in \{\s*from \{\s*opacity: 0;\s*\}\s*\}/);
    // The AI panel's Study and Chat tabs arrive with the same fade.
    expect(rule('.lb-arrive')).toMatch(/animation: lb-nview-in var\(--t-view\) var\(--ease-out\)/);
  });

  it('switches view at once under prefers-reduced-motion', () => {
    const reduced = mediaBlock('prefers-reduced-motion: reduce');
    // No fade for a note view or an AI panel tab.
    expect(reduced).toMatch(/\.lb-nview\[data-active='in'\],\s*\.lb-arrive \{\s*animation: none;/);
    // The view that was open leaves with no delay.
    expect(reduced).toMatch(/\.lb-nview:not\(\[data-active\]\) \{\s*transition: none;/);
  });

  it('stops every animation under prefers-reduced-motion', () => {
    const reduced = mediaBlock('prefers-reduced-motion: reduce');
    const animated = rulesIn(css.replace(reduced, '')).filter((entry) => /transition:|animation:/.test(entry.body));
    expect(animated.length).toBeGreaterThan(1);
    for (const entry of animated) {
      const last = entry.selector
        .split(/\s+/)
        .slice(-1)[0]
        .replace(/:[a-z-]+$/, '');
      expect(reduced, `${entry.selector} keeps moving`).toContain(last);
    }
  });
});
