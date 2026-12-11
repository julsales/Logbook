import {useEffect, useLayoutEffect, useRef, useState} from 'react';
import {useT} from '../../i18n';
import type {Notebook, NotePlacement} from '../../lib/notebooks';
import {shortDate} from '../../lib/notebooks';
import {useStudyActionRunning} from '../../lib/studyBusy';
import {BlockEditor} from '../BlockEditor';
import {NotebookIcon} from '../notebooks/NotebookIcon';
import {useAnyQuizGeneration} from '../quiz/quizGeneration';
import type {Note, Tag} from '../types';
import {Icon} from '../ui/Icon';

const TAG_NAME_MAX_LENGTH = 24;

/** What the icons over a selection ask the AI panel to do. */
export type SelectionAction = 'summarize' | 'flashcards' | 'ask';

type NoteSheetProps = {
  note: Note;
  tags: Tag[];
  placement?: NotePlacement;
  onChange: (note: Note) => void;
  onCreateTag: (name: string) => Promise<void>;
  onDetachTag: (id: number) => Promise<void>;
  onSelectionChange?: (selection: string) => void;
  onSelectionAction?: (action: SelectionAction) => void;
  onOpenNotebook?: (notebook: Pick<Notebook, 'name' | 'loose'>) => void;
};

const TOOLBAR_HEIGHT = 52;
const TOOLBAR_WIDTH = 144;

/**
 * Where the toolbar goes for the text selected in `body`: over the first line
 * of the selection, or under it when there is no room above. Null when the
 * browser cannot say where the selection is.
 */
function toolbarPosition(body: HTMLElement | null): {top: number; left: number} | null {
  const selection = window.getSelection();
  if (!body || !selection || selection.rangeCount === 0) return null;
  const range = selection.getRangeAt(0);
  if (typeof range.getClientRects !== 'function' || !body.contains(range.commonAncestorContainer)) return null;
  const first = range.getClientRects()[0];
  if (!first) return null;
  const frame = body.getBoundingClientRect();
  const above = first.top - frame.top - TOOLBAR_HEIGHT - 4;
  return {
    top: above >= -36 ? above : first.bottom - frame.top + 4,
    left: Math.max(0, Math.min(first.left - frame.left, frame.width - TOOLBAR_WIDTH)),
  };
}

/** The distance between two rules of the sheet. */
const RULE = 36;

/** Makes the title as tall as its lines, in whole rules, so the text under it stays on the rules. */
function fitToRules(field: HTMLTextAreaElement | null) {
  if (!field) return;
  field.style.height = 'auto';
  field.style.height = `${Math.max(2, Math.ceil(field.scrollHeight / RULE)) * RULE}px`;
}

/**
 * The title of the note. It is one line of text that wraps when the sheet is
 * narrow, so a long title is never cut off; Enter does not start a new line.
 */
function NoteTitle({value, onChange}: {value: string; onChange: (title: string) => void}) {
  const t = useT();
  const ref = useRef<HTMLTextAreaElement>(null);

  useLayoutEffect(() => fitToRules(ref.current), [value]);

  // The same title takes more lines when the sheet gets narrower.
  useEffect(() => {
    const field = ref.current;
    if (!field || typeof ResizeObserver === 'undefined') return;
    let width = field.clientWidth;
    const observer = new ResizeObserver(() => {
      if (field.clientWidth === width) return;
      width = field.clientWidth;
      fitToRules(field);
    });
    observer.observe(field);
    return () => observer.disconnect();
  }, []);

  return (
    <textarea
      ref={ref}
      className="lb-ntitle"
      aria-label={t('common.noteTitle')}
      rows={1}
      value={value}
      placeholder={t('common.untitled')}
      onChange={(event) => onChange(event.target.value.replace(/\s*[\r\n]+\s*/g, ' '))}
      onKeyDown={(event) => {
        if (event.key === 'Enter') event.preventDefault();
      }}
    />
  );
}

/** The ruled sheet: the path to the note, its date, title, tags and text. */
export function NoteSheet({
  note,
  tags,
  placement,
  onChange,
  onCreateTag,
  onDetachTag,
  onSelectionChange,
  onSelectionAction,
  onOpenNotebook,
}: NoteSheetProps) {
  const t = useT();
  const [addingTag, setAddingTag] = useState(false);
  const [tagDraft, setTagDraft] = useState('');
  const [toolbar, setToolbar] = useState<{top: number; left: number} | null>(null);
  const bodyRef = useRef<HTMLDivElement>(null);
  const created = shortDate(note.createdAt);
  const quizGenerating = useAnyQuizGeneration();
  const studyRunning = useStudyActionRunning();
  const generationBusy = quizGenerating || studyRunning;

  async function createTag() {
    const normalized = tagDraft.trim().slice(0, TAG_NAME_MAX_LENGTH);
    if (!normalized) return;
    await onCreateTag(normalized);
    setTagDraft('');
    setAddingTag(false);
  }

  function selectionChanged(selection: string) {
    onSelectionChange?.(selection);
    setToolbar(selection.trim() ? (toolbarPosition(bodyRef.current) ?? {top: -TOOLBAR_HEIGHT, left: 0}) : null);
  }

  function selectionButton(action: SelectionAction, label: string, icon: 'lines' | 'study' | 'chat') {
    const disabled = action !== 'ask' && generationBusy;
    return (
      <button
        type="button"
        aria-label={label}
        title={label}
        disabled={disabled}
        // The click must not take the selection away from the editor.
        onMouseDown={(event) => event.preventDefault()}
        onClick={() => onSelectionAction?.(action)}
      >
        <Icon name={icon} small />
      </button>
    );
  }

  return (
    <div className="lb-nb">
      {placement ? (
        <nav className="lb-crumb" aria-label={t('note.notebook')}>
          <button type="button" onClick={() => onOpenNotebook?.({name: placement.notebook, loose: placement.loose})}>
            <NotebookIcon notebook={placement} />
            <span>{placement.title}</span>
          </button>
          {placement.section ? (
            <>
              <span aria-hidden="true">/</span>
              <button
                type="button"
                onClick={() => onOpenNotebook?.({name: placement.notebook, loose: placement.loose})}
              >
                <span>{placement.section}</span>
              </button>
            </>
          ) : null}
          <span aria-hidden="true">/</span>
          <span aria-current="page">{note.title || t('common.untitled')}</span>
        </nav>
      ) : null}
      <article className="lb-sheet holes" aria-label={t('note.noteContent')}>
        {created ? (
          <time className="lb-mline lb-hand" dateTime={note.createdAt} title={t('note.created', {date: created})}>
            {created}
          </time>
        ) : null}
        <NoteTitle value={note.title} onChange={(title) => onChange({...note, title})} />
        <div className="lb-tags">
          {tags.map((tag) => (
            <button
              className="lb-t"
              type="button"
              key={tag.id}
              aria-label={t('note.removeTag', {name: tag.name})}
              title={t('note.removeTag', {name: tag.name})}
              onClick={() => void onDetachTag(tag.id)}
            >
              <Icon name="tag" small />
              <span>{tag.name}</span>
              <Icon name="close" className="x" />
            </button>
          ))}
          <button
            className="lb-t"
            type="button"
            aria-label={t('note.addTag')}
            aria-expanded={addingTag}
            onClick={() => setAddingTag(true)}
          >
            <Icon name="plus" small />
            {t('note.tagWord')}
          </button>
        </div>
        {addingTag ? (
          <div className="lb-tagadd">
            <input
              className="lb-in"
              aria-label={t('note.newTag')}
              placeholder={t('note.typeTag')}
              maxLength={TAG_NAME_MAX_LENGTH}
              autoFocus
              value={tagDraft}
              onChange={(event) => setTagDraft(event.target.value.slice(0, TAG_NAME_MAX_LENGTH))}
              onKeyDown={(event) => {
                if (event.key === 'Enter') void createTag();
                if (event.key === 'Escape') {
                  setAddingTag(false);
                  setTagDraft('');
                }
              }}
            />
            <button className="lb-btn p" type="button" onClick={() => void createTag()}>
              {t('note.createTag')}
            </button>
            <button
              className="lb-btn g"
              type="button"
              onClick={() => {
                setAddingTag(false);
                setTagDraft('');
              }}
            >
              {t('common.cancel')}
            </button>
          </div>
        ) : null}
        <div className="lb-nbody" ref={bodyRef}>
          <BlockEditor
            markdown={note.bodyMarkdown}
            onChange={(bodyMarkdown) => onChange({...note, bodyMarkdown})}
            onSelectionChange={selectionChanged}
          />
          {toolbar && onSelectionAction ? (
            <div className="lb-seltb" role="toolbar" aria-label={t('note.selectionActions')} style={toolbar}>
              {selectionButton('summarize', t('note.summarizeSelection'), 'lines')}
              {selectionButton('flashcards', t('note.generateFlashcards'), 'study')}
              {selectionButton('ask', t('note.ask'), 'chat')}
            </div>
          ) : null}
        </div>
      </article>
    </div>
  );
}
