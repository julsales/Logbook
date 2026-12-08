export type Theme = 'dark' | 'light';

export type NoteSummary = {
  id: number;
  title: string;
  preview: string;
  updatedAt: string;
  source: string;
  sourcePath: string;
  contentHash: string;
  fileStatus: string;
};

export function isWritableFileStatus(status: string | undefined): boolean {
  return !status || status === 'ok';
}

export type Note = {
  id: number;
  title: string;
  bodyMarkdown: string;
  source: string;
  sourcePath: string;
  contentHash: string;
  fileStatus: string;
  createdAt: string;
  updatedAt: string;
};

export type Tag = {
  id: number;
  name: string;
  createdAt: string;
};

export type Flashcard = {
  id: number;
  noteId: number;
  front: string;
  back: string;
  sortOrder: number;
  createdAt: string;
  updatedAt: string;
  reviewItemId?: number;
};

export type DueCard = {
  reviewItemId: number;
  flashcardId: number;
  noteId: number;
  front: string;
  back: string;
  dueAt: string;
  state: string;
};

export type ReviewHistoryEntry = {
  id: number;
  reviewItemId: number;
  flashcardId: number;
  front: string;
  result: string;
  reviewedAt: string;
  /** ENEM area when the card came from a derived question. */
  area?: string;
};

export type QuizQuestion = {
  id: number;
  attemptId: number;
  prompt: string;
  answer: string;
  userAnswer?: string;
  correct: boolean;
  sortOrder: number;
  area?: string;
};

export type QuizAttempt = {
  id: number;
  noteId: number;
  score: number;
  total: number;
  completedAt: string;
  questions?: QuizQuestion[];
};

export type QuizStart = {
  attempt: QuizAttempt;
  questions: QuizQuestion[];
};

export type ReviewRating = 'again' | 'hard' | 'good' | 'easy';

export type AppView =
  'today' | 'notes' | 'notebooks' | 'notebook' | 'trash' | 'study' | 'review' | 'quiz' | 'chat' | 'settings';
