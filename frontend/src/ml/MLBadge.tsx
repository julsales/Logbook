import {useT} from '../i18n';

/** Marks a surface that only exists because a downloadable predictive model is installed. */
export function MLBadge({title}: {title?: string}) {
  const t = useT();
  return (
    <span
      className="inline-flex items-center rounded-[3px] border border-[var(--warning)] px-1 text-[0.6875rem] font-bold uppercase leading-[1.4] tracking-[0.06em] text-[var(--warn-text)]"
      title={title ?? t('ml.badgeTitle')}
    >
      ML
    </span>
  );
}
