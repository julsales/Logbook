import {useLayoutEffect, useRef, useState} from 'react';
import {statusDotOnline, statusDotStandby} from './classes';
import {ModelPicker} from './ModelPicker';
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
  onCloseTab: (id: number) => void;
  theme: Theme;
  ollamaReady?: boolean;
  onSelectTab: (id: number) => void;
  onToggleTheme: () => void;
};

export function Titlebar({
  activeNoteID,
  openTabs,
  onCloseTab,
  theme,
  ollamaReady = false,
  onSelectTab,
  onToggleTheme,
}: TitlebarProps) {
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
          <button className="lb-ib" type="button" aria-label="Scroll tabs left" onClick={() => scrollTabs(-180)}>
            <Icon name="chevronLeft" small />
          </button>
        ) : null}
        <div ref={tablistRef} className="lb-tabstrip" role="tablist" aria-label="Workspace tabs">
          {openTabs.map((tab) => {
            const active = tab.id === activeNoteID;
            const title = tab.title || 'Untitled';
            return (
              <div className={`lb-tab${active ? ' on' : ''}`} data-tab-id={tab.id} key={tab.id}>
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
                <button className="lb-x" type="button" aria-label={`Close ${title}`} onClick={() => onCloseTab(tab.id)}>
                  <Icon name="close" small />
                </button>
              </div>
            );
          })}
        </div>
        {overflowing ? (
          <button className="lb-ib" type="button" aria-label="Scroll tabs right" onClick={() => scrollTabs(180)}>
            <Icon name="chevronRight" small />
          </button>
        ) : null}
      </div>

      <div className="lb-tbtools">
        <span
          className="inline-flex items-center px-1"
          role="status"
          aria-label={ollamaReady ? 'Local AI running' : 'Local AI on standby'}
          title={ollamaReady ? 'Local AI running' : 'Local AI on standby, starts with the first download'}
        >
          <span className={ollamaReady ? statusDotOnline : statusDotStandby} aria-hidden="true" />
        </span>
        <ModelPicker />
        <ThemeToggle theme={theme} onToggle={onToggleTheme} />
      </div>
    </header>
  );
}
