export const flashcardSurface = 'rounded-[8px] border border-[var(--border)] bg-[var(--surface)] p-4 shadow-[var(--shadow-1)]';

/** Deck grid — four cards per row on typical note editor width. */
export const flashcardDeckGrid = 'grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4';

/** Square index-card tile; width comes from the grid column. */
export const flashcardTile = 'aspect-square w-full rounded-[10px] border border-[var(--border)] bg-[var(--surface)] p-4 shadow-[var(--shadow-1)]';

/** Corner action on a deck tile (edit/delete). */
export const flashcardTileAction = 'rounded-[3px] border border-[var(--border)] bg-[var(--elevated)] px-1 py-0.5 text-[0.5625rem] font-semibold uppercase tracking-[0.04em] text-[var(--text-muted)] transition hover:border-[var(--warning)] hover:text-[var(--warning)]';

/** Dashed add-card tile matching flashcardTile dimensions. */
export const flashcardAddTile = `${flashcardTile} flex cursor-pointer items-center justify-center border-dashed bg-transparent transition hover:border-[var(--warning)] hover:bg-[var(--elevated)]`;

export const ratingButton = 'rounded-[4px] border border-[var(--border)] bg-[var(--elevated)] px-1.5 py-0.5 text-[0.625rem] font-semibold uppercase tracking-[0.05em] text-[var(--text-secondary)] transition hover:border-[var(--warning)] hover:text-[var(--warning)]';

export const ratingAgain = `${ratingButton} hover:border-[var(--danger)] hover:text-[var(--danger)]`;
