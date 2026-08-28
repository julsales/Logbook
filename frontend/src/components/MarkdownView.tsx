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

function anchorFromEvent(event: React.MouseEvent<HTMLDivElement>): HTMLAnchorElement | null {
  const target = event.target;
  const el = target instanceof Element ? target : target instanceof Node ? target.parentElement : null;
  if (!el) {
    return null;
  }
  const anchor = el.closest('a');
  if (!anchor || !event.currentTarget.contains(anchor)) {
    return null;
  }
  return anchor;
}

function handleLinkActivation(event: React.MouseEvent<HTMLDivElement>) {
  const anchor = anchorFromEvent(event);
  if (!anchor) {
    return;
  }
  event.preventDefault();
  event.stopPropagation();
  const safe = sanitizeHref(anchor.getAttribute('href') ?? '');
  if (safe && isExternalHref(safe)) {
    openInSystemBrowser(safe);
  }
}

export function MarkdownView({markdown}: MarkdownViewProps) {
  const html = renderMarkdown(markdown);

  return (
    <div
      className="markdown-body"
      dangerouslySetInnerHTML={{__html: html}}
      onClick={handleLinkActivation}
      onAuxClick={handleLinkActivation}
      onContextMenu={handleLinkActivation}
    />
  );
}
