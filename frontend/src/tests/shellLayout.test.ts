import {describe, expect, it} from 'vitest';
import css from '../styles/ui.css?raw';

// jsdom runs no transitions, so the rail's drawer motion is checked on the
// stylesheet: it slides open, and it does not move under reduced motion.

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

const reduced = mediaBlock('prefers-reduced-motion: reduce');
const moving = rulesIn(css.replace(reduced, ''));

/** Everything the stylesheet says for one selector, at any window width. */
function rule(selector: string): string {
  return moving
    .filter((entry) => entry.selector.split('{').pop()!.trim() === selector)
    .map((entry) => entry.body)
    .join('\n');
}

describe('the rail opening and closing', () => {
  it('slides its width open like a drawer and fades the labels in', () => {
    expect(rule('.lb-rail')).toMatch(/transition: width \d+ms/);
    expect(rule('.lb-rbl')).toMatch(/transition: opacity \d+ms/);
  });

  it('keeps the labels laid out in both states, so nothing jumps when it opens', () => {
    const expanded = moving.filter((entry) => entry.selector.includes(".lb-rail[data-expanded='true']"));
    expect(expanded.length).toBeGreaterThan(0);
    for (const entry of expanded) {
      // Only the width, the label's opacity and the chevron change.
      expect(entry.body, entry.selector).not.toMatch(/display:|padding:|justify-content:|align-items:|gap:/);
    }
  });

  it('does not animate under prefers-reduced-motion', () => {
    const still = rulesIn(reduced.slice(reduced.indexOf('{') + 1)).find((entry) => /transition: none/.test(entry.body));
    expect(still, 'no transition: none rule').toBeDefined();
    const selectors = still!.selector.split(',').map((selector) => selector.trim());
    expect(selectors).toEqual(expect.arrayContaining(['.lb-rail', '.lb-rbl', '.lb-rtg .lb-i']));
  });

  it('leaves no rail transition outside the reduced-motion rule', () => {
    const animated = moving.filter(
      (entry) => /\.lb-r(ail|b|bl|tg)\b/.test(entry.selector) && /transition:/.test(entry.body),
    );
    for (const entry of animated) {
      const last = entry.selector.replace(/\[.*?\]/g, '');
      expect(reduced, `${entry.selector} keeps moving`).toContain(last);
    }
  });
});
