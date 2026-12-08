import {t as translate, useT} from '../i18n';
import {fitText, languageFitLabel, modelSummary} from '../lib/chatModel';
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
  return size ? translate('ai.aboutOnDisk', {size}) : '';
}

function groupForDownload(models: DownloadableModel[]) {
  const groups = [
    {label: translate('ai.groupAlsoFits'), items: models.filter((model) => model.compatible && !model.embed)},
    {label: translate('ai.groupMayNotFit'), items: models.filter((model) => !model.compatible && !model.embed)},
    {label: translate('ai.groupIndexing'), items: models.filter((model) => model.embed)},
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
  const t = useT();
  const busy = pulling === model.id;
  const unfit = !model.compatible && !model.embed;
  const awaitingConfirm = unfit && confirmId === model.id;
  const label = unfit ? t('ai.installModelUnfit', {model: model.id}) : t('ai.installModel', {model: model.id});
  const percent = busy && progress ? progress.percent : -1;
  const flag = busy ? (percent >= 0 ? `${percent}%` : progress?.status || t('ai.starting')) : '';
  return (
    <>
      <div className={modelRow} role="listitem">
        <span className={modelDownloadName}>
          <span className={modelDownloadID}>{model.id}</span>
          <span className={modelDownloadSummary}>{modelSummary(model.id, model.summary)}</span>
          {model.embed ? null : <span className={modelDownloadSummary}>{fitText(model)}</span>}
          {model.languageFit ? (
            <span className={modelDownloadSummary}>{languageFitLabel(model.languageFit)}</span>
          ) : null}
        </span>
        <span
          className={modelDownloadMeta}
          aria-label={t('ai.occupies', {model: model.id, size: formatDisk(model.weightGB)})}
        >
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
                aria-label={t('ai.stopDownloading', {model: model.id})}
                onClick={onCancelDownload}
              >
                {stopping ? t('ai.stopping') : t('ai.stop')}
              </button>
            </>
          ) : (
            <button
              className={primary ? modelDownloadButtonPrimary : modelDownloadButton}
              type="button"
              aria-label={label}
              disabled={pulling !== ''}
              title={pulling !== '' ? t('ai.anotherDownload') : label}
              onClick={() => {
                onDownload(model.id);
              }}
            >
              <DownloadIcon />
              {t('ai.install')}
            </button>
          )}
        </span>
      </div>
      {busy ? (
        <div className={modelProgressRow}>
          <div
            className={modelProgressTrack}
            role="progressbar"
            aria-label={t('ai.downloading', {model: model.id})}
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
          <span>{t('ai.confirmInstallText', {model: model.id})}</span>
          <span className="flex gap-2">
            <button
              className={settingsWarningButton}
              type="button"
              aria-label={t('ai.confirmInstall', {model: model.id})}
              onClick={() => {
                onDownload(model.id);
              }}
            >
              {t('ai.installAnyway')}
            </button>
            <button
              className={settingsInlineButton}
              type="button"
              aria-label={t('ai.cancelInstall', {model: model.id})}
              autoFocus
              onClick={onCancelConfirm}
            >
              {t('common.cancel')}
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
  const t = useT();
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
              {t('ai.tryAgain')}
            </button>
          ) : null}
          <button className={settingsInlineButton} type="button" onClick={clearError}>
            {t('ai.dismiss')}
          </button>
        </span>
      </div>
    );
  }

  return (
    <section aria-labelledby="settings-ai">
      <h2 className={settingsSectionTitle} id="settings-ai">
        {t('ai.sectionTitle')}
      </h2>
      <LanguageSettings />
      <ContextSettings />

      <div className={settingsCard}>
        <h3 className={settingsCardHeader}>{t('ai.activeModel')}</h3>
        <p className={settingHint}>{activeMissing ? t('ai.activeHintMissing') : t('ai.activeHint')}</p>
        <div className={modelRow}>
          <span className={modelDownloadName}>
            <span className="flex min-w-0 items-center gap-2">
              <span className={modelDownloadID}>{activeModel || t('ai.notSelected')}</span>
              {activeEntry ? (
                <span className={modelFitBadge}>
                  {activeEntry.recommended ? t('ai.bestForMachine') : t('ai.notBestForMachine')}
                </span>
              ) : null}
            </span>
            {activeModel && models.length > 0 ? (
              <span className={`${modelDownloadSummary} flex items-center gap-1.5`}>
                {activeMissing ? <span className={statusDotMissing} aria-hidden="true" /> : null}
                <span className="truncate">
                  {[
                    activeEntry ? modelSummary(activeEntry.id, activeEntry.summary) : undefined,
                    formatDisk(activeEntry?.weightGB ?? 0),
                    installed.some((model) => model.id === activeModel)
                      ? t('ai.onThisMachine')
                      : activeUnfit
                        ? t('ai.notOnMachineLarger')
                        : t('ai.notOnMachine'),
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
                  {activePercent >= 0 ? `${activePercent}%` : progress?.status || t('ai.starting')}
                </span>
                <button
                  className={settingsInlineButton}
                  type="button"
                  aria-label={t('ai.stopDownloading', {model: activeModel})}
                  onClick={() => {
                    void cancelDownload();
                  }}
                >
                  {stopRequested ? t('ai.stopping') : t('ai.stop')}
                </button>
              </>
            ) : activeMissing ? (
              <button
                className={modelDownloadButtonPrimary}
                type="button"
                ref={downloadRef}
                aria-label={t('ai.downloadForChat', {model: activeModel})}
                disabled={pulling !== ''}
                onClick={() => {
                  void download(activeModel);
                }}
              >
                <DownloadIcon />
                {t('ai.download')}
              </button>
            ) : null}
          </span>
        </div>
        {activeEntry?.languageFit ? (
          <p className={settingHint} role={activeEntry.languageSupported ? undefined : 'status'}>
            {languageFitLabel(activeEntry.languageFit)}
            {!activeEntry.languageSupported ? t('ai.languageUnsupported') : ''}
          </p>
        ) : null}
        {errorText && failedId === activeModel ? <PullAlert /> : null}
        {activePulling ? (
          <div className={modelProgressRow}>
            <div
              className={modelProgressTrack}
              role="progressbar"
              aria-label={t('ai.downloading', {model: activeModel})}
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
            <span>{t('ai.confirmDownloadText', {model: activeModel})}</span>
            <span className="flex gap-2">
              <button
                className={settingsWarningButton}
                type="button"
                aria-label={t('ai.confirmDownload', {model: activeModel})}
                onClick={() => {
                  void download(activeModel, true);
                }}
              >
                {t('ai.downloadAnyway')}
              </button>
              <button
                className={settingsInlineButton}
                type="button"
                aria-label={t('ai.cancelDownload', {model: activeModel})}
                autoFocus
                onClick={() => setConfirmId('')}
              >
                {t('common.cancel')}
              </button>
            </span>
          </div>
        ) : null}
        <div className={backendRow}>
          <span className={ollamaReady ? statusDotOnline : statusDotStandby} aria-hidden="true" />
          <span className={settingDesc}>{ollamaReady ? t('ai.localRunning') : t('ai.localStandby')}</span>
        </div>
      </div>

      <div className={settingsCard}>
        <h3 className={libraryEmpty ? settingsCardHeaderQuiet : settingsCardHeader}>{t('ai.models')}</h3>
        <p className={settingHint}>{activeMissing ? t('ai.modelsHintMissing') : t('ai.modelsHint')}</p>
        {pulling ? (
          <p className={settingHint} role="status">
            {t('ai.downloadingOthers', {model: pulling})}
          </p>
        ) : null}
        {errorText && failedId !== activeModel ? <PullAlert /> : null}
        {catalogError ? (
          <div className={settingsAlert} role="alert">
            <span>{t('ai.catalogFailed')}</span>
            <button
              className={settingsInlineButton}
              type="button"
              onClick={() => {
                void loadModels();
              }}
            >
              {t('ai.tryAgain')}
            </button>
          </div>
        ) : !catalogLoaded ? (
          <Loading label={t('ai.loadingModels')} className="px-2 pb-4">
            <SkeletonRows rows={3} detail />
          </Loading>
        ) : models.length === 0 ? (
          <p className={`${settingDesc} px-4 pb-4`}>{t('ai.noCatalogModels')}</p>
        ) : (
          <>
            {installed.length > 0 ? (
              <ModelGroup label={t('ai.onThisMachine')}>
                <div className={installedModelList} role="list" aria-label={t('ai.installedModels')}>
                  {installed.map((model) => (
                    <Fragment key={model.id}>
                      <div className={modelRow} role="listitem">
                        <span className={modelDownloadName}>
                          <span className={modelDownloadID}>{model.id}</span>
                          <span className={modelDownloadSummary}>{modelSummary(model.id, model.summary)}</span>
                          {model.embed ? null : <span className={modelDownloadSummary}>{fitText(model)}</span>}
                          {model.languageFit ? (
                            <span className={modelDownloadSummary}>{languageFitLabel(model.languageFit)}</span>
                          ) : null}
                        </span>
                        <span
                          className={modelDownloadMeta}
                          aria-label={t('ai.occupies', {model: model.id, size: formatDisk(model.weightGB)})}
                        >
                          {formatDisk(model.weightGB)}
                        </span>
                        <span className={modelDownloadFlag}>
                          {!model.embed && model.id === activeModel ? t('ai.active') : ''}
                        </span>
                        <span className={modelRowAction}>
                          <button
                            className={settingsInlineButton}
                            type="button"
                            aria-label={t('ai.removeModel', {model: model.id})}
                            onClick={() => setRemoveId(model.id)}
                          >
                            {t('ai.remove')}
                          </button>
                        </span>
                      </div>
                      {removeId === model.id ? (
                        <div className={modelConfirmStrip}>
                          <span>
                            {t('ai.removeConfirm', {model: model.id, size: formatSize(model.weightGB)})}
                            {model.id === activeModel ? t('ai.removeActiveWarning') : ''}
                          </span>
                          <span className="flex gap-2">
                            <button
                              className={settingsDangerButton}
                              type="button"
                              aria-label={t('ai.confirmRemove', {model: model.id})}
                              onClick={() => {
                                void remove(model.id);
                              }}
                            >
                              {t('ai.remove')}
                            </button>
                            <button
                              className={settingsInlineButton}
                              type="button"
                              aria-label={t('ai.keepModel', {model: model.id})}
                              autoFocus
                              onClick={() => setRemoveId('')}
                            >
                              {t('ai.keep')}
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
              <ModelGroup label={t('ai.bestForMachine')}>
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
                {t('ai.everyModelDownloaded')}
              </p>
            ) : null}
            {extra.length > 0 ? (
              <>
                <div
                  className={modelListScroll}
                  id="more-models"
                  role="region"
                  aria-label={t('ai.moreModels')}
                  tabIndex={moreOpen ? -1 : undefined}
                  ref={moreRef}
                  hidden={!moreOpen}
                >
                  {activeMissing ? (
                    <p
                      className={`${settingDesc} sticky top-0 z-30 m-0 flex items-center gap-1.5 border-b border-[var(--border)] bg-[var(--surface)] px-4 py-2`}
                    >
                      <span className={statusDotMissing} aria-hidden="true" />
                      {t('ai.chatStillNeeds', {model: activeModel})}
                    </p>
                  ) : null}
                  {extra.length > 6 ? (
                    <div className={`${modelFilterRow} sticky top-0 z-20 bg-[var(--surface)]`}>
                      <input
                        className={modelFilterInput}
                        type="search"
                        value={filter}
                        aria-label={t('ai.filterModels')}
                        placeholder={t('ai.filterModelsPlaceholder')}
                        onChange={(event) => setFilter(event.target.value)}
                      />
                    </div>
                  ) : null}
                  {matchedExtra.length === 0 ? (
                    <p className={`${settingDesc} px-4 py-4`}>{t('ai.noModelsMatch')}</p>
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
                  {moreOpen
                    ? t('ai.hideOtherModels', {count: extra.length})
                    : t('ai.showOtherModels', {count: extra.length})}
                </button>
              </>
            ) : null}
          </>
        )}
      </div>

      <MLModelsCard />

      <div className={settingsCard}>
        <h3 className={prepromptOpen ? settingsCardHeader : settingsCardHeaderQuiet}>{t('ai.prepromptTitle')}</h3>
        <p className={settingHint}>{t('ai.prepromptHint')}</p>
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
              aria-label={t('ai.prepromptLabel')}
              placeholder={t('ai.prepromptPlaceholder')}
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
                  {t('ai.prepromptLong')}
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
                  {prepromptSaved ? t('ai.saved') : t('ai.saveWithShortcut', {shortcut: saveShortcut})}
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
                  {t('ai.revert')}
                </button>
              ) : null}
              {savedPreprompt.trim() === '' && preprompt.trim() === '' ? (
                <button className={settingsActionButton} type="button" onClick={() => setPrepromptOpened(false)}>
                  {t('ai.notNow')}
                </button>
              ) : null}
            </div>
          </div>
        ) : (
          <div className={settingRow}>
            <span className={settingDesc}>{t('ai.prepromptDefault')}</span>
            <button className={settingsActionButton} type="button" onClick={() => setPrepromptOpened(true)}>
              {t('ai.addPreprompt')}
            </button>
          </div>
        )}
      </div>
    </section>
  );
}
