# 0054. The interface is in English and Brazilian Portuguese

- Status: Accepted
- Date: 2026-12-06

## Context

The first-run setup and Settings already store an interface language ([0047](0047-first-run-setup-shows-once.md)), but nothing used it: the whole interface stayed in English. The AI output language ([0016](0016-ai-output-language.md)) is another setting and never translated the interface. Julia decided that every string of the interface is available in English and in Brazilian Portuguese, and that the language is chosen in Settings.

## Decision

- Every string a person reads in the interface exists in English and in Brazilian Portuguese: labels, buttons, placeholders, tooltips, accessible names, dialogs, empty states, errors the interface itself writes, counts and plurals, and the dates the interface formats.
- The interface language is one of Auto, English and Português (Brasil). The selector is in the setup and in Settings, under Personalization. Auto is the default: it follows the system language and reads any Portuguese as Brazilian Portuguese, and anything else as English. A person who picked a language keeps it, whatever the system says.
- A change applies at once, without restarting. The choice is saved per installation in `preferences.json` with the theme and the text size, and the language last used is remembered so the window does not open in English first.
- The interface language is separate from the AI output language ([0016](0016-ai-output-language.md)): changing one never changes the other, and neither translates a note.
- The messages live in `frontend/src/i18n/messages/`, one file per area with both languages side by side. The Brazilian Portuguese messages are typed against the English ones, and tests fail on a missing, empty or extra message, on a placeholder that differs between the languages, on an English message left untranslated, and on text written straight into a component instead of taken from the catalog.
- A new string is added to both languages in the same change as the screen that shows it.

## Consequences

- Text that does not come from the interface stays as it is: the person's notes, model names and the descriptions the model catalog gives, and the error messages the Go side writes. Translating those is a separate decision.
- A language is added by adding it to the catalog files, the selector and the Go language list in `internal/preferences`.
- The layout checks (`npm run test:responsive`) also run the tightest screens in Portuguese, which runs longer than English.
