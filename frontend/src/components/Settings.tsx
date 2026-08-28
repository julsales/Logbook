import {useEffect, useState} from 'react';
import {ListDownloadableModels, StartModelPull} from '../../wailsjs/go/main/App';
import {onWailsEvent} from '../lib/wailsEvents';
import {
  generalChatColumn,
  generalChatPage,
  installedModelList,
  installedModelRow,
  modelDownloadBox,
  modelDownloadFooter,
  modelDownloadGroup,
  modelDownloadOption,
  modelDownloadOptionActive,
  modelDownloadScroll,
  primaryButton,
  secondaryButton,
} from './classes';

type DownloadableModel = {
  id: string;
  installed: boolean;
  compatible: boolean;
  recommended: boolean;
  embed: boolean;
};

type PullPayload = {
  model?: string;
  status?: string;
  completed?: number;
  total?: number;
};

function normalizeModel(raw: unknown): DownloadableModel | null {
  if (!raw || typeof raw !== 'object') return null;
  const rec = raw as Record<string, unknown>;
  const id = String(rec.id ?? rec.ID ?? '');
  if (!id) return null;
  return {
    id,
    installed: Boolean(rec.installed ?? rec.Installed ?? false),
    compatible: Boolean(rec.compatible ?? rec.Compatible ?? false),
    recommended: Boolean(rec.recommended ?? rec.Recommended ?? false),
    embed: Boolean(rec.embed ?? rec.Embed ?? false),
  };
}

function fitLabel(model: DownloadableModel): string {
  if (model.embed) return 'Embeddings';
  if (model.recommended) return 'Recommended';
  if (model.compatible) return 'Fits this machine';
  return 'May not fit';
}

function groupForDownload(models: DownloadableModel[]) {
  const groups = [
    {label: 'Recommended', items: models.filter((model) => model.recommended && !model.embed)},
    {label: 'Fits this machine', items: models.filter((model) => model.compatible && !model.recommended && !model.embed)},
    {label: 'May not fit', items: models.filter((model) => !model.compatible && !model.embed)},
    {label: 'Embeddings', items: models.filter((model) => model.embed)},
  ];
  return groups.filter((group) => group.items.length > 0);
}

export function Settings({ollamaReady = false}: {ollamaReady?: boolean}) {
  const [models, setModels] = useState<DownloadableModel[]>([]);
  const [choice, setChoice] = useState('');
  const [pulling, setPulling] = useState('');
  const [progressText, setProgressText] = useState('');
  const [errorText, setErrorText] = useState('');

  async function load() {
    try {
      const raw = await ListDownloadableModels();
      setModels((raw ?? []).map(normalizeModel).filter((model): model is DownloadableModel => model !== null));
    } catch {
      setModels([]);
    }
  }

  useEffect(() => {
    void load();
  }, []);

  useEffect(() => {
    const unsubscribe = onWailsEvent<PullPayload>('model:pull', (payload) => {
      const model = String(payload?.model ?? '');
      const status = String(payload?.status ?? '');
      if (!model) return;
      if (status === 'done') {
        setPulling('');
        setProgressText('');
        void load();
        return;
      }
      if (status === 'error') {
        setPulling('');
        setProgressText('');
        setErrorText(`Could not download ${model}.`);
        return;
      }
      const completed = Number(payload?.completed ?? 0);
      const total = Number(payload?.total ?? 0);
      if (total > 0) {
        setProgressText(`${model}: ${Math.round((completed / total) * 100)}%`);
      } else if (status) {
        setProgressText(`${model}: ${status}`);
      }
    });
    return unsubscribe;
  }, []);

  const downloadable = models.filter((model) => !model.installed);
  const installed = models.filter((model) => model.installed);
  const selected = downloadable.some((model) => model.id === choice) ? choice : (downloadable[0]?.id ?? '');

  async function download() {
    if (!ollamaReady || pulling || !selected) return;
    setErrorText('');
    setPulling(selected);
    setProgressText(`Starting ${selected}…`);
    try {
      await StartModelPull(selected);
    } catch (err) {
      setPulling('');
      setProgressText('');
      setErrorText(err instanceof Error ? err.message : 'Could not start download.');
    }
  }

  return (
    <section className={generalChatPage} aria-label="Settings" data-testid="settings-page">
      <div className={generalChatColumn}>
        <div className="flex flex-col gap-1">
          <h1 className="m-0 text-[1.5rem] font-semibold text-[var(--text)]">Settings</h1>
          <p className="m-0 text-[0.8125rem] leading-snug text-[var(--text-secondary)]">
            Download official Ollama models for this machine. Choose the active chat model from the titlebar.
          </p>
        </div>

        <section className="flex flex-col gap-3" aria-labelledby="settings-local-ai">
          <div className="flex flex-col gap-1">
            <h2 className="m-0 text-[1.125rem] font-semibold text-[var(--text)]" id="settings-local-ai">
              Local AI
            </h2>
            <p className="m-0 text-[0.8125rem] leading-snug text-[var(--text-secondary)]" role="status">
              {ollamaReady ? 'Ollama is ready.' : 'Ollama is not ready. Notes, flashcards, and the rest of Logbook still work.'}
            </p>
          </div>

          {errorText ? <p className="m-0 text-[0.8125rem] text-[var(--danger)]" role="alert">{errorText}</p> : null}
          {progressText ? <p className="m-0 text-[0.8125rem] text-[var(--text-secondary)]">{progressText}</p> : null}

          {models.length === 0 ? (
            <p className="m-0 text-[0.8125rem] text-[var(--text-muted)]">No catalog models.</p>
          ) : downloadable.length === 0 ? (
            <p className="m-0 text-[0.8125rem] text-[var(--text-muted)]">All catalog models are downloaded.</p>
          ) : (
            <div className={modelDownloadBox}>
              <div
                className={modelDownloadScroll}
                role="listbox"
                aria-label="Available to download"
                aria-activedescendant={selected ? `download-option-${selected}` : undefined}
              >
                {groupForDownload(downloadable).map((group) => (
                  <div key={group.label}>
                    <p className={modelDownloadGroup}>{group.label}</p>
                    {group.items.map((model) => {
                      const active = model.id === selected;
                      return (
                        <button
                          className={`${modelDownloadOption} ${active ? modelDownloadOptionActive : ''}`}
                          type="button"
                          id={`download-option-${model.id}`}
                          role="option"
                          aria-selected={active}
                          key={model.id}
                          disabled={pulling !== ''}
                          onClick={() => setChoice(model.id)}
                        >
                          <span className="min-w-0 truncate">{model.id}</span>
                        </button>
                      );
                    })}
                  </div>
                ))}
              </div>
              <div className={modelDownloadFooter}>
                <button
                  className={ollamaReady ? primaryButton : secondaryButton}
                  type="button"
                  aria-label={`Download ${selected}`}
                  disabled={!ollamaReady || pulling !== ''}
                  onClick={() => { void download(); }}
                >
                  {pulling ? 'Downloading' : 'Download'}
                </button>
              </div>
            </div>
          )}

          <div className="flex flex-col gap-1">
            <h3 className="m-0 text-[0.8125rem] font-semibold text-[var(--text)]">Installed</h3>
            {installed.length === 0 ? (
              <p className="m-0 text-[0.8125rem] text-[var(--text-muted)]">No models downloaded yet.</p>
            ) : (
              <ul className={installedModelList} aria-label="Installed models">
                {installed.map((model) => (
                  <li className={installedModelRow} key={model.id}>
                    <span className="min-w-0 truncate font-semibold">{model.id}</span>
                    <span className="shrink-0 text-[0.6875rem] text-[var(--text-muted)]">{fitLabel(model)}</span>
                  </li>
                ))}
              </ul>
            )}
          </div>
        </section>
      </div>
    </section>
  );
}
