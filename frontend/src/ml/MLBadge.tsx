/** Marks a surface that only exists because a downloadable predictive model is installed. */
export function MLBadge({title = 'Uses a downloadable predictive model (machine learning)'}: {title?: string}) {
  return (
    <span
      className="inline-flex items-center rounded-[3px] border border-[var(--warning)] px-1 text-[0.6875rem] font-bold uppercase leading-[1.4] tracking-[0.06em] text-[var(--warn-text)]"
      title={title}
    >
      ML
    </span>
  );
}
