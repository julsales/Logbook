import {describe, expect, it} from 'vitest';
import {escapeHtml, renderMarkdown} from '../../components/renderMarkdown';

describe('renderMarkdown', () => {
  it('renders headings', () => {
    expect(renderMarkdown('# Hello')).toContain('<h1>Hello</h1>');
    expect(renderMarkdown('## Section')).toContain('<h2>Section</h2>');
  });

  it('renders paragraphs and inline formatting', () => {
    const html = renderMarkdown('The **mitochondrion** is a *double-membrane* organelle.');
    expect(html).toContain('<p>The <strong>mitochondrion</strong> is a <em>double-membrane</em> organelle.</p>');
  });

  it('renders inline code', () => {
    expect(renderMarkdown('Use `console.log` here.')).toContain('<p>Use <code>console.log</code> here.</p>');
  });

  it('renders fenced code blocks without interpreting Markdown inside them', () => {
    const md = '```\n# not a heading\n**not bold**\n```';
    const html = renderMarkdown(md);
    expect(html).toContain('<pre class="code-block"><code># not a heading\n**not bold**</code></pre>');
    expect(html).not.toContain('<h1>not a heading</h1>');
  });

  it('renders unordered lists', () => {
    const md = '- one\n- two\n- three';
    const html = renderMarkdown(md);
    expect(html).toContain('<ul>');
    expect(html).toContain('<li>one</li>');
    expect(html).toContain('</ul>');
  });

  it('sanitizes raw HTML in the source', () => {
    const html = renderMarkdown('<script>alert(1)</script>');
    expect(html).toContain('&lt;script&gt;');
    expect(html).not.toContain('<script>');
  });

  it('keeps safe external links and strips unsafe schemes', () => {
    const httpsLink = renderMarkdown('[x](https://example.com)');
    expect(httpsLink).toContain('<a href="https://example.com"');
    expect(httpsLink).toContain('rel="noopener noreferrer"');

    const httpLink = renderMarkdown('[x](http://example.com)');
    expect(httpLink).toContain('<a href="http://example.com"');

    const mailtoLink = renderMarkdown('[x](mailto:a@b.com)');
    expect(mailtoLink).toContain('<a href="mailto:a@b.com"');

    const fragment = renderMarkdown('[x](#section)');
    expect(fragment).toContain('<a href="#section"');
  });

  it('strips javascript: links so they never become an href', () => {
    const html = renderMarkdown('[x](javascript:alert(1))');
    expect(html).not.toContain('javascript:');
    expect(html).not.toContain('<a href');
    expect(html).toContain('x');
  });

  it('strips protocol-relative URLs that would inherit the WebView origin', () => {
    const html = renderMarkdown('[x](//evil.example)');
    expect(html).not.toContain('href="//evil');
    expect(html).not.toContain('//evil');
    expect(html).not.toContain('<a href');
  });

  it('strips data: URLs', () => {
    const html = renderMarkdown('[x](data:text/html,hi)');
    expect(html).not.toContain('data:');
    expect(html).not.toContain('<a href');
  });

  it('strips absolute and relative filesystem-style paths', () => {
    const absolute = renderMarkdown('[x](/etc/passwd)');
    expect(absolute).not.toContain('/etc/passwd');
    expect(absolute).not.toContain('<a href');

    const relative = renderMarkdown('[x](./secret)');
    expect(relative).not.toContain('./secret');
    expect(relative).not.toContain('<a href');
  });

  it('strips http URLs with an empty host', () => {
    const html = renderMarkdown('[x](http://)');
    expect(html).not.toContain('<a href');
  });

  it('HTML-escapes the sanitized href before interpolation', () => {
    const html = renderMarkdown('[x](https://example.com/?q=a&b=c)');
    expect(html).toContain('href="https://example.com/?q=a&amp;b=c"');
  });

  it('allows http(s) with a real host, mailto, and in-document fragments', () => {
    expect(renderMarkdown('[web](https://example.com/path)')).toContain(
      '<a href="https://example.com/path"',
    );
    expect(renderMarkdown('[web](http://example.com)')).toContain('<a href="http://example.com"');
    expect(renderMarkdown('[mail](mailto:user@example.com)')).toContain(
      '<a href="mailto:user@example.com"',
    );
    expect(renderMarkdown('[mail](mailto:user@example.com?subject=Hi)')).toContain(
      '<a href="mailto:user@example.com?subject=Hi"',
    );
    expect(renderMarkdown('[here](#section-1)')).toContain('<a href="#section-1"');
  });

  it('rejects mailto addresses and headers that are not a simple inbox link', () => {
    const cases = [
      '[pwn](mailto:not-an-email)',
      '[pwn](mailto:user@example.com?attach=/etc/passwd)',
      '[pwn](mailto:user@example.com?body=javascript:alert(1))',
      '[pwn](mailto:user@example.com,other@example.com)',
    ];
    for (const md of cases) {
      const html = renderMarkdown(md);
      expect(html).not.toContain('<a href');
      expect(html).toContain('pwn');
    }
  });

  it('rejects javascript, data, file, vbscript, protocol-relative, and relative hrefs', () => {
    const cases = [
      '[pwn](javascript:alert(1))',
      '[pwn](JAVASCRIPT:alert(1))',
      '[pwn](data:text/html,x)',
      '[pwn](file:///etc/passwd)',
      '[pwn](vbscript:msgbox(1))',
      '[pwn](//evil.example)',
      '[pwn](/foo)',
      '[pwn](./foo)',
      '[pwn](http://)',
      '[pwn](https://)',
    ];
    for (const md of cases) {
      const html = renderMarkdown(md);
      expect(html).not.toMatch(/javascript:/i);
      expect(html).not.toContain('href="//');
      expect(html).not.toContain('href="/foo"');
      expect(html).not.toContain('href="./foo"');
      expect(html).not.toMatch(/href="data:/i);
      expect(html).not.toMatch(/href="file:/i);
      expect(html).not.toMatch(/href="vbscript:/i);
      expect(html).toContain('pwn');
    }
  });

  it('html-escapes href when interpolating', () => {
    const html = renderMarkdown('[x](https://example.com/"onclick="alert(1))');
    expect(html).toContain('&quot;');
    expect(html).not.toMatch(/\sonclick=/i);
    const href = html.match(/href="([^"]*)"/)?.[1] ?? '';
    expect(href).not.toContain('"');
  });

  it('escapes query ampersands once in href attributes', () => {
    const html = renderMarkdown('[q](https://example.com?a=1&b=2)');
    expect(html).toContain('href="https://example.com?a=1&amp;b=2"');
    expect(html).not.toContain('&amp;amp;');
  });
});

describe('escapeHtml', () => {
  it('escapes every HTML special character', () => {
    expect(escapeHtml('<a href="x">y & z</a>\'')).toBe(
      '&lt;a href=&quot;x&quot;&gt;y &amp; z&lt;/a&gt;&#39;',
    );
  });
});
