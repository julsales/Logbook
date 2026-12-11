import {useCallback, useEffect, useRef, useState} from 'react';
import {ConfirmENEMFlashcards} from '../../wailsjs/go/main/App';
import {t as translate, useT} from '../i18n';
import {Dialog} from '../components/Dialog';
import {primaryButton, scrollArea, secondaryButton} from '../components/classes';
import {areaLabel, loadDerivedQuestions, type ENEMDerivedQuestion} from './enemQuestions';
import {Icon} from '../components/ui/Icon';
import {Menu} from '../components/ui/Menu';
import {MLBadge} from './MLBadge';
import {useENEMModel} from './useENEMModel';

type ENEMFlashcardsActionProps = {
  noteId: number;
  /** Changes whenever the note's flashcards were reloaded, so pending questions follow. */
  refreshKey?: unknown;
  onCreated: () => void | Promise<void>;
  onError?: (message: string) => void;
};

/**
 * Turns ENEM-derived questions into flashcards after explicit confirmation
 * (RF07). Shows nothing unless the downloaded ENEM model produced questions for
 * this note that are not cards yet.
 */
export function ENEMFlashcardsAction({noteId, refreshKey, onCreated, onError}: ENEMFlashcardsActionProps) {
  const t = useT();
  const {installed} = useENEMModel();
  const [pending, setPending] = useState<ENEMDerivedQuestion[]>([]);
  const [open, setOpen] = useState(false);
  const [chosen, setChosen] = useState<Set<number>>(new Set());
  const [saving, setSaving] = useState(false);
  const noteIdRef = useRef(noteId);
  noteIdRef.current = noteId;

  const refresh = useCallback(async () => {
    const requested = noteId;
    const derived = await loadDerivedQuestions(requested);
    if (noteIdRef.current !== requested) return;
    // AI-generated cards need confirmation: only questions not yet turned into cards are offered.
    setPending(derived.filter((question) => !question.flashcardId));
  }, [noteId]);

  useEffect(() => {
    setPending([]);
    setOpen(false);
    setChosen(new Set());
  }, [noteId]);

  useEffect(() => {
    void refresh();
  }, [refresh, refreshKey]);

  function openDialog() {
    setChosen(new Set(pending.map((question) => question.id)));
    setOpen(true);
  }

  function toggle(id: number) {
    setChosen((current) => {
      const next = new Set(current);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  }

  async function confirm() {
    const ids = pending.map((question) => question.id).filter((id) => chosen.has(id));
    if (ids.length === 0) return;
    setSaving(true);
    try {
      await ConfirmENEMFlashcards(noteId, ids);
      setOpen(false);
      await onCreated();
      await refresh();
    } catch (err) {
      onError?.(err instanceof Error ? err.message : translate('ml.createFlashcardsFailed'));
    } finally {
      setSaving(false);
    }
  }

  if (!installed || pending.length === 0) return null;
  const label = t('ml.fromEnem', {count: pending.length});
  return (
    <>
      <Menu label={t('ml.moreFlashcardActions')}>
        {(close) => (
          <button
            type="button"
            role="menuitem"
            aria-label={label}
            onClick={() => {
              close();
              openDialog();
            }}
          >
            <Icon name="sparkle" small />
            {label} <MLBadge />
          </button>
        )}
      </Menu>
      <Dialog title={t('ml.createFromEnemTitle')} open={open} onClose={() => setOpen(false)}>
        <p className="m-0 mb-3 text-[0.8125rem] text-[var(--text-secondary)]">{t('ml.createFromEnemHint')}</p>
        <ul className={`${scrollArea} m-0 mb-4 max-h-72 list-none overflow-y-auto p-0`}>
          {pending.map((question) => (
            <li className="border-b border-[var(--border)] py-2 last:border-b-0" key={question.id}>
              <label className="flex cursor-pointer items-start gap-2 text-[0.8125rem]">
                <input
                  className="mt-1"
                  type="checkbox"
                  checked={chosen.has(question.id)}
                  onChange={() => toggle(question.id)}
                />
                <span className="flex min-w-0 flex-col gap-0.5">
                  <span className="text-[var(--text)]">{question.question}</span>
                  <span className="text-[var(--text-secondary)]">{question.answer}</span>
                  <span className="text-[0.625rem] font-semibold uppercase tracking-[0.04em] text-[var(--text-muted)]">
                    {t('ml.enemArea', {area: areaLabel(question.area)})}
                  </span>
                </span>
              </label>
            </li>
          ))}
        </ul>
        <div className="flex justify-end gap-2">
          <button className={secondaryButton} type="button" onClick={() => setOpen(false)}>
            {t('ml.cancel')}
          </button>
          <button
            className={primaryButton}
            type="button"
            disabled={saving || chosen.size === 0}
            onClick={() => {
              void confirm();
            }}
          >
            {saving ? t('ml.creating') : t('ml.createFlashcards', {count: chosen.size})}
          </button>
        </div>
      </Dialog>
    </>
  );
}
