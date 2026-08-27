export const flashcardSurface = 'rounded-[8px] border border-[var(--border)] bg-[var(--surface)] p-4 shadow-[var(--shadow-1)]';

/** Responsive deck grid — fills available width with multiple cards per row. */
export const flashcardDeckGrid = 'grid grid-cols-[repeat(auto-fill,minmax(11.5rem,1fr))] gap-3';

/** Small square index-card for the flashcard list grid. */
export const flashcardTile = 'aspect-square rounded-[10px] border border-[var(--border)] bg-[var(--surface)] p-3 shadow-[var(--shadow-1)]';

/** Dashed add-card tile matching flashcardTile dimensions. */
export const flashcardAddTile = `${flashcardTile} flex cursor-pointer items-center justify-center border-dashed bg-transparent transition hover:border-[var(--warning)] hover:bg-[var(--elevated)]`;

export const ratingButton = 'rounded-[4px] border border-[var(--border)] bg-[var(--elevated)] px-1.5 py-0.5 text-[0.625rem] font-semibold uppercase tracking-[0.05em] text-[var(--text-secondary)] transition hover:border-[var(--warning)] hover:text-[var(--warning)]';

export const ratingAgain = `${ratingButton} hover:border-[var(--danger)] hover:text-[var(--danger)]`;
