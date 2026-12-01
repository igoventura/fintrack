---
description: Wrap up this session into an uncommitted handoff for the next session
---

Write a session handoff to `.handoff.md` at the repo root. Do **not** commit it.

Inspect the repo first — `docs/PROJECT.md` (tracker), the active part doc in `docs/parts/`,
and `git status` / recent commits — then fill in these sections in the file:

1. **Part** — the part/phase currently in progress: number, title, and Status
   (⬜/🔵/✅), as listed in `docs/PROJECT.md`.
2. **Done this session** — concrete work completed: files changed, commits, decisions made.
3. **Drift** — any place the implementation differs from the docs; note whether
   `docs/assets/decisions.md` needs updating.
4. **UI parity** — if this session touched the frontend, list every mockup screen opened and
   compared side by side with the app, the visible differences fixed, and any remaining or
   intentional deviations (with the `decisions.md` entry). If no screen was compared, say so
   explicitly — frontend work is not done until it has been checked against the mockup.
5. **Next** — the remaining Tasks and Acceptance criteria for the current part, in order
   (copy from the part doc), including its **UI parity (mockup screens)** list.
6. **Blockers / open questions** — anything unresolved (missing credentials, pending
   decisions, etc.).

Rules:

- Write to `.handoff.md` (Markdown), overwriting any previous handoff.
- Keep it concise and actionable — the next session starts by reading it.
- Do **not** `git add` or commit `.handoff.md`; it is git-ignored.
- If you also updated the tracker or docs this session, commit those separately
  (they are meant to be committed), and leave `.handoff.md` out of that commit.
