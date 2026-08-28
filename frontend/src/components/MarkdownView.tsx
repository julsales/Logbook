import {BrowserOpenURL} from '../../wailsjs/runtime/runtime';
import {renderMarkdown, sanitizeHref} from './renderMarkdown';

type MarkdownViewProps = {
  markdown: string;
};

function openInSystemBrowser(url: string) {
  try {
    BrowserOpenURL(url);
  } catch {
    // Unit tests / missing Wails runtime: preventDefault already blocked WebView navigation.
  }
}

function isExternalHref(href: string): boolean {
  const lower = href.toLowerCase();
  return lower.startsWith('https:') || lower.startsWith('http:') || lower.startsWith('mailto:');
}

export function MarkdownView({markdown}: MarkdownViewProps) {
  const html = renderMarkdown(markdown);

  function onClick(event: React.MouseEvent<HTMLDivElement>) {
    const target = event.target;
    if (!(target instanceof Element)) {
      return;
    }
    const anchor = target.closest('a');
    if (!anchor || !event.currentTarget.contains(anchor)) {
      return;
    }
    event.preventDefault();
    event.stopPropagation();
    const safe = sanitizeHref(anchor.getAttribute('href') ?? '');
    if (safe && isExternalHref(safe)) {
      openInSystemBrowser(safe);
    }
  }

  return (
    <div
      className="markdown-body"
      dangerouslySetInnerHTML={{__html: html}}
      onClick={onClick}
      onAuxClick={onClick}
    />
  );
}
