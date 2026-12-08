import {describe, expect, it} from 'vitest';
import css from '../styles/quiz.css?raw';

// jsdom does not lay anything out, so the narrow window and the motion rules
// are checked on the stylesheet itself, as in studyLayout.test.ts.

/** The window's width minus the 72px rail. */
const NARROW_MAIN = 800 - 72;

function rulesIn(source: string): {selector: string; body: string}[] {
  return Array.from(source.matchAll(/([^{}]+)\{([^{}]*)\}/g)).map((match) => ({
    selector: match[1].trim().split('\n').pop()!.trim(),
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

describe('Quiz screens at a narrow window', () => {
  it('never fixes a width wider than the narrow main area', () => {
    const tooWide: string[] = [];
    for (const {selector, body} of rulesIn(css)) {
      for (const match of body.matchAll(/(?:^|[;\s])(min-width|width|flex-basis):\s*(\d+)px/g)) {
        if (Number(match[2]) > NARROW_MAIN) tooWide.push(`${selector} { ${match[1]}: ${match[2]}px }`);
      }
    }
    expect(tooWide).toEqual([]);
  });

  it('lets the blank shrink with the sentence', () => {
    const blank = rulesIn(css).find((entry) => entry.selector === '.lb-qbl');
    expect(blank?.body).toMatch(/max-width:\s*100%/);
  });

  it('tightens the sheet below 760px', () => {
    expect(mediaBlock('max-width: 760px')).toMatch(/\.lb-qcard\s*\{[^}]*padding:\s*24px 20px/);
  });
});

describe('Quiz motion and colour', () => {
  it('animates only when motion is allowed', () => {
    const outside = css.replace(mediaBlock('prefers-reduced-motion: no-preference'), '');
    expect(outside).not.toMatch(/(?:^|[;{\s])(animation|transition):/);
  });

  it('marks a wrong answer with more than its colour', () => {
    const wrong = rulesIn(css).find((entry) => entry.selector === '.lb-qt .no');
    expect(wrong?.body).toMatch(/repeating-linear-gradient/);
  });

  it('writes the score in the hand, in coral that reads on paper', () => {
    const score = rulesIn(css).find((entry) => entry.selector === '.lb-qsc');
    expect(score?.body).toMatch(/var\(--hand\)/);
    expect(score?.body).toMatch(/color:\s*var\(--nb2\)/);
  });
});
