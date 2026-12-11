import {useLayoutEffect, useRef, useState} from 'react';
import {useT} from '../i18n';
import {colorClass} from '../lib/notebooks';
import type {NotePlacement} from '../lib/notebooks';
import type {Theme} from './types';
import {Icon} from './ui/Icon';
import {Logo} from './ui/Logo';
import {ThemeToggle} from './ui/ThemeToggle';

type OpenNoteTab = {
  id: number;
  title: string;
};

type TitlebarProps = {
  activeNoteID?: number;
  openTabs: OpenNoteTab[];
  /** Where each note lives: its tab takes the colour of the notebook. */
  placements?: Map<number, NotePlacement>;
  onCloseTab: (id: number) => void;
  theme: Theme;
  onSelectTab: (id: number) => void;
  onToggleTheme: () => void;
};

export function Titlebar({
  activeNoteID,
  openTabs,
  placements,
  onCloseTab,
  theme,
  onSelectTab,
  onToggleTheme,
}: TitlebarProps) {
  const t = useT();
  const tablistRef = useRef<HTMLDivElement>(null);
  const [overflowing, setOverflowing] = useState(false);

  useLayoutEffect(() => {
    const el = tablistRef.current;
    if (!el) return;
    const check = () => setOverflowing(el.scrollWidth > el.clientWidth + 1);
    check();
    const obs = new ResizeObserver(check);
    obs.observe(el);
    return () => obs.disconnect();
  }, [openTabs]);

  useLayoutEffect(() => {
    const el = tablistRef.current;
    if (!el || activeNoteID === undefined) return;
    const tab = el.querySelector(`[data-tab-id="${activeNoteID}"]`);
    if (tab && typeof tab.scrollIntoView === 'function') tab.scrollIntoView({block: 'nearest', inline: 'nearest'});
  }, [activeNoteID]);

  function scrollTabs(left: number) {
    tablistRef.current?.scrollBy({left, behavior: 'smooth'});
  }

  return (
    <header className="lb-tb">
      <span className="lb-logo" title="Logbook">
        <Logo />
        <span className="lb-vh">Logbook</span>
      </span>

      <div className="lb-tabs">
        {overflowing ? (
          <button
            className="lb-ib"
            type="button"
            aria-label={t('shell.scrollTabsLeft')}
            onClick={() => scrollTabs(-180)}
          >
            <Icon name="chevronLeft" small />
          </button>
        ) : null}
        <div ref={tablistRef} className="lb-tabstrip" role="tablist" aria-label={t('shell.workspaceTabs')}>
          {openTabs.map((tab) => {
            const active = tab.id === activeNoteID;
            const color = placements?.get(tab.id)?.color ?? 'neutral';
            const tint = color === 'neutral' ? '' : ` ${colorClass(color)}`;
            const title = tab.title || t('common.untitled');
            return (
              <div className={`lb-tab${active ? ' on' : ''}${tint}`} data-tab-id={tab.id} key={tab.id}>
                <button
                  className="lb-tabbtn"
                  role="tab"
                  aria-selected={active}
                  type="button"
                  title={title}
                  onClick={() => onSelectTab(tab.id)}
                >
                  <span>{title}</span>
                </button>
                <button
                  className="lb-x"
                  type="button"
                  aria-label={t('shell.closeTab', {title})}
                  onClick={() => onCloseTab(tab.id)}
                >
                  <Icon name="close" small />
                </button>
              </div>
            );
          })}
        </div>
        {overflowing ? (
          <button
            className="lb-ib"
            type="button"
            aria-label={t('shell.scrollTabsRight')}
            onClick={() => scrollTabs(180)}
          >
            <Icon name="chevronRight" small />
          </button>
        ) : null}
      </div>

      <div className="lb-tbtools">
        <ThemeToggle theme={theme} onToggle={onToggleTheme} />
      </div>
    </header>
  );
}
