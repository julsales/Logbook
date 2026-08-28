import {useLayoutEffect, useRef, useState} from 'react';
import {iconButton, statusDotOnline, statusDotStandby, tabButton, tabClose, tabItem, tabItemActive} from './classes';
import {ModelPicker} from './ModelPicker';
import type {Theme} from './types';

type OpenNoteTab = {
  id: number;
  title: string;
};

type TitlebarProps = {
  activeNoteID?: number;
  openTabs: OpenNoteTab[];
  onCloseTab: (id: number) => void;
  theme: Theme;
  workspaceLabel?: string;
  ollamaReady?: boolean;
  onSelectTab: (id: number) => void;
  onToggleTheme: () => void;
};

export function Titlebar({activeNoteID, openTabs, onCloseTab, theme, workspaceLabel = 'No workspace open', ollamaReady = false, onSelectTab, onToggleTheme}: TitlebarProps) {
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

  function scrollLeft() {
    tablistRef.current?.scrollBy({left: -180, behavior: 'smooth'});
  }

  function scrollRight() {
    tablistRef.current?.scrollBy({left: 180, behavior: 'smooth'});
  }

  return (
    <header className="relative z-40 flex h-10 shrink-0 items-center border-b border-[var(--border)] bg-[var(--surface)] text-[var(--text)]">
      <div className="flex w-[72px] shrink-0 items-center justify-center gap-1.5 px-1">
        <span className="shrink-0 text-[0.68rem] font-semibold italic tracking-[-0.02em] text-[var(--text-secondary)]">Logbook</span>
        <span
          className="inline-flex items-center"
          role="status"
          aria-label={ollamaReady ? 'Local AI running' : 'Local AI on standby'}
          title={ollamaReady ? 'Local AI running' : 'Local AI on standby, starts with the first download'}
        >
          <span className={ollamaReady ? statusDotOnline : statusDotStandby} aria-hidden="true" />
        </span>
      </div>

      <div className="flex min-w-0 flex-1 items-center gap-0 py-1">
        {overflowing ? (
          <button className={iconButton} type="button" aria-label="Scroll tabs left" onClick={scrollLeft}>
            ←
          </button>
        ) : null}
        <div
          ref={tablistRef}
          className="no-scrollbar flex min-w-0 flex-1 items-center gap-0.5 overflow-x-auto"
          role="tablist"
          aria-label="Workspace tabs"
        >
          {openTabs.map((tab) => {
            const active = tab.id === activeNoteID;
            return (
              <div
                className={`${tabItem} ${active ? tabItemActive : ''}`}
                data-tab-id={tab.id}
                key={tab.id}
              >
                <button
                  className={`${tabButton} ${active ? 'font-semibold' : 'font-medium'}`}
                  role="tab"
                  aria-selected={active}
                  type="button"
                  onClick={() => onSelectTab(tab.id)}
                >
                  <span className="truncate">{tab.title || 'Untitled'}</span>
                </button>
                <button
                  className={tabClose}
                  type="button"
                  aria-label={`Close ${tab.title || 'Untitled'}`}
                  onClick={() => onCloseTab(tab.id)}
                >
                  ×
                </button>
              </div>
            );
          })}
        </div>
        {overflowing ? (
          <button className={iconButton} type="button" aria-label="Scroll tabs right" onClick={scrollRight}>
            →
          </button>
        ) : null}
      </div>

      <div className="flex shrink-0 items-center justify-end gap-2 px-2">
        <span className="hidden min-w-0 max-w-[9rem] items-center gap-1.5 overflow-hidden text-ellipsis whitespace-nowrap text-[0.8125rem] italic text-[var(--text-secondary)] sm:flex" title="Local workspace status">
          <span className="h-2 w-2 shrink-0 rounded-full bg-[var(--text-muted)]" />
          {workspaceLabel}
        </span>
        <ModelPicker />
        <button
          className="relative h-7 w-[52px] shrink-0 rounded-full border border-[var(--border)] bg-[var(--elevated)] shadow-[inset_0_1px_3px_rgba(0,0,0,0.25)]"
          type="button"
          aria-label="Toggle theme"
          onClick={onToggleTheme}
        >
          <span className={`absolute top-0.5 left-[27px] flex h-[22px] w-[22px] items-center justify-center rounded-full bg-[var(--text)] text-[var(--bg)] shadow-[0_1px_3px_rgba(0,0,0,0.3)] transition ${theme === 'light' ? '-translate-x-6' : ''}`}>
            {theme === 'light' ? '☼' : '☾'}
          </span>
        </button>
      </div>
    </header>
  );
}
