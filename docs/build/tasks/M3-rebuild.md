# M3-rebuild: Rebuild plan for the clean-slate category list

- Milestone: M3 (before go-live)
- Branch / worktree: `t/M3-rebuild`, `../YNAB_AutoCategorizer.wt/M3-rebuild`
- Depends on: M3-simplify, M3-jevctx (merged); the clean-room design in `~/dev/finbot-blind/` (outside the repo)
- Touches (exclusive while running): docs/build/reports/, deploy/restructure/ (new spec file only)
- Plan refs: R6, R8, R8a, R10; STATE.md → Decisions 2026-11-23 (all entries)
- YNAB access: read-only live (`finbot restructure` without `--apply`: GETs only). Read-only copy of hoid's DB if
  needed (the copy loop in `tests/acceptance/M3/hoid_check.sh`). No writes anywhere, no Jev calls.
- Deploy: no

## Goal
Brendan gets one page he can approve step by step: how the live plan moves from today's 45 categories to the agreed
22-category Conscious Spending Plan list, what happens to past categorizations, what finbot must change before it
classifies against the new list, and how the 200+ labelling session fits in. Plus a restructure spec for the YNAB side.

## The agreed list
Start from `~/dev/finbot-blind/PROPOSAL.md` (revision 3: names, classifier descriptions, targets). Brendan's final
changes on top of it (2026-12-06):
- **Remove** Emergency fund.
- **Add** Larks Dues: $25 quarterly (Fixed Costs). Keep the next due date from `csp-2026-11b.json`.
- **Add** Reimbursement: work or other spending someone pays back. Pick the group and say why.
- 401(k): no contributions right now (the new employer hasn't set one up). It's a topic for the monthly meeting; no
  category change.

So: Fixed Costs (Mortgage, Utilities, Groceries, Fuel, Medical & therapy, Lessons school & activities, Household &
personal care, Subscriptions & fees, Gifts & celebrations, Irregular buffer, Larks Dues, and Reimbursement if it goes
here), Investments (Investing), Savings (Giving, Travel, Auto repairs & expenses, Auto replacement, Home improvement),
Guilt-Free (Guilt-free spending, Brendan fun money, Hilarie fun money).

`PROPOSAL.md` names people and real payees. Don't copy people's names into the repo; generic merchants are fine.

## Scope
1. **Mapping.** Every current visible category in the active plan (by group) → its new category, or "retire". Flag
   any current category with real spending in the last 12 months that has no clear home (for example home insurance,
   emergency preparedness, tech replacement) and propose one.
2. **Wipe options.** Brendan said he's open to "wipe all categories and categorizations and start brand new". Compare,
   with what each means for YNAB, finbot and history:
   - A. In place: create the new groups and categories, move balances, hide every old one. Past transactions keep
     their old (hidden) categories.
   - B. Like A, and also recategorize past transactions to the new list (how many rows, how many PATCH calls against
     the 200/hr budget, the risk, and whether `writer/` or restructure could even do it today).
   - C. A YNAB Fresh Start or new plan (check YNAB's docs for what it keeps and drops: categories, balances, bank
     links, targets) and finbot switching `YNAB_BUDGET_ID`, with the old plan becoming an archived label plan.
   Recommend one. Say plainly that every live step needs Brendan's explicit go on the exact printed list.
3. **Spec.** Write `deploy/restructure/csp-2026-12.json` for the recommended option, in the existing spec format (see
   `csp-2026-11b.json` and `cmd`'s restructure parser), with targets. If the format can't express something
   (moving balances, hiding, recategorizing), list it as a manual YNAB step instead. Supersedes `csp-2026-11b.json`;
   say whether that file should be deleted.
4. **finbot changes needed before classifying against the new list.** List them as follow-up tasks with a one-line
   scope each, in order. At least: `policy.json` descriptions for every target (from PROPOSAL.md, rewritten without
   people's names); excluding the no-transaction buckets (both fun money, Irregular buffer, Auto replacement) from
   candidates; `Needs a job!` as internal; dropping the YNAB-note fallback; the calibration label alias map (old →
   new, from scope 1) and `manual_labels` / `finbot label` for the session (M3-jevctx §5); `finbot sync --archived`
   on hoid; the store rules from PROPOSAL.md's hard cases (Costco/Walmart/Smith's → Groceries, Target/Amazon →
   Household, Amazon Nov 15–Dec 24 → Gifts): say whether each is a description, a payee rule, or needs code.
5. **Order of operations.** One numbered list from today to `CLASSIFY_MODE=auto`: who does each step (Brendan, sup,
   a builder), and which steps write to the live plan.
6. Write `docs/build/reports/M3-rebuild.md`: the final list (one table per CSP group: category, description, target),
   the mapping, the options and recommendation, the follow-up tasks and the order. Lead with what Brendan must decide.

## Out of scope
- Any YNAB write, `restructure --apply`, policy.json or code changes, calibration, deploys.

## Acceptance (each must be demonstrably checked)
- [ ] `./finbot restructure --spec deploy/restructure/csp-2026-12.json --plan <active plan>` (no `--apply`) parses and
      prints its change list with 0 unresolved; the count is in the report.
- [ ] Every current visible category appears in the mapping.
- [ ] Neither fun-money bucket, Irregular buffer nor Auto replacement is a classifier target.
- [ ] `grep -E '[0-9a-f]{8}-[0-9a-f]{4}' docs/build/reports/M3-rebuild.md deploy/restructure/csp-2026-12.json` → no
      matches; no people's names in either file.
- [ ] go build ./... && go vet ./... && go test ./... green

<!-- Builder appends ## Result and, if needed, ## Handoff below. -->

## Result
- Status: DONE
- What changed:
  - `docs/build/reports/M3-rebuild.md`: the owner's decisions first, then the final list (one table per CSP group), the
    mapping of all 58 visible and 9 hidden categories, options A/B/C with a recommendation (A, in place by renaming), the
    spec summary and hand steps H1–H6, follow-ups F1–F6, and the order of operations.
  - `deploy/restructure/csp-2026-12.json`: new spec. 66 changes: 15 renames, 3 creates, 18 targets, 30 moves to Retired.
- Acceptance:
  - restructure dry run on the live plan (no `--apply`): pass. 66 changes, unresolved 0, 22 warnings (fix 1: every
    retired category is marked `no_target`; the 22 that still have a target are listed for removal by hand, H3).
    `./finbot restructure --spec deploy/restructure/csp-2026-12.json`
  - every current visible category is in the mapping: pass. 58 visible (from a GET of the live categories) plus the 9
    hidden ones, report §2.
  - no fun-money bucket, Irregular buffer or Auto replacement as a classifier target: pass. Marked ✗ in §1 and
    excluded by F1's set-aside keywords `Money`/`Buffer`/`Replacement` (checked against `classify/policy.go:78`).
  - UUID grep and people's-name grep on both files: pass (no matches).
  - `go build ./... && go vet ./... && go test ./...`: pass.
- Deviations from brief:
  - The list has 21 categories, not 22: revision 3 had 20, minus 1, plus 2. Flagged as decision 2.
  - The brief says 45 current categories; the live plan has 58 visible today.
  - The fun-money buckets are renamed by hand in YNAB (H1): their current and agreed names contain people's names,
    which the spec may not hold.
  - Option A uses renames for categories whose whole history fits the new one, instead of creating every new
    category; history follows those renames.
- Follow-ups for backlog: F1–F6 in report §5. Close BA-27 as superseded. BA-25 is folded into H5. New owner questions:
  report decision 4 (home insurance). Decisions 5 and 6 need no action since the fix-1 correction.
- Docs follow-ups: delete `deploy/restructure/csp-2026-11.json` and `csp-2026-11b.json` once approved. STATE.md: fix
  "22-category" to 21.
- Fix 1 (review ../_reviews/M3-rebuild.md, 5 findings):
  1. Retired targets: option (b). All 33 `Retired` entries in the spec are `no_target`, so the dry run lists the 22
     with a target (H3 now covers them plus the six birthday categories). Option (c) is follow-up F7: `Goals` ignores
     categories in hidden groups. The report says why Cell Phone was the only one before: its past target date would
     have made the restructure roll it forward.
  2. §6: F1/F2 (and F7) are deployed the same day as the apply (step 8). The window from the apply to the deploy is
     left out of the dry-run judgement (step 10).
  3. §3: 172 retired lines, 18 movable (the 2 fun-money lines were counted by mistake).
  4. §3/Sources: the Fresh Start facts are marked as from YNAB's article (2026-12-03), read through its `.md` export,
     not tested.
  5. §2: a note that pre-window Gas & Transport lines are mixed (no alias; they go to the label pool).
  - Also fixed (not in the review): the first report misread milliunits, so every target and balance in decisions
    4–7 and H2 was 10 times too high. Corrected from the dry-run output. Decisions 5 and 6 no longer need action.
  - Re-checked: the dry run (above), the id and name greps (no matches), go build/vet/test (green).
- Fix 2 (re-review, 3 findings):
  1. H2 is now a rule: cover every negative Available in a category going to `Retired` (and the six birthday
     categories) before hiding. The 2026-12-06 balances from MCP `get_goals` are kept as an example only, with its
     limit noted (it lists only categories with targets). The correction note no longer says the balances come from
     the dry run, which prints none.
  2. Decision 6: the retired subscription targets are about $84/mo ($55.95 monthly plus about $28 annual). It's about
     $100 with Subs - YNAB, which is renamed, not retired. The conclusion stands.
  3. The correction paragraph moved below decision 9, so the numbered list is unbroken.
  - Re-checked: dry run 66 changes, unresolved 0, warnings 22. The id and name greps found nothing. go build/vet/test
    are green.
