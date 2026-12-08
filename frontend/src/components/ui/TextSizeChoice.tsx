import {useT} from '../../i18n';
import {TEXT_SIZES} from '../../lib/preferences';
import type {TextSize} from '../../lib/preferences';

type TextSizeChoiceProps = {
  /** Radio group name; unique where two choices can be on screen. */
  name: string;
  value: TextSize;
  onChange: (size: TextSize) => void;
};

/** The size of note text, as a segmented choice: Small, Medium or Large. */
export function TextSizeChoice({name, value, onChange}: TextSizeChoiceProps) {
  const t = useT();
  return (
    <div className="lb-seg" role="radiogroup" aria-label={t('shell.textSize')}>
      {TEXT_SIZES.map((size) => (
        <label key={size.id}>
          <input type="radio" name={name} checked={value === size.id} onChange={() => onChange(size.id)} />
          {t(size.label)}
        </label>
      ))}
    </div>
  );
}
