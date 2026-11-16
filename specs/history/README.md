# Historical implementation specs

This directory preserves completed phase/task instructions because they contain useful original intent, API boundaries, test expectations, limits, and regression clues.

They are **historical reference, not current source of truth**.

Rules for agents:

- Do not load this directory or a whole phase by default.
- Use the smallest specific task file when debugging behavior that originated there.
- Current `CONTEXT.md`, focused specs routed by `specs/README.md`, production code, and tests take precedence when history disagrees.
- Original files may mention their former paths under `specs/agents/`; interpret those as historical path references, not active loading instructions.
- Each phase's agent brief is `phase-N/phase-brief.md` (formerly `AGENTS.md`, renamed on 2026-11-16 so agent tools stop loading it as live instructions).
- Do not edit historical task text merely to make it look current. Add current behavior to the focused spec/changelog instead.

The old root Phase 1 `PLAN.md` is preserved here as `phase-1/hardening-plan.md` so its regression/testing rationale remains searchable without acting as the repository roadmap.
