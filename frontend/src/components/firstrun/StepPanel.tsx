import {useT} from '../../i18n';
import {Icon} from '../ui/Icon';
import {setupSteps, stepStatus} from './setupFlow';
import type {SetupScreen, SetupState} from './setupFlow';

const SCREEN_OF_STEP: SetupScreen[] = ['workspace', 'notes', 'ai', 'appearance'];

/** The four steps on the left. A finished step is a way back to it. */
export function StepPanel({state, onGoTo}: {state: SetupState; onGoTo: (screen: SetupScreen) => void}) {
  const t = useT();
  return (
    <nav className="lb-spanel" aria-label={t('firstRun.setupSteps')}>
      <ol className="lb-tl">
        {setupSteps().map((step, index) => {
          const status = stepStatus(state, index);
          // Starting with Import notes skips the workspace form: the default one is used.
          const reachable = status === 'done' && !(step.id === 'workspace' && state.entry === 'import');
          const body = (
            <>
              <span className="lb-tsi">
                <Icon name={step.icon} />
              </span>
              <span>
                <b>{step.label}</b>
                <span className="lb-lbl">{step.hint}</span>
              </span>
            </>
          );
          return (
            <li className={`lb-ts${status === 'done' ? ' done' : ''}`} key={step.id}>
              {reachable ? (
                <button
                  className="lb-tsb"
                  type="button"
                  aria-label={t('firstRun.stepDoneGoBack', {step: step.label})}
                  onClick={() => onGoTo(SCREEN_OF_STEP[index])}
                >
                  {body}
                </button>
              ) : (
                <span className="lb-tsb" aria-current={status === 'current' ? 'step' : undefined}>
                  {body}
                </span>
              )}
            </li>
          );
        })}
      </ol>
    </nav>
  );
}
