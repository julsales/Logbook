import {installStubs} from './stubs.mjs';

/** A step or control as a Playwright locator; `text` finds what has no role of its own. */
export function locate(page, [role, name]) {
  if (role === 'text') return page.getByText(name, {exact: typeof name === 'string'}).first();
  return page.getByRole(role, {name, exact: typeof name === 'string'}).first();
}

/** Opens a fresh page on one screen, at one window size and theme. */
export async function openScreen(browser, url, screen, width, theme, height) {
  const context = await browser.newContext({
    viewport: {width, height: height || Number(process.env.RESPONSIVE_HEIGHT) || 720},
    reducedMotion: 'reduce',
  });
  const page = await context.newPage();
  await page.addInitScript(installStubs, {...screen.scenario, theme});
  await page.goto(url);
  for (const step of screen.steps) {
    if (step[0] === 'key') await page.keyboard.press(step[1]);
    else if (step.length === 3) await locate(page, step).fill(step[2], {timeout: 10000});
    // A radio can be a visually hidden input under its label.
    else if (step[0] === 'radio') await locate(page, step).check({force: true, timeout: 10000});
    else await locate(page, step).click({timeout: 10000});
  }
  return page;
}
