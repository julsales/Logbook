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
  /** Current chat mode; when 'socratic' and the Socratic model is installed, it is shown as active. */
  mode?: ChatMode;
};

/**
 * The chat model, as a chip under a chat box: the list opens upwards. It is
 * the one place a model is switched outside Settings.
 */
export function ModelPicker({mode}: ModelPickerProps = {}) {
  const t = useT();
  const [open, setOpen] = useState(false);
  const [modelID, setModelID] = useState('');
  const [choices, setChoices] = useState<ChatModelChoice[]>([]);
  const [socratic, setSocratic] = useState<SocraticModelState>(NO_SOCRATIC_MODEL);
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
    if (mode !== 'socratic') return;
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
    const focusTarget = optionRefs.current.get(modelID);
    if (focusTarget) focusTarget.focus();
    window.addEventListener('pointerdown', onPointerDown);
    window.addEventListener('keydown', onKeyDown);
    return () => {
      window.removeEventListener('pointerdown', onPointerDown);
      window.removeEventListener('keydown', onKeyDown);
    };
  }, [open, modelID]);

  async function choose(id: string) {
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
    const order = groupChoices(choices).flatMap((group) => group.items.map((item) => item.id));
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

  selectedRef.current = modelID;
  const label = modelID || t('ai.modelFallback');
  // The chip is the only place the selection is visible from anywhere in the
  // app, so it should not look ready when the weights are not on disk.
  const selected = choices.find((choice) => choice.id === modelID);
  const missing = Boolean(modelID) && choices.length > 0 && selected !== undefined && !selected.installed;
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

  if (mode === 'socratic' && socratic.installed && socratic.id) {
    const shortName = socraticShortName(socratic.id);
    const activeLabel = t('ai.socraticModelActive', {model: shortName});
    return (
      <div className="lb-mpw" ref={rootRef}>
        <span className="lb-chip" role="status" aria-label={activeLabel} title={activeLabel}>
          <span className="machine-text truncate">{shortName}</span>
          <MLBadge />
        </span>
      </div>
    );
  }

  return (
    <div className="lb-mpw" ref={rootRef}>
      <button
        className="lb-chip"
        type="button"
        aria-label={
          t('ai.chatModelLabel', {model: modelID || t('ai.modelNotChosen')}) +
          (pulling ? t('ai.labelDownloading') : missing ? t('ai.labelNotHere') : '')
        }
        aria-haspopup="listbox"
        aria-expanded={open}
        aria-describedby={missing ? 'chat-model-state' : undefined}
        onClick={() => setOpen((current) => !current)}
      >
        {missing ? <span className="lb-mpdot" aria-hidden="true" /> : null}
        <span className="machine-text truncate">{label}</span>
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
                      const selected = choice.id === modelID;
                      return (
                        <li key={choice.id}>
                          <button
                            className="lb-mpo"
                            type="button"
                            role="option"
                            aria-selected={selected}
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
                              {selected ? (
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
              <span>{t('ai.downloadInSettings', {model: modelID})}</span>
            </button>
          ) : null}
        </div>
      ) : null}
    </div>
  );
}
