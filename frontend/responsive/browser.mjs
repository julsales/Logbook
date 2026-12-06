import {existsSync} from 'node:fs';
import {chromium} from 'playwright-core';

/**
 * Opens the Chromium that is already on the machine: the one Playwright
 * manages when it is installed, else the system Chrome. Set
 * LOGBOOK_CHROMIUM to point at another binary. It never downloads a browser.
 */
export async function launchBrowser() {
  const custom = process.env.LOGBOOK_CHROMIUM;
  if (custom) return chromium.launch({executablePath: custom});
  if (existsSync(chromium.executablePath())) return chromium.launch();
  return chromium.launch({channel: 'chrome'});
}
