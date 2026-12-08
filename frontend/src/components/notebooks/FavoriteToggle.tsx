import {useT} from '../../i18n';
import {Icon} from '../ui/Icon';

type FavoriteToggleProps = {
  /** The notebook's name as it is read aloud. */
  name: string;
  favorite: boolean;
  onToggle: () => void;
};

/** The star that marks a notebook as a favourite. */
export function FavoriteToggle({name, favorite, onToggle}: FavoriteToggleProps) {
  const t = useT();
  return (
    <button
      className="lb-nbf"
      type="button"
      title={favorite ? t('library.favoriteRemove') : t('library.favorite')}
      aria-label={t('library.favoriteName', {name})}
      aria-pressed={favorite}
      onClick={onToggle}
    >
      <Icon name="star" small />
    </button>
  );
}
