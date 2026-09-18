import {useState} from 'react';
import {RemoveNoteFromWorkspace, RestoreCachedCopy, StartExport} from '../../wailsjs/go/main/App';
import {BlockEditor} from './BlockEditor';
import {FlashcardEditor} from './FlashcardEditor';
import {QuizPanel} from './QuizPanel';
import {noteEditorHeader, noteEditorToolbar, primaryButton, scrollArea, secondaryButton} from './classes';
import {isWritableFileStatus, type Note, type Tag} from './types';

const field = 'w-full rounded-[6px] border border-[var(--border)] bg-[var(--surface)] px-3 py-2 text-sm text-[var(--text)] outline-none placeholder:text-[var(--text-muted)] focus:border-[var(--warning)] focus:shadow-[0_0_0_3px_rgba(212,165,116,0.15)]';

const tabBase = 'relative border-0 bg-transparent px-1 pb-2 text-[0.8125rem] text-[var(--text-secondary)] transition hover:text-[var(--text)]';
const tabActive = 'font-semibold text-[var(--text)] after:absolute after:left-0 after:right-0 after:bottom-0.5 after:h-0.5 after:rounded-full after:bg-[var(--warning)]';

const cardBtn = 'rounded-[4px] border border-[var(--border)] bg-transparent px-2 py-1 text-[0.6875rem] font-semibold uppercase tracking-[0.06em] text-[var(--text-muted)] transition hover:border-[var(--warning)] hover:text-[var(--warning)]';
const TAG_NAME_MAX_LENGTH = 24;

type NoteTab = 'note' | 'flashcards' | 'quiz';

type NoteEditorProps = {
  note: Note;
  tags: Tag[];
  saveState: 'saved' | 'saving' | 'error';
  onChange: (note: Note) => void;
  onCreateTag: (name: string) => Promise<void>;
  onDelete: () => void;
  onRemove: () => void;
  onDetachTag: (id: number) => Promise<void>;
  onRecovered?: (note: Note) => void;
  onError?: (message: string) => void;
  onStartReview?: () => void;
  onStartQuiz?: () => void;
  onOpenAI?: () => void;
  onOpenChat?: () => void;
  onSelectionChange?: (selection: string) => void;
};

export function NoteEditor({note, tags, saveState, onChange, onCreateTag, onDelete, onRemove, onDetachTag, onRecovered, onError, onStartReview, onStartQuiz, onOpenAI, onOpenChat, onSelectionChange}: NoteEditorProps) {
  const [activeTab, setActiveTab] = useState<NoteTab>('note');
  const [addingTag, setAddingTag] = useState(false);
  const [tagDraft, setTagDraft] = useState('');
  const [exportOpen, setExportOpen] = useState(false);
  const [confirmDelete, setConfirmDelete] = useState(false);

  async function createTag() {
    const normalized = tagDraft.trim().slice(0, TAG_NAME_MAX_LENGTH);
    if (!normalized) return;
    await onCreateTag(normalized);
    setTagDraft('');
    setAddingTag(false);
  }

  async function handleExport(kind: 'markdown' | 'txt' | 'json' | 'anki-tsv' | 'anki-apkg' | 'pdf') {
    setExportOpen(false);
    try {
      await StartExport(note.id, kind);
    } catch (err) {
      onError?.(err instanceof Error ? err.message : 'Export failed.');
    }
  }

  async function restoreCached() {
    try {
      const restored = await RestoreCachedCopy(note.id);
      onRecovered?.(restored as unknown as Note);
    } catch (err) {
      onError?.(err instanceof Error ? err.message : 'Restore failed.');
    }
  }

  async function removeMissing() {
    try {
      await RemoveNoteFromWorkspace(note.id);
      onRemove();
    } catch (err) {
      onError?.(err instanceof Error ? err.message : 'Remove failed.');
    }
  }

  return (
    <section className="relative flex flex-1 flex-col overflow-hidden" aria-label="Note editor">
      <header className={noteEditorHeader}>
        <div className="flex flex-wrap items-center gap-4">
          <div className="flex gap-4" role="tablist" aria-label="Note views">
            <button className={`${tabBase} ${activeTab === 'note' ? tabActive : ''}`} role="tab" aria-selected={activeTab === 'note'} type="button" onClick={() => setActiveTab('note')}>Note</button>
            <button className={`${tabBase} ${activeTab === 'flashcards' ? tabActive : ''}`} role="tab" aria-selected={activeTab === 'flashcards'} type="button" onClick={() => setActiveTab('flashcards')}>Flashcards</button>
            <button className={`${tabBase} ${activeTab === 'quiz' ? tabActive : ''}`} role="tab" aria-selected={activeTab === 'quiz'} type="button" onClick={() => setActiveTab('quiz')}>Quiz</button>
          </div>
        </div>

        <div className={noteEditorToolbar}>
          {onOpenChat ? (
            <button className={secondaryButton} type="button" onClick={onOpenChat}>
              Ask AI
            </button>
          ) : null}
          {onOpenAI ? (
            <button className={secondaryButton} type="button" onClick={onOpenAI}>
              Study with AI
            </button>
          ) : null}
          <span className="text-[0.75rem] italic text-[var(--text-secondary)]">
            {saveState === 'saving' ? 'Saving...' : saveState === 'error' ? 'Save failed' : 'Saved'}
            {!isWritableFileStatus(note.fileStatus) ? ` · ${note.fileStatus.replaceAll('_', ' ')}` : ''}
          </span>
          <div className="relative">
            <button
              className="inline-flex h-8 w-8 items-center justify-center rounded-[4px] border border-[var(--border)] bg-[var(--elevated)] text-[var(--text)] transition hover:bg-[var(--border)] hover:text-[var(--warning)]"
              type="button"
              aria-label="Share / Export"
              aria-haspopup="menu"
              aria-expanded={exportOpen}
              onClick={() => setExportOpen((open) => !open)}
            >
              <svg aria-hidden="true" className="h-[15px] w-[15px]" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><circle cx="18" cy="5" r="3"/><circle cx="6" cy="12" r="3"/><circle cx="18" cy="19" r="3"/><line x1="8.59" y1="13.51" x2="15.42" y2="17.49"/><line x1="15.41" y1="6.51" x2="8.59" y2="10.49"/></svg>
            </button>
            {exportOpen ? (
              <div className="absolute top-[calc(100%+4px)] right-0 z-50 flex min-w-[180px] flex-col gap-0.5 rounded-[6px] border border-[var(--border)] bg-[var(--surface)] p-1 shadow-[var(--shadow-3)]" role="menu">
                <button className="text-left rounded-[4px] border-0 bg-transparent px-4 py-1.5 text-[0.8125rem] text-[var(--text)] transition hover:bg-[var(--elevated)]" role="menuitem" type="button" onClick={() => { void handleExport('markdown'); }}>Markdown (.md)</button>
                <button className="text-left rounded-[4px] border-0 bg-transparent px-4 py-1.5 text-[0.8125rem] text-[var(--text)] transition hover:bg-[var(--elevated)]" role="menuitem" type="button" onClick={() => { void handleExport('txt'); }}>Plain text (.txt)</button>
                <button className="text-left rounded-[4px] border-0 bg-transparent px-4 py-1.5 text-[0.8125rem] text-[var(--text)] transition hover:bg-[var(--elevated)]" role="menuitem" type="button" onClick={() => { void handleExport('json'); }}>JSON (.json)</button>
                <button className="text-left rounded-[4px] border-0 bg-transparent px-4 py-1.5 text-[0.8125rem] text-[var(--text)] transition hover:bg-[var(--elevated)]" role="menuitem" type="button" onClick={() => { void handleExport('anki-tsv'); }}>Anki TSV (.tsv)</button>
                <button className="text-left rounded-[4px] border-0 bg-transparent px-4 py-1.5 text-[0.8125rem] text-[var(--text)] transition hover:bg-[var(--elevated)]" role="menuitem" type="button" onClick={() => { void handleExport('anki-apkg'); }}>Anki package (.apkg)</button>
                <button className="text-left rounded-[4px] border-0 bg-transparent px-4 py-1.5 text-[0.8125rem] text-[var(--text)] transition hover:bg-[var(--elevated)]" role="menuitem" type="button" onClick={() => { void handleExport('pdf'); }}>PDF (.pdf)</button>
              </div>
            ) : null}
          </div>
          <button
            className="inline-flex h-8 w-8 items-center justify-center rounded-[4px] border border-[var(--border)] bg-[var(--elevated)] text-[var(--danger)] transition hover:bg-[var(--border)] hover:text-[var(--danger)]"
            type="button"
            aria-label="Delete note"
            title="Delete note"
            onClick={() => setConfirmDelete(true)}
          >
            <svg aria-hidden="true" className="h-4 w-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
              <path d="M3 6h18" />
              <path d="M19 6v14c0 1-1 2-2 2H7c-1 0-2-1-2-2V6" />
              <path d="M8 6V4c0-1 1-2 2-2h4c1 0 2 1 2 2v2" />
            </svg>
          </button>
        </div>
      </header>

      {!isWritableFileStatus(note.fileStatus) ? (
        <div className="flex flex-wrap items-center gap-2 border-b border-[var(--border)] bg-[var(--surface)] px-6 py-2 sm:px-8" role="region" aria-label="Note recovery">
          <span className="text-[0.8125rem] text-[var(--text-secondary)]">This note is {note.fileStatus.replaceAll('_', ' ')}.</span>
          <button className={secondaryButton} type="button" onClick={() => { void restoreCached(); }}>Restore cached copy</button>
          <button className={secondaryButton} type="button" onClick={() => { void removeMissing(); }}>Remove from workspace</button>
        </div>
      ) : null}

      {confirmDelete ? (
        <div className="absolute inset-0 z-50 flex items-center justify-center bg-black/30" role="dialog" aria-label="Delete this note?">
          <div className="rounded-[8px] border border-[var(--border)] bg-[var(--bg)] p-6 shadow-[var(--shadow-3)]">
            <p className="m-0 mb-4 text-[0.9375rem] text-[var(--text)]">Delete this note?</p>
            <div className="flex justify-end gap-2">
              <button className={secondaryButton} type="button" onClick={() => setConfirmDelete(false)}>Cancel</button>
              <button className={`${primaryButton} !bg-[var(--danger)]`} type="button" onClick={() => { setConfirmDelete(false); onDelete(); }}>Delete</button>
            </div>
          </div>
        </div>
      ) : null}

      <div className={`${scrollArea} flex-1 overflow-y-auto px-6 py-8 sm:px-12`}>
        {activeTab === 'flashcards' ? (
          <FlashcardEditor key={note.id} noteId={note.id} onError={onError} onStartReview={onStartReview} onStartQuiz={onStartQuiz} />
        ) : activeTab === 'quiz' ? (
          <QuizPanel key={note.id} noteId={note.id} onError={onError} />
        ) : (
        <article className="mx-auto max-w-[720px]" aria-label="Note content">
          <input
            className="w-full border-0 bg-transparent p-0 font-serif text-[2rem] font-semibold leading-[1.25] tracking-[-0.02em] text-[var(--text)] outline-none placeholder:text-[var(--text-muted)]"
            aria-label="Note title"
            value={note.title}
            placeholder="Untitled"
            onChange={(event) => onChange({...note, title: event.target.value})}
          />
          {note.createdAt ? (
            <p className="m-0 mt-1 mb-1 text-[0.8125rem] italic text-[var(--text-secondary)]">
              <time dateTime={note.createdAt}>{formatCreatedAt(note.createdAt)}</time>
            </p>
          ) : (
            <p className="m-0 mt-1 mb-1 text-[0.8125rem] italic text-[var(--text-secondary)]">New note</p>
          )}

          <div className="mb-6 mt-3 flex flex-wrap gap-1.5">
            {tags.map((tag) => (
              <span className="inline-flex items-center gap-1.5 rounded-[4px] border border-[var(--border)] bg-[var(--elevated)] px-2 py-1 text-[0.6875rem] font-semibold uppercase tracking-[0.06em] text-[var(--text-secondary)]" key={tag.id}>
                <span className="max-w-[10rem] truncate" title={tag.name}>{tag.name}</span>
                <button className="cursor-pointer border-0 bg-transparent p-0 text-[0.7rem] text-[var(--text-muted)] transition hover:text-[var(--danger)]" type="button" aria-label={`Remove tag ${tag.name}`} onClick={() => void onDetachTag(tag.id)}>x</button>
              </span>
            ))}
            <button className={cardBtn} type="button" aria-label="Add tag" onClick={() => setAddingTag(true)}>+ tag</button>
            {addingTag ? (
              <div className="flex w-full items-center gap-2 pt-1">
                <input
                  className={`${field} max-w-[240px]`}
                  placeholder="Type a tag"
                  maxLength={TAG_NAME_MAX_LENGTH}
                  value={tagDraft}
                  onChange={(event) => setTagDraft(event.target.value.slice(0, TAG_NAME_MAX_LENGTH))}
                  onKeyDown={(event) => { if (event.key === 'Enter') void createTag(); }}
                />
                <button className={primaryButton} type="button" onClick={() => void createTag()}>Create tag</button>
                <button className={secondaryButton} type="button" onClick={() => { setAddingTag(false); setTagDraft(''); }}>Cancel</button>
              </div>
            ) : null}
          </div>

          <BlockEditor
            markdown={note.bodyMarkdown}
            onChange={(newMarkdown) => onChange({...note, bodyMarkdown: newMarkdown})}
            onSelectionChange={onSelectionChange}
          />
        </article>
        )}
      </div>
    </section>
  );
}

function formatCreatedAt(value: string): string {
  const match = /^(\d{4}-\d{2}-\d{2})T(\d{2}:\d{2})/.exec(value);
  if (!match) return value;
  return `Created ${match[1]} ${match[2]} UTC`;
}
