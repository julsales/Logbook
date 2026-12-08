import {useEffect, useRef, useState} from 'react';
import {OllamaVersionStatus} from '../../wailsjs/go/main/App';
import {BrowserOpenURL} from '../../wailsjs/runtime/runtime';
import {useT} from '../i18n';
import {onWailsEvent} from '../lib/wailsEvents';
import {Dialog} from './Dialog';
import {primaryButton, secondaryButton} from './classes';

const downloadURL = 'https://ollama.com/download';

type VersionStatus = {
  outdated?: boolean;
  version?: string;
  minimum?: string;
};

// Asks the user to update a system Ollama that is older than the app
// supports. The app keeps using it; it never switches to its own Ollama.
export function OllamaUpdateDialog() {
  const t = useT();
  const [status, setStatus] = useState<VersionStatus | null>(null);
  const [dismissed, setDismissed] = useState(false);
  // An ollama:version event is newer than the status read on mount, which
  // may still be the unchecked one when its reply arrives late.
  const eventSeenRef = useRef(false);

  useEffect(() => {
    let active = true;
    try {
      void Promise.resolve(OllamaVersionStatus()).then((value) => {
        if (active && value && !eventSeenRef.current) setStatus(value);
      }).catch(() => {});
    } catch {
      // Older bindings or tests without the method: nothing to show.
    }
    const unsubscribe = onWailsEvent<VersionStatus>('ollama:version', (value) => {
      if (!value) return;
      eventSeenRef.current = true;
      setStatus(value);
    });
    return () => {
      active = false;
      unsubscribe();
    };
  }, []);

  const open = Boolean(status?.outdated) && !dismissed;

  function openDownload() {
    try {
      BrowserOpenURL(downloadURL);
    } catch {
      // Unit tests run without the Wails runtime.
    }
  }

  return (
    <Dialog title={t('ai.updateOllamaTitle')} open={open} onClose={() => setDismissed(true)}>
      <p className="m-0 mb-4 text-[0.8125rem] leading-snug text-[var(--text-secondary)]">
        {t('ai.updateOllamaBody', {version: status?.version ?? '', minimum: status?.minimum ?? ''})}
      </p>
      <div className="flex justify-end gap-2">
        <button className={secondaryButton} type="button" onClick={() => setDismissed(true)}>
          {t('ai.notNow')}
        </button>
        <button className={primaryButton} type="button" onClick={openDownload}>
          {t('ai.updateOllama')}
        </button>
      </div>
    </Dialog>
  );
}
