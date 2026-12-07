# M3-notes: No YNAB-note fallback; `Needs a job!` is internal

- Milestone: M3 (before go-live)
- Branch / worktree: `t/M3-notes`, `../YNAB_AutoCategorizer.wt/M3-notes`
- Depends on: M3-rebuild (merged; report §5 F2)
- Touches (exclusive while running): classify/ (not classify/policy.json)
- Plan refs: docs/build/reports/M3-rebuild.md §5 F2; docs/build/reports/M3-jevctx.md (the note-leak hole)
- YNAB access: none
- Deploy: no (merged, deployed with F1 on the rebuild day)

## Goal
The classifier never sends a category's YNAB note to Jev or `claude`, and YNAB's `Needs a job!` placeholder is never a
candidate.

## Scope
- `classify/candidates.go` (around line 62): a candidate with no policy description gets an empty description, never
  the YNAB note. Remove the fallback and any now-dead plumbing for notes in the candidate path.
- Add `Needs a job!` to `internalNames` (match the way the other internal names are compared) so `Candidates` and
  `Eligible` both leave it out. Check whether `LabeledHistory` / calibration should drop labels on it too and do the
  same there if it is in `classify/`; otherwise list it as a follow-up.
- Tests: a category whose note holds a number and no description → request carries no note text; `Needs a job!` is not
  a candidate and not in `Eligible`.

## Out of scope
- `policy.json` (F1), the alias map (F3), any YNAB call, deploys.

## Acceptance (each must be demonstrably checked)
- [ ] New tests above pass; `grep -n -i note classify/candidates.go` shows no path that copies a YNAB note into a request.
- [ ] Candidates hash changes are expected: say so in the Result (calibration is redone after the rebuild anyway).
- [ ] go build ./... && go vet ./... && go test ./... green

## Result
- Status: DONE
- What changed:
  - `classify/candidates.go`: the YNAB-note fallback is gone; a candidate with no policy description gets `""`. `c.Note`
    is no longer read anywhere in `classify/` (the store field stays, used by the mirror).
  - `classify/candidates.go`: `Needs a job!` added to `internalNames` (folded, like the others), so `Candidates` and
    `Eligible` both drop it. When the plan has it, its name is also appended to `CandidateSet.SetAsides`, the list both
    callers (`classify/pipeline.go`, `calibrate/load.go`) already pass to `store.LabeledHistory` as `excludedNames`. So its
    labels are dropped from history at runtime and in calibration (no rule, no blocking dissent, no hard negative), with
    no change outside `classify/`.
  - Comments updated in `classify/types.go` (`Candidate.Description`) and `classify/policy.go` (`Descriptions`).
  - Tests: `TestCandidates_NoteNeverUsed`, `TestCandidates_NeedsAJobIsInternal`, `TestCandidates_Exclusions` updated
    (note no longer becomes the description), and `classify/jev` `TestClassify_NoCategoryNoteInRequest` (a note holding
    `$4,321.00` with no description: the Jev request body carries none of it; criterion is `Group: Home.`). Checked the
    tests fail with the old fallback restored.
- Acceptance:
  - New tests pass: `go test ./classify/...` → ok. `grep -n -i note classify/candidates.go` → only line 50, a comment
    saying the note is never sent; no code path copies a note.
  - Candidates hash: expected to change for any plan where a category had a YNAB note and no policy description (its
    description is now empty), and where `Needs a job!` exists (no longer a candidate). The current `calibration.json`
    will stop applying until calibration is redone, which is planned after the rebuild anyway.
  - `go build ./... && go vet ./... && go test ./...` → all green.
- Deviations from brief: none. Design choice: `Needs a job!` rides on `SetAsides` rather than a new field, to keep the
  change inside `classify/`; the field's comment says so.
- Follow-ups for backlog:
  - Optional rename of `CandidateSet.SetAsides` to something like `HistoryExcluded` (touches `calibrate/load.go`).
  - `gofmt -l classify` lists `classify/pipeline.go` and `classify/pipeline_test.go`. That was already true before this
    task; I didn't touch them.
- Docs follow-ups: CLAUDE.md `classify/` bullet: add `Needs a job!` to the excluded candidates ("set-asides, hidden,
  deleted and internal categories (YNAB's `Needs a job!` counts as internal)"), and say category descriptions come only
  from `policy.json`, never the YNAB note.
