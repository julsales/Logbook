import {useRef, useState} from 'react';
import type {KeyboardEvent} from 'react';
import {useT} from '../../i18n';
import type {MessageKey} from '../../i18n';
import {StudyIndicators} from '../../ml/StudyIndicators';
import {useENEMModel} from '../../ml/useENEMModel';
import {Icon} from '../ui/Icon';
import type {IconName} from '../ui/Icon';
import {GeneralMetrics} from './GeneralMetrics';
import {StudyHub} from './StudyHub';
import type {StudyHubProps} from './StudyHub';

type StudyTab = 'review' | 'metrics' | 'enem';

const TABS: {id: StudyTab; label: MessageKey; icon: IconName}[] = [
  {id: 'review', label: 'study.tabReview', icon: 'repeat'},
  {id: 'metrics', label: 'study.tabMetrics', icon: 'chart'},
  {id: 'enem', label: 'study.tabEnem', icon: 'quiz'},
];

/**
 * Study, in pages like a note: what to review, the general metrics and, once
 * the ENEM model is installed, the ENEM metrics. Each page reads its numbers
 * again when it opens.
 */
export function StudyPage(props: StudyHubProps) {
  const t = useT();
  const {installed} = useENEMModel();
  const [picked, setPicked] = useState<StudyTab>('review');
  const tabsRef = useRef<HTMLDivElement>(null);
  const tabs = TABS.filter((entry) => entry.id !== 'enem' || installed);
  const active = tabs.some((entry) => entry.id === picked) ? picked : 'review';

  function onKeyDown(event: KeyboardEvent<HTMLDivElement>) {
    const step = event.key === 'ArrowRight' ? 1 : event.key === 'ArrowLeft' ? -1 : 0;
    const edge = event.key === 'Home' ? 0 : event.key === 'End' ? tabs.length - 1 : -1;
    if (step === 0 && edge < 0) return;
    event.preventDefault();
    const current = tabs.findIndex((entry) => entry.id === active);
    const index = edge >= 0 ? edge : (current + step + tabs.length) % tabs.length;
    setPicked(tabs[index].id);
    tabsRef.current?.querySelectorAll<HTMLElement>('[role="tab"]')[index]?.focus();
  }

  return (
    <div className="lb-note">
      <header className="lb-nh">
        <div className="lb-vt" role="tablist" aria-label={t('study.views')} ref={tabsRef} onKeyDown={onKeyDown}>
          {tabs.map((entry) => (
            <button
              key={entry.id}
              role="tab"
              type="button"
              id={`study-tab-${entry.id}`}
              aria-controls={active === entry.id ? 'study-view' : undefined}
              aria-selected={active === entry.id}
              tabIndex={active === entry.id ? 0 : -1}
              onClick={() => setPicked(entry.id)}
            >
              <Icon name={entry.icon} small />
              {t(entry.label)}
            </button>
          ))}
        </div>
      </header>
      <div className="lb-nviews">
        <div
          className="lb-nview"
          role="tabpanel"
          id="study-view"
          aria-labelledby={`study-tab-${active}`}
          data-active="true"
        >
          {active === 'metrics' ? (
            <GeneralMetrics onError={props.onError} />
          ) : active === 'enem' ? (
            <StudyIndicators />
          ) : (
            <StudyHub {...props} />
          )}
        </div>
      </div>
    </div>
  );
}
