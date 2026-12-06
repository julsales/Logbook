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
  return (
    <div className="lb-seg" role="radiogroup" aria-label="Text size">
      {TEXT_SIZES.map((size) => (
        <label key={size.id}>
          <input type="radio" name={name} checked={value === size.id} onChange={() => onChange(size.id)} />
          {size.label}
        </label>
      ))}
    </div>
  );
}
