import type {CSSProperties} from 'react';
import {useT} from '../../i18n';
import {Icon} from '../ui/Icon';
import {Logo} from '../ui/Logo';

/**
 * The first thing a new install shows: the paper boat sails onto a ruled page
 * and the title rises onto the lines. All motion is skipped under
 * prefers-reduced-motion, where the page simply appears.
 */
export function WelcomeIntro({onNext}: {onNext: () => void}) {
  const t = useT();
  const title = t('firstRun.welcomeTitle').split(' ');
  return (
    <main className="lb-intro" aria-labelledby="welcome-title">
      <Logo className="lb-intro-boat" />
      <h1 id="welcome-title" aria-label={t('firstRun.welcomeTitle')}>
        {title.map((word, index) => (
          <span key={word} aria-hidden="true" style={{'--w': index} as CSSProperties}>
            {word}
            {index < title.length - 1 ? ' ' : ''}
          </span>
        ))}
      </h1>
      <p className="lb-intro-hand">{t('firstRun.tagline')}</p>
      <button
        className="lb-next"
        type="button"
        aria-label={t('firstRun.next')}
        title={t('firstRun.next')}
        autoFocus
        onClick={onNext}
      >
        <Icon name="arrowRight" />
      </button>
    </main>
  );
}
