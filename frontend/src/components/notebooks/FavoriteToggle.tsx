import {Icon} from '../ui/Icon';

type FavoriteToggleProps = {
  /** The notebook's name as it is read aloud. */
  name: string;
  favorite: boolean;
  onToggle: () => void;
};

/** The star that marks a notebook as a favourite. */
export function FavoriteToggle({name, favorite, onToggle}: FavoriteToggleProps) {
  return (
    <button
      className="lb-nbf"
      type="button"
      title={favorite ? 'Remove from favorites' : 'Favorite'}
      aria-label={`Favorite ${name}`}
      aria-pressed={favorite}
      onClick={onToggle}
    >
      <Icon name="star" small />
    </button>
  );
}
