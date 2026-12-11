import {t} from '../i18n';
import {shortDate} from './notebooks';

/** The shapes of a quiz as the screens read them, and the rules they share. */

export type QuizItemType = 'multiple_choice' | 'typed';
export type QuizKind = 'general' | 'enem';
export type QuizQuestionOrigin = 'enem' | 'generated';

export type QuizAlternative = {text: string; correct: boolean};

export type QuizItem = {
  id: number;
  quizId: number;
  type: QuizItemType;
  prompt: string;
  alternatives: QuizAlternative[];
  answer: string;
  explanation: string;
  area?: string;
  origin?: QuizQuestionOrigin;
};

export type Quiz = {id: number; noteId: number; title: string; kind: QuizKind; items: QuizItem[]};

export type QuizSummary = {
  id: number;
  noteId: number;
  title: string;
  kind: QuizKind;
  itemCount: number;
  multipleChoiceCount: number;
  typedCount: number;
  attemptCount: number;
  lastScore: number;
  lastTotal: number;
  lastCompletedAt: string;
};

/** What the student sees of a question before answering: never the answer. */
export type QuizQuestionView = {
  id: number;
  type: QuizItemType;
  prompt: string;
  alternatives: string[];
  area?: string;
  origin?: QuizQuestionOrigin;
};

/** A question after it was checked. */
export type QuizQuestionResult = {
  id: number;
  type: QuizItemType;
  prompt: string;
  alternatives: QuizAlternative[];
  answer: string;
  explanation: string;
  userAnswer: string;
  chosenIndex: number;
  correct: boolean;
  area?: string;
  origin?: QuizQuestionOrigin;
};

export type QuizAttempt = {
  id: number;
  quizId: number;
  noteId: number;
  score: number;
  total: number;
  completedAt: string;
  questions: QuizQuestionResult[];
};

export type QuizAttemptStart = {attemptId: number; quizId: number; questions: QuizQuestionView[]};

export type QuizPreviewItem = {
  id: number;
  type: QuizItemType;
  prompt: string;
  alternatives: string[];
  area?: string;
  origin?: QuizQuestionOrigin;
};

export type QuizDraft = {quizId: number; noteId: number; title: string; kind: QuizKind; items: QuizPreviewItem[]};

/** An item as it is being written in the editor. */
export type QuizItemDraft = {
  type: QuizItemType;
  prompt: string;
  alternatives: QuizAlternative[];
  answer: string;
  explanation: string;
};

export type QuizItemErrors = {
  prompt?: string;
  alternatives?: string;
  correct?: string;
  answer?: string;
  explanation?: string;
};

export const MIN_ALTERNATIVES = 2;
export const MAX_ALTERNATIVES = 5;
const MAX_PROMPT = 3000;
const MAX_SHORT = 500;
const MAX_EXPLANATION = 2000;

export const BLANK = '____';
const CLOZE_LEAD = /^fill in the missing word:\s*/i;
const LETTERS = 'ABCDE';

type Raw = Record<string, unknown>;

function record(raw: unknown): Raw {
  return raw && typeof raw === 'object' ? (raw as Raw) : {};
}

function list(raw: unknown): unknown[] {
  return Array.isArray(raw) ? raw : [];
}

function itemType(raw: unknown): QuizItemType {
  return raw === 'multiple_choice' ? 'multiple_choice' : 'typed';
}

function kind(raw: unknown): QuizKind {
  return raw === 'enem' ? 'enem' : 'general';
}

function questionOrigin(raw: unknown): QuizQuestionOrigin | undefined {
  return raw === 'enem' || raw === 'generated' ? raw : undefined;
}

function alternative(raw: unknown): QuizAlternative {
  const rec = record(raw);
  return {text: String(rec.text ?? ''), correct: Boolean(rec.correct)};
}

/** The text of an alternative, whether it came with its answer or without. */
function alternativeText(raw: unknown): string {
  return typeof raw === 'string' ? raw : String(record(raw).text ?? '');
}

export function normalizeQuizSummary(raw: unknown): QuizSummary {
  const rec = record(raw);
  return {
    id: Number(rec.id ?? 0),
    noteId: Number(rec.noteId ?? 0),
    title: String(rec.title ?? ''),
    kind: kind(rec.kind),
    itemCount: Number(rec.itemCount ?? 0),
    multipleChoiceCount: Number(rec.multipleChoiceCount ?? 0),
    typedCount: Number(rec.typedCount ?? 0),
    attemptCount: Number(rec.attemptCount ?? 0),
    lastScore: Number(rec.lastScore ?? 0),
    lastTotal: Number(rec.lastTotal ?? 0),
    lastCompletedAt: String(rec.lastCompletedAt ?? ''),
  };
}

export function normalizeQuizItem(raw: unknown): QuizItem {
  const rec = record(raw);
  return {
    id: Number(rec.id ?? 0),
    quizId: Number(rec.quizId ?? 0),
    type: itemType(rec.type),
    prompt: String(rec.prompt ?? ''),
    alternatives: list(rec.alternatives).map(alternative),
    answer: String(rec.answer ?? ''),
    explanation: String(rec.explanation ?? ''),
    area: String(rec.area ?? '') || undefined,
    origin: questionOrigin(rec.origin),
  };
}

export function normalizeQuiz(raw: unknown): Quiz {
  const rec = record(raw);
  return {
    id: Number(rec.id ?? 0),
    noteId: Number(rec.noteId ?? 0),
    title: String(rec.title ?? ''),
    kind: kind(rec.kind),
    items: list(rec.items).map(normalizeQuizItem),
  };
}

function questionView(raw: unknown): QuizQuestionView {
  const rec = record(raw);
  const alternatives = list(rec.alternatives).map(alternativeText);
  return {
    id: Number(rec.id ?? 0),
    // The older one-step starts send typed questions without a type.
    type: rec.type === 'multiple_choice' && alternatives.length > 0 ? 'multiple_choice' : 'typed',
    prompt: String(rec.prompt ?? ''),
    alternatives,
    area: String(rec.area ?? '') || undefined,
    origin: questionOrigin(rec.origin),
  };
}

/**
 * A started attempt, from StartQuizAttempt or from one of the one-step starts
 * (offline blanks, a chat proposal, derived ENEM questions). Answers that came
 * along are dropped here, so no screen can show them early. Null when nothing
 * was started.
 */
export function normalizeAttemptStart(raw: unknown): QuizAttemptStart | null {
  const rec = record(raw);
  const attempt = record(rec.attempt);
  const questions = list(rec.questions).map(questionView);
  const attemptId = Number(attempt.id ?? 0);
  if (!attemptId || questions.length === 0) return null;
  return {attemptId, quizId: Number(attempt.quizId ?? 0), questions};
}

export function normalizeQuestionResult(raw: unknown): QuizQuestionResult {
  const rec = record(raw);
  const chosen = rec.chosenIndex;
  return {
    id: Number(rec.id ?? 0),
    type: itemType(rec.type),
    prompt: String(rec.prompt ?? ''),
    alternatives: list(rec.alternatives).map(alternative),
    answer: String(rec.answer ?? ''),
    explanation: String(rec.explanation ?? ''),
    userAnswer: String(rec.userAnswer ?? ''),
    chosenIndex: typeof chosen === 'number' ? chosen : -1,
    correct: Boolean(rec.correct),
    area: String(rec.area ?? '') || undefined,
    origin: questionOrigin(rec.origin),
  };
}

export function normalizeAttempt(raw: unknown): QuizAttempt {
  const rec = record(raw);
  return {
    id: Number(rec.id ?? 0),
    quizId: Number(rec.quizId ?? 0),
    noteId: Number(rec.noteId ?? 0),
    score: Number(rec.score ?? 0),
    total: Number(rec.total ?? 0),
    completedAt: String(rec.completedAt ?? ''),
    questions: list(rec.questions).map(normalizeQuestionResult),
  };
}

/** A draft preview. Only questions, types and alternative texts are read. */
export function normalizeQuizDraft(raw: unknown): QuizDraft {
  const rec = record(raw);
  return {
    quizId: Number(rec.quizId ?? 0),
    noteId: Number(rec.noteId ?? 0),
    title: String(rec.title ?? ''),
    kind: kind(rec.kind),
    items: list(rec.items).map((entry) => {
      const item = record(entry);
      return {
        id: Number(item.id ?? 0),
        type: itemType(item.type),
        prompt: String(item.prompt ?? ''),
        alternatives: list(item.alternatives).map(alternativeText),
        area: String(item.area ?? '') || undefined,
        origin: questionOrigin(item.origin),
      };
    }),
  };
}

/** A, B, C… for the alternative at this position. */
export function alternativeLetter(index: number): string {
  return LETTERS[index] ?? String(index + 1);
}

/**
 * The alternative a key picks: 1 to 5 or A to E, when the question has that
 * many. -1 for any other key.
 */
export function alternativeForKey(key: string, count: number): number {
  const byLetter = key.length === 1 ? LETTERS.indexOf(key.toUpperCase()) : -1;
  const byNumber = /^[1-9]$/.test(key) ? Number(key) - 1 : -1;
  const index = byLetter >= 0 ? byLetter : byNumber;
  return index >= 0 && index < count ? index : -1;
}

/** True when a typed question keeps its blank inside the sentence. */
export function hasBlank(prompt: string): boolean {
  return prompt.includes(BLANK);
}

/** The sentence around the first blank of a fill-in-the-blank question. */
export function splitBlank(prompt: string): {before: string; after: string} {
  const sentence = prompt.replace(CLOZE_LEAD, '');
  const at = sentence.indexOf(BLANK);
  if (at < 0) return {before: sentence, after: ''};
  return {before: sentence.slice(0, at), after: sentence.slice(at + BLANK.length)};
}

/**
 * A question as a line of text, without the lead of the offline blanks. With
 * `fill` the blank is replaced by that word.
 */
export function promptText(prompt: string, fill?: string): string {
  const sentence = hasBlank(prompt) ? prompt.replace(CLOZE_LEAD, '') : prompt;
  return fill === undefined ? sentence : sentence.replace(BLANK, fill);
}

export function itemTypeLabel(type: QuizItemType, prompt = ''): string {
  if (type === 'multiple_choice') return t('quiz.typeMultipleChoice');
  return hasBlank(prompt) ? t('quiz.typeFillBlank') : t('quiz.typeTyped');
}

export function questionOriginLabel(origin?: QuizQuestionOrigin): string {
  if (origin === 'enem') return t('quiz.originEnem');
  if (origin === 'generated') return t('quiz.originGenerated');
  return '';
}

/** "5 questions: 3 multiple choice, 2 typed", or "3 typed questions" when all are alike. */
export function quizCountsLabel(quiz: QuizSummary): string {
  if (quiz.itemCount === 0) return t('quiz.noQuestionsYet');
  if (quiz.multipleChoiceCount > 0 && quiz.typedCount > 0) {
    return t('quiz.countsMixed', {
      questions: t('common.question', {count: quiz.itemCount}),
      multipleChoice: quiz.multipleChoiceCount,
      typed: quiz.typedCount,
    });
  }
  return t(quiz.multipleChoiceCount > 0 ? 'common.multipleChoiceQuestion' : 'common.typedQuestion', {
    count: quiz.itemCount,
  });
}

/** "Last 3 / 5 on 3 Nov", or that it was never finished. */
export function lastScoreLabel(quiz: QuizSummary): string {
  if (!quiz.lastCompletedAt || quiz.lastTotal === 0) return t('quiz.notTakenYet');
  return t('quiz.lastScore', {score: quiz.lastScore, total: quiz.lastTotal, date: shortDate(quiz.lastCompletedAt)});
}

export function emptyItemDraft(type: QuizItemType = 'multiple_choice'): QuizItemDraft {
  return {
    type,
    prompt: '',
    alternatives: [
      {text: '', correct: false},
      {text: '', correct: false},
      {text: '', correct: false},
      {text: '', correct: false},
    ],
    answer: '',
    explanation: '',
  };
}

export function draftFromItem(item: QuizItem): QuizItemDraft {
  const blank = emptyItemDraft(item.type);
  return {
    type: item.type,
    prompt: item.prompt,
    alternatives: item.alternatives.length >= MIN_ALTERNATIVES ? item.alternatives : blank.alternatives,
    answer: item.type === 'typed' ? item.answer : '',
    explanation: item.explanation,
  };
}

/** Ignores case and spacing, as the answer check does. */
function comparable(value: string): string {
  return value.trim().toLowerCase().replace(/\s+/g, ' ');
}

/**
 * What stops an item from being saved, by field; empty when it can be. The
 * app checks again when it saves; this is what the form says first.
 */
export function validateItemDraft(draft: QuizItemDraft): QuizItemErrors {
  const errors: QuizItemErrors = {};
  const prompt = draft.prompt.trim();
  if (!prompt) errors.prompt = t('quiz.errWriteQuestion');
  else if (prompt.length > MAX_PROMPT) errors.prompt = t('quiz.errQuestionLength', {max: MAX_PROMPT});
  if (draft.explanation.trim().length > MAX_EXPLANATION) {
    errors.explanation = t('quiz.errExplanationLength', {max: MAX_EXPLANATION});
  }

  if (draft.type === 'typed') {
    const answer = draft.answer.trim();
    if (!answer) errors.answer = t('quiz.errWriteAnswer');
    else if (answer.length > MAX_SHORT) errors.answer = t('quiz.errAnswerLength', {max: MAX_SHORT});
    return errors;
  }

  const texts = draft.alternatives.map((entry) => comparable(entry.text));
  const count = draft.alternatives.length;
  if (count < MIN_ALTERNATIVES || count > MAX_ALTERNATIVES) {
    errors.alternatives = t('quiz.errAlternativeCount', {min: MIN_ALTERNATIVES, max: MAX_ALTERNATIVES});
  } else if (texts.some((text) => !text)) {
    errors.alternatives = t('quiz.errFillAlternatives');
  } else if (draft.alternatives.some((entry) => entry.text.trim().length > MAX_SHORT)) {
    errors.alternatives = t('quiz.errAlternativeLength', {max: MAX_SHORT});
  } else if (new Set(texts).size !== texts.length) {
    errors.alternatives = t('quiz.errDuplicateAlternatives');
  }
  if (draft.alternatives.filter((entry) => entry.correct).length !== 1) {
    errors.correct = t('quiz.errOneCorrect');
  }
  return errors;
}

/** The item as the app saves it. */
export function itemInput(draft: QuizItemDraft) {
  const multipleChoice = draft.type === 'multiple_choice';
  return {
    type: draft.type,
    prompt: draft.prompt.trim(),
    alternatives: multipleChoice
      ? draft.alternatives.map((entry) => ({text: entry.text.trim(), correct: entry.correct}))
      : [],
    answer: multipleChoice ? '' : draft.answer.trim(),
    explanation: draft.explanation.trim(),
  };
}

export function errorMessage(err: unknown, fallback: string): string {
  if (err instanceof Error && err.message) return err.message;
  return typeof err === 'string' && err ? err : fallback;
}
