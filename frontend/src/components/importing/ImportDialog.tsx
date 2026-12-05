import {useId, useState} from 'react';
import type {ReactNode} from 'react';
import type {Notebook} from '../../lib/notebooks';
import {LOOSE_NOTES, countLabel, joinNames} from '../../lib/notebooks';
import {Icon} from '../ui/Icon';
import type {IconName} from '../ui/Icon';
import {Modal} from '../ui/Modal';
import type {FolderOutcome, FolderPlan, ImportFlow, ImportKind, ImportStep, PlannedNotebook} from './useImportFlow';

type ImportDialogProps = {
  flow: ImportFlow;
  notebooks: Notebook[];
  onOpenNotebooks: () => void;
  onOpenNote: (id: number) => void;
};

const COPY_NOTE = 'Logbook makes a copy. Your originals are never changed.';

const SOURCES: {kind: ImportKind; icon: IconName; title: string; hint: string}[] = [
  {kind: 'folder', icon: 'folder', title: 'Obsidian vault or folder', hint: 'Its folders can become notebooks.'},
  {kind: 'file', icon: 'note', title: 'TXT or Markdown', hint: 'One file becomes one note.'},
  {kind: 'pdf', icon: 'bookOpen', title: 'PDF', hint: "One file becomes one note. Scanned pages can't be read."},
];

/**
 * The import dialog, the same one from the source to the result. It only
 * draws the step it is given; `useImportFlow` owns what happens.
 */
export function ImportDialog({flow, notebooks, onOpenNotebooks, onOpenNote}: ImportDialogProps) {
  const titleId = useId();
  const {state} = flow;

  function done(after?: () => void) {
    flow.closeDialog();
    after?.();
  }

  return (
    <Modal labelledBy={titleId} onClose={flow.closeDialog} focusKey={state.step}>
      {renderStep()}
    </Modal>
  );

  function renderStep(): ReactNode {
    switch (state.step) {
      case 'source':
        return (
          <>
            <Header id={titleId} title="Import" onClose={flow.closeDialog} />
            <div className="lb-list impl">
              {SOURCES.map((source, index) => (
                <button
                  className="lb-act"
                  type="button"
                  key={source.kind}
                  data-autofocus={index === 0 ? true : undefined}
                  onClick={() => void flow.pick(source.kind)}
                >
                  <Icon name={source.icon} />
                  <span>
                    <b>{source.title}</b> <span className="lb-lbl">{source.hint}</span>
                  </span>
                </button>
              ))}
            </div>
            <p className="lb-lbl">{COPY_NOTE}</p>
          </>
        );
      case 'scanning':
        return (
          <>
            <Header id={titleId} title={`Reading ${state.name}`} />
            <div className="lb-impp">
              <div className="lb-progt ind" role="progressbar" aria-label="Reading">
                <span className="lb-progv" />
              </div>
              <p className="lb-lbl" aria-live="polite">
                Counting what is in it.
              </p>
            </div>
            <div className="lb-dlga">
              <button className="lb-btn g" type="button" data-autofocus onClick={flow.back}>
                Cancel
              </button>
            </div>
          </>
        );
      case 'folder':
        return <FolderConfirm titleId={titleId} flow={flow} state={state} />;
      case 'folderEmpty':
        return (
          <>
            <Header id={titleId} title="Import folder" onClose={flow.closeDialog} />
            <Picked
              name={state.name}
              detail="No Markdown notes in this folder"
              icon="folder"
              onChange={() => void flow.pick('folder')}
            />
            <p className="lb-lbl">There is nothing to import from here. Choose a folder that has .md files in it.</p>
            <Actions>
              <button className="lb-btn p" type="button" data-autofocus onClick={() => void flow.pick('folder')}>
                <Icon name="folder" small />
                Choose another folder
              </button>
              <BackButton onBack={flow.back} />
            </Actions>
          </>
        );
      case 'file':
        return (
          <>
            <Header id={titleId} title="Import TXT or Markdown" onClose={flow.closeDialog} />
            <Picked
              name={state.name}
              detail={fileKind(state.name)}
              icon="note"
              onChange={() => void flow.pick('file')}
            />
            <NotebookSelect notebooks={notebooks} value={state.notebook} onChange={flow.setNotebook} />
            <div className="lb-impsay">
              <p className="lb-lbl">{COPY_NOTE}</p>
            </div>
            <Actions>
              <ImportNoteButton onConfirm={() => void flow.confirm()} />
              <BackButton onBack={flow.back} />
            </Actions>
          </>
        );
      case 'pdf':
        return (
          <>
            <Header id={titleId} title="Import PDF" onClose={flow.closeDialog} />
            <Picked
              name={state.name}
              detail={`${state.pagesWithText} of ${countLabel(state.pages, 'page')} have text`}
              icon="bookOpen"
              onChange={() => void flow.pick('pdf')}
            />
            <NotebookSelect notebooks={notebooks} value={state.notebook} onChange={flow.setNotebook} />
            <div className="lb-impsay">
              <p className="lb-lbl">
                {state.pagesWithText < state.pages ? "Pages without text can't be read, so they are left out. " : ''}
                {COPY_NOTE}
              </p>
            </div>
            <Actions>
              <ImportNoteButton onConfirm={() => void flow.confirm()} />
              <BackButton onBack={flow.back} />
            </Actions>
          </>
        );
      case 'pdfEmpty':
        return (
          <>
            <Header id={titleId} title="Import PDF" onClose={flow.closeDialog} />
            <Picked
              name={state.name}
              detail={state.pages > 0 ? `No text found in ${countLabel(state.pages, 'page')}` : 'No text found'}
              icon="bookOpen"
              onChange={() => void flow.pick('pdf')}
            />
            <p className="lb-lbl">This PDF looks scanned, so Logbook has no text to import from it.</p>
            <Actions>
              <button className="lb-btn p" type="button" data-autofocus onClick={() => void flow.pick('pdf')}>
                <Icon name="bookOpen" small />
                Choose another PDF
              </button>
              <BackButton onBack={flow.back} />
            </Actions>
          </>
        );
      case 'copying':
        return (
          <>
            <Header id={titleId} title={`Importing ${state.name}`} />
            <div className="lb-impp">
              <div className="lb-progt ind" role="progressbar" aria-label="Import progress">
                <span className="lb-progv" />
              </div>
              <p className="lb-lbl" aria-live="polite">
                Copying the note.
              </p>
            </div>
          </>
        );
      case 'progress':
        return <Progress titleId={titleId} flow={flow} state={state} />;
      case 'stopped':
        return (
          <>
            <Header id={titleId} title="Import stopped" />
            <p className="lb-lbl">
              {countLabel(state.outcome.imported, 'note')} imported, {state.outcome.total - state.outcome.imported} not
              imported. The imported notes stay in your notebooks. Your originals were not changed.
            </p>
            <ResultActions onOpenNotebooks={() => done(onOpenNotebooks)} onDone={() => done()} />
          </>
        );
      case 'done':
        return (
          <>
            <Header id={titleId} title={`Imported ${countLabel(state.outcome.imported, 'note')}`} />
            <p className="lb-lbl">{placedSummary(state.outcome)}</p>
            <Skipped outcome={state.outcome} />
            <ResultActions onOpenNotebooks={() => done(onOpenNotebooks)} onDone={() => done()} />
          </>
        );
      case 'noteDone':
        return (
          <>
            <Header id={titleId} title={`Imported ${state.title}`} />
            <p className="lb-lbl">It's in {state.notebook || LOOSE_NOTES}.</p>
            <Actions>
              <button
                className="lb-btn p"
                type="button"
                data-autofocus
                onClick={() => done(() => onOpenNote(state.noteId))}
              >
                Open note
              </button>
              <button className="lb-btn g" type="button" onClick={() => done()}>
                Done
              </button>
            </Actions>
          </>
        );
      case 'failed':
        return (
          <>
            <Header id={titleId} title="Nothing imported" />
            <p className="lb-lbl">{failureText(state)}</p>
            {state.message ? <p className="lb-lbl lb-tt2">{state.message}</p> : null}
            <Actions>
              <button className="lb-btn p" type="button" data-autofocus onClick={() => void flow.pick(state.kind)}>
                Try again
              </button>
              <button className="lb-btn g" type="button" onClick={() => done()}>
                Done
              </button>
            </Actions>
          </>
        );
    }
  }
}

function fileKind(name: string): string {
  return /\.txt$/i.test(name) ? 'Text file' : 'Markdown file';
}

function failureText(state: Extract<ImportStep, {step: 'failed'}>): string {
  const what = state.name || (state.kind === 'folder' ? 'the folder' : 'the file');
  const where = state.kind === 'folder' ? 'folder' : 'file';
  return `Logbook couldn't read ${what}, so nothing was copied. Check that the ${where} is still there, then try again.`;
}

function placedSummary(outcome: FolderOutcome): string {
  const parts: string[] = [];
  if (outcome.notebooks.length > 0) {
    parts.push(`New ${outcome.notebooks.length === 1 ? 'notebook' : 'notebooks'}: ${joinNames(outcome.notebooks)}.`);
  }
  if (outcome.looseNotes > 0) {
    parts.push(`${countLabel(outcome.looseNotes, 'note')} went to ${LOOSE_NOTES}.`);
  }
  return parts.join(' ');
}

function Header({id, title, onClose}: {id: string; title: string; onClose?: () => void}) {
  return (
    <div className="lb-dlgh">
      <h2 className="lb-h2" id={id}>
        {title}
      </h2>
      {onClose ? (
        <button className="lb-ib" type="button" aria-label="Close" title="Close" onClick={onClose}>
          <Icon name="close" small />
        </button>
      ) : null}
    </div>
  );
}

function Actions({children}: {children: ReactNode}) {
  return <div className="lb-dlga">{children}</div>;
}

function BackButton({onBack}: {onBack: () => void}) {
  return (
    <button className="lb-btn g" type="button" onClick={onBack}>
      <Icon name="arrowLeft" small />
      Back
    </button>
  );
}

function ImportNoteButton({onConfirm}: {onConfirm: () => void}) {
  return (
    <button className="lb-btn p" type="button" data-autofocus onClick={onConfirm}>
      <Icon name="download" small />
      Import note
    </button>
  );
}

function ResultActions({onOpenNotebooks, onDone}: {onOpenNotebooks: () => void; onDone: () => void}) {
  return (
    <Actions>
      <button className="lb-btn p" type="button" data-autofocus onClick={onOpenNotebooks}>
        Open notebooks
      </button>
      <button className="lb-btn g" type="button" onClick={onDone}>
        Done
      </button>
    </Actions>
  );
}

type PickedProps = {
  name: string;
  detail: string;
  icon: IconName;
  onChange: () => void;
};

/** What was picked, with the way to pick something else. */
function Picked({name, detail, icon, onChange}: PickedProps) {
  return (
    <div className="lb-imph">
      <p className="lb-lbl">
        <b className="lb-tt">{name}</b>
        <br />
        {detail}
      </p>
      <button className="lb-btn g" type="button" onClick={onChange}>
        <Icon name={icon} small />
        Change
      </button>
    </div>
  );
}

type NotebookSelectProps = {
  notebooks: Notebook[];
  value: string;
  onChange: (notebook: string) => void;
};

function NotebookSelect({notebooks, value, onChange}: NotebookSelectProps) {
  const id = useId();
  const names = notebooks
    .filter((notebook) => !notebook.loose)
    .map((notebook) => notebook.name)
    .sort((a, b) => a.localeCompare(b));
  return (
    <div className="lb-field">
      <label htmlFor={id}>Notebook</label>
      <select className="lb-in" id={id} value={value} onChange={(event) => onChange(event.target.value)}>
        <option value="">{LOOSE_NOTES}</option>
        {names.map((name) => (
          <option key={name} value={name}>
            {name}
          </option>
        ))}
      </select>
    </div>
  );
}

type FolderConfirmProps = {
  titleId: string;
  flow: ImportFlow;
  state: Extract<ImportStep, {step: 'folder'}>;
};

function FolderConfirm({titleId, flow, state}: FolderConfirmProps) {
  const groupId = useId();
  const {plan, mode} = state;
  const canSplit = plan.perFolder.length > 0;
  return (
    <>
      <Header id={titleId} title="Import folder" onClose={flow.closeDialog} />
      <Picked
        name={plan.name}
        detail={`${countLabel(plan.notes, 'Markdown note')} in ${countLabel(plan.folders, 'folder')}`}
        icon="folder"
        onChange={() => void flow.pick('folder')}
      />
      {canSplit ? (
        <div className="lb-field">
          <span className="lb-lbl" id={`${groupId}-label`}>
            Organize
          </span>
          <div
            className="lb-seg"
            role="radiogroup"
            aria-labelledby={`${groupId}-label`}
            aria-describedby={`${groupId}-say`}
          >
            <label>
              <input
                type="radio"
                name={groupId}
                checked={mode === 'per-folder'}
                onChange={() => flow.setMode('per-folder')}
              />
              A notebook per folder
            </label>
            <label>
              <input type="radio" name={groupId} checked={mode === 'single'} onChange={() => flow.setMode('single')} />
              One notebook
            </label>
          </div>
        </div>
      ) : null}
      <div className="lb-impsay" id={`${groupId}-say`} aria-live="polite">
        {mode === 'per-folder' ? <PerFolderSay plan={plan} /> : <SingleSay plan={plan} />}
        <p className="lb-lbl">
          {mode === 'per-folder' && plan.looseNotes > 0
            ? `${countLabel(plan.looseNotes, 'note')} at the top of the folder ${plan.looseNotes === 1 ? 'goes' : 'go'} to ${LOOSE_NOTES}. `
            : ''}
          {COPY_NOTE}
        </p>
      </div>
      <Actions>
        <button className="lb-btn p" type="button" data-autofocus onClick={() => void flow.confirm()}>
          <Icon name="download" small />
          Import {countLabel(plan.notes, 'note')}
        </button>
        <BackButton onBack={flow.back} />
      </Actions>
    </>
  );
}

function renamed(planned: PlannedNotebook[]): PlannedNotebook[] {
  return planned.filter((entry) => entry.name !== entry.folder);
}

function PerFolderSay({plan}: {plan: FolderPlan}) {
  const folders = plan.perFolder.map((entry) => entry.folder);
  const taken = renamed(plan.perFolder);
  return (
    <>
      <p className="lb-lbl">
        {joinNames(folders)} {folders.length === 1 ? 'becomes a notebook. Its' : 'become notebooks. Their'} subfolders
        become sections.
      </p>
      {taken.length > 0 ? (
        <p className="lb-lbl lb-tt2">
          {taken.length === 1
            ? `You already have a ${taken[0].folder} notebook, so the new one is called ${taken[0].name}.`
            : `You already have notebooks with these names, so the new ones are called ${joinNames(taken.map((entry) => entry.name))}.`}
        </p>
      ) : null}
    </>
  );
}

function SingleSay({plan}: {plan: FolderPlan}) {
  const taken = renamed([plan.single]);
  return (
    <>
      <p className="lb-lbl">Everything goes into one notebook. Its folders become sections.</p>
      {taken.length > 0 ? (
        <p className="lb-lbl lb-tt2">
          You already have a {plan.single.folder} notebook, so the new one is called {plan.single.name}.
        </p>
      ) : null}
    </>
  );
}

type ProgressProps = {
  titleId: string;
  flow: ImportFlow;
  state: Extract<ImportStep, {step: 'progress'}>;
};

function Progress({titleId, flow, state}: ProgressProps) {
  const percent = state.total > 0 ? Math.min(100, Math.round((state.current / state.total) * 100)) : 0;
  return (
    <>
      <Header id={titleId} title={`Importing ${state.name}`} />
      <div className="lb-impp">
        <div
          className="lb-progt"
          role="progressbar"
          aria-label="Import progress"
          aria-valuemin={0}
          aria-valuemax={100}
          aria-valuenow={percent}
        >
          <span className="lb-progv" style={{width: `${percent}%`}} />
        </div>
        <p className="lb-lbl" aria-live="polite">
          {state.stopping ? 'Stopping…' : `${state.current} of ${countLabel(state.total, 'note')}`}
        </p>
      </div>
      <p className="lb-lbl">You can keep using Logbook while this runs. Stopping keeps the notes already imported.</p>
      <Actions>
        <button className="lb-btn p" type="button" data-autofocus onClick={flow.closeDialog}>
          Continue in background
        </button>
        <button className="lb-btn g" type="button" disabled={state.stopping} onClick={flow.stop}>
          Stop import
        </button>
      </Actions>
    </>
  );
}

function Skipped({outcome}: {outcome: FolderOutcome}) {
  const [open, setOpen] = useState(true);
  const listId = useId();
  if (outcome.skippedCount === 0) return null;
  const hidden = outcome.skippedCount - outcome.skipped.length;
  return (
    <div className="lb-impsk">
      <button type="button" aria-expanded={open} aria-controls={listId} onClick={() => setOpen((current) => !current)}>
        <Icon name="chevronDown" small />
        {countLabel(outcome.skippedCount, 'file')} skipped
      </button>
      {open ? (
        <ul id={listId}>
          {outcome.skipped.map((file) => (
            <li key={file.path}>
              <span>{file.path}</span>
              <span className="lb-lbl">{file.reason}</span>
            </li>
          ))}
          {hidden > 0 ? (
            <li>
              <span className="lb-lbl">and {hidden} more</span>
            </li>
          ) : null}
        </ul>
      ) : null}
    </div>
  );
}
