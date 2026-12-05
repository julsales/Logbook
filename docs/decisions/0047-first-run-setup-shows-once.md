# 0047. First-run setup shows once

- Status: Accepted
- Date: 2026-12-05

## Context

Until now a small onboarding dialog appeared whenever no workspace was open, so it could come back later in the life of an install. The interface redesign replaces it with a full-screen setup, and Julia decided that this setup belongs to the first launch only: what it asks can be changed afterwards in Settings.

## Decision

- The first launch ever opens with an animated welcome ("Welcome to Logbook", with a round Next button at the bottom right) and then the setup: workspace, notes, local AI, appearance, and a summary. The animation is skipped under `prefers-reduced-motion`.
- The setup never shows again. Whether it was completed is saved per installation, in `preferences.json` in the Logbook app-data folder, not in a workspace, so a new or reopened workspace cannot bring it back.
- An installation that already has a workspace counts as set up, and that answer is saved the first time it is read. If the preferences cannot be read, the app behaves as an existing install.
- When no workspace is open after the first run, a small dialog offers to create or open one. It is not the setup.
- The setup creates the workspace only when it is needed: when an import starts, or at the end. A model download starts only when the person asks for it, and it continues in the background.
- The theme chosen in the setup or later is saved in the same preferences file. The first run opens on Light paper.
- The interface language selector, in the setup and in Settings, only stores the preference. The interface stays in English and nothing is translated. The AI output language ([0016](0016-ai-output-language.md)) is a separate setting and is unchanged.

## Consequences

- Anything the setup asks must also be reachable from Settings.
- Leaving the setup halfway after an import created the workspace counts as set up on the next launch.
- A stored interface language exists before any translation does; a later decision says what it changes.
