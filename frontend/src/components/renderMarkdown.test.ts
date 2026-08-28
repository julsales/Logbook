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
});

describe('escapeHtml', () => {
  it('escapes every HTML special character', () => {
    expect(escapeHtml('<a href="x">y & z</a>\'')).toBe(
      '&lt;a href=&quot;x&quot;&gt;y &amp; z&lt;/a&gt;&#39;',
    );
  });
});
