import type {Notebook} from '../../lib/notebooks';
import {countLabel, notebookTitle} from '../../lib/notebooks';
import {Icon} from '../ui/Icon';
import {FavoriteToggle} from './FavoriteToggle';
import {NotebookIcon} from './NotebookIcon';

type NotebookShelfProps = {
  notebooks: Notebook[];
  onOpen: (notebook: Notebook) => void;
  onNew: () => void;
  onToggleFavorite: (notebook: Notebook) => void;
};

/** The shelf: every notebook, favourites first, and Loose notes. */
export function NotebookShelf({notebooks, onOpen, onNew, onToggleFavorite}: NotebookShelfProps) {
  return (
    <div className="lb-scroll">
      <div className="lb-page">
        <header className="lb-ph">
          <div className="lb-pht">
            <p className="lb-eyebrow">Library</p>
            <h1 className="lb-h1">Notebooks</h1>
          </div>
          <button className="lb-btn" type="button" onClick={onNew}>
            <Icon name="plus" small />
            New notebook
          </button>
        </header>
        <ul className="lb-rl nbl" aria-label="Notebooks">
          {notebooks.map((notebook) => {
            const title = notebookTitle(notebook);
            return (
              <li key={notebook.loose ? '\u0000loose' : notebook.name}>
                <button type="button" onClick={() => onOpen(notebook)}>
                  <NotebookIcon notebook={notebook} size="l" />
                  <span>{title}</span> <span className="lb-lbl">{countLabel(notebook.noteCount, 'note')}</span>
                </button>
                <FavoriteToggle name={title} favorite={notebook.favorite} onToggle={() => onToggleFavorite(notebook)} />
              </li>
            );
          })}
        </ul>
      </div>
    </div>
  );
}
