import type {CSSProperties} from 'react';
import {Icon} from '../ui/Icon';
import {Logo} from '../ui/Logo';

const TITLE = ['Welcome', 'to', 'Logbook'];

/**
 * The first thing a new install shows: the paper boat sails onto a ruled page
 * and the title rises onto the lines. All motion is skipped under
 * prefers-reduced-motion, where the page simply appears.
 */
export function WelcomeIntro({onNext}: {onNext: () => void}) {
  return (
    <main className="lb-intro" aria-labelledby="welcome-title">
      <Logo className="lb-intro-boat" />
      <h1 id="welcome-title" aria-label="Welcome to Logbook">
        {TITLE.map((word, index) => (
          <span key={word} aria-hidden="true" style={{'--w': index} as CSSProperties}>
            {word}
            {index < TITLE.length - 1 ? ' ' : ''}
          </span>
        ))}
      </h1>
      <p className="lb-intro-hand">Notes, flashcards and quizzes, kept on this computer.</p>
      <button className="lb-next" type="button" aria-label="Next" title="Next" autoFocus onClick={onNext}>
        <Icon name="arrowRight" />
      </button>
    </main>
  );
}
