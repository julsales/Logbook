export const iconButton = 'inline-flex h-[34px] w-[34px] items-center justify-center rounded-[4px] border-0 bg-transparent text-[var(--text-secondary)] transition hover:bg-[var(--elevated)] hover:text-[var(--text)]';

export const chip = 'inline-flex items-center gap-1 rounded-[4px] border border-[var(--border)] bg-[var(--elevated)] px-2 py-1 text-[0.6875rem] font-semibold uppercase tracking-[0.06em] text-[var(--text-secondary)]';

export const secondaryButton = 'inline-flex items-center justify-center rounded-[4px] border border-[var(--border)] bg-[var(--elevated)] px-3 py-1.5 text-xs font-semibold leading-snug text-[var(--text)] transition hover:-translate-y-px';

export const primaryButton = 'inline-flex items-center justify-center rounded-[4px] border-0 bg-[var(--primary)] px-3 py-1.5 text-xs font-semibold leading-snug text-[var(--bg)] shadow-[var(--shadow-1)] transition hover:-translate-y-px dark:bg-[var(--success)]';

export const scrollArea = 'paper-scrollbar';

export const tabItem = 'group flex h-8 flex-[1_1_180px] min-w-[132px] max-w-[180px] shrink items-center rounded-[6px] transition text-[var(--text-secondary)] hover:bg-[var(--elevated)] hover:text-[var(--text)] [&:not(:first-child)]:border-l [&:not(:first-child)]:border-[color-mix(in_srgb,var(--warning)_14%,transparent)]';

export const tabItemActive = 'bg-[var(--bg)] text-[var(--text)] shadow-[inset_0_0_0_1px_rgba(127,187,179,0.08)]';

export const tabButton = 'flex h-full min-w-0 flex-1 items-center px-3 text-left text-[0.8125rem] bg-transparent border-0 cursor-pointer';

export const tabClose = 'mr-1 flex h-6 w-6 shrink-0 items-center justify-center rounded-[4px] border-0 bg-transparent text-[var(--text-muted)] opacity-55 transition hover:bg-[var(--elevated)] hover:text-[var(--danger)] group-hover:opacity-100';

export const indexCard = 'rounded-[6px] border border-[var(--border)] bg-[var(--surface)] p-4 shadow-[var(--shadow-1)] transition hover:border-[color-mix(in_srgb,var(--warning)_35%,var(--border))]';

export const indexCardAccent = 'border-l-[3px] border-l-[var(--warning)]';

export const ratingAgain = 'rounded-[4px] border border-[var(--danger)]/50 bg-[var(--elevated)] px-4 py-2 text-xs font-semibold text-[var(--danger)] transition hover:bg-[var(--danger)]/10';

export const ratingHard = 'rounded-[4px] border border-[var(--warning)]/50 bg-[var(--elevated)] px-4 py-2 text-xs font-semibold text-[var(--warning)] transition hover:bg-[var(--warning)]/10';

export const ratingGood = 'rounded-[4px] border border-[var(--success)]/50 bg-[var(--elevated)] px-4 py-2 text-xs font-semibold text-[var(--success)] transition hover:bg-[var(--success)]/10';

export const ratingEasy = 'rounded-[4px] border border-[var(--info)]/50 bg-[var(--elevated)] px-4 py-2 text-xs font-semibold text-[var(--info)] transition hover:bg-[var(--info)]/10';

export const studyTabBase = 'relative border-0 bg-transparent px-1 pb-2 text-[0.8125rem] text-[var(--text-secondary)] transition hover:text-[var(--text)]';

export const studyTabActive = 'font-semibold text-[var(--text)] after:absolute after:left-0 after:right-0 after:bottom-0.5 after:h-0.5 after:rounded-full after:bg-[var(--warning)]';

export const statusDotOnline = 'h-2 w-2 shrink-0 rounded-full bg-[var(--success)]';

// Weights that are not on disk are a different problem from a sleeping runtime,
// and they need a different action, so they do not share the standby ring. The
// download glyph is reserved for the button that actually downloads.
export const statusDotMissing = 'h-2 w-2 shrink-0 rounded-full bg-[var(--warning)]';

// A backend that has not been asked to start yet is dormant, not broken, so it
// gets a muted dot instead of the danger colour.
export const statusDotStandby = 'h-2 w-2 shrink-0 rounded-full border border-[var(--text-secondary)] bg-transparent';

export const aiPanel = 'fixed top-10 right-0 bottom-0 z-30 flex w-full flex-col overflow-hidden border-l border-[var(--border)] bg-[var(--surface)] shadow-[var(--shadow-3)] max-sm:inset-x-0 max-sm:rounded-none sm:w-[340px] sm:rounded-l-[8px]';

export const aiPanelHeader = 'flex shrink-0 items-center justify-between gap-2 border-b border-[var(--border)] px-4 py-3';

export const aiPanelBody = 'flex min-h-0 flex-1 flex-col gap-3 overflow-y-auto p-4';

export const aiPanelActions = 'flex flex-wrap gap-2';

export const chatGenerationActions = 'grid min-w-0 grid-cols-1 gap-2 min-[360px]:grid-cols-2';

export const chatGenerationButton = 'flex min-h-11 min-w-0 w-full items-center justify-center rounded-[4px] border-0 px-3 py-2 text-center text-xs font-semibold leading-snug shadow-[var(--shadow-1)] transition hover:-translate-y-px';

export const chatTouchTarget = 'inline-flex items-center min-h-11';

export const noteEditorHeader = 'flex shrink-0 flex-wrap items-center justify-between gap-2 border-b border-[var(--border)] px-4 py-3 sm:gap-4 sm:px-8';

export const noteEditorToolbar = 'flex flex-wrap items-center justify-end gap-2';

export const aiMarkdownBox = 'rounded-[6px] border border-[var(--border)] bg-[var(--elevated)] p-3 text-[0.8125rem] text-[var(--text)]';

export const chatModeRow = 'flex flex-wrap gap-2';

export const chatInputRow = 'flex min-w-0 flex-wrap items-center gap-2';

export const chatMessages = 'chat-scrollbar flex min-h-0 flex-1 flex-col gap-3 overflow-y-auto pr-4 [scrollbar-gutter:stable]';

export const generalChatMessages = `${chatMessages} chat-scrollbar pr-4 [scrollbar-gutter:stable]`;

export const chatBubbleUser = 'self-end max-w-[90%] rounded-[6px] border border-[var(--border)] bg-[var(--elevated)] px-3 py-2 text-[0.8125rem] text-[var(--text)]';

export const chatBubbleAssistant = 'self-start max-w-[90%] rounded-[6px] border border-[var(--border)] bg-[var(--surface)] px-3 py-2 text-[0.8125rem] text-[var(--text)]';

export const generalChatPage = 'flex min-h-0 min-w-0 flex-1 flex-col overflow-hidden max-sm:overflow-x-hidden';

export const generalChatColumn = 'mx-auto flex min-h-0 w-full max-w-5xl flex-1 flex-col gap-3 px-4 py-4 sm:px-8';

export const citationList = 'mt-2 flex flex-wrap gap-1';

export const modelPickerButton = 'inline-flex max-w-[11rem] items-center gap-1 rounded-[4px] border border-[var(--border)] bg-[var(--elevated)] px-2 py-1 text-[0.6875rem] font-semibold tracking-[0.02em] text-[var(--text)] transition hover:border-[var(--warning)] hover:text-[var(--text)]';

// Two-line options at this height show five whole choices, so the menu never
// cuts a row in half and claims the list is longer than it can present.
export const modelPickerMenu = 'absolute right-0 z-50 mt-1 min-w-[18rem] overflow-hidden rounded-[6px] border border-[var(--border)] bg-[var(--surface)] shadow-[var(--shadow-3)]';

// The list scrolls; the signpost below it does not, so it can never sit on top
// of an option and make the menu look cut off.
export const modelPickerList = 'model-picker-list m-0 max-h-80 list-none overflow-y-auto p-1';

// The menu has no download control by design, so this is how it hands the
// request to the surface that does.
export const modelPickerFooterButton = 'flex min-h-11 w-full items-center gap-1 border-0 border-t border-[var(--warning)] bg-transparent px-3 text-left text-[0.6875rem] font-semibold text-[var(--warning)] transition hover:bg-[var(--elevated)]';

export const modelPickerGroupLabel = 'm-0 px-2 pt-2 pb-1 text-[0.625rem] font-semibold uppercase tracking-[0.08em] text-[var(--text-secondary)]';

export const modelPickerOption = 'flex w-full flex-col items-start gap-0.5 rounded-[4px] border-0 bg-transparent px-2 py-1.5 text-left text-[0.75rem] text-[var(--text)] transition hover:bg-[var(--elevated)]';

export const modelPickerOptionActive = 'bg-[var(--elevated)]';

export const settingsPage = 'flex min-h-0 min-w-0 flex-1 flex-col overflow-y-auto px-8 py-8 max-sm:px-4';

export const settingsPageContent = 'mx-auto flex w-full max-w-[960px] flex-col';

export const settingsHeader = 'mb-6 flex flex-col gap-1';

export const settingsHeaderTitle = 'm-0 text-[1.5rem] font-semibold text-[var(--text)]';

export const settingsHeaderLead = 'm-0 text-[0.8125rem] italic leading-snug text-[var(--text-secondary)]';

export const settingsNav = 'sticky top-0 z-[2] mb-6 flex min-w-0 flex-row gap-1 overflow-x-auto border-b border-[var(--border)] bg-[var(--bg)] pb-2';

export const settingsNavItem = 'relative inline-flex min-h-9 shrink-0 items-center rounded-[4px] border-0 bg-transparent px-2.5 py-2 text-[0.8125rem] font-semibold transition hover:bg-[var(--surface)]';

export const settingsNavItemActive = 'text-[var(--text)] after:absolute after:bottom-0 after:left-2 after:right-2 after:h-0.5 after:rounded-[4px] after:bg-[var(--warning)]';

export const settingsNavItemIdle = 'text-[var(--text-secondary)] hover:text-[var(--text)]';

// The section nav above already names the section on screen, so the heading
// stays for structure without repeating the label a second time.
export const settingsSectionTitle = 'sr-only';

// Lives inside the disclosed list, so proximity alone says what it filters.
export const modelFilterRow = 'flex items-center gap-3 border-b border-[var(--border)] px-4 py-2';

export const modelFilterInput = 'w-full rounded-[4px] border border-[var(--border)] bg-[var(--bg)] px-2 py-1.5 text-[0.8125rem] text-[var(--text)] outline-none placeholder:italic focus:border-[var(--warning)]';

export const settingsCard = 'mb-4 overflow-hidden rounded-[6px] border border-[var(--border)] bg-[var(--surface)] shadow-[var(--shadow-1)]';

export const settingsCardHeader = 'm-0 border-b border-[var(--border)] bg-[var(--elevated)] px-4 py-2 text-[0.6875rem] font-semibold uppercase tracking-[0.08em] text-[var(--text-secondary)]';

// Same width, same border, less voice: for a card that has nothing in it yet.
export const settingsCardHeaderQuiet = 'm-0 border-b border-[var(--border)] px-4 py-2 text-[0.6875rem] font-semibold uppercase tracking-[0.08em] text-[var(--text-secondary)]';

export const settingRow = 'flex items-center justify-between gap-6 border-b border-[var(--border)] px-4 py-4 last:border-b-0';

export const settingRowVertical = 'flex flex-col items-stretch gap-4 border-b border-[var(--border)] px-4 py-4 last:border-b-0';

export const settingRowText = 'flex min-w-0 flex-col gap-0.5';

export const settingLabel = 'text-[0.8125rem] font-semibold text-[var(--text)]';

export const settingDesc = 'text-[0.75rem] text-[var(--text-secondary)]';

export const settingHint = 'px-4 py-2 text-[0.75rem] text-[var(--text-secondary)]';

export const settingTextarea = 'w-full min-h-[80px] resize-y rounded-[4px] border border-[var(--border)] bg-[var(--bg)] px-3 py-1.5 text-[0.8125rem] text-[var(--text)] outline-none focus:border-[var(--warning)]';

// Bounded so a twelve-model catalog cannot stretch the page, but tall enough to
// show whole rows now that the filter lives inside the well.
export const modelListScroll = 'model-catalog-scroll paper-scrollbar h-72 overflow-y-scroll overscroll-contain';

export const modelGroupLabel = 'm-0 flex min-h-9 items-center border-b border-[var(--border)] bg-[var(--elevated)] px-4 text-[0.6875rem] font-semibold uppercase tracking-[0.08em] text-[var(--text-secondary)]';

// Every model row uses the same column widths so names, sizes, flags, and
// actions line up across the installed, recommended, and extra groups.
export const modelRow = 'flex min-h-[2.75rem] items-center gap-4 border-b border-[var(--border)] px-4 text-[0.8125rem] last:border-b-0';

export const modelDownloadName = 'flex min-w-0 flex-1 flex-col gap-0.5 py-2';

export const modelDownloadID = 'machine-text truncate text-[0.8125rem] font-semibold text-[var(--text)]';

export const modelFitBadge = 'shrink-0 rounded-[4px] border border-[var(--accent-green)] px-1.5 py-0.5 text-[0.625rem] font-semibold uppercase tracking-[0.06em] text-[var(--accent-green)]';

export const modelDownloadSummary = 'truncate text-[0.6875rem] text-[var(--text-secondary)]';

export const modelDownloadMeta = 'w-[6.75rem] shrink-0 text-right text-[0.6875rem] tabular-nums text-[var(--text-secondary)]';

export const modelDownloadFlag = 'w-24 shrink-0 text-right text-[0.6875rem] text-[var(--text-secondary)]';

export const modelRowAction = 'flex w-[7.5rem] shrink-0 items-center justify-end';

export const modelDownloadButton = 'inline-flex min-h-9 items-center gap-1.5 rounded-[4px] border border-[var(--border)] bg-[var(--elevated)] px-2.5 py-1.5 text-[0.6875rem] font-semibold text-[var(--text)] transition hover:border-[var(--warning)] disabled:cursor-not-allowed disabled:opacity-40';

// Exactly one filled button is on screen at a time: the download that unblocks
// chat while the selection is missing, and the hardware pick once it is not.
export const modelDownloadButtonPrimary = 'inline-flex min-h-11 items-center gap-1.5 rounded-[4px] border border-[var(--accent-green)] bg-[var(--accent-green)] px-2.5 py-1.5 text-[0.6875rem] font-semibold text-[var(--desk-base)] transition hover:brightness-110 disabled:cursor-not-allowed disabled:opacity-40';

export const modelProgressTrack = 'h-1.5 w-full overflow-hidden rounded-[4px] bg-[var(--elevated)]';

export const modelProgressFill = 'h-full bg-[var(--warning)] transition-[width]';

export const modelProgressRow = 'flex items-center gap-3 border-b border-[var(--border)] px-4 pb-3 last:border-b-0';

export const modelConfirmStrip = 'flex flex-wrap items-center justify-between gap-3 border-b border-[var(--border)] bg-[var(--elevated)] px-4 py-2 text-[0.75rem] text-[var(--text-secondary)] last:border-b-0';

export const modelListMoreButton = 'inline-flex min-h-11 w-full items-center justify-start gap-2 rounded-none border-0 border-t border-[var(--border)] bg-transparent px-4 text-[0.8125rem] font-semibold text-[var(--text)] transition hover:bg-[var(--elevated)]';

// Browsing the library is an aside while chat is still waiting on a download.
export const modelListMoreButtonQuiet = 'inline-flex min-h-11 w-full items-center justify-start gap-2 rounded-none border-0 bg-transparent px-4 text-[0.75rem] text-[var(--text-secondary)] transition hover:bg-[var(--elevated)] hover:text-[var(--text)]';

export const settingsActionButton = 'inline-flex min-h-11 items-center justify-center rounded-[4px] border border-[var(--border)] bg-[var(--elevated)] px-3 py-1.5 text-xs font-semibold leading-snug text-[var(--text)] transition hover:-translate-y-px';

// Destructive confirmations carry the danger colour so the safe option is not
// the only thing telling them apart.
export const settingsDangerButton = 'inline-flex min-h-9 items-center gap-1.5 rounded-[4px] border border-[var(--danger)] bg-transparent px-2.5 py-1.5 text-[0.6875rem] font-semibold text-[var(--danger)] transition hover:bg-[color-mix(in_srgb,var(--danger)_12%,transparent)]';

// The risky half of a confirmation should not look like the safe half.
export const settingsWarningButton = 'inline-flex min-h-9 items-center gap-1.5 rounded-[4px] border border-[var(--warning)] bg-transparent px-2.5 py-1.5 text-[0.6875rem] font-semibold text-[var(--warning)] transition hover:bg-[color-mix(in_srgb,var(--warning)_12%,transparent)]';

export const settingsInlineButton = 'inline-flex min-h-9 items-center gap-1.5 rounded-[4px] border border-[var(--border)] bg-[var(--surface)] px-2.5 py-1.5 text-[0.6875rem] font-semibold text-[var(--text)] transition hover:border-[var(--warning)]';

export const installedModelList = 'm-0 flex list-none flex-col p-0';

export const settingValue = 'shrink-0 text-[0.8125rem] font-semibold text-[var(--text)]';

export const settingsAlert = 'flex flex-wrap items-center justify-between gap-3 border-b border-[var(--border)] px-4 py-3 text-[0.8125rem] text-[var(--danger)] last:border-b-0';

export const backendRow = 'flex items-center gap-4 border-b border-[var(--border)] px-4 py-3 last:border-b-0';
