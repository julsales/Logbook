import {useEffect, useRef, useState} from 'react';
import {ListChatModelChoices, SelectedChatModel, SetSelectedChatModel} from '../../wailsjs/go/main/App';
import {
  modelPickerButton,
  modelPickerFooterButton,
  modelPickerGroupLabel,
  modelPickerList,
  modelPickerMenu,
  modelPickerMenuAbove,
  modelPickerOption,
  modelPickerOptionActive,
  statusDotMissing,
} from './classes';
import {Loading, SkeletonRows} from './ui/Skeleton';
import {
  AI_LANGUAGE_EVENT,
  CHAT_MODEL_EVENT,
  emitChatModelChange,
  emitChatModelInstall,
  type ChatModelChoice,
} from '../lib/chatModel';
import {onWailsEvent} from '../lib/wailsEvents';
import {WORKSPACE_OPENED_EVENT} from '../lib/workspaceEvents';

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
  };
}

// The chip is where selection actually happens, so it uses the same grouping
// the Settings library uses instead of one flat stack of tags.
function formatWeight(gb: number): string {
  if (!Number.isFinite(gb) || gb <= 0) return '';
  return `${gb.toFixed(1)} GB`;
}

function groupChoices(choices: ChatModelChoice[]) {
  const groups = [
    {label: 'Best for this machine', items: choices.filter((choice) => choice.recommended)},
    {label: 'Also fits this machine', items: choices.filter((choice) => choice.compatible && !choice.recommended)},
    {label: 'May not fit', items: choices.filter((choice) => !choice.compatible && !choice.recommended)},
  ];
  return groups.filter((group) => group.items.length > 0);
}

type ModelPickerProps = {
  /** `composer` is the plain chip under a chat box, whose menu opens upwards. */
  variant?: 'default' | 'composer';
};

export function ModelPicker({variant = 'default'}: ModelPickerProps = {}) {
  const composer = variant === 'composer';
  const [open, setOpen] = useState(false);
  const [modelID, setModelID] = useState('');
  const [choices, setChoices] = useState<ChatModelChoice[]>([]);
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
      setChooseError('Could not switch the chat model.');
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
  const label = modelID || 'Model';
  // The chip is the only place the selection is visible from anywhere in the
  // app, so it should not look ready when the weights are not on disk.
  const selected = choices.find((choice) => choice.id === modelID);
  const missing = Boolean(modelID) && choices.length > 0 && selected !== undefined && !selected.installed;
  const pulling = pullPercent !== null && missing;

  return (
    <div className={composer ? 'relative min-w-0' : 'relative shrink-0'} ref={rootRef}>
      <button
        className={composer ? 'lb-chip' : modelPickerButton}
        type="button"
        aria-label={`Chat model ${modelID || 'not chosen'}${pulling ? ', downloading' : missing ? ', not on this machine yet' : ''}`}
        aria-haspopup="listbox"
        aria-expanded={open}
        aria-describedby={missing ? 'chat-model-state' : undefined}
        onClick={() => setOpen((current) => !current)}
      >
        {missing ? <span className={statusDotMissing} aria-hidden="true" /> : null}
        <span className="machine-text truncate">{label}</span>
        {pulling ? (
          <span className="shrink-0 tabular-nums text-[0.75rem] text-[var(--text-secondary)]" aria-live="polite">
            {pullPercent !== null && pullPercent >= 0 ? `${pullPercent}%` : 'downloading'}
          </span>
        ) : missing ? (
          <span className="shrink-0 text-[0.75rem] text-[var(--text-secondary)]">not here</span>
        ) : null}
        <svg
          aria-hidden="true"
          className="h-3 w-3 shrink-0 text-[var(--text-muted)]"
          viewBox="0 0 12 12"
          fill="none"
          stroke="currentColor"
          strokeWidth="1.6"
          strokeLinecap="round"
          strokeLinejoin="round"
        >
          <path d="M3 4.5 6 8l3-3.5" />
        </svg>
      </button>
      {missing ? (
        <span className="sr-only" id="chat-model-state">
          Not on this machine yet
        </span>
      ) : null}
      {open ? (
        <div className={composer ? modelPickerMenuAbove : modelPickerMenu}>
          <ul className={modelPickerList} role="listbox" aria-label="Chat models">
            {chooseError ? (
              <li className="px-2 py-1.5 text-[0.8125rem] text-[var(--bad-text)]" role="alert">
                {chooseError}
              </li>
            ) : null}
            {!loaded ? (
              <li>
                <Loading label="Loading models…">
                  <SkeletonRows rows={3} />
                </Loading>
              </li>
            ) : choices.length === 0 ? (
              <li className="px-2 py-1.5 text-[0.75rem] text-[var(--text-muted)]">No catalog models.</li>
            ) : (
              groupChoices(choices).map((group) => (
                <li key={group.label}>
                  <p className={modelPickerGroupLabel}>{group.label}</p>
                  <ul role="group" aria-label={group.label}>
                    {group.items.map((choice) => {
                      const selected = choice.id === modelID;
                      return (
                        <li key={choice.id}>
                          <button
                            className={`${modelPickerOption} ${selected ? modelPickerOptionActive : ''}`}
                            type="button"
                            role="option"
                            aria-selected={selected}
                            ref={(node) => {
                              if (node) optionRefs.current.set(choice.id, node);
                              else optionRefs.current.delete(choice.id);
                            }}
                            onKeyDown={(event) => {
                              if (event.key === 'ArrowDown') {
                                event.preventDefault();
                                moveFocus(choice.id, 1);
                              }
                              if (event.key === 'ArrowUp') {
                                event.preventDefault();
                                moveFocus(choice.id, -1);
                              }
                              if (event.key === 'Home') {
                                event.preventDefault();
                                moveFocus(choice.id, 0);
                              }
                              if (event.key === 'End') {
                                event.preventDefault();
                                moveFocus(choice.id, Infinity);
                              }
                            }}
                            onClick={() => {
                              void choose(choice.id);
                            }}
                          >
                            <span className="machine-text font-semibold">
                              {choice.id}
                              {selected ? (
                                <span className="ml-1.5 text-[0.8125rem] font-normal text-[var(--text-secondary)]">
                                  {choice.installed ? 'Using this' : 'Waiting for download'}
                                </span>
                              ) : null}
                            </span>
                            <span className="flex items-center gap-1.5 text-[0.8125rem] text-[var(--text-secondary)]">
                              {choice.installed ? null : <span className={statusDotMissing} aria-hidden="true" />}
                              <span className="truncate">
                                {[
                                  choice.summary,
                                  formatWeight(choice.weightGB),
                                  choice.installed ? 'On this machine' : 'Not on this machine yet',
                                ]
                                  .filter(Boolean)
                                  .join(' · ')}
                              </span>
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
          {missing ? (
            <button
              className={modelPickerFooterButton}
              type="button"
              onClick={() => {
                setOpen(false);
                emitChatModelInstall();
              }}
            >
              Download <span className="machine-text">{modelID}</span> in Settings
            </button>
          ) : null}
        </div>
      ) : null}
    </div>
  );
}
