/** One number of the metrics pages, with its name above and what it means below. */
export function Metric({label, value, hint}: {label: string; value: string | number; hint?: string}) {
  return (
    <div className="lb-mt" role="group" aria-label={label}>
      <p className="lb-lbl">{label}</p>
      <p className="lb-stn">{value}</p>
      {hint ? <p className="lb-lbl">{hint}</p> : null}
    </div>
  );
}

/** A 0..1 rate as a percentage, or a dash when nothing was counted. */
export function percent(value: number, count: number): string {
  if (count <= 0) return '—';
  return `${Math.round(value * 100)}%`;
}
