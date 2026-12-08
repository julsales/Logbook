import {useEffect, useRef, useState} from 'react';
import {CreateDefaultWorkspace, LogFilePath, OpenDefaultWorkspace} from '../../wailsjs/go/main/App';
import {t as translate, useT} from '../i18n';
import {defaultWorkspaceName} from './firstrun/setupFlow';
import {Icon} from './ui/Icon';

/**
 * Shown when no workspace is open after the first run, for example when the
 * app data was removed. The full setup is for the first launch only, so this
 * offers just the two ways back to a workspace.
 */
export function WorkspaceGate({onReady}: {onReady: () => void}) {
  const t = useT();
  const [name, setName] = useState('');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [logPath, setLogPath] = useState('');
  const titleRef = useRef<HTMLHeadingElement>(null);

  useEffect(() => {
    titleRef.current?.focus();
  }, []);

  async function run(action: () => Promise<unknown>) {
    setBusy(true);
    setError('');
    setLogPath('');
    try {
      await action();
      onReady();
    } catch (err) {
      setError(errorMessage(err));
      setLogPath(await LogFilePath().catch(() => ''));
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="lb-scrim">
      <section className="lb-dlg" role="dialog" aria-modal="true" aria-labelledby="workspace-gate-title">
        <div className="flex flex-col gap-2">
          <h2 className="lb-h2 outline-none" id="workspace-gate-title" tabIndex={-1} ref={titleRef}>
            {t('shell.gateTitle')}
          </h2>
          <p className="lb-lbl">{t('shell.gateBody')}</p>
        </div>
        <form
          className="lb-field"
          onSubmit={(event) => {
            event.preventDefault();
            void run(() => CreateDefaultWorkspace(name.trim() || defaultWorkspaceName()));
          }}
        >
          <label htmlFor="workspace-gate-name">{t('shell.workspaceName')}</label>
          <input
            className="lb-in"
            id="workspace-gate-name"
            type="text"
            placeholder={defaultWorkspaceName()}
            value={name}
            onChange={(event) => setName(event.target.value)}
          />
          <p className="lb-lbl">{t('shell.gateHint')}</p>
          {error ? (
            <div className="lb-alert" role="alert">
              <span>{error}</span>
              {logPath ? <span className="lb-lbl">{t('shell.logFile', {path: logPath})}</span> : null}
            </div>
          ) : null}
          <div className="lb-dlga mt-4">
            <button className="lb-btn p" type="submit" disabled={busy}>
              <Icon name="plus" small />
              {t('shell.createWorkspace')}
            </button>
            <button className="lb-btn" type="button" disabled={busy} onClick={() => void run(OpenDefaultWorkspace)}>
              <Icon name="folder" small />
              {t('shell.openWorkspace')}
            </button>
          </div>
        </form>
      </section>
    </div>
  );
}

function errorMessage(err: unknown): string {
  if (err instanceof Error && err.message.trim()) return err.message;
  if (typeof err === 'string' && err.trim()) return err;
  return translate('shell.workspaceActionFailed');
}
