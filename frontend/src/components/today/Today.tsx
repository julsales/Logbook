import {useId} from 'react';
import {t as translate, tRich, useT} from '../../i18n';
import type {Notebook, NotePlacement} from '../../lib/notebooks';
import {colorClass, longDate, notebookTitle, shortDate, todayStrip} from '../../lib/notebooks';
import {NoteActionsMenu} from '../note/NoteActionsMenu';
import {FavoriteToggle} from '../notebooks/FavoriteToggle';
import {NotebookIcon} from '../notebooks/NotebookIcon';
import type {NoteSummary} from '../types';
import {Icon} from '../ui/Icon';
import {Loading, Skeleton} from '../ui/Skeleton';

/** A model that is downloading; `percent` is -1 while the size is unknown. */
export type ModelDownload = {
  model: string;
  percent: number;
};

type TodayProps = {
  /** True while the notes and notebooks are still being read. */
  loading?: boolean;
  /** Every note, newest first. */
  notes: NoteSummary[];
  notebooks: Notebook[];
  placements: Map<number, NotePlacement>;
  /** Cards due for review; undefined while it is not known. */
  dueCount?: number;
  modelDownload?: ModelDownload | null;
  today?: Date;
  onNewNote: () => void;
  onImport: () => void;
  onOpenNote: (id: number) => void;
  onReview: () => void;
  onOpenNotebook: (notebook: Notebook) => void;
  onAllNotebooks: () => void;
  onToggleFavorite: (notebook: Notebook) => void;
  /** Opens the Move to… picker for a recent note. */
  onMoveNote?: (noteId: number) => void;
  /** Moves a recent note to the trash. */
  onDeleteNote?: (noteId: number) => void;
};

const RECENT_NOTES = 4;

/** The home screen: pick up the last note, review, the notebooks, recent notes. */
export function Today(props: TodayProps) {
  const t = useT();
  const hasNotebooks = props.notebooks.some((notebook) => !notebook.loose);
  if (!props.loading && props.notes.length === 0 && !hasNotebooks) return <TodayEmpty {...props} />;

  const {notes, notebooks, placements, dueCount, today = new Date()} = props;
  const lastNote = notes[0];
  const strip = todayStrip(notebooks);

  return (
    <div className="lb-scroll">
      <div className="lb-page">
        <header className="lb-ph">
          <div className="lb-pht">
            <p className="lb-eyebrow">{t('library.overview')}</p>
            <h1 className="lb-h1">{t('library.today')}</h1>
            <p className="lb-lbl">{longDate(today)}</p>
          </div>
          <button className="lb-btn" type="button" onClick={props.onNewNote}>
            <Icon name="plus" small />
            {t('library.newNote')}
          </button>
        </header>

        {props.loading ? (
          <TodayLoading />
        ) : (
          <div className="lb-hgrid">
            <section className="lb-hk" aria-label={t('library.pickUp')}>
              <div className="lb-hka">
                {lastNote ? (
                  <button className="lb-hp" type="button" onClick={() => props.onOpenNote(lastNote.id)}>
                    <Icon name="pencil" />
                    <span className="lb-hpt">
                      <b>{t('library.keepWriting')}</b> <span className="lb-lbl">{lastNote.title}</span>
                    </span>
                    <Icon name="chevronRight" small />
                  </button>
                ) : (
                  <button className="lb-hp" type="button" onClick={props.onNewNote}>
                    <Icon name="pencil" />
                    <span className="lb-hpt">
                      <b>{t('library.startWriting')}</b> <span className="lb-lbl">{t('library.aNewNote')}</span>
                    </span>
                    <Icon name="chevronRight" small />
                  </button>
                )}
                <button className="lb-hp rev" type="button" onClick={props.onReview}>
                  <span className="lb-hpt">
                    <b>{t('library.review')}</b> <span className="lb-lbl">{dueLabel(dueCount)}</span>
                  </span>{' '}
                  <span className="lb-btn p">
                    <Icon name="study" small />
                    {t('library.start')}
                  </span>
                </button>
              </div>
              <DeskSketch />
            </section>

            <section className="lb-hsec" aria-labelledby="today-notebooks">
              <div className="lb-hsh">
                <h2 className="lb-h2" id="today-notebooks">
                  {t('library.notebooks')}
                </h2>
                <span className="lb-lbl">{t('library.favoritesFirst')}</span>
              </div>
              <div className="lb-nbs" data-count={strip.length}>
                {strip.map((notebook) => {
                  const title = notebookTitle(notebook);
                  return (
                    <div className="lb-nbi" key={notebook.loose ? '\u0000loose' : notebook.name}>
                      <button className="lb-nbm" type="button" onClick={() => props.onOpenNotebook(notebook)}>
                        <NotebookIcon notebook={notebook} />
                        <span>{title}</span>
                      </button>
                      <FavoriteToggle
                        name={title}
                        favorite={notebook.favorite}
                        onToggle={() => props.onToggleFavorite(notebook)}
                      />
                    </div>
                  );
                })}
                <button className="lb-nbm all" type="button" onClick={props.onAllNotebooks}>
                  <span>{t('library.allNotebooks')}</span>
                  <Icon name="arrowRight" small />
                </button>
              </div>
            </section>

            {notes.length > 0 ? (
              <section className="lb-hsec" aria-labelledby="today-recent">
                <h2 className="lb-h2" id="today-recent">
                  {t('library.recentNotes')}
                </h2>
                <ul className="lb-rg">
                  {notes.slice(0, RECENT_NOTES).map((note) => (
                    <li key={note.id}>
                      <RecentNote
                        note={note}
                        placement={placements.get(note.id)}
                        onOpen={props.onOpenNote}
                        onMove={props.onMoveNote}
                        onDelete={props.onDeleteNote}
                      />
                    </li>
                  ))}
                </ul>
              </section>
            ) : null}
          </div>
        )}
      </div>
    </div>
  );
}

function dueLabel(dueCount: number | undefined): string {
  if (dueCount === undefined) return translate('library.flashcards');
  if (dueCount === 0) return translate('library.noCardsDue');
  return translate('common.cardDue', {count: dueCount});
}

type RecentNoteProps = {
  note: NoteSummary;
  placement?: NotePlacement;
  onOpen: (id: number) => void;
  onMove?: (id: number) => void;
  onDelete?: (id: number) => void;
};

function RecentNote({note, placement, onOpen, onMove, onDelete}: RecentNoteProps) {
  const t = useT();
  const titleId = useId();
  const loose = placement?.loose ?? true;
  const color = loose ? 'neutral' : (placement?.color ?? 'neutral');
  const edited = shortDate(note.updatedAt);
  return (
    <>
      <button className={`lb-rk ${colorClass(color)}`} type="button" onClick={() => onOpen(note.id)}>
        <span className="lb-rks" aria-hidden="true" />
        <NotebookIcon notebook={{color, loose}} />
        <b id={titleId}>{note.title}</b>{' '}
        <span className="lb-lbl">
          <span className="lb-vh">{t('library.notebookLabel')}</span> {placement?.title ?? t('common.looseNotes')}
          {edited ? (
            <>
              {' · '}
              <span className="lb-vh">{t('library.edited')}</span> <time dateTime={note.updatedAt}>{edited}</time>
            </>
          ) : null}
        </span>
      </button>
      {onMove && onDelete ? (
        <NoteActionsMenu describedBy={titleId} onMove={() => onMove(note.id)} onDelete={() => onDelete(note.id)} />
      ) : null}
    </>
  );
}

/** Today before the library is read: bars where the text of each section will be. */
function TodayLoading() {
  const t = useT();
  return (
    <Loading label={t('library.loadingNotes')} className="lb-hgrid">
      <div className="lb-hk">
        <div className="lb-hka">
          <div className="lb-skc">
            <Skeleton lines={2} />
          </div>
          <div className="lb-skc">
            <Skeleton lines={2} />
          </div>
        </div>
      </div>
      <div className="lb-hsec">
        <Skeleton title lines={0} />
        <div className="lb-skg">
          {Array.from({length: 5}, (_, index) => (
            <div className="lb-skc" key={index}>
              <Skeleton lines={1} />
            </div>
          ))}
        </div>
      </div>
      <div className="lb-hsec">
        <Skeleton title lines={0} />
        <div className="lb-skg n4">
          {Array.from({length: 4}, (_, index) => (
            <div className="lb-skc tall" key={index}>
              <Skeleton lines={3} />
            </div>
          ))}
        </div>
      </div>
    </Loading>
  );
}

/** First open after the setup: one question and the two ways to start. */
function TodayEmpty({modelDownload, onNewNote, onImport}: TodayProps) {
  const t = useT();
  return (
    <div className="lb-scroll">
      <section className="lb-emp" aria-labelledby="today-empty">
        <h1 className="lb-h1" id="today-empty">
          {t('library.whatStudying')}
        </h1>
        <p className="lb-lead">{t('library.emptyLead')}</p>
        <div className="lb-list">
          <button className="lb-act pri" type="button" onClick={onNewNote}>
            <Icon name="plus" />
            {t('library.newNote')}
          </button>
          <button className="lb-act" type="button" onClick={onImport}>
            <Icon name="download" />
            {t('library.import')}
          </button>
        </div>
        {modelDownload ? (
          <div className="lb-prog">
            <p className="lb-lbl">
              {tRich('library.downloadingInBackground', {
                model: <span className="lb-mono">{modelDownload.model}</span>,
              })}
            </p>
            <div
              className={`lb-progt${modelDownload.percent < 0 ? ' ind' : ''}`}
              role="progressbar"
              aria-label={t('library.modelDownload')}
              aria-valuemin={0}
              aria-valuemax={100}
              aria-valuenow={modelDownload.percent < 0 ? undefined : modelDownload.percent}
            >
              <span
                className="lb-progv"
                style={modelDownload.percent < 0 ? undefined : {width: `${modelDownload.percent}%`}}
              />
            </div>
          </div>
        ) : null}
      </section>
    </div>
  );
}

/** Two sheets and a pen line: decoration beside the two main actions. */
function DeskSketch() {
  return (
    <svg className="lb-hki" viewBox="0 0 220 120" aria-hidden="true">
      <g transform="rotate(-7 86 62)">
        <rect className="p1" x="48" y="14" width="76" height="96" rx="4" />
        <path className="l" d="M60 34h44M60 46h36" />
      </g>
      <g transform="rotate(5 150 60)">
        <rect className="p2" x="110" y="8" width="84" height="104" rx="4" />
        <path className="m" d="M124 28h22" />
        <path className="l" d="M124 44h56M124 56h48M124 68h36" />
      </g>
      <path className="c" d="M70 100c22-22 40 6 62-10s34-34 62-30" />
      <circle className="o" cx="132" cy="90" r="7" />
      <circle className="d" cx="70" cy="100" r="3.5" />
      <circle className="d" cx="194" cy="60" r="3.5" />
    </svg>
  );
}
