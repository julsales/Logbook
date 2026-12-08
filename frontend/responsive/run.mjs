/**
 * Layout checks jsdom cannot make: every redesigned screen is rendered in a
 * real browser, with the Go bindings stubbed, at each supported window width
 * and in both themes. The first-run screens are also checked at each window
 * size in SIZES (their height matters: the actions must stay in view), as are
 * the trash, the Move to… picker, the selection bar and the toast, and
 * ruled text is checked to sit on its rules at every Text size. Run with `npm run test:responsive`; set
 * RESPONSIVE_ONLY to a pattern to run only the screens whose name matches.
 */
import assert from 'node:assert/strict';
import {after, before, describe, test} from 'node:test';
import {launchBrowser} from './browser.mjs';
import {locate, openScreen} from './drive.mjs';
import {heightProblems, ruledTextProblems} from './heights.mjs';
import {SCREENS, SCROLLS_INSIDE, SIZES, TEXT_SIZES, THEMES, WIDTHS} from './screens.mjs';
import {SCREENS_PT} from './screens.pt.mjs';
import {startServer} from './server.mjs';

const only = new RegExp(process.env.RESPONSIVE_ONLY || '.');
const screens = SCREENS.filter((screen) => only.test(screen.name));
const portuguese = SCREENS_PT.filter((screen) => only.test(screen.name));

let server;
let browser;

before(async () => {
  server = await startServer();
  browser = await launchBrowser();
});

after(async () => {
  await browser?.close();
  await server?.close();
});

/** What is wrong with the layout of the page as it stands; empty when nothing is. */
function layoutProblems() {
  const width = window.innerWidth;
  const height = window.innerHeight;
  const problems = [];
  const root = document.documentElement;
  if (root.scrollWidth > width + 1) problems.push(`the page scrolls sideways (${root.scrollWidth}px wide)`);
  // The window itself never scrolls: a screen scrolls its own content.
  if (root.scrollHeight > height + 1) problems.push(`the page scrolls down (${root.scrollHeight}px tall)`);

  const name = (element) =>
    `${element.tagName.toLowerCase()} "${(element.getAttribute('aria-label') || element.textContent || '').trim().replace(/\s+/g, ' ').slice(0, 40)}"`;

  for (const element of document.querySelectorAll('button, a[href], input, select, textarea, [role="tab"]')) {
    const box = element.getBoundingClientRect();
    const style = getComputedStyle(element);
    if (box.width < 2 || box.height < 2 || style.visibility !== 'visible') continue;
    let reachable = true;
    for (let child = element, parent = element.parentElement; parent; child = parent, parent = parent.parentElement) {
      // What is placed against the window (a row's menu) is not clipped by the boxes around it.
      if (getComputedStyle(child).position === 'fixed') break;
      const parentStyle = getComputedStyle(parent);
      const parentBox = parent.getBoundingClientRect();
      const cutX =
        (parentStyle.overflowX === 'hidden' || parentStyle.overflowX === 'clip') &&
        (box.right > parentBox.right + 2 || box.left < parentBox.left - 2);
      const cutY =
        (parentStyle.overflowY === 'hidden' || parentStyle.overflowY === 'clip') &&
        (box.bottom > parentBox.bottom + 2 || box.top < parentBox.top - 2);
      if (cutX || cutY) {
        problems.push(`${name(element)} is cut off by ${name(parent).slice(0, 30)}`);
        reachable = false;
        break;
      }
      // Whatever lies further out can be scrolled to.
      if (parentStyle.overflowY === 'auto' || parentStyle.overflowY === 'scroll') break;
      if (parentStyle.overflowX === 'auto' || parentStyle.overflowX === 'scroll') break;
    }
    if (!reachable) continue;
    const onScreen = box.right > 0 && box.left < width && box.bottom > 0 && box.top < height;
    if (onScreen && (box.right > width + 1 || box.left < -1)) problems.push(`${name(element)} runs off the window`);
  }

  // Text longer than its field is cut off where nobody can read it: a title
  // must wrap instead.
  for (const field of document.querySelectorAll('input:not([type]), input[type="text"], textarea')) {
    if (!field.value || field.clientWidth < 2) continue;
    if (field.scrollWidth > field.clientWidth + 1) problems.push(`${name(field)} cuts off its text`);
  }
  return problems;
}

/** The layout checks of a list of screens, at every width and in both themes. */
function layoutSuites(suffix, list) {
  for (const theme of THEMES) {
    describe(`${theme} theme${suffix}`, () => {
      for (const screen of list) {
        test(screen.name, async () => {
          for (const width of WIDTHS) {
            const page = await openScreen(browser, server.url, screen, width, theme);
            try {
              const at = `${screen.name}, ${theme}, ${width}px`;
              for (const control of screen.visible) {
                await locate(page, control)
                  .waitFor({state: 'visible', timeout: 5000})
                  .catch(() => assert.fail(`${at}: ${control[0]} ${control[1]} is not visible`));
              }
              // Measured before anything is scrolled, so a control cut off by
              // a box that cannot scroll is still where a person would find it.
              assert.deepEqual(await page.evaluate(layoutProblems), [], at);
              for (const control of screen.visible) {
                const target = locate(page, control);
                await target.scrollIntoViewIfNeeded();
                const box = await target.boundingBox();
                assert.ok(box, `${at}: ${control[0]} ${control[1]} has no box`);
                assert.ok(
                  box.x >= -1 && box.x + box.width <= width + 1,
                  `${at}: ${control[0]} ${control[1]} runs off the window (${Math.round(box.x)} to ${Math.round(box.x + box.width)})`,
                );
              }
            } finally {
              await page.context().close();
            }
          }
        });
      }
    });
  }
}

layoutSuites('', screens);
// Portuguese runs longer than English, so its tightest screens are measured too.
layoutSuites(', in Portuguese', portuguese);

const firstRun = screens.filter((screen) => screen.scenario?.firstRun);

describe('window heights', () => {
  for (const screen of firstRun) {
    test(screen.name, async () => {
      for (const [width, height] of SIZES) {
        const page = await openScreen(browser, server.url, screen, width, 'light', height);
        try {
          const at = `${screen.name}, ${width}x${height}`;
          for (const control of screen.visible) {
            await locate(page, control)
              .waitFor({state: 'visible', timeout: 5000})
              .catch(() => assert.fail(`${at}: ${control[0]} ${control[1]} is not visible`));
          }
          const scrollsInside = (SCROLLS_INSIDE[screen.name] ?? []).includes(`${width}x${height}`);
          assert.deepEqual(await page.evaluate(heightProblems, {scrollsInside}), [], at);
        } finally {
          await page.context().close();
        }
      }
    });
  }
});

const pinned = screens.filter((screen) => screen.pinned);

describe('trash, move and selection at each window size', () => {
  for (const theme of THEMES) {
    for (const screen of pinned) {
      test(`${screen.name}, ${theme}`, async () => {
        for (const [width, height] of SIZES) {
          const page = await openScreen(browser, server.url, screen, width, theme, height);
          try {
            const at = `${screen.name}, ${theme}, ${width}x${height}`;
            for (const control of [...screen.visible, ...screen.pinned]) {
              await locate(page, control)
                .waitFor({state: 'visible', timeout: 5000})
                .catch(() => assert.fail(`${at}: ${control[0]} ${control[1]} is not visible`));
            }
            assert.deepEqual(await page.evaluate(layoutProblems), [], at);
            // What is pinned is whole and on screen as the page stands: nothing is scrolled first.
            for (const control of screen.pinned) {
              const box = await locate(page, control).boundingBox();
              assert.ok(box, `${at}: ${control[0]} ${control[1]} has no box`);
              assert.ok(
                box.x >= -1 && box.x + box.width <= width + 1 && box.y >= -1 && box.y + box.height <= height + 1,
                `${at}: ${control[0]} ${control[1]} is not whole on screen (${Math.round(box.x)},${Math.round(box.y)} to ${Math.round(box.x + box.width)},${Math.round(box.y + box.height)})`,
              );
            }
          } finally {
            await page.context().close();
          }
        }
      });
    }
  }
});

describe('text on the rules', () => {
  const appearance = SCREENS.find((screen) => screen.name === 'setup-appearance');
  const note = SCREENS.find((screen) => screen.name === 'note');

  test('the Text size preview of the setup', {skip: !only.test('setup-appearance')}, async () => {
    for (const [width, height] of SIZES) {
      const page = await openScreen(browser, server.url, appearance, width, 'light', height);
      try {
        for (const [label, size] of TEXT_SIZES) {
          await locate(page, ['radio', label]).check({force: true});
          const at = `preview, ${label}, ${width}x${height}`;
          assert.deepEqual(
            await page.evaluate(ruledTextProblems, {sheet: '.lb-pv', text: '.lb-pv', size, minLines: 4}),
            [],
            at,
          );
        }
      } finally {
        await page.context().close();
      }
    }
  });

  test('the note sheet', {skip: !only.test('note')}, async () => {
    for (const width of WIDTHS) {
      const page = await openScreen(browser, server.url, note, width, 'light');
      try {
        await page.locator('.lb-sheet .cm-content').waitFor({state: 'visible', timeout: 5000});
        for (const [label, size] of TEXT_SIZES) {
          // What the Text size setting does: it selects the size on <html>.
          await page.evaluate((value) => {
            document.documentElement.dataset.textSize = value;
          }, label.toLowerCase());
          const at = `note sheet, ${label}, ${width}px`;
          assert.deepEqual(
            await page.evaluate(ruledTextProblems, {
              sheet: '.lb-sheet',
              text: '.lb-sheet .cm-content',
              size,
              minLines: 6,
            }),
            [],
            at,
          );
        }
      } finally {
        await page.context().close();
      }
    }
  });
});
