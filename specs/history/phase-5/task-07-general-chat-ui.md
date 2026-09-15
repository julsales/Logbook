# Phase 5 Task 07 — General chat UI

## Goal

Full-page general chat matching `wireframe/index.html` (`#generalChatContent`, sidebar Chat). Distinct from the note side-chat drawer. Citations visible. UI never blocks.

## UI

- Sidebar control labeled **Chat** opens the general chat page (wireframe `switchToGeneralChat`).
- Title/empty state: "Ask anything about your study material. Citations show which notes and references informed each answer."
- Input placeholder: "Search across your library…" + Send.
- Ask / Explain / Socratic mode switcher (same modes as side chat; does not change retrieval scope).
- Stream assistant tokens via `generalchat:token` (not `chat:token`).
- Show citation titles under the assistant bubble (note or KB names). Clicking a note citation may open that note if easy; not required.
- Disabled copy when Ollama is not ready (same sentence as the AI panel).
- Assistant markdown via `MarkdownView`. Never raw HTML.

## Responsive check (required)

Verify at ~1280px and ~375px:

- Desktop: chat column uses the main pane; sidebar stays 56px; input visible.
- Narrow: no horizontal page scroll; mode buttons and input wrap; Chat nav control remains reachable.

Use shared classes in `frontend/src/components/classes.ts`.

## Tests

Frontend tests: Chat nav opens the page, empty state, send calls mocked `StartGeneralChat`, citations render, mode switch, Ollama-disabled Send. Assert side chat still exists (Ask AI drawer) and does not use general-chat bindings. No real Ollama.
