import {BrowserOpenURL} from '../../wailsjs/runtime/runtime';
import {sanitizeHref} from '../components/renderMarkdown';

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

export function handleExternalLinkEvent(event: Event): void {
  const target = event.target;
  const el = target instanceof Element ? target : target instanceof Node ? target.parentElement : null;
  if (!el) {
    return;
  }
  const anchor = el.closest('a');
  if (!(anchor instanceof HTMLAnchorElement)) {
    return;
  }
  event.preventDefault();
  event.stopPropagation();
  const safe = sanitizeHref(anchor.getAttribute('href') ?? '');
  if (safe && isExternalHref(safe)) {
    openInSystemBrowser(safe);
  }
}

export function installExternalLinkGuard(root: EventTarget = document): () => void {
  const opts: AddEventListenerOptions = {capture: true};
  root.addEventListener('click', handleExternalLinkEvent, opts);
  root.addEventListener('auxclick', handleExternalLinkEvent, opts);
  root.addEventListener('contextmenu', handleExternalLinkEvent, opts);
  return () => {
    root.removeEventListener('click', handleExternalLinkEvent, opts);
    root.removeEventListener('auxclick', handleExternalLinkEvent, opts);
    root.removeEventListener('contextmenu', handleExternalLinkEvent, opts);
  };
}
