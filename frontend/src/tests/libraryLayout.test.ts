import {describe, expect, it} from 'vitest';
import css from '../styles/library.css?raw';

// jsdom does not lay anything out, so the narrow window is checked on the
// stylesheet itself: nothing may demand more room than an 800px window has,
// and the wide grids must have a narrower form.

/** The window's width minus the 72px rail. */
const NARROW_MAIN = 800 - 72;

function rulesIn(source: string): {selector: string; body: string}[] {
  return Array.from(source.matchAll(/([^{}]+)\{([^{}]*)\}/g)).map((match) => ({
    selector: match[1].trim(),
    body: match[2],
  }));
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

describe('Today, notebooks and drawer at a narrow window', () => {
  it('never fixes a width or a minimum width wider than the narrow main area', () => {
    const tooWide: string[] = [];
    for (const {selector, body} of rulesIn(css)) {
      for (const match of body.matchAll(/(?:^|[;\s])(min-width|width|flex-basis):\s*(\d+)px/g)) {
        if (Number(match[2]) > NARROW_MAIN) tooWide.push(`${selector} { ${match[1]}: ${match[2]}px }`);
      }
      for (const match of body.matchAll(/flex:\s*\d+\s+0\s+(\d+)px/g)) {
        if (Number(match[1]) > NARROW_MAIN) tooWide.push(`${selector} { flex-basis: ${match[1]}px }`);
      }
    }
    expect(tooWide).toEqual([]);
  });

  it('builds every grid from columns that can shrink', () => {
    const columns = Array.from(css.matchAll(/grid-template-columns:\s*([^;]+);/g)).map((match) => match[1].trim());
    expect(columns.length).toBeGreaterThan(5);
    for (const value of columns) {
      expect(value, value).toMatch(/minmax\(0, 1fr\)|^1fr( 1fr)?$/);
    }
  });

  it('narrows the notebooks strip and the recent notes below 980px', () => {
    const narrow = mediaBlock('max-width: 980px');
    expect(narrow).toMatch(/\.lb-nbs[^{]*\{\s*grid-template-columns: repeat\(3, minmax\(0, 1fr\)\)/);
    expect(narrow).toMatch(/\.lb-rg\s*\{\s*grid-template-columns: repeat\(2, minmax\(0, 1fr\)\)/);
    expect(narrow).toMatch(/\.lb-hki\s*\{\s*display: none/);
  });

  it('stacks everything in one or two columns below 640px', () => {
    const small = mediaBlock('max-width: 640px');
    expect(small).toMatch(/\.lb-hka\s*\{\s*grid-template-columns: minmax\(0, 1fr\)/);
    expect(small).toMatch(/\.lb-rg\s*\{\s*grid-template-columns: minmax\(0, 1fr\)/);
    expect(small).toMatch(/\.lb-page\s*\{\s*padding: 24px 16px 40px/);
  });

  it('keeps the drawer and the menus inside the window', () => {
    const rules = rulesIn(css);
    const drawer = rules.find((rule) => rule.selector === '.lb-drawer');
    expect(drawer?.body).toMatch(/width: 320px/);
    expect(drawer?.body).toMatch(/max-width: 100%/);
    const menu = rules.find((rule) => rule.selector === '.lb-menup');
    expect(menu?.body).toMatch(/max-width: calc\(100vw - 32px\)/);
  });

  it('lets long names shrink with an ellipsis instead of pushing the layout', () => {
    const rules = rulesIn(css);
    for (const selector of ['.lb-nbm > span', '.lb-rk b', '.lb-tn > span', '.lb-nbd .ct', '.lb-dvt > span']) {
      const rule = rules.find((entry) => entry.selector === selector);
      expect(rule?.body, selector).toMatch(/text-overflow: ellipsis/);
      expect(rule?.body, selector).toMatch(/min-width: 0|overflow: hidden/);
    }
  });

  it('stops every animation under prefers-reduced-motion', () => {
    const reduced = mediaBlock('prefers-reduced-motion: reduce');
    expect(reduced).toMatch(/\.lb-progt\.ind \.lb-progv\s*\{\s*animation: none/);
    const animated = rulesIn(css.replace(reduced, '')).filter((rule) => /transition:|animation:/.test(rule.body));
    for (const rule of animated) {
      const lastSelector = rule.selector.split(',').pop()!.trim().split(/\s+/).slice(-2).join(' ');
      expect(reduced, `${rule.selector} keeps moving`).toContain(lastSelector.replace(/\[.*\]/, ''));
    }
  });
});
