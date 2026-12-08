# 0050. Note text size is a saved preference

- Status: Accepted
- Date: 2026-12-05

## Context

The Appearance step of the first-run setup and the Personalization tab of Settings were drawn with a Text size choice marked as proposed, and the setup preview showed placeholder bars. Reviewing the redesign, Julia decided that the step is the text-size setting: the choice is real, and the preview shows sample note text that changes with it.

## Decision

- Note text has three sizes: Small (16px), Medium (18px, the default) and Large (21px).
- The size is saved per installation, in `preferences.json` with the theme and the interface language ([0047](0047-first-run-setup-shows-once.md)). A missing or unknown value reads as Medium.
- It applies to the text of the note sheet and of a summary sheet. Headings scale with it. The rules of the sheet stay 36px apart at every size, and the note title, the interface and flashcards do not change.
- It is chosen in the Appearance step of the setup and in Settings, under Personalization. The change applies at once.
- The setup preview shows a sample title and two lines of note text at the chosen size.
- The Lines choice of the wireframe (none, ruled, grid) is not built: a sheet is always ruled.

## Consequences

- Anything that draws note text reads `--note-size` instead of a fixed size.
- A later Lines choice needs its own decision.
