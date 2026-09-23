// Lightweight Phase-1 Markdown renderer. Outputs sanitized HTML; raw HTML
// in the source is escaped rather than executed, and only a safe link scheme
// whitelist is allowed.

const CONTROL_CHARS = /[\u0000-\u001F\u007F]/;
const SAFE_FRAGMENT = /^#[A-Za-z0-9._:/-]*$/;
const DANGEROUS_SCHEME = /(?:javascript|data|vbscript|file):/i;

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
    .replace(/&lt;/g, '<')
    .replace(/&gt;/g, '>')
    .replace(/&quot;/g, '"')
    .replace(/&#39;/g, "'")
    .replace(/&amp;/g, '&');
}

function decodeHref(href: string): string {
  let decoded = href;
  for (let i = 0; i < 4; i++) {
    try {
      const next = decodeURIComponent(decoded);
      if (next === decoded) {
        break;
      }
      decoded = next;
    } catch {
      break;
    }
  }
  return decoded;
}

const MAILTO_ADDR =
  /^[A-Za-z0-9.!#$%&'*+\/=?^_`{|}~-]+@[A-Za-z0-9](?:[A-Za-z0-9-]{0,61}[A-Za-z0-9])?(?:\.[A-Za-z0-9](?:[A-Za-z0-9-]{0,61}[A-Za-z0-9])?)+$/;
const MAILTO_QUERY_KEYS = new Set(['subject', 'body', 'cc', 'bcc']);

function isSafeMailto(href: string): boolean {
  if (!href.toLowerCase().startsWith('mailto:')) {
    return false;
  }
  const rest = href.slice('mailto:'.length);
  if (!rest || rest.startsWith('//') || DANGEROUS_SCHEME.test(href)) {
    return false;
  }
  const qIndex = rest.indexOf('?');
  const address = qIndex === -1 ? rest : rest.slice(0, qIndex);
  const query = qIndex === -1 ? '' : rest.slice(qIndex + 1);
  if (address.includes(',') || address.includes(';') || !MAILTO_ADDR.test(address)) {
    return false;
  }
  if (!query) {
    return true;
  }
  let params: URLSearchParams;
  try {
    params = new URLSearchParams(query);
  } catch {
    return false;
  }
  for (const [key, value] of params) {
    if (!MAILTO_QUERY_KEYS.has(key.toLowerCase())) {
      return false;
    }
    if (DANGEROUS_SCHEME.test(value) || CONTROL_CHARS.test(value)) {
      return false;
    }
    if ((key.toLowerCase() === 'cc' || key.toLowerCase() === 'bcc') && !MAILTO_ADDR.test(value)) {
      return false;
    }
  }
  return true;
}

function isSafeHttp(href: string): boolean {
  let url: URL;
  try {
    url = new URL(href);
  } catch {
    return false;
  }
  if (url.protocol !== 'http:' && url.protocol !== 'https:') {
    return false;
  }
  return url.hostname.length > 0;
}

/** Allow only http(s) with a host, mailto without nested schemes, and in-page fragments. */
export function sanitizeHref(href: string): string {
  const decoded = decodeHref(unescapeHtml(href).trim()).trim();
  if (!decoded || CONTROL_CHARS.test(decoded) || decoded.startsWith('//')) {
    return '';
  }
  if (SAFE_FRAGMENT.test(decoded) || isSafeMailto(decoded) || isSafeHttp(decoded)) {
    return decoded;
  }
  return '';
}

function inline(text: string): string {
  let out = escapeHtml(text);

  // Code spans first so formatting characters inside them are untouched.
  out = out.replace(/`([^`]+)`/g, '<code>$1</code>');
  out = out.replace(/\*\*([^*]+)\*\*/g, '<strong>$1</strong>');
  out = out.replace(/__([^_]+)__/g, '<strong>$1</strong>');
  out = out.replace(/(?<!\*)\*([^*]+)\*(?!\*)/g, '<em>$1</em>');
  out = out.replace(/(?<!_)_([^_]+)_(?!_)/g, '<em>$1</em>');
  out = out.replace(/\[([^\]]+)\]\(([^)]+)\)/g, (_match, label, href) => {
    const safe = sanitizeHref(href);
    return safe
      ? `<a href="${escapeHtml(safe)}" rel="noopener noreferrer">${label}</a>`
      : label;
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
