---
target: "Phase 4 side chat drawer PR #62"
total_score: 17
max_score: 40
na_heuristics: 
p0_count: 1
p1_count: 3
timestamp: 2026-08-28T18-41-27Z
slug: frontend-src-components-sidechat-tsx
---
# Critique — Phase 4 side chat drawer (PR #62)

Target: `frontend/src/components/SideChat.tsx` on `origin/cursor/phase4-side-chat-ui-32b1` (stacked on PRs #56–#61). Mode: Operate.

## Design Health Score

| # | Heuristic | Score | Key Issue |
|---|-----------|-------|-----------|
| 1 | Visibility of System Status | 2 | Study tab has spinner + `aria-live`; chat streaming has no caret, live region, or Stop |
| 2 | Match System / Real World | 2 | **Socratic** unexplained; titlebar says Ollama, panel says Local AI |
| 3 | User Control and Freedom | 2 | Close exists; no Esc (unlike Dialog); no stop-stream; Study↔Chat unmounts SideChat |
| 4 | Consistency and Standards | 1 | Ask AI vs Study with AI vs Chat/Study tabs vs Sidebar Study (FSRS) |
| 5 | Error Prevention | 2 | Flashcard Confirm exists; selection actions stay enabled then scold |
| 6 | Recognition Rather Than Recall | 2 | CAG selection never shown; mode meaning must be remembered |
| 7 | Flexibility and Efficiency | 1 | Enter-to-send only; ReviewSession has 1–4 keys; chat has none |
| 8 | Aesthetic and Minimalist Design | 2 | 340px stuffed with 3 modes + 4 chips; conversation is leftover |
| 9 | Error Recovery | 2 | `role="alert"` but “Chat failed.”; optimistic bubble stays; no Retry |
| 10 | Help and Documentation | 1 | One italic empty line; onboarding never mentions chat |
| **Total** | | **17/40** | **Poor** |

## Design Specificity Verdict

**Start here.** Shell is authored for Logbook. Chat surface is category-interchangeable.

**LLM assessment:** Desk/paper chrome (IBM Plex, 4px buttons, 340px overlay that does not push layout) is product-specific. `SideChat` is a generic LLM sidebar: Ask/Explain/Socratic, messenger bubbles, Send, four equal chips. Recolor to zinc and it is Notion AI. DESIGN.md wants JetBrains Mono for AI output and index-card geometry; replies are 0.8125rem serif Markdown in 6px bordered pills. No selection chip, no lamp-lit stream, no paper margin-note.

**Deterministic scan:** `detect.mjs` exit 2, 4 findings, all `side-tab` on `style.css` (code-block / blockquote / table left bars). Three are false positives; code-fence amber bars are intentional DESIGN.md-adjacent accents, not card chrome. Detector missed Tailwind `border-l-[3px]` on `indexCardAccent` and did not flag any `.tsx`. Real integrity issues are in components, not in those CSS hits.

**Visual overlays:** None. Browser visualization skipped — no running Wails/dev UI. Fallback: source + detector.

## Overall Impression

The drawer geometry is right. The chat inside it is an LLM control panel bolted onto a study desk. The single biggest opportunity: make Chat a conversation about the visible note (quoted selection, streaming as handwriting), and park study verbs on the artifacts they create — not as four chips competing with Send.

## What's Working

1. `aiPanel` is `fixed`, `sm:w-[340px]`, `sm:rounded-l-[8px]`, overlay not reflow — DESIGN.md honored.
2. Draft flashcards require Confirm/Dismiss and call `ConfirmChatFlashcards`, never `CreateFlashcard`.
3. Offline copy is humane: “Local AI is not ready. Notes, flashcards, and the rest of Logbook still work.” Shared tokens, amber focus, serif voice.

## Priority Issues

**[P0] Start quiz is a dead end**
- **What:** `SideChat.handleStartQuiz` calls `ProposeChatAction(..., 'start_quiz')` then shows “Quiz started.” Backend creates an attempt (`internal/chat/actions.go`). UI never calls App’s `onStartQuiz` / `QuizPanel`. `FlashcardEditor` already navigates correctly.
- **Why it matters:** User believes a quiz began and cannot take it. Spec: “Start a quiz from chat.”
- **Fix:** Reuse the same navigation as NoteEditor → `setAppView('quiz')`, or return an Open quiz control. Kill the toast-only path.
- **Suggested command:** `$impeccable harden`

**[P1] Three doors, two Studys, duplicated verbs**
- **What:** Note toolbar **Ask AI** + **Study with AI**; drawer tabs Study / Chat; Chat repeats Summarize / Explain / Draft (+ quiz). Sidebar **Study** is FSRS review.
- **Why it matters:** Three meanings of “study.” First-timers cannot map the IA. Cognitive load 7/8 failed.
- **Fix:** One toolbar control into the drawer; Chat = conversation; keep study verbs on the Study tab (or after a turn). Rename sidebar Study to Review.
- **Suggested command:** `$impeccable distill`

**[P1] CAG selection is invisible**
- **What:** `selection` is a hidden string. No chip, count, or quote. Actions stay enabled, then “Select text in the note…”
- **Why it matters:** User cannot see what the model will use. Phase 4 is selection-scoped CAG.
- **Fix:** Persistent **Using selection** chip with truncated quote + clear. Disable selection actions until there is a highlight.
- **Suggested command:** `$impeccable clarify`

**[P1] Stream is silent and disposable**
- **What:** Tokens append with no caret, Stop, or `aria-live`. `chatMessages` is a labeled `div`, not `role="log"`. Switching to Study unmounts `SideChat` mid-stream. Study tab already has `aria-live="polite"`.
- **Why it matters:** Feels hung; screen readers silent; tab switch drops the thread UI.
- **Fix:** Keep chat mounted; caret + Stop; `role="log"` + live region; don’t unmount mid-stream.
- **Suggested command:** `$impeccable harden`

**[P2] Confirm is a shrug**
- **What:** Button text is “Confirm”. No card count, no success, no jump to Flashcards.
- **Why it matters:** High-stakes write to study data feels like Dismiss.
- **Fix:** **Add N cards**; then open FlashcardEditor or a one-line “Cards added.”
- **Suggested command:** `$impeccable clarify`

## Persona Red Flags

**Alex (power user):** No shortcuts, no Stop, no model picker (`gemma3:4b` hidden). Dual toolbar buttons are tax. Tab switch kills the stream. ReviewSession already has 1–4 keys; chat has none.

**Jordan (first-timer):** Ask AI vs Study with AI vs Chat vs Ask. Socratic is unlabeled jargon. Learns selection only after a failed click. Start quiz lies.

**Sam (a11y):** Thread not a live region; busy is disabled chrome, not announced. Drawer is not Dialog (no Esc, no focus trap, no restore). Tabs without `tabpanel`/`aria-controls`. Touch targets: secondaryButton ~28–32px, iconButton 34px, sidebar 40px, tab close 24px. Global `prefers-reduced-motion` 0.01ms kill in `style.css`. Settings is a labeled button with no `onClick`.

## Minor Observations

- `chatMessages` omits `paper-scrollbar`.
- `studyTabActive` uses `after:rounded-full`; theme toggle is a pill; DESIGN.md bans pills.
- Titlebar Settings/Imports use ⚙ ↧; DESIGN.md: no emojis unless semantic.
- Composer `rounded-[6px]` vs buttons 4px; `aiPanelBody` `p-4` vs token 24px.
- No auto-scroll on new tokens; `--shadow-3` uses black, not warm paper.
- `primaryButton` uses Tailwind `dark:` while theme is `[data-theme='dark']` — dark-mode primary may not switch.
- `html`/`body` hardcode desk hex; overlays use `bg-black/30`.
- Empty copy ≠ placeholder (“question about the note” vs “Ask about this note…”).

## Questions to Consider

1. If the drawer must not push layout, why is the note it cites allowed to disappear under 340px of chrome?
2. If Ask/Explain/Socratic need a tutorial to mean anything, do they belong as always-on tabs — or as the first user message?
3. What if Chat were only a conversation, and every study verb lived on the artifact it creates?
