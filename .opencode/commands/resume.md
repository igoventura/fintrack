---
description: Load the previous session's handoff and continue where it left off
---

Start by reading `.handoff.md` at the repo root, if it exists. Then:

1. Open `docs/PROJECT.md` and reconcile the tracker with the handoff.
2. Pick up the part named in the handoff and follow its **Start (kickoff)** block,
   **Tasks**, **Acceptance criteria**, and **UI parity (mockup screens)** checkpoints in
   `docs/parts/`.
3. If `.handoff.md` is missing or empty, fall back to `docs/PROJECT.md` and start the
   next ⬜ part instead.

Keep working within the current part's scope. Frontend work is only done after opening the mockup
and the app side by side and fixing visible differences; record the check in the handoff. When you
finish, run `/handoff` again to leave a fresh handoff for the following session.
