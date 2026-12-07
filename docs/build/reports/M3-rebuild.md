# M3-rebuild: moving the live plan to the agreed Conscious Spending Plan list

Date: 2026-12-06. Read-only work: one `finbot restructure` dry run against the live plan (one GET), one read of the
live category list (GET), and the MCP tools for spending counts. Nothing was written anywhere.

**Recommendation: option A, done in place by renaming.** Each new category reuses the old category whose history fits it
completely, so its past transactions take the new name. Everything else moves to `Retired` and gets hidden. That's 66
API changes in one run (67 requests), then about 15 minutes of hand steps in YNAB. Every live step below needs your
explicit go on the exact printed list. Nothing has been applied.

## Decisions for the owner

1. **Approve option A** (§3) and the 66 printed changes (§4). Or pick C (Fresh Start) instead.
2. **Count.** The list has **21** categories, not 22. Revision 3 had 20. Removing Emergency fund and adding Larks Dues
   and Reimbursement makes 21. Nothing is missing. The earlier note just miscounted.
3. **Reimbursement goes in Fixed Costs**, where it already is, so it needs no change. An unpaid reimbursement is a cost
   someone else will pay back. It doesn't build toward a goal, so it isn't Savings. It nets to $0 over time, so it
   gets no target. It is a classifier target. Confirm.
4. **Home insurance.** `Home - Insurance` has a target of $800 by 2027-06-28, but nothing was spent from it in the
   last 12 months. If the premium is paid through mortgage escrow, retire it, since Mortgage covers it. If it is billed
   directly, add "home insurance premium" to Mortgage's description and about $67/mo to Mortgage's target. Which is it?
5. **Auto insurance (no action needed unless you disagree).** `Auto - Insurance` has a target of $766 by 2027-02-11,
   which looks like one 6-month premium. History shows about $1,300 in February and $800 in August. The new Auto
   repairs & expenses target of $350/mo was set from that history, so it already covers insurance.
6. **Subscriptions & fees at $225/mo (no action needed).** The retired subscription targets come to about $84/mo:
   Spotify, Canva and Google One at $55.95/mo together, plus Amazon Prime $149.08 by Aug, Disney+ $171.91 by Aug and
   domains $12 by Jul (about $28/mo together). Adding Subs - YNAB ($16.10/mo), which is renamed into Subscriptions &
   fees rather than retired, brings it to about $100/mo. $225 also covers card fees and interest, and matches the $221/mo seen in history.
7. **Categories with no clear home** (§2, flagged): emergency preparedness and tech/computer replacement go to
   Household & personal care. Medical & dental (savings) goes to Medical & therapy, and its $2,500 goal is dropped.
   Confirm.

8. **The two fun-money buckets** are named after people, and this repo keeps names out of its files. So the spec leaves
   them alone, and you rename them by hand in YNAB (hand step H1). If you'd rather the spec do it, pick names without
   people's names (for example "Fun money 1" and "Fun money 2").
9. **Delete `deploy/restructure/csp-2026-11.json` and `csp-2026-11b.json`.** `csp-2026-12.json` replaces both, and
   neither was ever applied. BA-27 (approve 11b) closes as superseded.

*Correction (fix 1):* the first version of this report misread YNAB's milliunits as cents in decisions 4–7 and
hand step H2, so every target and balance quoted there was 10 times too high. The target figures in decisions 4–7
and §4 now come from the restructure dry run's output. The balances in H2 come from MCP `get_goals` on 2026-12-06,
since the dry run prints no balances.

## 1. The final list

The targets are monthly unless a date is given. The descriptions are what the classifier gets (follow-up F1). They
are the clean-room text with people's names removed. ✗ marks a bucket that gets no transactions and is **not a
classifier target**.

### Fixed Costs
| Category | Description | Target |
|---|---|---|
| Mortgage | The monthly mortgage ACH from checking (the current servicer, or the previous one before Sep 2025). Nothing else. | $2,670 |
| Utilities | Electricity, natural gas, the city water/sewer/trash bill, home internet, mobile phone plan. Recurring bills from utility companies only. Not Home improvement (repairs). | $375 |
| Groceries | Supermarkets and warehouse clubs (Smith's, Macey's, Harmons, Trader Joe's, Costco, Walmart), farm stands, meat processing, bread from neighbours. Costco, Walmart and Smith's always go here. Not restaurants (Guilt-free). Not Target or Amazon (Household). | $950 |
| Fuel | Gas stations (including Smith's Fuel, Costco Gas, Maverik) and parking. Not repairs, insurance or registration (Auto repairs & expenses). | $160 |
| Medical & therapy | Therapy, doctors, labs, eye care, pharmacy, medical equipment, medical collections. Bills paid from the HSA stay off-budget. | $360 |
| Lessons, school & activities | Children's music lessons, performing-arts classes, sports leagues, school and district fees, camps, the music store. Venmo notes saying "lessons" or "tuition" go here, except an adult's own voice tuition (Guilt-free). Not tickets to shows (Guilt-free). | $675 |
| Household & personal care | Target, Amazon, dollar and thrift stores, clothing, shoes, haircuts, beauty supplies, pet supplies, home goods, emergency-preparedness supplies, small electronics. The default for general-merchandise stores. Not groceries. Not gifts in Nov–Dec (Gifts). | $600 |
| Subscriptions & fees | Streaming, music, cloud storage, apps, YNAB, Amazon Prime, card annual fees, interest, foreign-transaction and cash-advance fees, tax software. Not one-off game or app purchases (Guilt-free). | $225 (decision 6) |
| Gifts & celebrations | Christmas, birthdays, Halloween, weddings, teacher appreciation, thank-you gifts. Venmo notes saying "gift", "birthday", "wedding". Amazon from Nov 15 to Dec 24 defaults here. Not donations (Giving). | $2,500 by 2027-12-01 |
| ✗ Irregular buffer | Buffer for costs you forgot. No transactions. Money moves out of it to cover overspending. | $150/mo up to $3,000 |
| Larks Dues | The Larks quarterly dues. | $25 by 2027-02-18, quarterly |
| Reimbursement | Work or other spending that someone will pay back, such as work travel or a purchase made for someone else. The payback inflow goes here too. | none |

### Investments
| Category | Description | Target |
|---|---|---|
| Investing | Transfers to Wealthfront, or to a brokerage or IRA, from checking. Payroll 401(k) and HSA deductions never reach the budget. | $1,332 (Wealthfront $117 plus $1,215 spare; revisit at the monthly meeting while there's no employer 401(k)) |

### Savings
| Category | Description | Target |
|---|---|---|
| Giving | Tithing, fast offerings and donations to the church, charities, school auctions and fundraisers. Builds a balance and is spent whenever they give. No schedule. Not gifts to people. | $875 (no due date) |
| Travel | Flights, hotels, cruises, rental cars, Turo, home exchange, and everything bought on a trip. Anything on the Venture card goes here. Relatives' cruise repayments come back here. Not local outings (Guilt-free). | $400 |
| Auto repairs & expenses | Auto insurance (Progressive, every 6 months), DMV registration, tires, oil changes, glass, mechanics, car parts, car wash. Not fuel. | $350 (decision 5) |
| ✗ Auto replacement | No transactions until a car is bought. Then the car purchase or down payment goes here. | $400 |
| Home improvement | Home Depot, Lowe's, hardware stores, plumbers, HVAC, lawn service, sprinklers, fence, cleaners, house projects, tools for the house. Not utility bills. Not furniture or decor (Household). | $450 |

### Guilt-Free
| Category | Description | Target |
|---|---|---|
| Guilt-free spending | Restaurants, fast food, treats, movies, shows, concerts, games, books, hobbies (disc golf, 3-D printing, golf, bike-shop purchases for personal riding), an adult's voice tuition (Venmo to the voice teacher), yard sales, small Venmo paybacks to friends for food or tickets. The default for anything discretionary. | $1,400 |
| ✗ Fun money (adult 1) | Budget bucket only. No transactions. Money moves out at the monthly meeting. | $150 |
| ✗ Fun money (adult 2) | Same. | $150 |

**Classifier targets: 17.** The other 4 are never targets: both fun-money buckets, Irregular buffer and Auto replacement.
The policy alone can drop them (F1): the set-aside keywords `Money`, `Buffer` and `Replacement` match exactly those
four once the old categories are hidden (`classify/policy.go:78` matches whole words, plus a plural).

## 2. Mapping: every current category → new

The counts are non-transfer lines in the active plan, 2025-12-01 to 2026-12-05 (MCP `compare_spending`). The plan also
holds 230 uncategorized lines ($33,720.86) in that window. "Rename" means the category is kept, so its history takes
the new name. "Retire → X" means it moves to `Retired` and is hidden. Its history keeps the old name, and the
calibration alias map (F3) reads it as X.

58 visible categories, plus 9 already hidden.

**Fixed Costs (25)**
| Current | → New | How | 12-mo lines / $ |
|---|---|---|---|
| Home - Mortgage | Mortgage | rename | 9 / $22,900.38 |
| Home - Electric | Utilities | rename | 9 / $91.43 |
| Home - Highland City Utilities | Utilities | retire | 3 / $587.37 |
| Home - Natural Gas | Utilities | retire | 1 / $122.47 |
| Home - Internet | Utilities | retire | 2 / $129.98 |
| Home - Cell Phone | Utilities | retire (its target is removed by hand) | 2 / $31.57 |
| Home - Insurance | Mortgage, or retire (**flag**, decision 4) | retire | 0 |
| Auto - Insurance | Auto repairs & expenses (**flag**, decision 5) | retire | 0 |
| Home - Lawn Service | Home improvement | retire | 2 / $159.26 |
| Gas & Transport | Fuel | rename (older lines are mixed, see note) | 0 |
| Groceries | Groceries | stays (new target) | 0 |
| Household & Kids | split: Household & personal care / Lessons, school & activities (no clean alias: label it) | retire | 0 |
| Home - Kids Classes & Education | Lessons, school & activities | rename | 2 / $68.76 |
| Reimbursement | Reimbursement | stays | 0 |
| Subs - YNAB | Subscriptions & fees | rename | 3 / $48.30 |
| Subs - Amazon Prime, Spotify, Disney+, Canva, Google Domains Website, TrainerRoad, Google One, Bark, GoPro, Point.Me (10) | Subscriptions & fees | retire | 6 / $127.06 |

**Giving (3)**
| Current | → New | How | 12-mo |
|---|---|---|---|
| Church - Tithing | Giving | rename, move to Savings | 0 |
| Church - Fast Offerings | Giving | retire | 0 |
| Giving - Generosity | Giving | retire | 0 |

**Investments (3)**
| Current | → New | How | 12-mo |
|---|---|---|---|
| Stock Investments | Investing | rename | 0 |
| Retirement | Investing | retire | 0 |
| Mortgage Payoff | Investing | retire | 0 |

**Savings Goals (16)**
| Current | → New | How | 12-mo |
|---|---|---|---|
| Holiday - Christmas | Gifts & celebrations | rename, move to Fixed Costs | 3 / $173.76 |
| Holiday - Halloween | Gifts & celebrations | retire | 0 |
| Birthday - ‹child› Gifts, Birthday - ‹child› Party (6, two per child) | Gifts & celebrations | left in `Savings Goals`, which is hidden by hand (H5) | 0 |
| Buffer | Irregular buffer | rename, move to Fixed Costs | 0 |
| Wise - Buffer | Irregular buffer | retire | 0 |
| Wise - Emergency Preparedness | Household & personal care (**flag**, decision 7) | retire | 0 |
| Wise - Medical & Dental | Medical & therapy (**flag**: its $2,500 goal is dropped) | retire | 2 / $77.64 |
| Auto - Repairs and Expenses | Auto repairs & expenses | rename, move to Savings | 8 / $348.85 |
| Auto - Replacement | Auto replacement | rename, move to Savings | 0 |
| Home - Improvement / Maintenance | Home improvement | rename, move to Savings | 1 / $212.54 |
| Home - Tech / Computer Replacement | Household & personal care (**flag**, decision 7) | retire | 0 |

**Guilt-Free (8)**
| Current | → New | How | 12-mo |
|---|---|---|---|
| Dining Out | Guilt-free spending | rename | 0 |
| Shopping | Guilt-free spending (old description mixed Amazon and gifts in: label it) | retire | 0 |
| Voice Lessons | Guilt-free spending | retire | 0 |
| Fun - ‹adult› Under The Radar (2) | ‹adult› fun money | rename by hand (H1); past lines alias to Guilt-free spending | 2 / $155.35 |
| Fun - Larks Dues | Larks Dues | rename, move to Fixed Costs | 0 |
| Fun - Next Trip | Travel | rename, move to Savings | 3 / $304.62 |
| Business Bike | none: the bike business is off the list | retire | 0 |

**Retired (3 visible)**
| Current | → New | How | 12-mo |
|---|---|---|---|
| Discretionary | no mechanical mapping: label it (F3) | stays, hidden | 150 / $4,307.69 |
| Talk About | no mechanical mapping: label it | stays, hidden | 4 / $131.09 |
| Needs a job! | none (internal, F2) | stays, hidden | 0 |

**Already hidden (9, unchanged):** Home - Riverton City Utilities, England 2025, San Diego Spring Break 2023, Audible
Subscription, Canva (old), Home - Clothing, Subs - Costco Membership, 2019 Disneyland, and Kids and Subscriptions in
`True Expenses`. For the alias map: Riverton → Utilities, the two trips and Disneyland → Travel, Audible and both
Canva/Costco/Subscriptions → Subscriptions & fees, Clothing → Household & personal care, Kids → none (label it).

**Gas & Transport note:** its old description also covered rideshare, tolls and transit. The rename carries every
older line into Fuel's history. There are none in the last 12 months, and older ones weren't counted. F3 and the
labelling session should treat pre-window Gas & Transport lines as mixed: no alias, so they go to the label pool.

**No clear home with real spending:** none beyond Discretionary and Talk About (154 lines), which can only be sorted by
a person: the labelling session. The flags above (home insurance, auto insurance, emergency preparedness, tech
replacement, medical savings) are categories with targets but little or no spending.

## 3. The options

| | A. In place (recommended) | B. A + recategorize history | C. Fresh Start |
|---|---|---|---|
| YNAB | 66 API changes plus hand steps. Bank links, plan id, payees and history all stay. Renamed categories take their history with them (38 lines in 12 months). Retired ones are hidden but keep their history. | A, plus re-pointing the past transactions that sit in retired categories to new ones | A new plan copied from today's: accounts, linked balances, Direct Import connections (no relinking), scheduled transactions, targets, notes, payees and **the old categories** carry over. Transaction history and assigned money do not, and the money starts in Ready to Assign. The old plan is archived but fully readable. *(From YNAB's article as published 2026-12-03, read 2026-12-06 through its markdown export; not tested on a real plan.)* |
| Still needs the restructure? | it is the restructure | yes | **yes**: the new plan starts with today's 58 categories, so the same spec runs against the new plan id |
| finbot | No code change from the restructure itself. Policy and alias map follow-ups (§5). The candidates hash changes, so calibrate afterwards (that was already planned). | Needs a new write path (below) | New `YNAB_BUDGET_ID`: full export of the new plan. The MCP tools read only the active plan, so spending history, snapshot averages and income events restart from zero. human_locks, decisions, questions, write_log, `tag-account` tags (18 accounts, by account id) and the import and alert cursors all belong to the old plan: re-tag, and expect a quiet first month of alerts. The old plan becomes a label plan through `sync --archived` (it has `Discretionary`). |
| History | All kept, readable in YNAB under the old names. The alias map covers calibration. | Rewritten in YNAB | Split across two plans |
| Risk | Low: 66 category-only writes, guarded by `--confirm-live`, the run cap and the hourly budget. No transaction is touched. | High (below) | Medium: an account-level change that's hard to undo, and loses MCP continuity |

**B in numbers.** In the last 12 months, 172 categorized lines sit in categories that would be retired (§2). 154 of
them (Discretionary, Talk About) have no mechanical mapping, so only 18 could be moved automatically. The two
fun-money lines aren't counted: those categories are renamed, not retired. One bulk PATCH
carries many transactions, so B costs only a few requests out of the 200/hr. **But nothing can do it today.**
`writer.Apply` refuses outside `auto`, refuses anything dated before `CLASSIFY_AUTO_SINCE` (by design, never the
backlog), and skips locked rows. Every human-categorized approved row has a `first_touch` lock, and those are exactly
these rows. `restructure` only writes categories. B would need a new bulk write path on the most safety-critical part
of finbot, and it would overwrite human choices. YNAB's past months would also look wrong: the money assigned in past
months stays in the old categories, so moved transactions would show as overspending in the new ones. The calibration
gain is the same as the alias map plus the labelling session, which write nothing. **Not recommended.**

**Why A over C.** C's only extra is an empty history, and A's hidden `Retired` group gives the same clean screen. C
still needs the full restructure, and it costs finbot its history, locks, tags and MCP continuity. Moving the
assigned money is nearly free under A: on 2026-12-06 every category's available balance is $0 or overspent, so there
is no positive balance to move. Under C all assigned money would go back to Ready to Assign.

## 4. The spec: `deploy/restructure/csp-2026-12.json`

`./finbot restructure --spec deploy/restructure/csp-2026-12.json` (live plan, no `--apply`), run 2026-12-06:
**66 changes, unresolved: 0, warnings: 22**. Every warning is a retired category that still has a target, listed
for removal by hand (H3). That's 67 requests with the
GET, under the run cap of 100. It needs 120 or more left on the token's hour when applied, so pass `--used`. The
changes:
- **Renames:** 7 in place (Mortgage, Utilities, Fuel, Lessons, Subscriptions & fees, Investing, Guilt-free
  spending), plus 8 with a move (Gifts & celebrations, Irregular buffer, Larks Dues, Giving, Travel, Auto repairs
  & expenses, Auto replacement, Home improvement).
- **New:** the group `Savings`, and the categories Medical & therapy and Household & personal care.
- **Targets:** 18. **Moves to `Retired`:** 30.

**Retired targets.** Every category moved to `Retired`, plus the three that already sit there, is marked
`no_target`. The API can't clear a target, so the dry run lists the 22 that still have one under "Check in YNAB"
(for example Home - Insurance $800, Auto - Insurance $766, Wise - Medical & Dental $2,500). The 11 others print "has
no target". The first version marked only Home - Cell Phone. That was not a policy on retired targets. Cell Phone was
the only retired category with a past target date (2026-11-27), and without `no_target` the restructure would have
spent a write rolling that date forward. The six birthday categories can't be in the spec (they're named after
people), so their targets are also cleared by hand in H3. This matters because `DB.Goals` (store/snapshot_read.go)
checks only the category's own hidden flag, not its group's. So until the targets are gone, or F7 lands, MCP
`get_goals` would still list these as live goals.

The spec is in the existing format (`cmd/restructure.go`) and holds no ids and no people's names. Re-run the dry run on
the day you apply: the count must still be 66, or the difference explained.

**Hand steps in YNAB the format can't express** (after `--apply`, before finbot's next policy deploy):
- H1. Rename each `Fun - ‹adult› Under The Radar` to `‹adult› fun money`, and set its target to $150/mo.
- H2. **Rule:** before hiding anything (H5), go through every category that is moving to `Retired`, plus the six
  birthday categories in `Savings Goals`. Cover each negative Available from Ready to Assign until it is $0. Read the
  balances in YNAB on the day: they change daily, and the list below isn't complete.
  *Example only, from MCP `get_goals` on 2026-12-06 (it lists only categories that have targets, so target-less ones
  such as Shopping or Household & Kids may be overspent too):* retired and overspent: Discretionary −$185.92, Home -
  Highland City Utilities −$196.84, Wise - Medical & Dental −$77.64, Home - Internet −$64.99, Subs - Spotify −$23.63,
  Subs - Google One −$21.48, Home - Cell Phone −$16.46. Kept, and overspent (they keep their balances; cover them as
  usual): Home - Mortgage −$2,666.94, Fun - Next Trip (Travel) −$215.00, Home - Improvement / Maintenance −$212.54,
  the first fun-money bucket −$155.35, Auto - Repairs and Expenses −$68.73, Holiday - Christmas −$42.96, Home - Kids
  Classes (Lessons) −$34.38, Subs - YNAB −$16.10, Home - Electric (Utilities) −$13.11.
- H3. Remove the targets on the 22 retired categories the dry run lists under "Check in YNAB" (the API can't clear
  one), and on the six birthday categories in `Savings Goals`.
- H4. Check the target types. The API sets an amount and a date, not the cadence. Irregular buffer: $150/mo up to
  $3,000. Gifts: $2,500 by Dec 1, yearly. Larks Dues: $25 every 3 months. Giving: monthly, no due date. New targets on
  Medical & therapy and Household & personal care: monthly "needed for spending".
- H5. Hide the groups `Retired`, `Savings Goals` (only the six birthday categories are left in it), `Giving` (now
  empty), `Subscriptions`, `Monthly Variable Expenses` and `Target Balance Goals`. This also closes BA-25.
- H6. Order the categories within each group as in §1 (the API can't order them).

## 5. finbot changes before classifying against the new list

In order. None of them writes to YNAB.

| # | Task | Scope | Who |
|---|---|---|---|
| F1 | Policy v3 | `classify/policy.json`: the §1 description for each of the 17 targets. Set-aside keywords become `Money`, `Buffer` and `Replacement` (this drops the four ✗ buckets). Remove `Giving` and `Trip`, which would now hide real targets, and the keywords that only match hidden categories. No code. | builder |
| F2 | Drop the note fallback, and make `Needs a job!` internal | `classify/candidates.go:62`: a target with no policy description gets none, never the YNAB note. Add `Needs a job!` to `internalNames`. Tests. | builder |
| F3 | Label alias map | old → new from §2, keyed by name and plan, applied in `LabeledHistory`, calibration, payee rules and `payee_previous_categories`. Discretionary, Talk About, Household & Kids, Shopping, Kids, Business Bike and Needs a job! map to *no label*, so those rows go to the labelling pool. | builder |
| F4 | `manual_labels` and `finbot label` | M3-jevctx §5: migration, sampler (reusing `calibrate.route`), CLI prompt loop on the Mac against a DB copy, `finbot labels export/import`. A manual label outranks YNAB's category. | builder (+ review) |
| F5 | `finbot sync --archived` on hoid | GETs only. Fills `plan_scan` so archived history feeds labels and calibration. | sup, with the owner's OK |
| F6 | Store rules | **Costco, Walmart, Smith's → Groceries** and **Target, Amazon → Household**: description (F1) plus labels. Unanimous payee rules (3 or more labels) then form by themselves, so no code. Smith's Fuel and Costco Gas normalize to different payees from the stores, so their rules stay separate. **Amazon Nov 15–Dec 24 → Gifts**: description first. Amazon's labels will be mixed, so no payee rule fires and Jev has to read the date. If dry run shows misses, add a small seasonal policy rule (needs code: a payee, date window and category entry checked before the model). | F1; code only if needed |
| F7 | Goals ignores hidden groups | `store/snapshot_read.go` `Goals` (MCP `get_goals`): leave out, or flag as hidden, categories whose group is hidden, the way `classify.Eligible` already does. It backs up H3, so a target missed by hand doesn't show as a live goal. Tests. | builder |

## 6. Order of operations, from today to `CLASSIFY_MODE=auto`

Steps marked **LIVE** write to the live plan.

1. **Owner:** decisions 1–9 above.
2. **sup:** dispatch F1–F4 and F7 (they can run in parallel; F4 after F3's alias shape is settled). Merge F1 and F2,
   but don't deploy them yet: before the apply they describe categories that don't exist. Delete the two old specs
   (decision 9).
3. **sup, with the owner's OK:** F5, `finbot sync --archived` on hoid (GETs only).
4. **Owner:** labelling session with `finbot label` on the Mac: about 300 rows, 35–45 minutes, against the §1 names.
   It can run before the restructure, since only the names matter.
5. **sup:** re-run the dry run and show the owner the exact printed list.
6. **Owner: go** on that list. Then **LIVE:** `finbot restructure --spec deploy/restructure/csp-2026-12.json --apply
   --confirm-live --used <n>`, run by sup or the owner.
7. **Owner, LIVE by hand in YNAB:** H1–H6.
8. **sup, the same day as step 6:** deploy F1, F2 and F7 (F3 and F4 too, if they're merged). Import the labels to
   hoid. Until this deploy, hoid's dry run uses policy v2 against the new names. Its `Giving` keyword hides the new
   Giving target, and the renamed targets fall back to their YNAB notes. So the questions and `dry-run-report` numbers
   from between the apply and this deploy are noise. Nothing is written, since the mode is `dry_run`.
9. **sup:** `finbot calibrate` (Jev calls, no YNAB writes), commit `calibration.json`, deploy.
10. **Dry run for at least a week:** `finbot dry-run-report`, judged against the new labels. Leave out decisions made
    before the step-8 deploy, and count the week from that deploy.
11. **Owner:** close BA-24 (unapproved, already-categorized rows), then choose `CLASSIFY_MODE=auto` and
    `CLASSIFY_AUTO_SINCE`. **LIVE:** from then on, finbot writes categories on new transactions.

Steps 6 and 7 are best done together, early in a month, so that the month's assignments start in the new categories.

Sources: YNAB, "Plan Resets and Fresh Starts in YNAB" (updated 2026-12-03),
https://support.ynab.com/en_us/plan-resets-and-fresh-starts-HkXYR_c0q. The HTML page renders through JavaScript; the
text was read from https://support.ynab.com/en_us/plan-resets-and-fresh-starts-HkXYR_c0q.md on 2026-12-06.
