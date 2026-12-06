import {useT} from '../../i18n';
import type {Theme} from '../types';
import {Icon} from './Icon';

/** The sun button in the title bar. It shows the theme in use and switches to the other one. */
export function ThemeToggle({theme, onToggle}: {theme: Theme; onToggle: () => void}) {
  const t = useT();
  const next = theme === 'dark' ? t('shell.lightPaper') : t('shell.darkDesk');
  return (
    <button
      className="lb-tbb"
      type="button"
      aria-label={t('shell.switchTheme')}
      title={t('shell.switchToTheme', {theme: next})}
      onClick={onToggle}
    >
      <Icon name={theme === 'dark' ? 'moon' : 'sun'} small />
    </button>
  );
}
