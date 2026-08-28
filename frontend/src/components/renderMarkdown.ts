// Lightweight Phase-1 Markdown renderer. Outputs sanitized HTML; raw HTML
// in the source is escaped rather than executed, and only a safe link scheme
// whitelist is allowed.

const ALLOWED_LINK_SCHEMES = /^(https?|mailto):/i;

export function escapeHtml(text: string): string {
  return text
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;');
}

function unescapeHtml(text: string): string {
  return text
    .replace(/&quot;/g, '"')
    .replace(/&#39;/g, "'")
    .replace(/&lt;/g, '<')
    .replace(/&gt;/g, '>')
    .replace(/&amp;/g, '&');
}

/** Allow http(s) with a real host, mailto, and conservative in-document #fragments. */
export function sanitizeHref(href: string): string {
  const trimmed = href.trim();
  if (!trimmed) {
    return '';
  }
  if (trimmed.startsWith('#')) {
    return /^#[A-Za-z0-9._~-]*$/.test(trimmed) ? trimmed : '';
  }
  if (trimmed.startsWith('//') || trimmed.startsWith('/')) {
    return '';
  }
  if (!ALLOWED_LINK_SCHEMES.test(trimmed)) {
    return '';
  }
  if (/^https?:/i.test(trimmed)) {
    try {
      const parsed = new URL(trimmed, 'http://wails.localhost');
      if (
        (parsed.protocol !== 'http:' && parsed.protocol !== 'https:') ||
        !parsed.hostname ||
        !trimmed.toLowerCase().includes(parsed.hostname.toLowerCase())
      ) {
        return '';
      }
      return trimmed;
    } catch {
      return '';
    }
  }
  return trimmed;
}

function inline(text: string): string {
  let out = escapeHtml(text);

  // Code spans first so formatting characters inside them are untouched.
  out = out.replace(/`([^`]+)`/g, '<code>$1</code>');
  out = out.replace(/\*\*([^*]+)\*\*/g, '<strong>$1</strong>');
  out = out.replace(/__([^_]+)__/g, '<strong>$1</strong>');
  out = out.replace(/(?<!\*)\*([^*]+)\*(?!\*)/g, '<em>$1</em>');
  out = out.replace(/(?<!_)_([^_]+)_(?!_)/g, '<em>$1</em>');
  out = out.replace(/\[([^\]]+)\]\(([^)]+)\)/g, (match, label, href) => {
    const safe = sanitizeHref(unescapeHtml(href));
    return safe
      ? `<a href="${escapeHtml(safe)}" target="_blank" rel="noopener noreferrer">${escapeHtml(label)}</a>`
      : escapeHtml(label);
  });

  return out;
}

export function renderMarkdown(markdown: string): string {
  const lines = (markdown || '').split('\n');
  const blocks: string[] = [];
  let paragraphLines: string[] = [];
  let inCode = false;
  let codeBuffer: string[] = [];
  let inList = false;

  function flushParagraph() {
    if (paragraphLines.length > 0) {
      blocks.push(`<p>${inline(paragraphLines.join(' '))}</p>`);
      paragraphLines = [];
    }
  }

  function flushList() {
    if (inList) {
      blocks.push('</ul>');
      inList = false;
    }
  }

  function flushCode() {
    if (inCode) {
      blocks.push(`<pre class="code-block"><code>${escapeHtml(codeBuffer.join('\n'))}</code></pre>`);
      inCode = false;
      codeBuffer = [];
    }
  }

  for (let raw of lines) {
    const line = raw.replace(/\r$/, '');

    if (inCode) {
      if (/^```/.test(line)) {
        flushCode();
      } else {
        codeBuffer.push(line);
      }
      continue;
    }

    if (/^```/.test(line)) {
      flushParagraph();
      flushList();
      inCode = true;
      continue;
    }

    const heading = line.match(/^(#{1,6})\s+(.*)$/);
    if (heading) {
      flushParagraph();
      flushList();
      const level = heading[1].length;
      blocks.push(`<h${level}>${inline(heading[2])}</h${level}>`);
      continue;
    }

    if (/^\s*$/.test(line)) {
      flushParagraph();
      flushList();
      continue;
    }

    const listMatch = line.match(/^(\s*)[-*]\s+(.*)$/);
    if (listMatch) {
      flushParagraph();
      if (!inList) {
        blocks.push('<ul>');
        inList = true;
      }
      blocks.push(`<li>${inline(listMatch[2])}</li>`);
      continue;
    }

    flushList();
    paragraphLines.push(line);
  }

  flushParagraph();
  flushList();
  flushCode();

  return blocks.join('\n');
}
