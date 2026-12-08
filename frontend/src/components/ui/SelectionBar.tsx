import {useLayoutEffect, useRef} from 'react';
import type {ReactNode} from 'react';
import {useT} from '../../i18n';
import type {Selection} from '../../lib/useSelection';
import {Icon} from './Icon';

type SelectionBarProps = {
  selection: Selection;
  /** The actions on the selection, as buttons. */
  children: ReactNode;
};

/** "3 selected" with the actions on the selection. It shows once a row is selected. */
export function SelectionBar({selection, children}: SelectionBarProps) {
  const t = useT();
  const ref = useRef<HTMLDivElement>(null);
  const shown = selection.count > 0;

  // A toast rises above the bar of a page (not the drawer's): the page says
  // the bar is there, so the stylesheet needs no :has() over the whole view.
  useLayoutEffect(() => {
    const main = shown ? ref.current?.closest('.lb-view')?.closest<HTMLElement>('.lb-main') : null;
    if (!main) return;
    main.dataset.selbar = 'true';
    return () => {
      delete main.dataset.selbar;
    };
  }, [shown]);

  if (!shown) return null;
  return (
    <div className="lb-selbar" role="toolbar" aria-label={t('common.selection')} ref={ref}>
      <button
        className="lb-ib"
        type="button"
        aria-label={t('common.clearSelection')}
        title={t('common.clearSelectionEsc')}
        onClick={selection.clear}
      >
        <Icon name="close" small />
      </button>
      <span className="lb-selbarn" aria-live="polite">
        {t('common.selectedCount', {count: selection.count})}
      </span>
      {selection.all ? null : (
        <button className="lb-btn g" type="button" onClick={selection.selectAll}>
          {t('common.selectAll')}
        </button>
      )}
      <span className="lb-selbara">{children}</span>
    </div>
  );
}

type RowCheckboxProps = {
  /** What the row holds, for the checkbox's name: "Select Mitochondria". */
  name: string;
  checked: boolean;
  /** `range` is true when Shift was held. */
  onToggle: (range: boolean) => void;
};

/** The checkbox of one row. Shift-click selects the rows in between. */
export function RowCheckbox({name, checked, onToggle}: RowCheckboxProps) {
  const t = useT();
  return (
    <label className="lb-ck">
      <input
        type="checkbox"
        aria-label={t('common.selectRow', {name})}
        checked={checked}
        // A checkbox changes on a click, so the event says whether Shift was held.
        onChange={(event) => onToggle(Boolean((event.nativeEvent as MouseEvent).shiftKey))}
      />
    </label>
  );
}
