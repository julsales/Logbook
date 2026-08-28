import {type MouseEvent} from 'react';
import {BrowserOpenURL} from '../../wailsjs/runtime/runtime';
import {renderMarkdown, sanitizeHref} from './renderMarkdown';

type MarkdownViewProps = {
  markdown: string;
};

export function MarkdownView({markdown}: MarkdownViewProps) {
  const html = renderMarkdown(markdown);

  function handleClick(event: MouseEvent<HTMLDivElement>) {
    const node = event.target;
    if (!(node instanceof Node)) {
      return;
    }
    const el = node instanceof Element ? node : node.parentElement;
    if (!el) {
      return;
    }
    const anchor = el.closest('a');
    if (!anchor || !event.currentTarget.contains(anchor)) {
      return;
    }
    event.preventDefault();
    const href = sanitizeHref(anchor.getAttribute('href') ?? '');
    if (/^(https?:|mailto:)/i.test(href)) {
      BrowserOpenURL(href);
    }
  }

  return (
    <div
      className="markdown-body"
      dangerouslySetInnerHTML={{__html: html}}
      onClick={handleClick}
      onAuxClick={handleClick}
    />
  );
}
