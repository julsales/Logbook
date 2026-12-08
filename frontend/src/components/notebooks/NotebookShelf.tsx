import type {Notebook} from '../../lib/notebooks';
import {useT} from '../../i18n';
import {notebookTitle} from '../../lib/notebooks';
import {Icon} from '../ui/Icon';
import {Loading, SkeletonRows} from '../ui/Skeleton';
import {FavoriteToggle} from './FavoriteToggle';
import {NotebookIcon} from './NotebookIcon';

type NotebookShelfProps = {
  /** True while the shelf is still being read. */
  loading?: boolean;
  notebooks: Notebook[];
  onOpen: (notebook: Notebook) => void;
  onNew: () => void;
  onToggleFavorite: (notebook: Notebook) => void;
};

/** The shelf: every notebook, favourites first, and Loose notes. */
export function NotebookShelf({loading = false, notebooks, onOpen, onNew, onToggleFavorite}: NotebookShelfProps) {
  const t = useT();
  return (
    <div className="lb-scroll">
      <div className="lb-page">
        <header className="lb-ph">
          <div className="lb-pht">
            <p className="lb-eyebrow">{t('library.library')}</p>
            <h1 className="lb-h1">{t('library.notebooks')}</h1>
          </div>
          <button className="lb-btn" type="button" onClick={onNew}>
            <Icon name="plus" small />
            {t('library.newNotebook')}
          </button>
        </header>
        {loading ? (
          <Loading label={t('library.loadingNotebooks')} className="lb-skbox">
            <SkeletonRows rows={5} detail />
          </Loading>
        ) : null}
        <ul className="lb-rl nbl" aria-label={t('library.notebooks')} hidden={loading}>
          {notebooks.map((notebook) => {
            const title = notebookTitle(notebook);
            return (
              <li key={notebook.loose ? '\u0000loose' : notebook.name}>
                <button type="button" onClick={() => onOpen(notebook)}>
                  <NotebookIcon notebook={notebook} size="l" />
                  <span>{title}</span> <span className="lb-lbl">{t('common.note', {count: notebook.noteCount})}</span>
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
