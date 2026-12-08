import {useT} from '../../i18n';
import {Icon} from '../ui/Icon';
import {Menu} from '../ui/Menu';

type NoteActionsMenuProps = {
  /** The id of the element that holds the note's title. */
  describedBy: string;
  onMove: () => void;
  onDelete: () => void;
};

/** The three-dot menu of a note in a list: Move to… and Delete. */
export function NoteActionsMenu({describedBy, onMove, onDelete}: NoteActionsMenuProps) {
  const t = useT();
  return (
    <Menu label={t('library.noteActions')} describedBy={describedBy} floating>
      {(close) => (
        <>
          <button
            type="button"
            role="menuitem"
            onClick={() => {
              close();
              onMove();
            }}
          >
            <Icon name="folder" small />
            {t('library.moveTo')}
          </button>
          <button
            type="button"
            role="menuitem"
            onClick={() => {
              close();
              onDelete();
            }}
          >
            <Icon name="trash" small />
            {t('common.delete')}
          </button>
        </>
      )}
    </Menu>
  );
}
