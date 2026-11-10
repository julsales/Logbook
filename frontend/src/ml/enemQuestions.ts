import {ENEMDatasetStatus, ListENEMDerivedQuestions} from '../../wailsjs/go/main/App';

/** One LLM-derived ENEM question served to the quiz and the flashcard proposal. */
export type ENEMDerivedQuestion = {
  id: number;
  noteId: number;
  baseQuestionId: string;
  area: string;
  model: string;
  question: string;
  answer: string;
  filterDecision: string;
  flashcardId: number;
};

export const ENEM_GENERATION_DONE_EVENT = 'enem:generation:done';
export const ENEM_GENERATION_ERROR_EVENT = 'enem:generation:error';
export const ENEM_IMPORT_DONE_EVENT = 'enem:import:done';
/** Progress and terminal events of every background job (internal/app.Operations). */
export const OPERATION_PROGRESS_EVENT = 'operation:progress';
export const OPERATION_DONE_EVENT = 'operation:done';

export const AREA_LABELS: Record<string, string> = {
  linguagens: 'Linguagens',
  humanas: 'Humanas',
  natureza: 'Natureza',
  matematica: 'Matemática',
};

export function areaLabel(area: string): string {
  return AREA_LABELS[area] ?? area;
}

export function normalizeDerivedQuestion(raw: Record<string, unknown>): ENEMDerivedQuestion {
  return {
    id: Number(raw.id ?? 0),
    noteId: Number(raw.noteId ?? 0),
    baseQuestionId: String(raw.baseQuestionId ?? ''),
    area: String(raw.area ?? ''),
    model: String(raw.model ?? ''),
    question: String(raw.question ?? ''),
    answer: String(raw.answer ?? ''),
    filterDecision: String(raw.filterDecision ?? ''),
    flashcardId: Number(raw.flashcardId ?? 0),
  };
}

/** Bindings may be absent in tests or before the workspace opens; treat that as empty. */
export async function loadDerivedQuestions(noteId: number): Promise<ENEMDerivedQuestion[]> {
  try {
    const listed = await ListENEMDerivedQuestions(noteId);
    return ((listed ?? []) as unknown as Record<string, unknown>[]).map(normalizeDerivedQuestion);
  } catch {
    return [];
  }
}

export async function loadDatasetCount(): Promise<number> {
  try {
    const status = (await ENEMDatasetStatus()) as unknown as {questions?: number} | null;
    return Number(status?.questions ?? 0);
  } catch {
    return 0;
  }
}
