---
version: alpha
name: Logbook
description: A warm paperlike study log — cream pages by day, cozy dark desk by night.
colors:
  # Light mode — paper
  paper-base: "#F5F0E8"
  paper-surface: "#F0EBE0"
  paper-elevated: "#EBE5D8"
  paper-border: "#E0D8C8"
  ink-primary: "#2C2416"
  ink-secondary: "#6B5E4A"
  ink-muted: "#9C8E7A"

  # Dark mode — warm Everforest-inspired
  desk-base: "#232A2E"
  desk-surface: "#2D353B"
  desk-elevated: "#343F44"
  desk-border: "#3A464C"
  lamp-primary: "#D3C6AA"
  lamp-secondary: "#A5AFA8"
  lamp-muted: "#5B6B66"

  # Accents — shared across modes
  accent-green: "#A7C080"
  accent-amber: "#D4A574"
  accent-red: "#E67E80"
  accent-blue: "#7FBBB3"

  # Semantic
  primary: "{colors.ink-primary}"
  success: "{colors.accent-green}"
  warning: "{colors.accent-amber}"
  danger: "{colors.accent-red}"
  info: "{colors.accent-blue}"

typography:
  h1:
    fontFamily: IBM Plex Serif
    fontSize: 2rem
    fontWeight: 600
    lineHeight: 1.25
    letterSpacing: "-0.01em"
  h2:
    fontFamily: IBM Plex Serif
    fontSize: 1.5rem
    fontWeight: 600
    lineHeight: 1.3
  h3:
    fontFamily: IBM Plex Serif
    fontSize: 1.125rem
    fontWeight: 600
    lineHeight: 1.35
  body-lg:
    fontFamily: IBM Plex Serif
    fontSize: 1.125rem
    lineHeight: 1.7
  body-md:
    fontFamily: IBM Plex Serif
    fontSize: 0.9375rem
    lineHeight: 1.65
  body-sm:
    fontFamily: IBM Plex Serif
    fontSize: 0.8125rem
    lineHeight: 1.5
  code-md:
    fontFamily: JetBrains Mono
    fontSize: 0.875rem
    lineHeight: 1.6
  label-caps:
    fontFamily: IBM Plex Serif
    fontSize: 0.6875rem
    fontWeight: 600
    letterSpacing: "0.08em"
    textTransform: uppercase

rounded:
  sm: 4px
  md: 6px
  lg: 8px

layout:
  titlebar: 44px
  sidebar: 56px
  note-list: 260px
  ai-panel: 340px

spacing:
  xs: 4px
  sm: 8px
  md: 16px
  lg: 24px
  xl: 32px
  xxl: 48px

components:
  card-note:
    backgroundColor: "{colors.paper-surface}"
    textColor: "{colors.ink-primary}"
    rounded: "{rounded.sm}"
    padding: 16px
  card-note-desktop:
    backgroundColor: "{colors.desk-surface}"
    textColor: "{colors.lamp-primary}"
    rounded: "{rounded.sm}"
    padding: 16px
  sidebar-icon:
    backgroundColor: "{colors.paper-base}"
    textColor: "{colors.ink-secondary}"
    size: 56px
  sidebar-icon-desktop:
    backgroundColor: "{colors.desk-base}"
    textColor: "{colors.lamp-secondary}"
    size: 56px
  button-primary:
    backgroundColor: "{colors.ink-primary}"
    textColor: "{colors.paper-base}"
    rounded: "{rounded.sm}"
    padding: 12px
  button-primary-desktop:
    backgroundColor: "{colors.accent-green}"
    textColor: "{colors.desk-base}"
    rounded: "{rounded.sm}"
    padding: 12px
  button-primary-hover:
    backgroundColor: "{colors.accent-amber}"
    textColor: "{colors.ink-primary}"
    rounded: "{rounded.sm}"
    padding: 12px
  chip-tag:
    backgroundColor: "{colors.paper-elevated}"
    textColor: "{colors.ink-secondary}"
    rounded: "{rounded.sm}"
    padding: 6px
  chip-tag-desktop:
    backgroundColor: "{colors.desk-elevated}"
    textColor: "{colors.lamp-secondary}"
    rounded: "{rounded.sm}"
    padding: 6px
  ai-panel:
    backgroundColor: "{colors.paper-surface}"
    textColor: "{colors.ink-primary}"
    rounded: "{rounded.lg}"
    padding: 24px
  ai-panel-desktop:
    backgroundColor: "{colors.desk-surface}"
    textColor: "{colors.lamp-primary}"
    rounded: "{rounded.lg}"
    padding: 24px
  divider:
    backgroundColor: "{colors.paper-border}"
    size: 1px
  divider-desktop:
    backgroundColor: "{colors.desk-border}"
    size: 1px
  status-dot-online:
    backgroundColor: "{colors.accent-green}"
    size: 8px
  status-dot-offline:
    backgroundColor: "{colors.accent-red}"
    size: 8px
  link:
    textColor: "{colors.info}"
  input-placeholder:
    textColor: "{colors.ink-muted}"
  input-placeholder-desktop:
    textColor: "{colors.lamp-muted}"
---

## Overview

Logbook feels like a physical desk — warm and inviting, never clinical. The light
mode renders cream paper pages with soft depth; the dark mode shifts to a cozy
evening desk lit by a warm lamp. Everything evokes analog study tools: index
cards, typewriter text, faint pencil lines. It is a **consumer study app**, not
a developer IDE.

The voice is quiet, calm, and unpretentious. It does not demand attention — it
creates a space where the user can focus. Interaction is gentle: soft shadows,
subtle transitions, no harsh pops.

All tokens use warm undertones. Pure white (`#FFFFFF`) and pure black
(`#000000`) are never used. The palette is anchored on cream in light mode and
warm charcoal with olive-green undertones in dark mode (Everforest-inspired).

## Colors

### Light Mode — Paper

- **Paper base (`{colors.paper-base}`):** Page background. The primary canvas.
- **Paper surface (`{colors.paper-surface}`):** Card surfaces, sidebar, panels.
  Slightly darker than base to create layered depth.
- **Paper elevated (`{colors.paper-elevated}`):** Hover states, modals, the AI
  drawer. The deepest paper layer before shadow takes over.
- **Paper border (`{colors.paper-border}`):** Subtle separators — like faint
  pencil lines. Use for card edges, input borders, dividers.
- **Ink primary (`{colors.ink-primary}`):** Headlines, body text, icons. A warm
  brown-black — never pure black.
- **Ink secondary (`{colors.ink-secondary}`):** Supporting text, sidebar labels,
  metadata. Lighter warm gray.
- **Ink muted (`{colors.ink-muted}`):** Placeholder text, disabled states. Use
  sparingly — must remain readable.

### Dark Mode — Desk

- **Desk base (`{colors.desk-base}`):** Page background. Warm dark charcoal with
  olive undertone.
- **Desk surface (`{colors.desk-surface}`):** Card surfaces, sidebar, AI panel.
- **Desk elevated (`{colors.desk-elevated}`):** Hover states, modals.
- **Desk border (`{colors.desk-border}`):** Separators in dark mode.
- **Lamp primary (`{colors.lamp-primary}`):** Headlines, body text. A warm beige
  — like a lamp's glow on paper. Never pure white.
- **Lamp secondary (`{colors.lamp-secondary}`):** Supporting text, muted labels.
  Slightly lighter than Everforest's grey2 to pass WCAG AA on desk surfaces.
- **Lamp muted (`{colors.lamp-muted}`):** Placeholder text. Very low contrast —
  barely visible until focus.

### Accents — Shared

- **Accent green (`{colors.accent-green}`):** Success states, active Ollama
  indicator, study-complete badges. Muted moss green — never neon.
- **Accent amber (`{colors.accent-amber}`):** Links, hover backgrounds, highlight
  markers, flashcard progress. Warm gold — the interaction signal.
- **Accent red (`{colors.accent-red}`):** Errors, delete confirmations, offline
  indicator. Soft brick red — urgent without alarm.
- **Accent blue (`{colors.accent-blue}`):** Info states, link text, BYOK status.
  Muted teal-blue.

### Semantic Aliases

- `primary` → `{colors.ink-primary}` (the default text foreground)
- `success` → `{colors.accent-green}`
- `warning` → `{colors.accent-amber}`
- `danger` → `{colors.accent-red}`
- `info` → `{colors.accent-blue}`

## Typography

Two typefaces. One voice.

- **IBM Plex Serif** for everything that is read: headings, body, labels,
  metadata. A warm, literary serif that mimics printed pages.
- **JetBrains Mono** for code blocks, AI output, file paths, JSON snippets.

Scale is restrained — no display sizes. The largest heading is 2rem. This is a
study tool, not a marketing site. Weight carries hierarchy (`600` for headings,
`400` for body). Letter spacing is slightly tightened on headings to enhance the
typeset feel.

Small-caps labels (`label-caps`) are used for metadata, timestamps, and filter
chips — compact and scannable without competing with body text.

## Layout

4-region fixed layout — always visible, never reflowing:

| Region       | Width     | Content                                          |
|--------------|-----------|--------------------------------------------------|
| Titlebar     | 44px      | Logo, nav tabs (Notes / Sync), Ollama status dot |
| Icon sidebar | 56px      | Vertical icon nav — Notes, Sync, Settings        |
| Note list    | 260px     | Search field, filter chips, scrollable note cards |
| Main area    | flex      | Note editor, Sync dashboard, or Settings screen  |
| AI panel     | 340px     | Lateral drawer, opens on "Study with AI" click   |

Spacing uses a 4px baseline. `md` (16px) for intra-component gaps, `lg` (24px)
for inter-component gaps, `xxl` (48px) for section breaks. Sidebar and
titlebar are fixed; main area flexes. AI panel overlays from the right as a
drawer — it does not push the layout.

When the user selects a note, the note-list (folder) panel is hidden so the
note editor, flashcards, and quiz can use the full main area. The back button
in the document header restores the folder panel.

## Elevation & Depth

Depth is conveyed through soft, offset shadows — mimicking paper stacked on a
desk, not floating UI cards. No hard drop shadows. No blur-based glass effects.

Light mode shadows have a warm brown tint. Dark mode shadows use a deeper
charcoal tint. Shadow spread is wider in dark mode to compensate for lower
perceived contrast.

Three depth levels:
1. **Flat** — base background, sidebar. No shadow.
2. **Raised** — note cards, filter chips, tooltips. Subtle paper layer.
3. **Overlay** — AI panel drawer, modals, dropdowns. Strongest paper depth.

## Shapes

Corners use the rounded tokens above: `{rounded.sm}` (4px) for cards, chips,
buttons, and badges; `{rounded.md}` (6px) for larger inputs and tab bars;
`{rounded.lg}` (8px) for overlays, the AI panel drawer, and the app chrome.
Keep corners soft — never sharp like a code editor and never pill-shaped
(`border-radius: 999px`) like a social app.

No circular avatars. No pill badges. Everything rectangular with soft corners —
like index cards and paper sheets.

## Components

- `card-note` / `card-note-desktop` — the primary surface for each note in the
  list. Light paper by day, warm card by night. The selected note is highlighted
  with an amber (`{colors.accent-amber}`) border and a soft paper shadow — not
  a full fill — so it stays readable and quiet.
- `button-primary` / `button-primary-desktop` — the only high-emphasis action
  per screen. In light mode, dark ink on cream paper. In dark mode, moss green
  on warm charcoal.
- `button-primary-hover` — shared hover state. Amber background with dark ink
  text. The amber signals interaction without blowing out contrast.
- `chip-tag` / `chip-tag-desktop` — small labels for source filters and tags.
  Compact, not pill-shaped.
- `ai-panel` / `ai-panel-desktop` — the lateral drawer for AI interactions.
  Warm surface, slightly elevated.
- `divider` / `divider-desktop` — 1px hairline separators using border colors.
- `status-dot-online` / `status-dot-offline` — 8px dots in the titlebar showing
  Ollama connection state. Green = running, red = stopped.
- `link` — inline links use the info accent (teal-blue).
- `input-placeholder` / `input-placeholder-desktop` — low-contrast placeholder
  text for search fields and inputs.

Every interactive component has an explicit light and dark variant suffixed
`-desktop`. This keeps the single-mode render path simple while making the mode
switch explicit in the token file.

## Quiz Feedback States

The quiz uses a two-step answering pattern to prevent accidental submits and to
give clear, color-coded feedback:

1. **Selection state** — options are hoverable; the active radio uses the accent
   amber (`{colors.accent-amber}`) accent color.
2. **Confirm action** — a "Confirm" button appears below the question box only
   after the user selects an option. It uses the same primary button style as
   `button-primary` / `button-primary-desktop`.
3. **Correct answer** — the selected option turns green using
   `{colors.accent-green}` (subtle 18% tint background + solid border).
4. **Wrong answer** — the selected option turns red using
   `{colors.accent-red}` (subtle 18% tint background + solid border).
5. **Correct reveal** — when the user answers incorrectly, the correct option
   is highlighted in amber (`{colors.accent-amber}`, 22% tint background + solid
   border) so the right answer is unmistakable.

After confirming, all inputs in that question are disabled and options become
non-interactive (`locked` state). The Confirm button is hidden again once
feedback is shown.

## Quiz Summary & Focus Mode

When every question in a quiz has been confirmed, a summary panel appears below
the question list:

- **Score** — displays `"X / Y correct"` using the heading scale and the default
  text color (`{colors.ink-primary}` / `{colors.lamp-primary}`).
- **Redo** — ghost-style primary button that resets the entire quiz: clears
  selections, removes `correct`/`incorrect`/`reveal`/`locked` states, hides the
  summary, and removes any focus-mode highlights.
- **Focus on the wrongs** — high-emphasis primary button that activates a guided
  review based only on missed questions.

### Focus-on-the-wrongs flow

1. The app collects the `data-focus` identifiers from every incorrectly
   answered question.
2. In the **Note** view, any element (paragraph, phrase, list item, code block)
   sharing one of those identifiers receives the existing `.highlight` class,
   marking it in amber (`{colors.accent-amber}`).
3. In the **Flashcards** view, all cards stay visible, but those whose
   `data-focus` matches a missed question receive a small red badge with a white
   exclamation mark (`{colors.accent-red}`) in the lower-right corner. A short
   explanatory hint appears above the grid.
4. A **Clear marks** button appears at the bottom of the flashcard grid when
   focus mode is active. Clicking it removes all red badges, the explanatory
   hint, and the yellow highlights from the **Note** view.
5. The active view switches to **Note** so the user immediately re-reads the
   relevant source material, while the marked flashcards remain flagged for a
   follow-up review session.

This keeps the feedback loop tight: answer, see the score, and jump straight
back to the content that needs more attention.

## Resizable Panels

The divider between the subject tree and the main reading area is a draggable
resizer (`panel-resizer`). Hovering or dragging it highlights the handle in
amber (`{colors.accent-amber}`). As the user drags:

- The subject tree width changes between a minimum and maximum range.
- The main area automatically adjusts to fill the remaining space.

## Folder Tree Interaction

Folder and subject rows are clickable. A click shows a brief press feedback
(for example a slight scale and an elevated background) but does **not** keep
a persistent selection color on the row. Persistent selection is shown on the
active note card instead. Branch rows expand and collapse on click without
entering a selected state.

## Font Scaling

Font size is controlled by a slider in **Settings**, defaulting to the middle
(50%) of its range (`--content-scale: 1.1`). The scale is applied via
`transform: scale` with width/height compensation so the layout does not
reflow:

- The **study content** area (note body, flashcards grid, quiz list).
- The **subject tree** panel, so cards and labels in the subjects list also
  scale proportionally; the panel width is recalculated to match the scaled
  size.
- A preview box in Settings labeled *"this is what you gonna see"* — only this
  preview text changes size while the rest of the Settings UI remains at a
  fixed size.

## Settings Panel

Clicking the settings icon in the icon sidebar opens a dedicated **Settings**
view in the main area. It uses the same card-row pattern as the quiz summary,
with each setting presented as a clean horizontal row:

- **Theme** — a ghost button toggles between light and dark modes.
- **Font size** — a full-width slider adjusts `--content-scale` for the reading
  area, with a live preview box below it.
- **Notifications** — a toggle switch enables or disables review reminders.
- **Close notes** — a ghost button clears the current note and returns the main
  area to the empty state.

Toggle switches use `{colors.accent-green}` for the active state and
`{colors.border}` for the inactive state, with a circular knob in
`{colors.paper-base}` / `{colors.desk-base}`.

The settings icon sits at the bottom of the icon sidebar, pushed down by
`margin-top: auto` to keep it visually separated from the primary navigation
icons.

## Recent Filter

The subject tree has filter chips: **All**, **Has cards**, and **Recent**.
Clicking **Recent** hides the default subject tree and shows a flat list of
recently opened notes inside the same `tree-scroll` container, following the
same visual pattern as the **All** view. Notes are grouped by when they were
last opened:

- `opened less than an hour ago`
- `opened less than two hours ago`
- `opened today`
- `opened this week`

Each group shows note cards with the same style as the subject tree. Opening a
note from any view updates its position in the recent list.

## Settings Panel Behavior

When the settings icon is clicked, the subject tree panel and its resizer are
completely hidden so the settings view can use the full main area. The sidebar
also exits focused mode. Returning via the subjects icon or the back button
restores the subject tree and the resizer.

## Do's and Don'ts

- **Do** use token references (`{colors.paper-base}`) instead of literal hex in
  component implementations.
- **Do** use warm undertones everywhere. The palette prohibits pure white and
  pure black.
- **Do** prefer soft shadows over hard borders for depth.
- **Do** keep the AI panel as a drawer — it should never push or reflow the main
  content.
- **Don't** introduce colors outside this palette without extending it here first.
- **Don't** nest component variants. `button-primary-desktop` is a sibling, not
  a child of `button-primary`.
- **Don't** use pure `#FFFFFF` text in dark mode — always `lamp-primary`
  (`#D3C6AA`).
- **Don't** use Material-style shadow tokens. Logbook shadows are paper-inspired
  — warm-tinted, soft-spread, subtle.
