import {useEffect, useRef, useState} from 'react';
import {
  CancelModelPull,
  GetChatPreprompt,
  ListDownloadableModels,
  RemoveModel,
  SelectedChatModel,
  SetChatPreprompt,
  StartModelPull,
} from '../../wailsjs/go/main/App';
import {AI_LANGUAGE_EVENT, CHAT_MODEL_EVENT} from '../lib/chatModel';
import {t} from '../i18n';
import {onWailsEvent} from '../lib/wailsEvents';

export type DownloadableModel = {
  id: string;
  installed: boolean;
  compatible: boolean;
  recommended: boolean;
  embed: boolean;
  weightGB: number;
  summary: string;
  languageFit?: string;
  languageSupported?: boolean;
  /** Memory the model takes once loaded, and what this machine can give it. */
  needsGB?: number;
  budgetGB?: number;
  budgetSource?: 'gpu' | 'ram';
};

type PullPayload = {
  model?: string;
  status?: string;
  completed?: number;
  total?: number;
  message?: string;
  next?: string;
};

export type PullProgress = {
  model: string;
  percent: number;
  status: string;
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
    weightGB: Number(rec.weightGB ?? rec.WeightGB ?? 0),
    summary: String(rec.summary ?? rec.Summary ?? ''),
    languageFit: String(rec.languageFit ?? ''),
    languageSupported: Boolean(rec.languageSupported),
    needsGB: Number(rec.needsGB ?? rec.NeedsGB ?? 0),
    budgetGB: Number(rec.budgetGB ?? rec.BudgetGB ?? 0),
    budgetSource: String(rec.budgetSource ?? rec.BudgetSource ?? '') === 'gpu' ? 'gpu' : 'ram',
  };
}

function safeCall<T>(fn: unknown, fallback: T): Promise<T> {
  if (typeof fn !== 'function') return Promise.resolve(fallback);
  try {
    return Promise.resolve((fn as () => T | Promise<T>)()).catch(() => fallback);
  } catch {
    return Promise.resolve(fallback);
  }
}

export function useModelLibrary(active: boolean) {
  const [models, setModels] = useState<DownloadableModel[]>([]);
  const [activeModel, setActiveModel] = useState('');
  const [moreOpen, setMoreOpen] = useState(false);
  const [filter, setFilter] = useState('');
  const [catalogError, setCatalogError] = useState(false);
  /** False until the catalog answered once, so the list can show it is loading. */
  const [catalogLoaded, setCatalogLoaded] = useState(false);
  const [confirmId, setConfirmId] = useState('');
  const [pulling, setPulling] = useState('');
  const [pullJob, setPullJob] = useState('');
  const [stopRequested, setStopRequested] = useState(false);
  const stopRequestedRef = useRef(false);
  const downloadRef = useRef<HTMLButtonElement>(null);
  const loadEpochRef = useRef(0);

  const [removeId, setRemoveId] = useState('');
  const [progress, setProgress] = useState<PullProgress | null>(null);
  const [errorText, setErrorText] = useState('');
  const [failedId, setFailedId] = useState('');
  const [prepromptError, setPrepromptError] = useState('');
  const [preprompt, setPreprompt] = useState('');
  const [savedPreprompt, setSavedPreprompt] = useState('');
  const [prepromptSaved, setPrepromptSaved] = useState(false);
  const [prepromptOpened, setPrepromptOpened] = useState(false);

  async function loadModels() {
    const epoch = ++loadEpochRef.current;
    if (typeof ListDownloadableModels !== 'function') {
      setCatalogError(true);
      setModels([]);
    } else {
      try {
        const raw = await ListDownloadableModels();
        if (epoch !== loadEpochRef.current) return;
        const next = (raw ?? []).map(normalizeModel).filter((model): model is DownloadableModel => model !== null);
        setModels(next);
        setCatalogError(false);
      } catch {
        if (epoch !== loadEpochRef.current) return;
        setModels([]);
        setCatalogError(true);
      }
    }
    setCatalogLoaded(true);
    try {
      const selected = String((await safeCall(SelectedChatModel, '')) ?? '');
      if (epoch !== loadEpochRef.current) return;
      setActiveModel(selected);
    } catch {
      if (epoch !== loadEpochRef.current) return;
      setActiveModel('');
    }
  }

  useEffect(() => {
    if (!active) return;
    void loadModels();
    const reload = () => {
      void loadModels();
    };
    window.addEventListener(AI_LANGUAGE_EVENT, reload);
    void safeCall(GetChatPreprompt, '').then((value) => {
      setPreprompt(value);
      setSavedPreprompt(value);
    });
    return () => {
      loadEpochRef.current++;
      window.removeEventListener(AI_LANGUAGE_EVENT, reload);
    };
  }, [active]);

  useEffect(() => {
    function onChatModelChange(event: Event) {
      const id = String((event as CustomEvent<string>).detail ?? '');
      if (id) setActiveModel(id);
    }
    window.addEventListener(CHAT_MODEL_EVENT, onChatModelChange);
    return () => window.removeEventListener(CHAT_MODEL_EVENT, onChatModelChange);
  }, []);

  useEffect(() => {
    stopRequestedRef.current = stopRequested;
  }, [stopRequested]);

  useEffect(() => {
    if (!prepromptSaved) return;
    const timer = window.setTimeout(() => setPrepromptSaved(false), 2000);
    return () => window.clearTimeout(timer);
  }, [prepromptSaved]);

  useEffect(() => {
    if (!confirmId && !removeId) return;
    function onKeyDown(event: KeyboardEvent) {
      if (event.key !== 'Escape') return;
      setConfirmId('');
      setRemoveId('');
    }
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [confirmId, removeId]);

  useEffect(() => {
    const unsubscribe = onWailsEvent<PullPayload>('model:pull', (payload) => {
      const model = String(payload?.model ?? '');
      const status = String(payload?.status ?? '');
      if (!model) return;
      const next = String(payload?.next ?? '');
      if (status === 'done' && next) {
        // The same job goes on with the embedding model; keep it cancelable.
        // Its row lives under More models, so show it with its progress and Stop.
        setMoreOpen(true);
        setFilter('');
        setPulling(next);
        setProgress({model: next, percent: -1, status: t('ai.starting')});
        void loadModels();
        return;
      }
      if (status === 'done' || status === 'canceled') {
        setPulling('');
        setPullJob('');
        setProgress(null);
        void loadModels();
        return;
      }
      if (status === 'error') {
        setPulling('');
        setPullJob('');
        setProgress(null);
        setFailedId(model);
        const message = String(payload?.message ?? '').trim();
        setErrorText(message || t('ai.finishDownloadFailed', {model}));
        return;
      }
      const completed = Number(payload?.completed ?? 0);
      const total = Number(payload?.total ?? 0);
      setProgress({
        model,
        percent: total > 0 ? Math.round((completed / total) * 100) : -1,
        status: status || t('ai.starting'),
      });
    });
    return unsubscribe;
  }, []);

  const installed = models.filter((model) => model.installed);
  const activeInstalled = installed.some((model) => model.id === activeModel);
  const activeEntry = models.find((model) => model.id === activeModel);
  const activeMissing = Boolean(activeModel) && models.length > 0 && !activeInstalled;
  const activeUnfit = Boolean(activeEntry && !activeEntry.compatible && !activeEntry.embed);
  const activePulling = Boolean(activeModel) && pulling === activeModel;
  const activePercent = activePulling && progress ? progress.percent : -1;
  const prepromptLong = preprompt.trim().split(/\s+/).filter(Boolean).length > 300;
  const prepromptOpen = prepromptOpened || savedPreprompt.trim() !== '';
  const downloadable = models.filter((model) => !model.installed);
  const recommended = downloadable.filter((model) => model.recommended && !model.embed && model.id !== activeModel);
  const extra = downloadable.filter((model) => (!model.recommended || model.embed) && model.id !== activeModel);
  const libraryEmpty = installed.length === 0 && recommended.length === 0;
  const query = filter.trim().toLowerCase();
  const matchedExtra = query
    ? extra.filter((model) => `${model.id} ${model.summary}`.toLowerCase().includes(query))
    : extra;

  async function download(id: string, skipConfirm = false) {
    const model = models.find((item) => item.id === id);
    if (!skipConfirm && model && !model.compatible && !model.embed && confirmId !== id) {
      setConfirmId(id);
      return;
    }
    if (pulling) return;
    setConfirmId('');
    setErrorText('');
    setFailedId('');
    setStopRequested(false);
    setPulling(id);
    setProgress({model: id, percent: -1, status: t('ai.starting')});
    try {
      const job = String((await StartModelPull(id)) ?? '');
      setPullJob(job);
      if (stopRequestedRef.current) void cancelDownload(job);
    } catch (err) {
      setPulling('');
      setProgress(null);
      setFailedId(id);
      setErrorText(err instanceof Error ? err.message : t('ai.startDownloadFailed'));
    }
  }

  async function cancelDownload(jobID = pullJob) {
    setStopRequested(true);
    if (!jobID) {
      return;
    }
    try {
      await CancelModelPull(jobID);
    } catch {
      setErrorText(t('ai.stopDownloadFailed'));
    }
  }

  async function remove(id: string) {
    setRemoveId('');
    setErrorText('');
    try {
      await RemoveModel(id);
      await loadModels();
    } catch (err) {
      setErrorText(err instanceof Error ? err.message : t('ai.removeFailed', {model: id}));
    }
  }

  async function savePreprompt() {
    try {
      await SetChatPreprompt(preprompt);
      setPrepromptSaved(true);
      setPrepromptError('');
      setSavedPreprompt(preprompt);
    } catch (err) {
      setPrepromptError(err instanceof Error ? err.message : t('ai.savePrepromptFailed'));
    }
  }

  function clearError() {
    setErrorText('');
    setFailedId('');
  }

  return {
    models,
    activeModel,
    moreOpen,
    setMoreOpen,
    filter,
    setFilter,
    catalogError,
    catalogLoaded,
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
    activeInstalled,
    activeEntry,
    activeMissing,
    activeUnfit,
    activePulling,
    activePercent,
    prepromptLong,
    prepromptOpen,
    downloadable,
    recommended,
    extra,
    libraryEmpty,
    matchedExtra,
  };
}
