# M3-goals: `get_goals` ignores categories in hidden groups

- Milestone: M3 (before go-live)
- Branch / worktree: `t/M3-goals`, `../YNAB_AutoCategorizer.wt/M3-goals`
- Depends on: M3-rebuild (merged; report §5 F7)
- Touches (exclusive while running): store/snapshot_read.go and its tests, mcp/ (only if the tool's output needs a field)
- Plan refs: docs/build/reports/M3-rebuild.md §4 (H3, H5) and §5 F7
- YNAB access: none
- Deploy: no (deployed with F1 on the rebuild day)

## Goal
After the rebuild hides the `Retired` group and others, MCP `get_goals` doesn't list their categories as live goals.

## Scope
- `store/snapshot_read.go` `Goals`: leave out categories whose group is hidden (or deleted), the same rule
  `classify.Eligible` uses for `GroupHidden`. Keep today's handling of the category's own hidden and deleted flags.
  Pick leave-out vs. flag; prefer leave-out unless an MCP caller needs to see hidden goals, and say why.
- Check the other MCP reads in `store/snapshot_read.go` and `store/transactions_read.go` for the same gap; fix only
  `Goals`, list any others as follow-ups.
- Tests: a category with a target in a hidden group is not returned; one in a visible group is.

## Out of scope
- Classifier, YNAB calls, deploys.

## Acceptance (each must be demonstrably checked)
- [ ] New tests pass; existing `Goals` / MCP tests still pass.
- [ ] go build ./... && go vet ./... && go test ./... green
