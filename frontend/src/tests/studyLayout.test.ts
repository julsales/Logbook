import {describe, expect, it} from 'vitest';
import css from '../styles/study.css?raw';

// jsdom does not lay anything out, so the narrow window and the motion rules
// are checked on the stylesheet itself, as in noteLayout.test.ts.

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

describe('Study, review and chat at a narrow window', () => {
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
    expect(columns.length).toBeGreaterThan(1);
    for (const value of columns) expect(value, value).toMatch(/minmax\(0, 1fr\)/);
  });

  it('stacks the Study summary and drops to two ratings a row when narrow', () => {
    expect(mediaBlock('max-width: 820px')).toMatch(/\.lb-stsum\s*\{\s*grid-template-columns: minmax\(0, 1fr\)/);
    expect(mediaBlock('max-width: 760px')).toMatch(
      /\.lb-rates\s*\{\s*grid-template-columns: repeat\(2, minmax\(0, 1fr\)\)/,
    );
  });

  it('lets long card fronts, notebook names and citations shrink instead of pushing the layout', () => {
    for (const selector of ['.lb-stt', '.lb-strow .lb-lbl', '.lb-cite > span']) {
      expect(rule(selector), selector).toMatch(/text-overflow: ellipsis/);
    }
    expect(rule('.lb-rq')).toMatch(/overflow-wrap: break-word/);
    expect(rule('.lb-m')).toMatch(/overflow-wrap: anywhere/);
  });

  it('writes the review card on ruled paper with the margin line on top', () => {
    const card = rule('.lb-rcard');
    expect(card).toMatch(/background-color: var\(--paper\)/);
    expect(card).toMatch(/var\(--margin\)/);
    expect(card).toMatch(/var\(--rule\)/);
    expect(rule('.lb-rq')).toMatch(/var\(--line\) var\(--note\)/);
  });

  it('scrolls the chat messages in a centered reading column with hidden scrollbar, petrol user bubbles and borderless assistant replies', () => {
    expect(rule('.lb-chat')).toMatch(/max-width: 1200px/);
    const messages = rule('.lb-msgs');
    expect(messages).toMatch(/overflow: hidden auto/);
    expect(messages).toMatch(/max-width: 780px/);
    const userBubble = rule('.lb-m.u');
    expect(userBubble).toMatch(/background: var\(--primary\)/);
    expect(userBubble).toMatch(/color: var\(--on-primary\)/);
    expect(userBubble).toMatch(/border-radius: 16px 4px 16px 16px/);
    const assistant = rule('.lb-m.a');
    expect(assistant).toMatch(/background: transparent/);
    expect(assistant).toMatch(/box-shadow: none/);
    expect(assistant).toMatch(/max-width: 85%/);
    expect(rule('.lb-chat.empty .lb-composer')).toMatch(/margin: 0 auto auto/);
    expect(rule('.chat-scrollbar')).toMatch(/scrollbar-width:\s*none/);
  });

  it('turns and slides the card only when motion is welcome', () => {
    const welcome = mediaBlock('prefers-reduced-motion: no-preference');
    const reduced = mediaBlock('prefers-reduced-motion: reduce');
    const outside = css.replace(welcome, '').replace(reduced, '');
    expect(rulesIn(outside).filter((entry) => /animation:/.test(entry.body))).toEqual([]);
    expect(welcome).toMatch(/\.lb-flip\.in\s*\{\s*animation: lb-card-in/);

    const moving = rulesIn(outside).filter((entry) => /transition:/.test(entry.body));
    expect(moving.length).toBeGreaterThan(1);
    for (const entry of moving) expect(reduced, `${entry.selector} keeps moving`).toContain(entry.selector);
    expect(reduced).toMatch(/transition: none/);
  });
});
