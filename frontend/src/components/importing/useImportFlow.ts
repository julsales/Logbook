import {useCallback, useEffect, useRef, useState} from 'react';
import {
  CancelOperation,
  FolderImportResult,
  ImportFileToNotebook,
  ImportPDFToNotebook,
  InspectPDFImport,
  PickObsidianImportFolder,
  PickPDFImportFile,
  PickTXTImportFile,
  ScanImportFolder,
  StartFolderImport,
} from '../../../wailsjs/go/main/App';
import {onWailsEvent} from '../../lib/wailsEvents';
import {t} from '../../i18n';

export type ImportKind = 'folder' | 'file' | 'pdf';
export type FolderMode = 'per-folder' | 'single';

export type PlannedNotebook = {folder: string; name: string};

export type FolderPlan = {
  name: string;
  notes: number;
  folders: number;
  looseNotes: number;
  single: PlannedNotebook;
  perFolder: PlannedNotebook[];
};

export type SkippedFile = {path: string; reason: string};

export type FolderOutcome = {
  status: 'done' | 'stopped' | 'failed';
  name: string;
  imported: number;
  total: number;
  notebooks: string[];
  looseNotes: number;
  skipped: SkippedFile[];
  skippedCount: number;
};

/** Where the import dialog is. One value from the first screen to the last. */
export type ImportStep =
  | {step: 'source'}
  | {step: 'scanning'; name: string}
  | {step: 'folder'; path: string; plan: FolderPlan; mode: FolderMode}
  | {step: 'folderEmpty'; name: string}
  | {step: 'file'; path: string; name: string; notebook: string}
  | {step: 'pdf'; path: string; name: string; pages: number; pagesWithText: number; notebook: string}
  | {step: 'pdfEmpty'; name: string; pages: number}
  | {step: 'copying'; name: string}
  | {step: 'progress'; jobId: string; name: string; current: number; total: number; stopping: boolean}
  | {step: 'stopped'; outcome: FolderOutcome}
  | {step: 'done'; outcome: FolderOutcome}
  | {step: 'noteDone'; noteId: number; title: string; notebook: string}
  | {step: 'failed'; kind: ImportKind; name: string; message: string};

export type ImportBadge = 'none' | 'running' | 'finished';

export type ImportFlow = {
  open: boolean;
  state: ImportStep;
  badge: ImportBadge;
  /** The Import button's name while the badge shows. */
  badgeLabel: string;
  openDialog: () => void;
  /** Closes the dialog. A running import continues in the background. */
  closeDialog: () => void;
  pick: (kind: ImportKind) => Promise<void>;
  back: () => void;
  setMode: (mode: FolderMode) => void;
  setNotebook: (notebook: string) => void;
  confirm: () => Promise<void>;
  stop: () => void;
};

type OperationPayload = {
  JobID?: string;
  jobId?: string;
  Current?: number;
  current?: number;
  Total?: number;
  total?: number;
};

const SOURCE: ImportStep = {step: 'source'};

/** The last part of a path, whichever separator the system uses. */
export function baseName(path: string): string {
  const parts = path.split(/[\\/]/).filter(Boolean);
  return parts[parts.length - 1] ?? path;
}

function message(err: unknown): string {
  if (err instanceof Error && err.message.trim()) return err.message;
  if (typeof err === 'string' && err.trim()) return err;
  return '';
}

function normalizeOutcome(raw: Partial<FolderOutcome> | null | undefined, name: string): FolderOutcome {
  const status = raw?.status === 'stopped' || raw?.status === 'failed' ? raw.status : 'done';
  return {
    status,
    name: raw?.name || name,
    imported: raw?.imported ?? 0,
    total: raw?.total ?? 0,
    notebooks: raw?.notebooks ?? [],
    looseNotes: raw?.looseNotes ?? 0,
    skipped: raw?.skipped ?? [],
    skippedCount: raw?.skippedCount ?? 0,
  };
}

/**
 * The import dialog's state, kept outside the dialog so a folder import can
 * go on, and end, while the dialog is closed.
 */
export function useImportFlow(onImported: () => void): ImportFlow {
  const [open, setOpen] = useState(false);
  const [state, setState] = useState<ImportStep>(SOURCE);
  const [unseenResult, setUnseenResult] = useState(false);
  const openRef = useRef(open);
  const stateRef = useRef(state);
  // Each pick or scan gets a number; a reply for an older one is dropped.
  const attempt = useRef(0);
  const onImportedRef = useRef(onImported);
  // Jobs that ended before confirm() had their id; confirm() reads them.
  const endedEarly = useRef(new Set<string>());
  openRef.current = open;
  stateRef.current = state;
  onImportedRef.current = onImported;

  useEffect(() => {
    const offProgress = onWailsEvent<OperationPayload>('operation:progress', (payload) => {
      const jobId = payload?.JobID ?? payload?.jobId;
      setState((current) =>
        current.step === 'progress' && current.jobId === jobId
          ? {
              ...current,
              current: payload?.Current ?? payload?.current ?? current.current,
              total: payload?.Total ?? payload?.total ?? current.total,
            }
          : current,
      );
    });
    const offDone = onWailsEvent<OperationPayload>('operation:done', (payload) => {
      const jobId = payload?.JobID ?? payload?.jobId;
      const current = stateRef.current;
      if (current.step !== 'progress' || current.jobId !== jobId) {
        if (jobId && current.step === 'folder') endedEarly.current.add(jobId);
        return;
      }
      void finishFolderImport(current.jobId, current.name);
    });
    return () => {
      offProgress();
      offDone();
    };
  }, []);

  async function finishFolderImport(jobId: string, name: string) {
    let outcome: FolderOutcome;
    try {
      outcome = normalizeOutcome((await FolderImportResult(jobId)) as Partial<FolderOutcome>, name);
    } catch {
      outcome = normalizeOutcome({status: 'failed'}, name);
    }
    onImportedRef.current();
    if (outcome.status === 'failed' || (outcome.status === 'done' && outcome.imported === 0)) {
      setState({step: 'failed', kind: 'folder', name: outcome.name, message: ''});
    } else {
      setState({step: outcome.status, outcome});
    }
    if (!openRef.current) setUnseenResult(true);
  }

  const openDialog = useCallback(() => {
    setOpen(true);
    setUnseenResult(false);
  }, []);

  const closeDialog = useCallback(() => {
    setOpen(false);
    const current = stateRef.current;
    // A running import stays as it is; anything else starts over next time.
    if (current.step === 'progress') return;
    attempt.current += 1;
    setState(SOURCE);
  }, []);

  async function pickFolder() {
    const run = ++attempt.current;
    const path = await PickObsidianImportFolder();
    if (!path || run !== attempt.current) return;
    const name = baseName(path);
    setState({step: 'scanning', name});
    try {
      const plan = (await ScanImportFolder(path)) as FolderPlan;
      if (run !== attempt.current) return;
      if (!plan || plan.notes === 0) {
        setState({step: 'folderEmpty', name: plan?.name || name});
        return;
      }
      const perFolder = plan.perFolder ?? [];
      setState({
        step: 'folder',
        path,
        plan: {...plan, perFolder},
        mode: perFolder.length > 0 ? 'per-folder' : 'single',
      });
    } catch (err) {
      if (run !== attempt.current) return;
      setState({step: 'failed', kind: 'folder', name, message: message(err)});
    }
  }

  async function pickFile() {
    const run = ++attempt.current;
    const path = await PickTXTImportFile();
    if (!path || run !== attempt.current) return;
    const notebook = stateRef.current.step === 'file' ? stateRef.current.notebook : '';
    setState({step: 'file', path, name: baseName(path), notebook});
  }

  async function pickPDF() {
    const run = ++attempt.current;
    const path = await PickPDFImportFile();
    if (!path || run !== attempt.current) return;
    const name = baseName(path);
    const notebook = stateRef.current.step === 'pdf' ? stateRef.current.notebook : '';
    setState({step: 'scanning', name});
    try {
      const info = await InspectPDFImport(path);
      if (run !== attempt.current) return;
      if (!info || info.pagesWithText === 0) {
        setState({step: 'pdfEmpty', name, pages: info?.pages ?? 0});
        return;
      }
      setState({step: 'pdf', path, name, pages: info.pages, pagesWithText: info.pagesWithText, notebook});
    } catch (err) {
      if (run !== attempt.current) return;
      setState({step: 'failed', kind: 'pdf', name, message: message(err)});
    }
  }

  async function pick(kind: ImportKind) {
    try {
      if (kind === 'folder') await pickFolder();
      else if (kind === 'file') await pickFile();
      else await pickPDF();
    } catch (err) {
      setState({step: 'failed', kind, name: '', message: message(err)});
    }
  }

  async function confirmNote(current: Extract<ImportStep, {step: 'file' | 'pdf'}>) {
    const run = ++attempt.current;
    setState({step: 'copying', name: current.name});
    try {
      const note =
        current.step === 'file'
          ? await ImportFileToNotebook(current.path, current.notebook)
          : await ImportPDFToNotebook(current.path, current.notebook);
      onImportedRef.current();
      if (run !== attempt.current) return;
      setState({step: 'noteDone', noteId: note.ID, title: note.Title || current.name, notebook: current.notebook});
    } catch (err) {
      if (run !== attempt.current) return;
      setState({step: 'failed', kind: current.step, name: current.name, message: message(err)});
    }
  }

  async function confirm() {
    const current = stateRef.current;
    if (current.step === 'file' || current.step === 'pdf') {
      await confirmNote(current);
      return;
    }
    if (current.step !== 'folder') return;
    const total = current.plan.notes;
    endedEarly.current.clear();
    try {
      const jobId = await StartFolderImport(current.path, current.mode);
      if (endedEarly.current.delete(jobId)) {
        await finishFolderImport(jobId, current.plan.name);
        return;
      }
      setState({step: 'progress', jobId, name: current.plan.name, current: 0, total, stopping: false});
    } catch (err) {
      setState({step: 'failed', kind: 'folder', name: current.plan.name, message: message(err)});
    }
  }

  function stop() {
    const current = stateRef.current;
    if (current.step !== 'progress') return;
    setState({...current, stopping: true});
    void CancelOperation(current.jobId);
  }

  function back() {
    attempt.current += 1;
    setState(SOURCE);
  }

  function setMode(mode: FolderMode) {
    setState((current) => (current.step === 'folder' ? {...current, mode} : current));
  }

  function setNotebook(notebook: string) {
    setState((current) => (current.step === 'file' || current.step === 'pdf' ? {...current, notebook} : current));
  }

  const running = state.step === 'progress';
  const badge: ImportBadge = open ? 'none' : running ? 'running' : unseenResult ? 'finished' : 'none';
  const badgeLabel =
    badge === 'running' && state.step === 'progress'
      ? t('importing.badgeRunning', {current: state.current, total: state.total})
      : badge === 'finished'
        ? t('importing.badgeFinished')
        : t('importing.title');

  return {open, state, badge, badgeLabel, openDialog, closeDialog, pick, back, setMode, setNotebook, confirm, stop};
}
