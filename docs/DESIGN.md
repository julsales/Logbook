---
version: alpha
name: Logbook
description: A study notebook on screen. Cool white paper with a petrol pen by day, a dark desk by night.
colors:
  # Light paper
  paper: "#FDFDFB"
  card: "#FFFFFF"
  bg: "#EDF0F0"
  surface: "#ECEFEF"
  elevated: "#E1E6E6"
  ground: "#D9DFDF"
  border: "#D0D7D7"
  bar: "#D4DBDB"
  line: "#AFBABA"
  rule: "#C6DFE0"
  margin: "#E39B85"
  sel: "#FFD9C9"
  text: "#1B2527"
  text2: "#526064"
  primary: "#1F5F68"
  on-primary: "#FFFFFF"
  accent: "#1F5F68"
  accent-hover: "#174A51"
  ok: "#64904E"
  warn: "#B4935F"
  bad: "#C96350"
  info: "#1F6A72"

  # Dark desk
  desk-paper: "#1A2022"
  desk-card: "#212829"
  desk-bg: "#161B1C"
  desk-surface: "#1F2526"
  desk-elevated: "#293132"
  desk-ground: "#0F1314"
  desk-border: "#343E40"
  desk-bar: "#384244"
  desk-line: "#4A5658"
  desk-rule: "#2A3D42"
  desk-margin: "#8F5240"
  desk-sel: "#6B3B2C"
  desk-text: "#E2E7E7"
  desk-text2: "#A6B0B1"
  desk-primary: "#86CCD2"
  desk-on-primary: "#0F1314"
  desk-accent: "#86CCD2"
  desk-accent-hover: "#A6DDE1"
  desk-ok: "#9BBD80"
  desk-warn: "#CDB17F"
  desk-bad: "#E08E78"
  desk-info: "#5FB0B8"

  # Notebook colours: three complementary pairs, plus neutral for Loose notes
  notebook-neutral: "#7F8B8C"
  notebook-petrol: "#1F6A72"
  notebook-coral: "#C96350"
  notebook-plum: "#7A4E86"
  notebook-moss: "#64904E"
  notebook-kraft: "#B4935F"
  notebook-slate: "#5C6878"
  desk-notebook-neutral: "#7F8B8C"
  desk-notebook-petrol: "#5FB0B8"
  desk-notebook-coral: "#E08E78"
  desk-notebook-plum: "#B48CC0"
  desk-notebook-moss: "#9BBD80"
  desk-notebook-kraft: "#CDB17F"
  desk-notebook-slate: "#8F9CAE"

  # Semantic
  success: "{colors.ok}"
  warning: "{colors.warn}"
  danger: "{colors.bad}"

typography:
  display:
    fontFamily: Newsreader
    fontSize: 88px
    fontWeight: 500
    lineHeight: 1.05
    letterSpacing: "-0.02em"
  h1:
    fontFamily: Newsreader
    fontSize: 44px
    fontWeight: 500
    lineHeight: 1.2
    letterSpacing: "-0.015em"
  h1-setup:
    fontFamily: Newsreader
    fontSize: 36px
    fontWeight: 500
    lineHeight: 1.2
    letterSpacing: "-0.015em"
  h2:
    fontFamily: Newsreader
    fontSize: 24px
    fontWeight: 500
    lineHeight: 1.3
  h3:
    fontFamily: Hanken Grotesk
    fontSize: 18px
    fontWeight: 600
    lineHeight: 1.4
  lead:
    fontFamily: Hanken Grotesk
    fontSize: 18px
    lineHeight: 1.65
  body:
    fontFamily: Hanken Grotesk
    fontSize: 16px
    lineHeight: 1.65
  label:
    fontFamily: Hanken Grotesk
    fontSize: 15px
    lineHeight: 1.5
  eyebrow:
    fontFamily: Hanken Grotesk
    fontSize: 13px
    fontWeight: 600
    letterSpacing: "0.08em"
    textTransform: uppercase
  note-body:
    fontFamily: Newsreader
    fontSize: 18px
    lineHeight: 36px
  note-body-small:
    fontFamily: Newsreader
    fontSize: 16px
    lineHeight: 36px
  note-body-large:
    fontFamily: Newsreader
    fontSize: 21px
    lineHeight: 36px
  hand:
    fontFamily: Satisfy
    fontSize: 22px
    lineHeight: 24px
  code:
    fontFamily: JetBrains Mono
    fontSize: 15px
    lineHeight: 1.6

rounded:
  paper: 3px
  tab: 4px
  control: 6px
  box: 8px
  nav: 10px
  full: 50%

spacing:
  xs: 4px
  sm: 8px
  md: 12px
  lg: 16px
  xl: 24px
  xxl: 32px
  section: 48px

components:
  titlebar:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.text}"
    height: 52px
  titlebar-desk:
    backgroundColor: "{colors.desk-surface}"
    textColor: "{colors.desk-text}"
    height: 52px
  titlebar-tab-active:
    backgroundColor: "{colors.card}"
    textColor: "{colors.text}"
    rounded: "{rounded.tab}"
    height: 40px
  titlebar-tab-active-desk:
    backgroundColor: "{colors.desk-card}"
    textColor: "{colors.desk-text}"
    rounded: "{rounded.tab}"
    height: 40px
  rail:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.text2}"
    width: 72px
  rail-desk:
    backgroundColor: "{colors.desk-surface}"
    textColor: "{colors.desk-text2}"
    width: 72px
  rail-item-current:
    backgroundColor: "{colors.elevated}"
    textColor: "{colors.text}"
    rounded: "{rounded.control}"
    size: 48px
  rail-item-current-desk:
    backgroundColor: "{colors.desk-elevated}"
    textColor: "{colors.desk-text}"
    rounded: "{rounded.control}"
    size: 48px
  button-primary:
    backgroundColor: "{colors.primary}"
    textColor: "{colors.on-primary}"
    rounded: "{rounded.control}"
    height: 44px
    padding: 20px
  button-primary-desk:
    backgroundColor: "{colors.desk-primary}"
    textColor: "{colors.desk-on-primary}"
    rounded: "{rounded.control}"
    height: 44px
    padding: 20px
  button-primary-hover:
    backgroundColor: "{colors.accent-hover}"
    textColor: "{colors.on-primary}"
    rounded: "{rounded.control}"
  button-primary-hover-desk:
    backgroundColor: "{colors.desk-accent-hover}"
    textColor: "{colors.desk-on-primary}"
    rounded: "{rounded.control}"
  button-secondary:
    backgroundColor: "{colors.bg}"
    textColor: "{colors.text}"
    rounded: "{rounded.control}"
    height: 44px
    padding: 20px
  button-secondary-desk:
    backgroundColor: "{colors.desk-bg}"
    textColor: "{colors.desk-text}"
    rounded: "{rounded.control}"
    height: 44px
    padding: 20px
  button-round-next:
    backgroundColor: "{colors.primary}"
    textColor: "{colors.on-primary}"
    rounded: "{rounded.full}"
    size: 72px
  button-round-next-desk:
    backgroundColor: "{colors.desk-primary}"
    textColor: "{colors.desk-on-primary}"
    rounded: "{rounded.full}"
    size: 72px
  input:
    backgroundColor: "{colors.card}"
    textColor: "{colors.text}"
    rounded: "{rounded.control}"
    height: 44px
    padding: 12px
  input-desk:
    backgroundColor: "{colors.desk-card}"
    textColor: "{colors.desk-text}"
    rounded: "{rounded.control}"
    height: 44px
    padding: 12px
  card:
    backgroundColor: "{colors.card}"
    textColor: "{colors.text}"
    rounded: "{rounded.box}"
    padding: 24px
  card-desk:
    backgroundColor: "{colors.desk-card}"
    textColor: "{colors.desk-text}"
    rounded: "{rounded.box}"
    padding: 24px
  segment-selected:
    backgroundColor: "{colors.primary}"
    textColor: "{colors.on-primary}"
    rounded: "{rounded.box}"
    height: 44px
  segment-selected-desk:
    backgroundColor: "{colors.desk-primary}"
    textColor: "{colors.desk-on-primary}"
    rounded: "{rounded.box}"
    height: 44px
  settings-nav:
    backgroundColor: "{colors.elevated}"
    textColor: "{colors.text2}"
    rounded: "{rounded.nav}"
    padding: 4px
  settings-nav-desk:
    backgroundColor: "{colors.desk-elevated}"
    textColor: "{colors.desk-text2}"
    rounded: "{rounded.nav}"
    padding: 4px
  setup-step-current:
    backgroundColor: "{colors.primary}"
    textColor: "{colors.on-primary}"
    rounded: "{rounded.full}"
    size: 48px
  setup-step-current-desk:
    backgroundColor: "{colors.desk-primary}"
    textColor: "{colors.desk-on-primary}"
    rounded: "{rounded.full}"
    size: 48px
  sheet:
    backgroundColor: "{colors.paper}"
    textColor: "{colors.text}"
    rounded: "{rounded.paper}"
  sheet-desk:
    backgroundColor: "{colors.desk-paper}"
    textColor: "{colors.desk-text}"
    rounded: "{rounded.paper}"
  sheet-ground:
    backgroundColor: "{colors.ground}"
  sheet-ground-desk:
    backgroundColor: "{colors.desk-ground}"
  ai-panel:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.text}"
    rounded: "{rounded.box}"
    width: 340px
  ai-panel-desk:
    backgroundColor: "{colors.desk-surface}"
    textColor: "{colors.desk-text}"
    rounded: "{rounded.box}"
    width: 340px
  divider:
    backgroundColor: "{colors.border}"
    size: 1px
  divider-desk:
    backgroundColor: "{colors.desk-border}"
    size: 1px
  focus-ring:
    backgroundColor: "{colors.primary}"
    size: 2px
  focus-ring-desk:
    backgroundColor: "{colors.desk-primary}"
    size: 2px
  skeleton:
    backgroundColor: "{colors.bar}"
    rounded: 6px
    height: 12px
  skeleton-desk:
    backgroundColor: "{colors.desk-bar}"
    rounded: 6px
    height: 12px
  typing-dots:
    backgroundColor: "{colors.text2}"
    rounded: "{rounded.full}"
    size: 6px
  typing-dots-desk:
    backgroundColor: "{colors.desk-text2}"
    rounded: "{rounded.full}"
    size: 6px

---

## Overview

Logbook looks like a school notebook and the desk around it. The interface is
plain and cool: grey-white panels, one petrol accent, a grotesque typeface.
The paper belongs to the things you study: a note is a ruled sheet with a
coral margin line and punched holes, a flashcard is an index card, and a quiz
score is written by hand. Screens that only organise work (Today, Notebooks,
Settings, the setup) stay plain interface, with no ruled paper.

Two themes share one layout: **Light paper** and **Dark desk**. The theme is
`data-theme` on `<html>`, chosen in the first-run setup, in Settings, or with
the sun button in the title bar, and it is remembered between launches.

The tokens live in `frontend/src/styles/tokens.css` with the same names as
here; the dark theme drops the `desk-` prefix because it overrides the same
variables. `frontend/src/styles/ui.css` holds the shared classes built on
them, and `frontend/src/styles/library.css` the classes of Today, the
notebooks, the notes drawer and the import dialog. Change a value in this
file and in `tokens.css` in the same commit.

## Colors

### Surfaces

- **bg (`{colors.bg}` / `{colors.desk-bg}`):** the window background, with a
  faint paper grain over it.
- **surface (`{colors.surface}`):** the title bar and the rail.
- **card (`{colors.card}`):** boxes that hold content or choices: option
  lists, setting rows, inputs, the active title-bar tab. Cards carry the
  `box` shadow.
- **elevated (`{colors.elevated}`):** hover and current states, and the track
  behind the Settings tabs.
- **paper (`{colors.paper}`):** sheets and index cards only, and the first-run
  setup page.
- **ground (`{colors.ground}`):** the desk under a sheet. Sheet holes show it.
- **border, bar, line:** hairlines, skeleton bars and progress tracks, and the
  dashed connector between setup steps.

### Paper marks

- **rule (`{colors.rule}`):** the horizontal ruled lines of a sheet.
- **margin (`{colors.margin}`):** the coral margin line, and handwritten
  scores.
- **sel (`{colors.sel}`):** the highlighter over selected note text.

### Text

- **text** for headings and body, **text2** for supporting text, labels and
  idle icons. Both pass 4.5:1 on every surface of their theme. There is no
  third, fainter grey: placeholder text uses `text2`.

### Accent

Petrol is the only interface accent. `primary` fills the one main action of a
screen, the selected segment and the current setup step; `accent` marks
hover borders, the current tab underline and progress; `ring` is the focus
outline. In Dark desk the same roles use a light petrol with dark text on it.

### Status

`ok`, `warn`, `bad` and `info` colour borders, fills and icons. They are too
light for text on the light theme, so a message uses the derived
`--ok-text`, `--warn-text` or `--bad-text` (the status colour mixed with
ink), or plain `text` beside a coloured border.

### Notebook colours

A notebook has one of six colours, in three complementary pairs: petrol and
coral, plum and moss, kraft and slate. `notebook-neutral` is for Loose notes.
The Dark desk values are lighter so the icons stay visible. Notebook colours
tint a notebook's icon, tab stripe and card band; they are never used for
actions or status.

## Typography

- **Newsreader** for what is read and for titles: note text, page titles,
  card questions. Weight 500 for headings, 400 for text.
- **Hanken Grotesk** for the interface: buttons, labels, lists, settings.
  400 for text, 600 for emphasis and buttons.
- **Satisfy** for the few handwritten marks: the date in a sheet margin, the
  quiz score, the line under the welcome title. Never for anything that must
  be read to use the app.
- **JetBrains Mono** for machine strings: model IDs, file paths.

The fonts are bundled with the app (no network). The interface base is 16px;
the smallest text is 13px, for eyebrows and group headings only. Titles use
`text-wrap: balance`.

Note text has three sizes, chosen as Text size in the setup and in Settings:
Small 16px, Medium 18px (the default) and Large 21px. The token is
`--note-size`, selected by `data-text-size` on `<html>`; headings on a sheet
scale with it. The rules of a sheet stay 36px apart at every size, and the
interface does not change size. Ruled text is lowered by `--on-rule`
(`17px - 0.23em`, the em being the text's own) so its baseline lands on the
rule at every size; a heading, being larger, is raised by the difference. A note title that does not fit wraps and grows
in whole rules.

## Layout

| Region    | Size           | Content                                              |
|-----------|----------------|------------------------------------------------------|
| Title bar | 52px high      | Logo (72px), note tabs, theme button                 |
| Rail      | 72px, or 216px | Icon navigation; expands to show labels              |
| Main area | flex           | The current screen                                   |
| Drawer    | 320px          | Notes drawer, over the main area                     |
| AI panel  | 340px          | Over the note, from the right; it never pushes text  |

Spacing follows a 4px baseline. Controls are 44px high, rail buttons 48px,
so every target is easy to hit. Page content is centred with a maximum width
(1040px for Settings, 800px for a setup step). The window can be as narrow as
about 800px: at 1100px the setup panel shrinks; at 960px two-column blocks
stack; at 820px the setup steps become a row (and the blocks have room for
two columns again); at 640px the rail moves to the bottom.

The window itself never scrolls, at any height. Each screen fills the window
(a column whose scrolling part has `min-height: 0`) and scrolls only its own
content. The first-run setup is full screen: its own title bar with the logo
and the theme button, a step panel on the left (480px, as tall as its four
steps) and the step on the right. The title bar, the step panel and the
step's actions stay in place; the actions keep at least 16px from the bottom
edge, and only the step's content scrolls, when the window is too short for
it (it fades out under the actions). Below 780px of height the spacing
tightens, and again below 640px, so a step still fits: every step fits from
1024x768 up, and at 800x600 only the two import steps scroll.

## Elevation & Depth

Three cool-grey shadows, soft and low: `s1` for a resting card (with a wider
second layer, as `box`), `s2` for a sheet, a menu or the round Next button,
`s3` for dialogs, drawers and the AI panel. Dark desk uses plain black
shadows. A scrim (`rgba(16,22,32,.28)`) sits behind dialogs.

## Shapes

- **Paper is nearly square:** sheets and index cards use 2-3px.
- **Controls use 6px:** buttons, inputs, menu rows, rail buttons.
- **Boxes use 8px:** cards, setting rows, segmented choices, dialogs; the
  Settings tab track uses 10px.
- **Circles** are for step markers, colour swatches and the round Next button
  of the welcome screen.

## Motion

Motion is short and has a job. Three durations and one curve are tokens in
`tokens.css`:

| Token        | Value                             | For                                           |
| ------------ | --------------------------------- | --------------------------------------------- |
| `--t-fast`   | 160ms                             | Hover, small state changes, labels fading in  |
| `--t-view`   | 220ms                             | A view that arrives: a note tab, an AI panel tab |
| `--t-drawer` | 240ms                             | The rail and the Notes drawer opening and closing |
| `--ease-out` | `cubic-bezier(0.2, 0.7, 0.2, 1)`  | All of the above                              |

A setup step arrives in 260ms. The welcome intro is the one staged
moment: the boat sails in, the wave draws, the title rises word by word, the
Next button arrives last, and the boat keeps a slow bob. A review card turns
over in 560ms and the next one slides in from the right in 320ms. The rail
opens and closes like a drawer: only its width moves, in 240ms, while its
buttons and labels keep one layout (the closed rail clips them) and the labels
fade in over 160ms. The Notes drawer slides in from the left edge and back
out in `--t-drawer`, with its scrim fading; it leaves the page when the slide
ends. Skeleton bars carry a slow 1.6s shimmer and the typing dots a 1.2s
bounce.

The views of a note (Note, Summaries, Flashcards, Quiz) are stacked in one
cell and stay built once opened. The view that opens fades in over the last
one in `--t-view`; the last one stays drawn underneath until the fade ends,
so there is no blank frame, and nothing changes size or place. A view that is
opened again shows what it held (text, scroll position, open forms) and reads
its data again without going back to its loading state. The AI panel's Study
and Chat tabs arrive with the same fade, and the chat thread comes back at
the place the reader left it.

Everything respects `prefers-reduced-motion`: animations are skipped and
content is simply there (the rail jumps to its width, the drawer appears and
goes at once, a view changes instantly, skeleton bars and typing dots are
still).

## Components

- `titlebar`, `titlebar-tab-active`: open notes are tabs in the title bar.
  It holds the logo, the tabs and the theme button, and nothing about AI.
- `model-picker`: the chip under a chat box (general chat and the AI panel's
  chat) that switches the chat model; its list opens upwards, 384px wide (the
  panel's width in the AI panel). A row wraps its text and never cuts it: the
  model id in mono, its summary, its size with why it fits this machine
  ("9.3 GB · Fits in 16 GB GPU"), and whether it is on this machine. The
  model in use carries a petrol badge with a check and "Using this". An amber
  dot always has its words beside it ("Not on this machine yet") and a legend
  under the list. Arrow keys, Home and End move between rows, Enter picks,
  Esc closes and returns focus to the chip.
  The active tab is lighter than the bar (`--tab-on`), with a 2px top line
  in the notebook colour; a note whose notebook has no colour gets no line.
- Checkbox: drawn by the app (`ui.css`), not by the webview: a 20px box with
  a `primary` fill and a tick, or a dash when partly ticked.
- `rail`, `rail-item-current`: icon buttons with a tooltip and an accessible
  name; the current screen has the `elevated` background.
- `button-primary`: one per screen. `button-secondary` is the same shape with
  a border and no fill; the ghost button has no border and `text2`.
- `button-round-next`: the arrow button at the bottom right of the welcome
  intro.
- `input`: a `card` field with a border darker than `border`, so the field
  edge passes 3:1.
- `card`: option lists and setting rows.
- `segment-selected`: the chosen option of a segmented choice.
- `settings-nav`: Settings tabs, each with an icon; the current tab is a card
  with a petrol underline.
- `setup-step-current`: the round marker of the current setup step. A done
  step keeps a petrol outline.
- `sheet`, `sheet-ground`: the ruled note sheet on the desk.
- `ai-panel`: the AI drawer over a note.
- `focus-ring`: a 2px outline, 2px away, on every focusable element.
- Notebook marks: a book icon in the notebook colour (a note icon in neutral
  for Loose notes), a star that fills in petrol for a favourite, section tabs
  with a 3px top stripe in the notebook colour, and a band of the colour at
  22% over a recent-note card.
- Import badge: a petrol dot on the rail's Import button while an import
  runs, a check when it ended and the result was not opened yet.
- Review card: an index card on `paper`, ruled every 44px (32px when the
  text is long) with the margin line across the top, a handwritten Front or
  Back, and the text in the note face on the lines.
- Rating: a `card` button with a 3px bottom edge in its status colour (Again
  `bad`, Hard `warn`, Good `ok`, Easy `info`); the marked one takes the `bg`
  fill and an ink outline. Colour is never the only mark: each has an icon, a
  name and its key.
- `toast` (`ui/Toast.tsx`): what just happened, with at most one action
  (Undo). A compact `card` bar (`elevated` in Dark desk) with a `border`,
  `s2` shadow, 3px petrol left edge and petrol action button at the bottom
  right of the screen, beside the open AI panel and above a selection bar. It
  is a polite live region, leaves after 8 seconds, waits while the pointer or
  the focus is on it, and its action also answers Ctrl+Z when nobody is
  typing. It rises 8px in `--t-view`, only when motion is allowed. Moving to
  the trash and moving notes never ask first: the toast undoes them.
- Row selection (`ui/SelectionBar.tsx`): a checkbox in `primary` at
  the start of a note row, shown under the pointer or the focus and on every
  row once one is selected (always where nothing hovers); a selected row
  takes `primary` at 9%. The selection bar is a `card` with `s2` that sticks
  to the bottom of the list (a strip above the footer in the Notes drawer):
  Clear, "N selected", Select all, then the actions. Shift-click selects a
  range, Esc clears, Ctrl+A selects all.
- Note row menu: the three-dot button of a note row opens against the
  window, so a list that clips its rows cannot cut it off, and upwards when
  there is no room below.
- Move to… picker: the notebook › section tree as one radio group in a
  `card` box, sections indented 48px, the choice on `primary` at 12% with a
  check, "Current location" beside where the note is, and New notebook
  inline under the tree.
- Trash rows: two lines (name with what it is, then "Deleted <date> ·
  Deleted forever in N days"), the notebook's book icon in its colour, and
  Restore and Delete forever as ghost buttons that keep only their icon
  under 980px. Delete forever and Empty trash are the only confirmations.
- `skeleton` (`ui/Skeleton.tsx`): bars shaped like lines of text, 12px high
  and fully rounded, 16px apart, in the `bar` colour (`--skel`), the last line
  shorter. It stands wherever text is loading, in place of a spinner or a
  "Loading…" line: `Skeleton` for paragraphs (with a taller title bar, or one
  bar per rule on a sheet), `SkeletonRows` for a list, and `Loading` around
  them, which says what is loading once as a status. The bars are hidden from
  a screen reader. A loading screen never shows its empty-state text.
- `typing-dots`: three 6px dots in `text2` beside the status text of a reply
  or a study action that is being written. A chat reply shows them with
  skeleton lines until the first words arrive, then with the text.
- `text-size-preview`: the corner of a sheet in the setup's Appearance step,
  with a sample title and two lines at the chosen Text size, on the rules.
- Chat: the question is an `elevated` bubble on the right, the answer a
  `card` on the left; a citation is a bordered chip with a note icon. The
  message box is a `card` with only Send in it; the mode and the model sit
  under it without a box.

Each component has a light and a `-desk` variant so the theme switch is
explicit in the token file.

## Do's and Don'ts

- **Do** use the tokens (`var(--card)`, `bg-card`) instead of literal colours.
- **Do** keep petrol for actions and focus, and notebook colours for
  notebooks.
- **Do** show a skeleton where text is loading, and say what is loading once.
- **Do** keep ruled paper for notes, summaries, flashcards and quizzes.
- **Do** give every icon button an `aria-label` and a visible focus ring.
- **Don't** add a colour, radius or font here without adding it to
  `tokens.css`, and the other way round.
- **Don't** use a status colour as text on the light theme; use the `-text`
  variant.
- **Don't** let the AI panel or a drawer push the main content.
- **Don't** use a spinner for text that is on its way, or let a title be cut
  off where it could wrap.
- **Don't** animate anything that ignores `prefers-reduced-motion`.
