import {useRef, useState} from 'react';
import type {KeyboardEvent, ReactNode} from 'react';
import {RemoveNoteFromWorkspace, RestoreCachedCopy, StartExport} from '../../wailsjs/go/main/App';
import {fileStatusLabel, t as translate, useT} from '../i18n';
import type {MessageKey} from '../i18n';
import type {Notebook, NotePlacement} from '../lib/notebooks';
import {FlashcardEditor} from './FlashcardEditor';
import {ExportNoteDialog} from './note/ExportNoteDialog';
import type {ExportKind} from './note/ExportNoteDialog';
import {MoveNoteDialog} from './note/MoveNoteDialog';
import {NoteSheet} from './note/NoteSheet';
import type {SelectionAction} from './note/NoteSheet';
import {SummariesTab} from './note/SummariesTab';
import {QuizRun} from './quiz/QuizRun';
import type {QuizRunSource} from './quiz/QuizRun';
import {QuizTab} from './quiz/QuizTab';
import {isWritableFileStatus, type Note, type Tag} from './types';
import {ConfirmDialog} from './ui/ConfirmDialog';
import {Icon} from './ui/Icon';
import type {IconName} from './ui/Icon';
import {Menu} from './ui/Menu';

export type NoteTab = 'note' | 'summaries' | 'flashcards' | 'quiz';

const TABS: {id: NoteTab; label: MessageKey; icon: IconName}[] = [
  {id: 'note', label: 'note.tabNote', icon: 'note'},
  {id: 'summaries', label: 'note.tabSummaries', icon: 'lines'},
  {id: 'flashcards', label: 'note.tabFlashcards', icon: 'study'},
  {id: 'quiz', label: 'note.tabQuiz', icon: 'quiz'},
];

/** How often each view of one note was opened; a view that was never opened is not built. */
type Visits = {noteId: number; counts: Partial<Record<NoteTab, number>>; switched: boolean};

/**
 * One view of the note. A view that was opened stays built while another one
 * shows, so coming back to it does not load it again: its text, its scroll
 * position and its open forms are where they were left. The stylesheet stacks
 * the views and fades the open one in over the last one.
 */
function NoteView({
  id,
  active,
  arriving,
  children,
}: {
  id: NoteTab;
  active: boolean;
  arriving: boolean;
  children: ReactNode;
}) {
  return (
    <div
      className="lb-nview"
      role="tabpanel"
      id={`note-view-${id}`}
      aria-labelledby={`note-tab-${id}`}
      data-view={id}
      data-active={active ? (arriving ? 'in' : 'true') : undefined}
      aria-hidden={active ? undefined : true}
      // A view that is not showing takes no click, key or focus.
      {...(active ? {} : {inert: ''})}
    >
      {children}
    </div>
  );
}

type NoteEditorProps = {
  note: Note;
  tags: Tag[];
  saveState: 'saved' | 'saving' | 'error';
  /** The open view; leave out to let the screen keep it. */
  tab?: NoteTab;
  onTabChange?: (tab: NoteTab) => void;
  /** Where the note lives, for the path above the sheet. */
  placement?: NotePlacement;
  notebooks?: Notebook[];
  /** Changes when the AI panel saved a summary or kept a card. */
  studyRevision?: number;
  onChange: (note: Note) => void;
  onCreateTag: (name: string) => Promise<void>;
  onDelete: () => void;
  onRemove: () => void;
  onDetachTag: (id: number) => Promise<void>;
  onRecovered?: (note: Note) => void;
  onError?: (message: string) => void;
  onStartReview?: () => void;
  /** True when the Flashcards tab should open with a new card to write. */
  newCardRequested?: boolean;
  onNewCardOpened?: () => void;
  /** Opens the AI panel, optionally on what the selection toolbar asked for. */
  onOpenAI?: (action?: SelectionAction) => void;
  /** Opens the AI panel to write a quiz of this kind. */
  onGenerateQuiz?: (kind: 'general' | 'enem') => void;
  /** Runs a quiz on its own screen; without it the quiz runs inside the tab. */
  onRunQuiz?: (source: QuizRunSource) => void;
  onSelectionChange?: (selection: string) => void;
  /** Resolves to an error message, or to nothing when the note moved. */
  onMove?: (notebook: string, section: string) => Promise<string | void>;
  onOpenNotebook?: (notebook: Pick<Notebook, 'name' | 'loose'>) => void;
};

type OpenDialog = 'move' | 'export' | 'delete' | null;

/** One note: its view tabs, its actions and the open view. */
export function NoteEditor({
  note,
  tags,
  saveState,
  tab,
  onTabChange,
  placement,
  notebooks = [],
  studyRevision = 0,
  onChange,
  onCreateTag,
  onDelete,
  onRemove,
  onDetachTag,
  onRecovered,
  onError,
  onStartReview,
  newCardRequested = false,
  onNewCardOpened,
  onOpenAI,
  onGenerateQuiz,
  onRunQuiz,
  onSelectionChange,
  onMove,
  onOpenNotebook,
}: NoteEditorProps) {
  const t = useT();
  const [ownTab, setOwnTab] = useState<NoteTab>('note');
  const [dialog, setDialog] = useState<OpenDialog>(null);
  const [ownQuiz, setOwnQuiz] = useState<{noteId: number; source: QuizRunSource; run: number} | null>(null);
  const tabsRef = useRef<HTMLDivElement>(null);
  const activeTab = tab ?? ownTab;
  const [visits, setVisits] = useState<Visits>({noteId: note.id, counts: {[activeTab]: 1}, switched: false});
  const [shownTab, setShownTab] = useState(activeTab);
  // Another note starts over; another tab counts one more visit. Set while
  // rendering, so the view is never drawn one frame late.
  let seen = visits;
  if (visits.noteId !== note.id) {
    seen = {noteId: note.id, counts: {[activeTab]: 1}, switched: false};
    setVisits(seen);
    setShownTab(activeTab);
  } else if (shownTab !== activeTab) {
    seen = {...visits, counts: {...visits.counts, [activeTab]: (visits.counts[activeTab] ?? 0) + 1}, switched: true};
    setVisits(seen);
    setShownTab(activeTab);
  }
  const visited = (id: NoteTab) => (seen.counts[id] ?? 0) > 0;
  const view = (id: NoteTab, children: ReactNode) =>
    visited(id) ? (
      <NoteView id={id} active={activeTab === id} arriving={seen.switched} key={id}>
        {children}
      </NoteView>
    ) : null;
  // A view that stays built reads its data again each time it is opened,
  // without going back to its loading state.
  const revisionOf = (id: NoteTab) => studyRevision + (seen.counts[id] ?? 1) - 1;
  const writable = isWritableFileStatus(note.fileStatus);

  function selectTab(next: NoteTab) {
    setOwnTab(next);
    onTabChange?.(next);
  }

  function onTabKeyDown(event: KeyboardEvent<HTMLDivElement>) {
    const step = event.key === 'ArrowRight' ? 1 : event.key === 'ArrowLeft' ? -1 : 0;
    const edge = event.key === 'Home' ? 0 : event.key === 'End' ? TABS.length - 1 : -1;
    if (step === 0 && edge < 0) return;
    event.preventDefault();
    const current = TABS.findIndex((entry) => entry.id === activeTab);
    const index = edge >= 0 ? edge : (current + step + TABS.length) % TABS.length;
    selectTab(TABS[index].id);
    tabsRef.current?.querySelectorAll<HTMLElement>('[role="tab"]')[index]?.focus();
  }

  async function exportAs(kind: ExportKind) {
    setDialog(null);
    try {
      await StartExport(note.id, kind);
    } catch (err) {
      onError?.(err instanceof Error ? err.message : translate('note.exportFailed'));
    }
  }

  async function restoreCached() {
    try {
      const restored = await RestoreCachedCopy(note.id);
      onRecovered?.(restored as unknown as Note);
    } catch (err) {
      onError?.(err instanceof Error ? err.message : translate('note.restoreFailed'));
    }
  }

  async function removeMissing() {
    try {
      await RemoveNoteFromWorkspace(note.id);
      onRemove();
    } catch (err) {
      onError?.(err instanceof Error ? err.message : translate('note.removeFailed'));
    }
  }

  const saveLabel =
    saveState === 'saving' ? t('note.saving') : saveState === 'error' ? t('note.saveFailed') : t('note.saved');
  const placementLabel = placement ? [placement.title, placement.section].filter(Boolean).join(' · ') : undefined;

  return (
    <section className="lb-note" aria-label={t('note.editor')}>
      <header className="lb-nh">
        <div className="lb-vt" role="tablist" aria-label={t('common.noteViews')} ref={tabsRef} onKeyDown={onTabKeyDown}>
          {TABS.map((entry) => (
            <button
              key={entry.id}
              role="tab"
              type="button"
              id={`note-tab-${entry.id}`}
              aria-controls={visited(entry.id) ? `note-view-${entry.id}` : undefined}
              aria-selected={activeTab === entry.id}
              tabIndex={activeTab === entry.id ? 0 : -1}
              onClick={() => selectTab(entry.id)}
            >
              <Icon name={entry.icon} small />
              {t(entry.label)}
            </button>
          ))}
        </div>
        {activeTab === 'note' || saveState !== 'saved' || !writable ? (
          <span className={`lb-saved${saveState === 'error' ? ' bad' : ''}`} role="status">
            <Icon name={saveState === 'error' ? 'info' : saveState === 'saving' ? 'sync' : 'check'} small />
            <span>
              {saveLabel}
              {!writable ? ` · ${fileStatusLabel(note.fileStatus)}` : ''}
            </span>
          </span>
        ) : null}
        {onOpenAI ? (
          <button
            className="lb-btn"
            type="button"
            aria-label={t('note.studyWithAi')}
            title={t('note.studyWithAi')}
            onClick={() => onOpenAI()}
          >
            <Icon name="sparkle" small />
            <span>{t('note.studyWithAi')}</span>
          </button>
        ) : null}
        <Menu label={t('note.moreActions')}>
          {(close) => (
            <>
              {onMove ? (
                <button
                  type="button"
                  role="menuitem"
                  onClick={() => {
                    close();
                    setDialog('move');
                  }}
                >
                  <Icon name="folder" small />
                  {t('note.moveToNotebook')}
                </button>
              ) : null}
              <button
                type="button"
                role="menuitem"
                onClick={() => {
                  close();
                  setDialog('export');
                }}
              >
                <Icon name="share" small />
                {t('note.shareOrExport')}
              </button>
              <button
                type="button"
                role="menuitem"
                onClick={() => {
                  close();
                  setDialog('delete');
                }}
              >
                <Icon name="trash" small />
                {t('note.deleteNote')}
              </button>
            </>
          )}
        </Menu>
      </header>

      {!writable ? (
        <div className="lb-nrec" role="region" aria-label={t('note.recovery')}>
          <span>{t('note.isStatus', {status: fileStatusLabel(note.fileStatus)})}</span>
          <button className="lb-btn" type="button" onClick={() => void restoreCached()}>
            {t('note.restoreCached')}
          </button>
          <button className="lb-btn g" type="button" onClick={() => void removeMissing()}>
            {t('note.removeFromWorkspace')}
          </button>
        </div>
      ) : null}

      <div className="lb-nviews">
        {view(
          'note',
          <NoteSheet
            note={note}
            tags={tags}
            placement={placement}
            onChange={onChange}
            onCreateTag={onCreateTag}
            onDetachTag={onDetachTag}
            onSelectionChange={onSelectionChange}
            onSelectionAction={onOpenAI}
            onOpenNotebook={onOpenNotebook}
          />,
        )}
        {view(
          'summaries',
          <SummariesTab
            key={note.id}
            noteId={note.id}
            revision={revisionOf('summaries')}
            onGenerate={onOpenAI ? () => onOpenAI() : undefined}
            onError={onError}
          />,
        )}
        {view(
          'flashcards',
          <div className="lb-scroll">
            <div className="lb-page">
              <FlashcardEditor
                key={note.id}
                noteId={note.id}
                placementLabel={placementLabel}
                refreshKey={revisionOf('flashcards')}
                onError={onError}
                onStartReview={onStartReview}
                newCardRequested={newCardRequested}
                onNewCardOpened={onNewCardOpened}
                onGenerate={onOpenAI ? () => onOpenAI() : undefined}
              />
            </div>
          </div>,
        )}
        {view(
          'quiz',
          ownQuiz && ownQuiz.noteId === note.id ? (
            <QuizRun
              key={ownQuiz.run}
              noteId={note.id}
              source={ownQuiz.source}
              onError={onError}
              onExit={() => setOwnQuiz(null)}
              onOpenNote={() => {
                setOwnQuiz(null);
                selectTab('note');
              }}
            />
          ) : (
            <div className="lb-scroll">
              <div className="lb-page">
                <QuizTab
                  key={note.id}
                  noteId={note.id}
                  refreshKey={revisionOf('quiz')}
                  onError={onError}
                  onGenerate={onGenerateQuiz}
                  onRun={
                    onRunQuiz ??
                    ((source) => setOwnQuiz((current) => ({noteId: note.id, source, run: (current?.run ?? 0) + 1})))
                  }
                />
              </div>
            </div>
          ),
        )}
      </div>

      {dialog === 'move' && onMove ? (
        <MoveNoteDialog
          notebooks={notebooks}
          placement={placement}
          onMove={async (notebook, section) => {
            const failure = await onMove(notebook, section);
            if (!failure) setDialog(null);
            return failure;
          }}
          onClose={() => setDialog(null)}
        />
      ) : null}
      {dialog === 'export' ? (
        <ExportNoteDialog onExport={(kind) => void exportAs(kind)} onClose={() => setDialog(null)} />
      ) : null}
      {dialog === 'delete' ? (
        <ConfirmDialog
          title={t('note.deleteTitle')}
          confirmLabel={t('note.deleteNote')}
          icon="trash"
          onConfirm={() => {
            setDialog(null);
            onDelete();
          }}
          onClose={() => setDialog(null)}
        >
          {t('note.deleteBody', {title: note.title || t('common.untitled')})}
        </ConfirmDialog>
      ) : null}
    </section>
  );
}
