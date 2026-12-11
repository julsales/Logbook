import {useEffect, useRef, useState} from 'react';
import type {KeyboardEvent as ReactKeyboardEvent} from 'react';
import {ListChatModelChoices, SelectedChatModel, SetSelectedChatModel} from '../../wailsjs/go/main/App';
import {t as translate, useT} from '../i18n';
import {Icon} from './ui/Icon';
import {Loading, SkeletonRows} from './ui/Skeleton';
import {
  AI_LANGUAGE_EVENT,
  CHAT_MODEL_EVENT,
  emitChatModelChange,
  emitChatModelInstall,
  fitText,
  modelSummary,
  type ChatModelChoice,
} from '../lib/chatModel';
import {onWailsEvent} from '../lib/wailsEvents';
import {WORKSPACE_OPENED_EVENT} from '../lib/workspaceEvents';
import {MLBadge} from '../ml/MLBadge';
import {loadSocraticModel, NO_SOCRATIC_MODEL, type SocraticModelState} from '../ml/socraticModel';
import type {ChatMode} from './chatModes';

function normalizeChoice(raw: unknown): ChatModelChoice | null {
  if (!raw || typeof raw !== 'object') return null;
  const rec = raw as Record<string, unknown>;
  const id = String(rec.id ?? rec.ID ?? '');
  if (!id) return null;
  return {
    id,
    compatible: Boolean(rec.compatible ?? rec.Compatible ?? false),
    recommended: Boolean(rec.recommended ?? rec.Recommended ?? false),
    installed: Boolean(rec.installed ?? rec.Installed ?? false),
    summary: String(rec.summary ?? rec.Summary ?? ''),
    weightGB: Number(rec.weightGB ?? rec.WeightGB ?? 0),
    needsGB: Number(rec.needsGB ?? rec.NeedsGB ?? 0),
    budgetGB: Number(rec.budgetGB ?? rec.BudgetGB ?? 0),
    budgetSource: String(rec.budgetSource ?? rec.BudgetSource ?? '') === 'gpu' ? 'gpu' : 'ram',
  };
}

// The chip is where selection happens, so it uses the same grouping the
// Settings library uses instead of one flat stack of tags.
function formatWeight(gb: number): string {
  if (!Number.isFinite(gb) || gb <= 0) return '';
  return `${gb.toFixed(1)} GB`;
}

function groupChoices(choices: ChatModelChoice[]) {
  const groups = [
    {label: translate('ai.bestForMachine'), items: choices.filter((choice) => choice.recommended)},
    {
      label: translate('ai.groupAlsoFits'),
      items: choices.filter((choice) => choice.compatible && !choice.recommended),
    },
    {
      label: translate('ai.groupMayNotFit'),
      items: choices.filter((choice) => !choice.compatible && !choice.recommended),
    },
  ];
  return groups.filter((group) => group.items.length > 0);
}

function socraticShortName(id: string): string {
  const leaf = id.split('/').pop() || id;
  return leaf.replace(/:[^:]+$/, '') || leaf;
}

type ModelPickerProps = {
  /** Current chat mode; when 'socratic' and the Socratic model is installed, it defaults to it while still letting the user switch. */
  mode?: ChatMode;
  /** Called with the active model ID for the current mode whenever it changes. */
  onModelChange?: (modelID: string) => void;
};

/**
 * The chat model, as a chip under a chat box: the list opens upwards. It is
 * the one place a model is switched outside Settings.
 */
export function ModelPicker({mode, onModelChange}: ModelPickerProps = {}) {
  const t = useT();
  const [open, setOpen] = useState(false);
  const [modelID, setModelID] = useState('');
  const [choices, setChoices] = useState<ChatModelChoice[]>([]);
  const [socratic, setSocratic] = useState<SocraticModelState>(NO_SOCRATIC_MODEL);
  /** Explicit non-Socratic override chosen while in Socratic mode; null uses the installed Socratic model. */
  const [socraticOverride, setSocraticOverride] = useState<string | null>(null);
  /** False until the models were read once: an open list shows it is loading. */
  const [loaded, setLoaded] = useState(false);
  const [chooseError, setChooseError] = useState('');
  const [pullPercent, setPullPercent] = useState<number | null>(null);
  const rootRef = useRef<HTMLDivElement>(null);
  const optionRefs = useRef(new Map<string, HTMLButtonElement>());
  const selectedRef = useRef('');

  useEffect(() => {
    let active = true;
    let loadEpoch = 0;

    async function load() {
      const epoch = ++loadEpoch;
      try {
        const [selected, rawChoices] = await Promise.all([SelectedChatModel(), ListChatModelChoices()]);
        if (!active || epoch !== loadEpoch) return;
        setModelID(String(selected ?? ''));
        setChoices(
          (rawChoices ?? []).map(normalizeChoice).filter((choice): choice is ChatModelChoice => choice !== null),
        );
      } catch {
        if (active && epoch === loadEpoch) {
          setModelID('');
          setChoices([]);
        }
      }
      if (active) setLoaded(true);
    }

    void load();
    function onChanged(event: Event) {
      const id = String((event as CustomEvent<string>).detail ?? '');
      if (id) setModelID(id);
    }
    function onWorkspaceOpened() {
      void load();
    }
    const unsubscribePull = onWailsEvent<{model?: string; status?: string; completed?: number; total?: number}>(
      'model:pull',
      (payload) => {
        const status = String(payload?.status ?? '');
        if (status === 'done' || status === 'error' || status === 'canceled') {
          setPullPercent(null);
          void load();
          return;
        }
        if (String(payload?.model ?? '') !== selectedRef.current) return;
        const total = Number(payload?.total ?? 0);
        const completed = Number(payload?.completed ?? 0);
        setPullPercent(total > 0 ? Math.round((completed / total) * 100) : -1);
      },
    );
    window.addEventListener(CHAT_MODEL_EVENT, onChanged);
    window.addEventListener(WORKSPACE_OPENED_EVENT, onWorkspaceOpened);
    window.addEventListener(AI_LANGUAGE_EVENT, onWorkspaceOpened);
    return () => {
      active = false;
      unsubscribePull();
      window.removeEventListener(CHAT_MODEL_EVENT, onChanged);
      window.removeEventListener(WORKSPACE_OPENED_EVENT, onWorkspaceOpened);
      window.removeEventListener(AI_LANGUAGE_EVENT, onWorkspaceOpened);
    };
  }, []);

  useEffect(() => {
    if (mode !== 'socratic') {
      setSocraticOverride(null);
      return;
    }
    let active = true;
    const refresh = () => {
      void loadSocraticModel().then((next) => {
        if (active) setSocratic(next);
      });
    };
    refresh();
    const unsubscribe = onWailsEvent<{status?: string}>('model:pull', (payload) => {
      if (payload?.status === 'done') refresh();
    });
    return () => {
      active = false;
      unsubscribe();
    };
  }, [mode]);

  const socraticAvailable = mode === 'socratic' && socratic.installed && Boolean(socratic.id);
  const usingSocratic = socraticAvailable && socraticOverride === null;
  const activeID = usingSocratic ? socratic.id : socraticAvailable && socraticOverride ? socraticOverride : modelID;

  useEffect(() => {
    if (activeID) onModelChange?.(activeID);
  }, [activeID, onModelChange]);

  useEffect(() => {
    if (!open) return;
    function onPointerDown(event: PointerEvent) {
      if (rootRef.current && !rootRef.current.contains(event.target as Node)) {
        setOpen(false);
      }
    }
    function onKeyDown(event: KeyboardEvent) {
      if (event.key !== 'Escape') return;
      setOpen(false);
      // Focus goes back to the button that opened the list.
      rootRef.current?.querySelector<HTMLElement>('[aria-haspopup="listbox"]')?.focus();
    }
    const focusTarget = optionRefs.current.get(activeID);
    if (focusTarget) focusTarget.focus();
    window.addEventListener('pointerdown', onPointerDown);
    window.addEventListener('keydown', onKeyDown);
    return () => {
      window.removeEventListener('pointerdown', onPointerDown);
      window.removeEventListener('keydown', onKeyDown);
    };
  }, [open, activeID]);

  async function choose(id: string) {
    if (socraticAvailable) {
      setChooseError('');
      if (id === socratic.id) {
        setSocraticOverride(null);
        setOpen(false);
        return;
      }
      setSocraticOverride(id);
      const chosen = choices.find((choice) => choice.id === id);
      if (chosen?.installed !== false) setOpen(false);
      return;
    }
    try {
      await SetSelectedChatModel(id);
      setModelID(id);
      setChooseError('');
      emitChatModelChange(id);
      const chosen = choices.find((choice) => choice.id === id);
      // Closing here would look like the job is done while the weights are
      // still missing, and would hide the line that says where to get them.
      if (chosen?.installed !== false) setOpen(false);
    } catch {
      // Closing on failure hid the fact that nothing changed.
      setChooseError(t('ai.switchModelFailed'));
    }
  }

  // role="listbox" promises arrow keys, so it has to keep that promise.
  function moveFocus(from: string, delta: number) {
    const catalogOrder = groupChoices(choices).flatMap((group) => group.items.map((item) => item.id));
    const order = socraticAvailable ? [socratic.id, ...catalogOrder] : catalogOrder;
    if (order.length === 0) return;
    const current = order.indexOf(from);
    const next =
      delta === 0
        ? 0
        : delta === Infinity
          ? order.length - 1
          : Math.min(Math.max(current + delta, 0), order.length - 1);
    optionRefs.current.get(order[next])?.focus();
  }

  selectedRef.current = activeID;
  const label = usingSocratic ? socraticShortName(socratic.id) : activeID || t('ai.modelFallback');
  // The chip is the only place the selection is visible from anywhere in the
  // app, so it should not look ready when the weights are not on disk.
  const selected = usingSocratic ? undefined : choices.find((choice) => choice.id === activeID);
  const missing =
    !usingSocratic && Boolean(activeID) && choices.length > 0 && selected !== undefined && !selected.installed;
  const pulling = pullPercent !== null && missing;

  const anyMissing = choices.some((choice) => !choice.installed);

  function onOptionKeyDown(event: ReactKeyboardEvent<HTMLButtonElement>, id: string) {
    const delta =
      event.key === 'ArrowDown'
        ? 1
        : event.key === 'ArrowUp'
          ? -1
          : event.key === 'Home'
            ? 0
            : event.key === 'End'
              ? Infinity
              : null;
    if (delta === null) return;
    event.preventDefault();
    moveFocus(id, delta);
  }

  return (
    <div className="lb-mpw" ref={rootRef}>
      <button
        className="lb-chip"
        type="button"
        aria-label={
          t('ai.chatModelLabel', {model: usingSocratic ? label : activeID || t('ai.modelNotChosen')}) +
          (pulling ? t('ai.labelDownloading') : missing ? t('ai.labelNotHere') : '')
        }
        aria-haspopup="listbox"
        aria-expanded={open}
        aria-describedby={missing ? 'chat-model-state' : undefined}
        onClick={() => setOpen((current) => !current)}
      >
        {missing ? <span className="lb-mpdot" aria-hidden="true" /> : null}
        <span className="machine-text truncate">{label}</span>
        {usingSocratic ? <MLBadge /> : null}
        {pulling ? (
          <span className="lb-mpst" aria-live="polite">
            {pullPercent !== null && pullPercent >= 0 ? `${pullPercent}%` : t('ai.chipDownloading')}
          </span>
        ) : missing ? (
          <span className="lb-mpst">{t('ai.chipNotHere')}</span>
        ) : null}
        <Icon name="chevronDown" small />
      </button>
      {missing ? (
        <span className="sr-only" id="chat-model-state">
          {t('ai.notOnMachine')}
        </span>
      ) : null}
      {open ? (
        <div className="lb-mp">
          <ul className="lb-mpl" role="listbox" aria-label={t('ai.chatModels')}>
            {chooseError ? (
              <li className="lb-mpnote bad" role="alert">
                {chooseError}
              </li>
            ) : null}
            {socraticAvailable ? (
              <li>
                <p className="lb-mpg">{t('ai.socraticModelGroup')}</p>
                <ul role="group" aria-label={t('ai.socraticModelGroup')}>
                  <li>
                    <button
                      className="lb-mpo"
                      type="button"
                      role="option"
                      aria-selected={usingSocratic}
                      ref={(node) => {
                        if (node) optionRefs.current.set(socratic.id, node);
                        else optionRefs.current.delete(socratic.id);
                      }}
                      onKeyDown={(event) => onOptionKeyDown(event, socratic.id)}
                      onClick={() => {
                        void choose(socratic.id);
                      }}
                    >
                      <span className="lb-mpn">
                        <span className="lb-mpi">
                          <span className="machine-text">{socraticShortName(socratic.id)}</span>
                          <MLBadge />
                        </span>
                        {usingSocratic ? (
                          <span className="lb-mpcur">
                            <Icon name="check" small />
                            {t('ai.usingThis')}
                          </span>
                        ) : null}
                      </span>
                      <span className="lb-mpd">{t('ai.socraticModelSummary')}</span>
                      <span className="lb-mpd">
                        {[formatWeight(socratic.weightGB), t('ai.onThisMachine')].filter(Boolean).join(' · ')}
                      </span>
                    </button>
                  </li>
                </ul>
              </li>
            ) : null}
            {!loaded ? (
              <li>
                <Loading label={t('ai.loadingModels')}>
                  <SkeletonRows rows={3} />
                </Loading>
              </li>
            ) : choices.length === 0 ? (
              <li className="lb-mpnote">{t('ai.noCatalogModels')}</li>
            ) : (
              groupChoices(choices).map((group) => (
                <li key={group.label}>
                  <p className="lb-mpg">{group.label}</p>
                  <ul role="group" aria-label={group.label}>
                    {group.items.map((choice) => {
                      const isSelected = !usingSocratic && choice.id === activeID;
                      return (
                        <li key={choice.id}>
                          <button
                            className="lb-mpo"
                            type="button"
                            role="option"
                            aria-selected={isSelected}
                            ref={(node) => {
                              if (node) optionRefs.current.set(choice.id, node);
                              else optionRefs.current.delete(choice.id);
                            }}
                            onKeyDown={(event) => onOptionKeyDown(event, choice.id)}
                            onClick={() => {
                              void choose(choice.id);
                            }}
                          >
                            <span className="lb-mpn">
                              <span className="machine-text">{choice.id}</span>
                              {isSelected ? (
                                <span className="lb-mpcur">
                                  <Icon name="check" small />
                                  {choice.installed ? t('ai.usingThis') : t('ai.waitingDownload')}
                                </span>
                              ) : null}
                            </span>
                            {choice.summary ? (
                              <span className="lb-mpd">{modelSummary(choice.id, choice.summary)}</span>
                            ) : null}
                            <span className="lb-mpd">
                              {[formatWeight(choice.weightGB), fitText(choice)].filter(Boolean).join(' · ')}
                            </span>
                            <span className="lb-mpd lb-mpi">
                              {choice.installed ? null : <span className="lb-mpdot" aria-hidden="true" />}
                              {choice.installed ? t('ai.onThisMachine') : t('ai.notOnMachine')}
                            </span>
                          </button>
                        </li>
                      );
                    })}
                  </ul>
                </li>
              ))
            )}
          </ul>
          {anyMissing ? (
            <p className="lb-mpleg">
              <span className="lb-mpdot" aria-hidden="true" />
              <span>{t('ai.legendNotHere')}</span>
            </p>
          ) : null}
          {missing ? (
            <button
              className="lb-mpf"
              type="button"
              onClick={() => {
                setOpen(false);
                emitChatModelInstall();
              }}
            >
              <Icon name="download" small />
              <span>{t('ai.downloadInSettings', {model: activeID})}</span>
            </button>
          ) : null}
        </div>
      ) : null}
    </div>
  );
}
