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

## Result
- Status: DONE
- What changed:
  - `store/snapshot_read.go` `Goals`: leaves out categories whose group is hidden or deleted
    (`COALESCE(g.hidden,0)=0 AND COALESCE(g.deleted,0)=0`), the same rule as `classify.Eligible`'s
    `GroupHidden`/`GroupDeleted`. The category's own flags are handled as before: deleted is dropped, hidden is
    reported (`Hidden`). A category with no group row is still returned, as before.
  - Leave-out rather than flag: hiding a group is how the rebuild retires categories (H5), so their targets aren't live
    goals. `get_goals` and the `get_financial_snapshot` goal summary (count, complete, total left) both come from
    `Goals`, and a flag would still inflate that summary unless every caller filtered it. No MCP caller needs retired
    targets, and the tool's output needed no new field.
  - New `store/snapshot_read_test.go`: a visible group's goal is returned; hidden-group and deleted-group goals are
    not; a category's own hidden flag is reported, and its own deleted flag drops it. This test fails without the fix.
  - `mcp/tools_snapshot_test.go` fixture: added a `Retired` hidden group with a goal. The existing `TestGoals`
    (2 goals, $6,000 left) now covers it end to end.
- Acceptance:
  - New tests pass, and existing Goals/MCP tests still pass: pass (`go test ./store -run TestGoals`, `go test ./mcp`)
  - `go build ./... && go vet ./... && go test ./...`: pass
- Deviations from brief: none
- Follow-ups for backlog: none. The other MCP reads don't have this gap. `QueryLines`, `CategoryTotals`,
  `MonthlyFlows`, `IncomeLines` and `HistoryRange` read transactions, and spending under a since-hidden category is
  still real history, so it should stay. `Accounts` doesn't involve categories. `NameMatches` keeps even deleted rows
  on purpose, so old transactions stay findable.
- Docs follow-ups: CLAUDE.md `store/` or `mcp/` line could note "`Goals` leaves out categories in hidden or deleted
  groups".
