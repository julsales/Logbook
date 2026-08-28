import {describe, expect, it} from 'vitest';
import {escapeHtml, renderMarkdown} from './renderMarkdown';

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
    const safe = renderMarkdown('[example](https://example.com)');
    expect(safe).toContain('<a href="https://example.com"');

    const unsafe = renderMarkdown('[bad](javascript:alert(1))');
    expect(unsafe).not.toContain('javascript:');
    expect(unsafe).toContain('bad');
  });

  it('allows http(s) with a real host, mailto, and in-document fragments', () => {
    expect(renderMarkdown('[web](https://example.com/path)')).toContain(
      '<a href="https://example.com/path"',
    );
    expect(renderMarkdown('[web](http://example.com)')).toContain('<a href="http://example.com"');
    expect(renderMarkdown('[mail](mailto:user@example.com)')).toContain(
      '<a href="mailto:user@example.com"',
    );
    expect(renderMarkdown('[here](#section-1)')).toContain('<a href="#section-1"');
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
