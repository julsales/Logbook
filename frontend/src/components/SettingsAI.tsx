import {fitText} from '../lib/chatModel';
import {Fragment, useEffect, useRef, type ReactNode} from 'react';
import {
  backendRow,
  installedModelList,
  modelConfirmStrip,
  modelDownloadButton,
  modelDownloadButtonPrimary,
  modelDownloadFlag,
  modelDownloadID,
  modelDownloadMeta,
  modelDownloadName,
  modelDownloadSummary,
  modelFitBadge,
  modelFilterInput,
  modelFilterRow,
  modelGroupLabel,
  modelListMoreButton,
  modelListMoreButtonQuiet,
  modelListScroll,
  modelProgressFill,
  modelProgressRow,
  modelProgressTrack,
  modelRow,
  modelRowAction,
  settingDesc,
  settingHint,
  settingRow,
  settingRowVertical,
  settingTextarea,
  settingsActionButton,
  settingsAlert,
  settingsCard,
  settingsCardHeader,
  settingsCardHeaderQuiet,
  settingsDangerButton,
  settingsInlineButton,
  settingsSectionTitle,
  settingsWarningButton,
  statusDotMissing,
  statusDotOnline,
  statusDotStandby,
} from './classes';
import type {DownloadableModel, PullProgress} from './useModelLibrary';
import {useModelLibrary} from './useModelLibrary';
import {Loading, SkeletonRows} from './ui/Skeleton';
import {LanguageSettings} from './LanguageSettings';
import {ContextSettings} from './ContextSettings';
import {DownloadIcon} from './DownloadIcon';
import {MLModelsCard} from '../ml/MLModelsCard';

const saveShortcut =
  typeof navigator !== 'undefined' && /Mac|iPhone|iPad/.test(navigator.platform) ? 'Cmd+S' : 'Ctrl+S';

function formatSize(gb: number): string {
  if (!Number.isFinite(gb) || gb <= 0) return '';
  if (gb < 1) return `${Math.round(gb * 1024)} MB`;
  return `${gb.toFixed(1)} GB`;
}

function formatDisk(gb: number): string {
  const size = formatSize(gb);
  return size ? `about ${size} on disk` : '';
}

function groupForDownload(models: DownloadableModel[]) {
  const groups = [
    {label: 'Also fits this machine', items: models.filter((model) => model.compatible && !model.embed)},
    {label: 'May not fit', items: models.filter((model) => !model.compatible && !model.embed)},
    {label: 'Note indexing', items: models.filter((model) => model.embed)},
  ];
  return groups.filter((group) => group.items.length > 0);
}

function ModelGroup({label, children, sticky = false}: {label: string; children: ReactNode; sticky?: boolean}) {
  return (
    <div>
      <p className={sticky ? `${modelGroupLabel} sticky top-0 z-10` : modelGroupLabel}>{label}</p>
      <div className="flex flex-col" role="list" aria-label={label}>
        {children}
      </div>
    </div>
  );
}

function CatalogDownloadRow({
  model,
  pulling,
  progress,
  confirmId,
  onDownload,
  onCancelConfirm,
  onCancelDownload,
  primary,
  stopping,
}: {
  model: DownloadableModel;
  pulling: string;
  progress: PullProgress | null;
  confirmId: string;
  onDownload: (id: string) => void;
  onCancelConfirm: () => void;
  onCancelDownload: () => void;
  primary: boolean;
  stopping: boolean;
}) {
  const busy = pulling === model.id;
  const unfit = !model.compatible && !model.embed;
  const awaitingConfirm = unfit && confirmId === model.id;
  const label = unfit ? `Install ${model.id} (may not fit this machine)` : `Install ${model.id}`;
  const percent = busy && progress ? progress.percent : -1;
  const flag = busy ? (percent >= 0 ? `${percent}%` : progress?.status || 'Starting…') : '';
  return (
    <>
      <div className={modelRow} role="listitem">
        <span className={modelDownloadName}>
          <span className={modelDownloadID}>{model.id}</span>
          <span className={modelDownloadSummary}>{model.summary}</span>
          {model.embed ? null : <span className={modelDownloadSummary}>{fitText(model)}</span>}
          {model.languageFit ? <span className={modelDownloadSummary}>{model.languageFit}</span> : null}
        </span>
        <span className={modelDownloadMeta} aria-label={`${model.id} occupies ${formatDisk(model.weightGB)}`}>
          {formatDisk(model.weightGB)}
        </span>
        <span className={modelRowAction}>
          {busy ? (
            <>
              <span className="text-[0.8125rem] tabular-nums text-[var(--text-secondary)]" aria-live="polite">
                {flag}
              </span>
              <button
                className={settingsInlineButton}
                type="button"
                aria-label={`Stop downloading ${model.id}`}
                onClick={onCancelDownload}
              >
                {stopping ? 'Stopping…' : 'Stop'}
              </button>
            </>
          ) : (
            <button
              className={primary ? modelDownloadButtonPrimary : modelDownloadButton}
              type="button"
              aria-label={label}
              disabled={pulling !== ''}
              title={pulling !== '' ? 'Another download is running' : label}
              onClick={() => {
                onDownload(model.id);
              }}
            >
              <DownloadIcon />
              Install
            </button>
          )}
        </span>
      </div>
      {busy ? (
        <div className={modelProgressRow}>
          <div
            className={modelProgressTrack}
            role="progressbar"
            aria-label={`Downloading ${model.id}`}
            aria-valuemin={0}
            aria-valuemax={100}
            aria-valuenow={percent >= 0 ? percent : undefined}
          >
            <div
              className={percent >= 0 ? modelProgressFill : `${modelProgressFill} progress-indeterminate`}
              style={percent >= 0 ? {width: `${percent}%`} : undefined}
            />
          </div>
        </div>
      ) : null}
      {awaitingConfirm ? (
        <div className={modelConfirmStrip}>
          <span>
            {model.id} is larger than this machine comfortably runs. Installing is allowed; it takes the disk space
            either way and does not change what chat uses.
          </span>
          <span className="flex gap-2">
            <button
              className={settingsWarningButton}
              type="button"
              aria-label={`Confirm install ${model.id}`}
              onClick={() => {
                onDownload(model.id);
              }}
            >
              Install anyway
            </button>
            <button
              className={settingsInlineButton}
              type="button"
              aria-label={`Cancel install ${model.id}`}
              autoFocus
              onClick={onCancelConfirm}
            >
              Cancel
            </button>
          </span>
        </div>
      ) : null}
    </>
  );
}

function ChevronIcon({open}: {open: boolean}) {
  return (
    <svg
      aria-hidden="true"
      className={`h-3.5 w-3.5 shrink-0 transition-transform ${open ? 'rotate-180' : ''}`}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.8"
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      <path d="m6 9 6 6 6-6" />
    </svg>
  );
}

type SettingsAIProps = {
  ollamaReady?: boolean;
  installFocusToken?: number;
};

export function SettingsAI({ollamaReady = false, installFocusToken = 0}: SettingsAIProps) {
  const moreRef = useRef<HTMLDivElement>(null);
  const {
    models,
    activeModel,
    moreOpen,
    setMoreOpen,
    filter,
    setFilter,
    catalogError,
    confirmId,
    setConfirmId,
    pulling,
    stopRequested,
    removeId,
    setRemoveId,
    progress,
    errorText,
    failedId,
    prepromptError,
    preprompt,
    setPreprompt,
    savedPreprompt,
    prepromptSaved,
    setPrepromptSaved,
    prepromptOpened,
    setPrepromptOpened,
    downloadRef,
    loadModels,
    download,
    cancelDownload,
    remove,
    savePreprompt,
    clearError,
    installed,
    activeEntry,
    activeMissing,
    activeUnfit,
    activePulling,
    activePercent,
    prepromptLong,
    prepromptOpen,
    recommended,
    extra,
    libraryEmpty,
    matchedExtra,
    downloadable,
    catalogLoaded,
  } = useModelLibrary(true);

  useEffect(() => {
    if (installFocusToken <= 0) return;
    window.setTimeout(() => downloadRef.current?.focus(), 0);
  }, [installFocusToken, downloadRef]);

  function PullAlert() {
    return (
      <div className={settingsAlert} role="alert">
        <span>{errorText}</span>
        <span className="flex gap-2">
          {failedId ? (
            <button
              className={settingsInlineButton}
              type="button"
              onClick={() => {
                void download(failedId, true);
              }}
            >
              Try again
            </button>
          ) : null}
          <button className={settingsInlineButton} type="button" onClick={clearError}>
            Dismiss
          </button>
        </span>
      </div>
    );
  }

  return (
    <section aria-labelledby="settings-ai">
      <h2 className={settingsSectionTitle} id="settings-ai">
        AI and Chat
      </h2>
      <LanguageSettings />
      <ContextSettings />

      <div className={settingsCard}>
        <h3 className={settingsCardHeader}>Active Model</h3>
        <p className={settingHint}>
          {activeMissing
            ? 'The local AI behind chat and summaries. Download it to start chat.'
            : 'The local AI behind chat and summaries. Change which one from the model name at the top right of the window.'}
        </p>
        <div className={modelRow}>
          <span className={modelDownloadName}>
            <span className="flex min-w-0 items-center gap-2">
              <span className={modelDownloadID}>{activeModel || 'Not selected'}</span>
              {activeEntry ? (
                <span className={modelFitBadge}>
                  {activeEntry.recommended ? 'Best for this machine' : 'Not the best for this machine'}
                </span>
              ) : null}
            </span>
            {activeModel && models.length > 0 ? (
              <span className={`${modelDownloadSummary} flex items-center gap-1.5`}>
                {activeMissing ? <span className={statusDotMissing} aria-hidden="true" /> : null}
                <span className="truncate">
                  {[
                    activeEntry?.summary,
                    formatDisk(activeEntry?.weightGB ?? 0),
                    installed.some((model) => model.id === activeModel)
                      ? 'On this machine'
                      : activeUnfit
                        ? 'Not on this machine yet, and larger than it fits'
                        : 'Not on this machine yet',
                  ]
                    .filter(Boolean)
                    .join(' · ')}
                </span>
              </span>
            ) : null}
          </span>
          <span className={modelRowAction}>
            {activePulling ? (
              <>
                <span className="text-[0.8125rem] tabular-nums text-[var(--text-secondary)]" aria-live="polite">
                  {activePercent >= 0 ? `${activePercent}%` : progress?.status || 'Starting…'}
                </span>
                <button
                  className={settingsInlineButton}
                  type="button"
                  aria-label={`Stop downloading ${activeModel}`}
                  onClick={() => {
                    void cancelDownload();
                  }}
                >
                  {stopRequested ? 'Stopping…' : 'Stop'}
                </button>
              </>
            ) : activeMissing ? (
              <button
                className={modelDownloadButtonPrimary}
                type="button"
                ref={downloadRef}
                aria-label={`Download ${activeModel} for chat`}
                disabled={pulling !== ''}
                onClick={() => {
                  void download(activeModel);
                }}
              >
                <DownloadIcon />
                Download
              </button>
            ) : null}
          </span>
        </div>
        {activeEntry?.languageFit ? (
          <p className={settingHint} role={activeEntry.languageSupported ? undefined : 'status'}>
            {activeEntry.languageFit}
            {!activeEntry.languageSupported ? '. Consider a model with documented support for this language.' : ''}
          </p>
        ) : null}
        {errorText && failedId === activeModel ? <PullAlert /> : null}
        {activePulling ? (
          <div className={modelProgressRow}>
            <div
              className={modelProgressTrack}
              role="progressbar"
              aria-label={`Downloading ${activeModel}`}
              aria-valuemin={0}
              aria-valuemax={100}
              aria-valuenow={activePercent >= 0 ? activePercent : undefined}
            >
              <div
                className={activePercent >= 0 ? modelProgressFill : `${modelProgressFill} progress-indeterminate`}
                style={activePercent >= 0 ? {width: `${activePercent}%`} : undefined}
              />
            </div>
          </div>
        ) : null}
        {activeMissing && confirmId === activeModel ? (
          <div className={modelConfirmStrip}>
            <span>
              {activeModel} is larger than this machine comfortably runs. Downloading is allowed, but chat may be slow.
            </span>
            <span className="flex gap-2">
              <button
                className={settingsWarningButton}
                type="button"
                aria-label={`Confirm download ${activeModel}`}
                onClick={() => {
                  void download(activeModel, true);
                }}
              >
                Download anyway
              </button>
              <button
                className={settingsInlineButton}
                type="button"
                aria-label={`Cancel download ${activeModel}`}
                autoFocus
                onClick={() => setConfirmId('')}
              >
                Cancel
              </button>
            </span>
          </div>
        ) : null}
        <div className={backendRow}>
          <span className={ollamaReady ? statusDotOnline : statusDotStandby} aria-hidden="true" />
          <span className={settingDesc}>
            {ollamaReady
              ? 'Local AI is running on this machine. Nothing leaves it.'
              : 'Local AI is on standby. The first download installs the engine, then the model.'}
          </span>
        </div>
      </div>

      <div className={settingsCard}>
        <h3 className={libraryEmpty ? settingsCardHeaderQuiet : settingsCardHeader}>Models</h3>
        <p className={settingHint}>
          {activeMissing
            ? 'Extra models you can keep on this machine. They do not start chat.'
            : 'Bigger models answer better, smaller ones run faster. Installing keeps a model here without changing what chat uses.'}
        </p>
        {pulling ? (
          <p className={settingHint} role="status">
            Downloading {pulling}. Other installs wait their turn.
          </p>
        ) : null}
        {errorText && failedId !== activeModel ? <PullAlert /> : null}
        {catalogError ? (
          <div className={settingsAlert} role="alert">
            <span>Could not load the model catalog.</span>
            <button
              className={settingsInlineButton}
              type="button"
              onClick={() => {
                void loadModels();
              }}
            >
              Try again
            </button>
          </div>
        ) : !catalogLoaded ? (
          <Loading label="Loading models…" className="px-2 pb-4">
            <SkeletonRows rows={3} detail />
          </Loading>
        ) : models.length === 0 ? (
          <p className={`${settingDesc} px-4 pb-4`}>No catalog models.</p>
        ) : (
          <>
            {installed.length > 0 ? (
              <ModelGroup label="On this machine">
                <div className={installedModelList} role="list" aria-label="Installed models">
                  {installed.map((model) => (
                    <Fragment key={model.id}>
                      <div className={modelRow} role="listitem">
                        <span className={modelDownloadName}>
                          <span className={modelDownloadID}>{model.id}</span>
                          <span className={modelDownloadSummary}>{model.summary}</span>
                          {model.embed ? null : <span className={modelDownloadSummary}>{fitText(model)}</span>}
                          {model.languageFit ? <span className={modelDownloadSummary}>{model.languageFit}</span> : null}
                        </span>
                        <span
                          className={modelDownloadMeta}
                          aria-label={`${model.id} occupies ${formatDisk(model.weightGB)}`}
                        >
                          {formatDisk(model.weightGB)}
                        </span>
                        <span className={modelDownloadFlag}>
                          {!model.embed && model.id === activeModel ? 'Active' : ''}
                        </span>
                        <span className={modelRowAction}>
                          <button
                            className={settingsInlineButton}
                            type="button"
                            aria-label={`Remove ${model.id}`}
                            onClick={() => setRemoveId(model.id)}
                          >
                            Remove
                          </button>
                        </span>
                      </div>
                      {removeId === model.id ? (
                        <div className={modelConfirmStrip}>
                          <span>
                            Remove {model.id} and free about {formatSize(model.weightGB)} on this machine?
                            {model.id === activeModel
                              ? ' Chat will stop answering until a model is downloaded again.'
                              : ''}
                          </span>
                          <span className="flex gap-2">
                            <button
                              className={settingsDangerButton}
                              type="button"
                              aria-label={`Confirm removing ${model.id}`}
                              onClick={() => {
                                void remove(model.id);
                              }}
                            >
                              Remove
                            </button>
                            <button
                              className={settingsInlineButton}
                              type="button"
                              aria-label={`Keep ${model.id}`}
                              autoFocus
                              onClick={() => setRemoveId('')}
                            >
                              Keep
                            </button>
                          </span>
                        </div>
                      ) : null}
                    </Fragment>
                  ))}
                </div>
              </ModelGroup>
            ) : null}
            {recommended.length > 0 ? (
              <ModelGroup label="Best for this machine">
                {recommended.map((model) => (
                  <CatalogDownloadRow
                    key={model.id}
                    model={model}
                    pulling={pulling}
                    progress={progress}
                    confirmId={confirmId}
                    onDownload={(id) => {
                      void download(id);
                    }}
                    onCancelConfirm={() => setConfirmId('')}
                    onCancelDownload={() => {
                      void cancelDownload();
                    }}
                    stopping={stopRequested}
                    primary={false}
                  />
                ))}
              </ModelGroup>
            ) : null}
            {downloadable.length === 0 ? (
              <p className={`${settingDesc} border-t border-[var(--border)] px-4 py-4`}>
                Every catalog model is already downloaded.
              </p>
            ) : null}
            {extra.length > 0 ? (
              <>
                <div
                  className={modelListScroll}
                  id="more-models"
                  role="region"
                  aria-label="More models"
                  tabIndex={moreOpen ? -1 : undefined}
                  ref={moreRef}
                  hidden={!moreOpen}
                >
                  {activeMissing ? (
                    <p
                      className={`${settingDesc} sticky top-0 z-30 m-0 flex items-center gap-1.5 border-b border-[var(--border)] bg-[var(--surface)] px-4 py-2`}
                    >
                      <span className={statusDotMissing} aria-hidden="true" />
                      {`Chat still needs ${activeModel}. These stay on the machine only.`}
                    </p>
                  ) : null}
                  {extra.length > 6 ? (
                    <div className={`${modelFilterRow} sticky top-0 z-20 bg-[var(--surface)]`}>
                      <input
                        className={modelFilterInput}
                        type="search"
                        value={filter}
                        aria-label="Filter other models"
                        placeholder="Filter other models, for example qwen or llama"
                        onChange={(event) => setFilter(event.target.value)}
                      />
                    </div>
                  ) : null}
                  {matchedExtra.length === 0 ? (
                    <p className={`${settingDesc} px-4 py-4`}>No models match that filter.</p>
                  ) : (
                    groupForDownload(matchedExtra).map((group) => (
                      <ModelGroup key={group.label} label={group.label} sticky>
                        {group.items.map((model) => (
                          <CatalogDownloadRow
                            key={model.id}
                            model={model}
                            pulling={pulling}
                            progress={progress}
                            confirmId={confirmId}
                            onDownload={(id) => {
                              void download(id);
                            }}
                            onCancelConfirm={() => setConfirmId('')}
                            onCancelDownload={() => {
                              void cancelDownload();
                            }}
                            stopping={stopRequested}
                            primary={false}
                          />
                        ))}
                      </ModelGroup>
                    ))
                  )}
                </div>
                <button
                  className={libraryEmpty && activeMissing ? modelListMoreButtonQuiet : modelListMoreButton}
                  type="button"
                  aria-expanded={moreOpen}
                  aria-controls="more-models"
                  onClick={() => {
                    setMoreOpen((open) => {
                      if (!open) window.setTimeout(() => moreRef.current?.focus(), 0);
                      return !open;
                    });
                  }}
                >
                  <ChevronIcon open={moreOpen} />
                  {moreOpen ? `Hide other models (${extra.length})` : `More models (${extra.length})`}
                </button>
              </>
            ) : null}
          </>
        )}
      </div>

      <MLModelsCard />

      <div className={settingsCard}>
        <h3 className={prepromptOpen ? settingsCardHeader : settingsCardHeaderQuiet}>Chat Pre-Prompt</h3>
        <p className={settingHint}>
          A standing instruction for how chat should answer. Applies to chat only, not to summaries, flashcards, or
          quizzes.
        </p>
        {prepromptError ? (
          <p className={settingsAlert} role="alert">
            {prepromptError}
          </p>
        ) : null}
        {prepromptOpen ? (
          <div className={settingRowVertical}>
            <textarea
              className={settingTextarea}
              value={preprompt}
              aria-label="Chat pre-prompt"
              placeholder="How chat should sound on this desk"
              onChange={(event) => {
                setPreprompt(event.target.value);
                setPrepromptSaved(false);
              }}
              onKeyDown={(event) => {
                if (event.key === 's' && (event.metaKey || event.ctrlKey)) {
                  event.preventDefault();
                  void savePreprompt();
                }
              }}
            />
            <div className="flex flex-wrap items-center gap-2">
              {prepromptLong ? (
                <span className={`${settingDesc} flex-1`} role="status">
                  Long pre-prompts crowd out the note on small models. Under 300 words keeps room to answer.
                </span>
              ) : (
                <span className="flex-1" />
              )}
              {preprompt !== savedPreprompt || prepromptSaved ? (
                <button
                  className={settingsActionButton}
                  type="button"
                  aria-live="polite"
                  title={saveShortcut}
                  onClick={() => {
                    void savePreprompt();
                  }}
                >
                  {prepromptSaved ? 'Saved' : `Save (${saveShortcut})`}
                </button>
              ) : null}
              {preprompt !== savedPreprompt ? (
                <button
                  className={settingsActionButton}
                  type="button"
                  onClick={() => {
                    setPreprompt(savedPreprompt);
                    setPrepromptSaved(false);
                  }}
                >
                  Revert
                </button>
              ) : null}
              {savedPreprompt.trim() === '' && preprompt.trim() === '' ? (
                <button className={settingsActionButton} type="button" onClick={() => setPrepromptOpened(false)}>
                  Not now
                </button>
              ) : null}
            </div>
          </div>
        ) : (
          <div className={settingRow}>
            <span className={settingDesc}>Chat answers in its own voice until you set one.</span>
            <button className={settingsActionButton} type="button" onClick={() => setPrepromptOpened(true)}>
              Add a pre-prompt
            </button>
          </div>
        )}
      </div>
    </section>
  );
}
