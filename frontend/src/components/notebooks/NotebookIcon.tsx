import type {Notebook} from '../../lib/notebooks';
import {colorClass} from '../../lib/notebooks';
import {Icon} from '../ui/Icon';

type NotebookIconProps = {
  notebook: Pick<Notebook, 'color' | 'loose'>;
  /** `m` for a page heading, `l` for a shelf row; the default is 24px. */
  size?: 'm' | 'l';
};

/** A book in the notebook's colour; Loose notes is a neutral note. */
export function NotebookIcon({notebook, size}: NotebookIconProps) {
  return (
    <Icon
      name={notebook.loose ? 'note' : 'book'}
      className={`lb-bk ${colorClass(notebook.loose ? 'neutral' : notebook.color)}${size ? ` ${size}` : ''}`}
    />
  );
}
