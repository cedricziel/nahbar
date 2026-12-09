---
name: story-climb
description: Raise the Nahbar board-story score one cluster at a time — pick the next open acceptance criteria from `make score`, specify them as OpenSpec scenarios with `**Story:**` trace lines, add pending story tests, then build the behavior and remove `pending`. Use when asked to work on board stories, amend specs from the planning board, or continue the hill climb. Not for spec-backlog scenarios without a board story.
---

# Story climb

The score is computed, not committed: `make score` prints it, CI ratchets it against the base commit, the handbook publishes `stand.json` for `main`. The catalog of jobs, stories and AK is `docs/stories/katalog.md`; conventions are in `docs/user-stories.md`. Read those two first.

## One round

1. `git fetch origin main && git rebase origin/main`, then `make score`. The `next:` list shows open AK, Phase 1 first, with their state:
   - `unspecified`: no scenario names the AK.
   - `untested`: scenarios exist, no story test.
   - `pending`: tests exist and call `pending`.
2. Pick one cluster: the AK that share a capability or a missing building block (for example everything about cancellations). Prefer clusters that unblock others and the Phase 1 deadline.
3. **Spec PR** (when `unspecified`): open an OpenSpec change named after the cluster (`openspec/changes/<name>/` with proposal, specs and tasks; rules in `openspec/config.yaml`). Write each AK as requirements with concrete WHEN/THEN scenarios that use the personas Petra, Nicole, Matthias and Frau Meier, and add `- **Story:** S<n> AK<m>` under each title. If an existing scenario already describes the AK, add the trace line there instead of a new scenario. In the same PR add a tagged story test per scenario: a real test where the behavior already exists, `pending(...)` where it does not. Run `openspec validate --all` and `make score`. Commit no score file; CI compares the score with `main` and fails a drop.
4. **Build PR**: implement the behavior test-first, replace `pending` with the real test, tick the change's tasks, run `make score` and the `verify` skill.
5. Merge when CI is green (the `openspec` job rejects a stale or dropping score), deploy as `openspec/config.yaml` asks, and report the new board score.

## Rules

- Specs in the repo are the source of truth; the Excaliself board only mirrors them.
- Never remove a scenario or its trace line to raise the score; change a scenario only when the requirement changed.
- An AK counts only through tests that run in CI or that you ran with `make stories`.
- Keep each PR under about 500 lines; split spec and build work.
- The public handbook regenerates from the same catalog, specs and tags (`make handbook`); run it when you change the catalog format or rename a story.
