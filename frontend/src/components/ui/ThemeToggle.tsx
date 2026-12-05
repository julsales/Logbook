import type {Theme} from '../types';
import {Icon} from './Icon';

/** The sun button in the title bar. It shows the theme in use and switches to the other one. */
export function ThemeToggle({theme, onToggle}: {theme: Theme; onToggle: () => void}) {
  const next = theme === 'dark' ? 'Light paper' : 'Dark desk';
  return (
    <button className="lb-tbb" type="button" aria-label="Switch theme" title={`Switch to ${next}`} onClick={onToggle}>
      <Icon name={theme === 'dark' ? 'moon' : 'sun'} small />
    </button>
  );
}
