import {useId, useState} from 'react';
import type {ReactNode} from 'react';
import {t as translate, useT} from '../../i18n';
import type {MessageKey} from '../../i18n';
import type {Notebook} from '../../lib/notebooks';
import {joinNames, looseNotes} from '../../lib/notebooks';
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

const SOURCES: {kind: ImportKind; icon: IconName; title: MessageKey; hint: MessageKey}[] = [
  {kind: 'folder', icon: 'folder', title: 'importing.sourceFolder', hint: 'importing.sourceFolderHint'},
  {kind: 'file', icon: 'note', title: 'importing.sourceFile', hint: 'importing.sourceFileHint'},
  {kind: 'pdf', icon: 'bookOpen', title: 'importing.sourcePdf', hint: 'importing.sourcePdfHint'},
];

/**
 * The import dialog, the same one from the source to the result. It only
 * draws the step it is given; `useImportFlow` owns what happens.
 */
export function ImportDialog({flow, notebooks, onOpenNotebooks, onOpenNote}: ImportDialogProps) {
  const t = useT();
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
            <Header id={titleId} title={t('importing.title')} onClose={flow.closeDialog} />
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
                    <b>{t(source.title)}</b> <span className="lb-lbl">{t(source.hint)}</span>
                  </span>
                </button>
              ))}
            </div>
            <p className="lb-lbl">{t('importing.copyNote')}</p>
          </>
        );
      case 'scanning':
        return (
          <>
            <Header id={titleId} title={t('importing.reading', {name: state.name})} />
            <div className="lb-impp">
              <div className="lb-progt ind" role="progressbar" aria-label={t('importing.readingBar')}>
                <span className="lb-progv" />
              </div>
              <p className="lb-lbl" aria-live="polite">
                {t('importing.counting')}
              </p>
            </div>
            <div className="lb-dlga">
              <button className="lb-btn g" type="button" data-autofocus onClick={flow.back}>
                {t('importing.cancel')}
              </button>
            </div>
          </>
        );
      case 'folder':
        return <FolderConfirm titleId={titleId} flow={flow} state={state} />;
      case 'folderEmpty':
        return (
          <>
            <Header id={titleId} title={t('importing.importFolder')} onClose={flow.closeDialog} />
            <Picked
              name={state.name}
              detail={t('importing.noMarkdown')}
              icon="folder"
              onChange={() => void flow.pick('folder')}
            />
            <p className="lb-lbl">{t('importing.nothingToImport')}</p>
            <Actions>
              <button className="lb-btn p" type="button" data-autofocus onClick={() => void flow.pick('folder')}>
                <Icon name="folder" small />
                {t('importing.chooseAnotherFolder')}
              </button>
              <BackButton onBack={flow.back} />
            </Actions>
          </>
        );
      case 'file':
        return (
          <>
            <Header id={titleId} title={t('importing.importFile')} onClose={flow.closeDialog} />
            <Picked
              name={state.name}
              detail={fileKind(state.name)}
              icon="note"
              onChange={() => void flow.pick('file')}
            />
            <NotebookSelect notebooks={notebooks} value={state.notebook} onChange={flow.setNotebook} />
            <div className="lb-impsay">
              <p className="lb-lbl">{t('importing.copyNote')}</p>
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
            <Header id={titleId} title={t('importing.importPdf')} onClose={flow.closeDialog} />
            <Picked
              name={state.name}
              detail={t('importing.pdfHasText', {
                withText: state.pagesWithText,
                pages: t('common.page', {count: state.pages}),
              })}
              icon="bookOpen"
              onChange={() => void flow.pick('pdf')}
            />
            <NotebookSelect notebooks={notebooks} value={state.notebook} onChange={flow.setNotebook} />
            <div className="lb-impsay">
              <p className="lb-lbl">
                {state.pagesWithText < state.pages ? t('importing.pagesWithoutText') : ''}
                {t('importing.copyNote')}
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
            <Header id={titleId} title={t('importing.importPdf')} onClose={flow.closeDialog} />
            <Picked
              name={state.name}
              detail={
                state.pages > 0
                  ? t('importing.noTextIn', {pages: t('common.page', {count: state.pages})})
                  : t('importing.noText')
              }
              icon="bookOpen"
              onChange={() => void flow.pick('pdf')}
            />
            <p className="lb-lbl">{t('importing.pdfScanned')}</p>
            <Actions>
              <button className="lb-btn p" type="button" data-autofocus onClick={() => void flow.pick('pdf')}>
                <Icon name="bookOpen" small />
                {t('importing.chooseAnotherPdf')}
              </button>
              <BackButton onBack={flow.back} />
            </Actions>
          </>
        );
      case 'copying':
        return (
          <>
            <Header id={titleId} title={t('importing.importingName', {name: state.name})} />
            <div className="lb-impp">
              <div className="lb-progt ind" role="progressbar" aria-label={t('importing.importProgress')}>
                <span className="lb-progv" />
              </div>
              <p className="lb-lbl" aria-live="polite">
                {t('importing.copyingNote')}
              </p>
            </div>
          </>
        );
      case 'progress':
        return <Progress titleId={titleId} flow={flow} state={state} />;
      case 'stopped':
        return (
          <>
            <Header id={titleId} title={t('importing.stopped')} />
            <p className="lb-lbl">
              {t('importing.stoppedBody', {
                imported: t('common.note', {count: state.outcome.imported}),
                notImported: state.outcome.total - state.outcome.imported,
              })}
            </p>
            <ResultActions onOpenNotebooks={() => done(onOpenNotebooks)} onDone={() => done()} />
          </>
        );
      case 'done':
        return (
          <>
            <Header
              id={titleId}
              title={t('importing.importedNotes', {notes: t('common.note', {count: state.outcome.imported})})}
            />
            <p className="lb-lbl">{placedSummary(state.outcome)}</p>
            <Skipped outcome={state.outcome} />
            <ResultActions onOpenNotebooks={() => done(onOpenNotebooks)} onDone={() => done()} />
          </>
        );
      case 'noteDone':
        return (
          <>
            <Header id={titleId} title={t('importing.importedTitle', {title: state.title})} />
            <p className="lb-lbl">{t('importing.itsIn', {place: state.notebook || looseNotes()})}</p>
            <Actions>
              <button
                className="lb-btn p"
                type="button"
                data-autofocus
                onClick={() => done(() => onOpenNote(state.noteId))}
              >
                {t('importing.openNote')}
              </button>
              <button className="lb-btn g" type="button" onClick={() => done()}>
                {t('importing.done')}
              </button>
            </Actions>
          </>
        );
      case 'failed':
        return (
          <>
            <Header id={titleId} title={t('importing.nothingImported')} />
            <p className="lb-lbl">{failureText(state)}</p>
            {state.message ? <p className="lb-lbl lb-tt2">{state.message}</p> : null}
            <Actions>
              <button className="lb-btn p" type="button" data-autofocus onClick={() => void flow.pick(state.kind)}>
                {t('importing.tryAgain')}
              </button>
              <button className="lb-btn g" type="button" onClick={() => done()}>
                {t('importing.done')}
              </button>
            </Actions>
          </>
        );
    }
  }
}

function fileKind(name: string): string {
  return /\.txt$/i.test(name) ? translate('importing.textFile') : translate('importing.markdownFile');
}

function failureText(state: Extract<ImportStep, {step: 'failed'}>): string {
  const where = translate(state.kind === 'folder' ? 'importing.theFolder' : 'importing.theFile');
  return translate('importing.couldNotRead', {what: state.name || where, where});
}

function placedSummary(outcome: FolderOutcome): string {
  const parts: string[] = [];
  if (outcome.notebooks.length > 0) {
    parts.push(
      translate('importing.newNotebooks', {count: outcome.notebooks.length, names: joinNames(outcome.notebooks)}),
    );
  }
  if (outcome.looseNotes > 0) {
    parts.push(
      translate('importing.looseWent', {
        notes: translate('common.note', {count: outcome.looseNotes}),
        loose: looseNotes(),
      }),
    );
  }
  return parts.join(' ');
}

function Header({id, title, onClose}: {id: string; title: string; onClose?: () => void}) {
  const t = useT();
  return (
    <div className="lb-dlgh">
      <h2 className="lb-h2" id={id}>
        {title}
      </h2>
      {onClose ? (
        <button
          className="lb-ib"
          type="button"
          aria-label={t('importing.close')}
          title={t('importing.close')}
          onClick={onClose}
        >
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
  const t = useT();
  return (
    <button className="lb-btn g" type="button" onClick={onBack}>
      <Icon name="arrowLeft" small />
      {t('importing.back')}
    </button>
  );
}

function ImportNoteButton({onConfirm}: {onConfirm: () => void}) {
  const t = useT();
  return (
    <button className="lb-btn p" type="button" data-autofocus onClick={onConfirm}>
      <Icon name="download" small />
      {t('importing.importNote')}
    </button>
  );
}

function ResultActions({onOpenNotebooks, onDone}: {onOpenNotebooks: () => void; onDone: () => void}) {
  const t = useT();
  return (
    <Actions>
      <button className="lb-btn p" type="button" data-autofocus onClick={onOpenNotebooks}>
        {t('importing.openNotebooks')}
      </button>
      <button className="lb-btn g" type="button" onClick={onDone}>
        {t('importing.done')}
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
  const t = useT();
  return (
    <div className="lb-imph">
      <p className="lb-lbl">
        <b className="lb-tt">{name}</b>
        <br />
        {detail}
      </p>
      <button className="lb-btn g" type="button" onClick={onChange}>
        <Icon name={icon} small />
        {t('importing.change')}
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
  const t = useT();
  const id = useId();
  const names = notebooks
    .filter((notebook) => !notebook.loose)
    .map((notebook) => notebook.name)
    .sort((a, b) => a.localeCompare(b));
  return (
    <div className="lb-field">
      <label htmlFor={id}>{t('importing.notebook')}</label>
      <select className="lb-in" id={id} value={value} onChange={(event) => onChange(event.target.value)}>
        <option value="">{looseNotes()}</option>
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
  const t = useT();
  const groupId = useId();
  const {plan, mode} = state;
  const canSplit = plan.perFolder.length > 0;
  return (
    <>
      <Header id={titleId} title={t('importing.importFolder')} onClose={flow.closeDialog} />
      <Picked
        name={plan.name}
        detail={t('importing.folderCounts', {
          notes: t('common.markdownNote', {count: plan.notes}),
          folders: t('common.folder', {count: plan.folders}),
        })}
        icon="folder"
        onChange={() => void flow.pick('folder')}
      />
      {canSplit ? (
        <div className="lb-field">
          <span className="lb-lbl" id={`${groupId}-label`}>
            {t('importing.organize')}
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
              {t('importing.perFolder')}
            </label>
            <label>
              <input type="radio" name={groupId} checked={mode === 'single'} onChange={() => flow.setMode('single')} />
              {t('importing.oneNotebook')}
            </label>
          </div>
        </div>
      ) : null}
      <div className="lb-impsay" id={`${groupId}-say`} aria-live="polite">
        {mode === 'per-folder' ? <PerFolderSay plan={plan} /> : <SingleSay plan={plan} />}
        <p className="lb-lbl">
          {mode === 'per-folder' && plan.looseNotes > 0
            ? t('importing.looseTop', {count: plan.looseNotes, loose: looseNotes()})
            : ''}
          {t('importing.copyNote')}
        </p>
      </div>
      <Actions>
        <button className="lb-btn p" type="button" data-autofocus onClick={() => void flow.confirm()}>
          <Icon name="download" small />
          {t('importing.importCount', {notes: t('common.note', {count: plan.notes})})}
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
  const t = useT();
  const folders = plan.perFolder.map((entry) => entry.folder);
  const taken = renamed(plan.perFolder);
  return (
    <>
      <p className="lb-lbl">{t('importing.becomesNotebook', {count: folders.length, names: joinNames(folders)})}</p>
      {taken.length > 0 ? (
        <p className="lb-lbl lb-tt2">
          {taken.length === 1
            ? t('importing.takenOne', {folder: taken[0].folder, name: taken[0].name})
            : t('importing.takenMany', {names: joinNames(taken.map((entry) => entry.name))})}
        </p>
      ) : null}
    </>
  );
}

function SingleSay({plan}: {plan: FolderPlan}) {
  const t = useT();
  const taken = renamed([plan.single]);
  return (
    <>
      <p className="lb-lbl">{t('importing.singleSay')}</p>
      {taken.length > 0 ? (
        <p className="lb-lbl lb-tt2">{t('importing.takenOne', {folder: plan.single.folder, name: plan.single.name})}</p>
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
  const t = useT();
  const percent = state.total > 0 ? Math.min(100, Math.round((state.current / state.total) * 100)) : 0;
  return (
    <>
      <Header id={titleId} title={t('importing.importingName', {name: state.name})} />
      <div className="lb-impp">
        <div
          className="lb-progt"
          role="progressbar"
          aria-label={t('importing.importProgress')}
          aria-valuemin={0}
          aria-valuemax={100}
          aria-valuenow={percent}
        >
          <span className="lb-progv" style={{width: `${percent}%`}} />
        </div>
        <p className="lb-lbl" aria-live="polite">
          {state.stopping
            ? t('importing.stopping')
            : t('importing.progressOf', {current: state.current, notes: t('common.note', {count: state.total})})}
        </p>
      </div>
      <p className="lb-lbl">{t('importing.keepUsing')}</p>
      <Actions>
        <button className="lb-btn p" type="button" data-autofocus onClick={flow.closeDialog}>
          {t('importing.continueBackground')}
        </button>
        <button className="lb-btn g" type="button" disabled={state.stopping} onClick={flow.stop}>
          {t('importing.stopImport')}
        </button>
      </Actions>
    </>
  );
}

function Skipped({outcome}: {outcome: FolderOutcome}) {
  const t = useT();
  const [open, setOpen] = useState(true);
  const listId = useId();
  if (outcome.skippedCount === 0) return null;
  const hidden = outcome.skippedCount - outcome.skipped.length;
  return (
    <div className="lb-impsk">
      <button type="button" aria-expanded={open} aria-controls={listId} onClick={() => setOpen((current) => !current)}>
        <Icon name="chevronDown" small />
        {t('importing.skipped', {files: t('common.file', {count: outcome.skippedCount})})}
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
              <span className="lb-lbl">{t('importing.andMore', {count: hidden})}</span>
            </li>
          ) : null}
        </ul>
      ) : null}
    </div>
  );
}
