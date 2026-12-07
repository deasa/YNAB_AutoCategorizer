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
