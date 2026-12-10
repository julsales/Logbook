import {useCallback, useRef, useState} from 'react';
import {ListNotebooks, SetNotebookFavorite, SetNotebookInReview} from '../../../wailsjs/go/main/App';
import type {Notebook} from '../../lib/notebooks';
import {t} from '../../i18n';
import {normalizeNotebook} from '../../lib/notebooks';

export type NotebooksState = {
  notebooks: Notebook[];
  /** False until the shelf was read once, so a screen can tell "loading" from "none". */
  loaded: boolean;
  /** Reads the shelf again. It keeps the last shelf when the read fails. */
  refresh: () => Promise<void>;
  toggleFavorite: (notebook: Notebook) => Promise<void>;
  setInReview: (notebook: Notebook, inReview: boolean) => Promise<void>;
};

/** The shelf of the open workspace. */
export function useNotebooks(onError: (message: string) => void): NotebooksState {
  const [notebooks, setNotebooks] = useState<Notebook[]>([]);
  const [loaded, setLoaded] = useState(false);
  const load = useRef(0);
  const onErrorRef = useRef(onError);
  onErrorRef.current = onError;

  const refresh = useCallback(async () => {
    const run = ++load.current;
    try {
      const shelf = ((await ListNotebooks()) ?? []).map(normalizeNotebook);
      if (run === load.current) setNotebooks(shelf);
    } catch {
      // The shelf is read alongside the notes, which report a closed or
      // broken workspace themselves.
    } finally {
      setLoaded(true);
    }
  }, []);

  const toggleFavorite = useCallback(
    async (notebook: Notebook) => {
      const favorite = !notebook.favorite;
      // Show the star at once; the shelf is read again for the new order.
      setNotebooks((current) => current.map((entry) => (entry === notebook ? {...entry, favorite} : entry)));
      try {
        await SetNotebookFavorite(notebook.name, favorite);
      } catch (err) {
        onErrorRef.current(err instanceof Error && err.message ? err.message : t('library.changeFavoriteFailed'));
      }
      await refresh();
    },
    [refresh],
  );

  const setInReview = useCallback(
    async (notebook: Notebook, inReview: boolean) => {
      try {
        await SetNotebookInReview(notebook.name, inReview);
      } catch (err) {
        onErrorRef.current(err instanceof Error && err.message ? err.message : t('library.changeReviewFailed'));
      }
      await refresh();
    },
    [refresh],
  );

  return {notebooks, loaded, refresh, toggleFavorite, setInReview};
}
