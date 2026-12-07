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
