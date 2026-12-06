/**
 * Checks that depend on the height of the window. Each function runs in the
 * page (it is passed to page.evaluate), so it cannot use anything outside
 * itself.
 */

/**
 * What is wrong with a first-run screen at this window size; empty when
 * nothing is. `scrollsInside` is true where the step is known to be taller
 * than the window: it may then scroll inside itself, and only there.
 */
export function heightProblems({scrollsInside}) {
  // The least room between an action and the bottom edge of the window.
  const EDGE = 16;
  const height = window.innerHeight;
  const problems = [];
  const box = (element) => element.getBoundingClientRect();
  const name = (element) =>
    `${element.tagName.toLowerCase()} "${(element.getAttribute('aria-label') || element.textContent || '').trim().replace(/\s+/g, ' ').slice(0, 40)}"`;

  // The window never scrolls, so nothing can be pushed off its top.
  const root = document.documentElement;
  if (root.scrollHeight > height + 1) problems.push(`the page scrolls down (${root.scrollHeight}px in ${height}px)`);
  const first = document.querySelector('.lb-first');
  if (!first) return ['the first-run screen is not there'];
  if (first.scrollHeight > first.clientHeight + 1) {
    problems.push(`the first-run screen scrolls (${first.scrollHeight}px in ${first.clientHeight}px)`);
  }
  if (first.scrollTop !== 0 || window.scrollY !== 0) problems.push('the screen is scrolled away from its top');

  // The title bar and its logo are whole.
  const bar = first.querySelector('.lb-tb');
  if (bar) {
    const barBox = box(bar);
    if (Math.abs(barBox.top) > 0.5) problems.push(`the title bar starts at ${barBox.top}px`);
    const logo = bar.querySelector('svg.lb-lgb');
    if (!logo) problems.push('the title bar has no logo');
    else {
      const logoBox = box(logo);
      if (logoBox.top < barBox.top + 2 || logoBox.bottom > barBox.bottom - 2) {
        problems.push(
          `the logo (${Math.round(logoBox.top)} to ${Math.round(logoBox.bottom)}px) is cut by the title bar (${Math.round(barBox.top)} to ${Math.round(barBox.bottom)}px)`,
        );
      }
      // Every stroke of the drawing is inside the box the logo is given.
      for (const shape of logo.querySelectorAll('path')) {
        if (box(shape).top < barBox.top) problems.push('a line of the logo is above the title bar');
      }
    }
    const panel = first.querySelector('.lb-spanel');
    if (panel && box(panel).top < barBox.bottom) problems.push('the steps panel lies under the title bar');
    const title = first.querySelector('#setup-title');
    if (title && box(title).top < barBox.bottom) problems.push('the title lies under the title bar');
  }

  // The steps panel is as tall as its steps, not as the window.
  const panel = first.querySelector('.lb-spanel');
  if (panel) {
    const panelBox = box(panel);
    const list = panel.querySelector('.lb-tl');
    const style = getComputedStyle(panel);
    const needed = box(list).height + parseFloat(style.paddingTop) + parseFloat(style.paddingBottom);
    if (panelBox.height > needed + 2) {
      problems.push(`the steps panel is ${Math.round(panelBox.height)}px tall for ${Math.round(needed)}px of steps`);
    }
    if (panelBox.bottom > height - EDGE + 0.5) problems.push('the steps panel touches the bottom edge');
    if (panel.scrollHeight > panel.clientHeight + 1) problems.push('the steps panel cuts its steps');
  }

  // A step fits without scrolling, except where it is known not to.
  const content = first.querySelector('.lb-ss');
  if (content) {
    const overflows = content.scrollHeight > content.clientHeight + 1;
    if (overflows && !scrollsInside) {
      problems.push(`the step scrolls (${content.scrollHeight}px of content in ${content.clientHeight}px)`);
    }
    if (overflows && !/auto|scroll/.test(getComputedStyle(content).overflowY)) {
      problems.push('the step is cut off and cannot scroll');
    }
  }
  const intro = first.querySelector('.lb-intro');
  if (intro && intro.scrollHeight > intro.clientHeight + 1) {
    problems.push(`the welcome scrolls (${intro.scrollHeight}px in ${intro.clientHeight}px)`);
  }

  // The actions are whole and clear of the bottom edge, with nothing scrolled.
  const actions = [...first.querySelectorAll('.lb-sf button, .lb-next')];
  if (first.querySelector('.lb-sf') && actions.length === 0) problems.push('the footer has no action');
  for (const action of actions) {
    const actionBox = box(action);
    if (actionBox.height < 2) continue;
    if (actionBox.top < 0 || actionBox.bottom > height) problems.push(`${name(action)} is not fully in the window`);
    else if (height - actionBox.bottom < EDGE - 0.5) {
      problems.push(`${name(action)} is ${Math.round(height - actionBox.bottom)}px from the bottom edge`);
    }
    // Nothing lies over it: the point in its middle is the action itself.
    const top = document.elementFromPoint(actionBox.left + actionBox.width / 2, actionBox.top + actionBox.height / 2);
    if (top && !action.contains(top)) problems.push(`${name(action)} is covered`);
  }

  // Where the step fits, every control in it is in view as well.
  if (content && !scrollsInside) {
    for (const control of content.querySelectorAll('button, a[href], input, select, textarea')) {
      const controlBox = box(control);
      if (controlBox.width < 2 || controlBox.height < 2) continue;
      if (controlBox.top < 0 || controlBox.bottom > height - EDGE + 0.5) {
        problems.push(`${name(control)} is not in view`);
      }
    }
  }
  return problems;
}

/**
 * What is wrong with ruled text; empty when every line of text sits on a
 * rule. `sheet` is the element that draws the rules, 36px apart with the
 * line in the last pixel of each; `text` holds the text; `size` is the font
 * size the body text must have; `minLines` guards against measuring nothing.
 *
 * A line of text is on its rule when its baseline is at the rule. The
 * baseline is the bottom of the line's text box less the descent of its font.
 */
export async function ruledTextProblems({sheet, text, size, minLines}) {
  const RULE = 36;
  // The baseline may be this far from the top of the rule line, in px.
  const TOLERANCE = 1.5;
  await document.fonts.ready;
  // A change of Text size reaches the text one frame later (the stylesheet
  // gives every change a near-zero transition under reduced motion).
  await new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(done)));
  const paper = document.querySelector(sheet);
  const holder = document.querySelector(text);
  if (!paper || !holder) return [`${sheet} or ${text} is not there`];

  const problems = [];
  const image = getComputedStyle(paper).backgroundImage;
  if (!/repeating-linear-gradient/.test(image)) problems.push('the sheet draws no rules');

  const top = paper.getBoundingClientRect().top;
  const canvas = document.createElement('canvas').getContext('2d');
  const seen = new Set();
  let bodyLines = 0;
  const walker = document.createTreeWalker(holder, NodeFilter.SHOW_TEXT);
  for (let node = walker.nextNode(); node; node = walker.nextNode()) {
    if (!node.data.trim()) continue;
    const style = getComputedStyle(node.parentElement);
    const fontSize = parseFloat(style.fontSize);
    // Hidden Markdown marks have no size and no line of their own.
    if (!(fontSize > 0) || style.visibility === 'hidden') continue;
    canvas.font = style.font;
    const descent = canvas.measureText('x').fontBoundingBoxDescent;
    const range = document.createRange();
    range.selectNodeContents(node);
    for (const rect of range.getClientRects()) {
      if (rect.width < 1) continue;
      const baseline = rect.bottom - descent - top;
      const key = Math.round(baseline);
      if (seen.has(key)) continue;
      seen.add(key);
      if (Math.abs(fontSize - size) < 0.5) bodyLines += 1;
      // Where the baseline falls in its 36px row: the rule is at 35px.
      const inRow = ((baseline % RULE) + RULE) % RULE;
      const off = inRow - (RULE - 1);
      const distance = Math.min(Math.abs(off), RULE - Math.abs(off));
      if (distance > TOLERANCE) {
        problems.push(
          `"${node.data.trim().slice(0, 24)}" (${fontSize}px) has its baseline ${inRow.toFixed(1)}px into the row, ${distance.toFixed(1)}px off the rule`,
        );
      }
    }
  }
  if (bodyLines === 0) problems.push(`no text at ${size}px: the Text size did not apply`);
  if (seen.size < minLines) problems.push(`only ${seen.size} lines of text were found`);
  return problems;
}
