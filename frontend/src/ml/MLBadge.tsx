/** Marks a surface that only exists because the optional ENEM pack is installed. */
export function MLBadge() {
  return (
    <span
      className="inline-flex items-center rounded-[3px] border border-[var(--warning)] px-1 text-[0.5625rem] font-bold uppercase leading-[1.4] tracking-[0.06em] text-[var(--warning)]"
      title="Part of the optional ENEM pack (machine learning)"
    >
      ML
    </span>
  );
}
