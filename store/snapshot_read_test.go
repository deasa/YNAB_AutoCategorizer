package store

import (
	"context"
	"strings"
	"testing"
)

func TestGoals_LeavesOutHiddenAndDeletedGroups(t *testing.T) {
	db, _ := openTest(t)
	ctx := context.Background()
	const plan = "plan-1"
	tb := ptr("TB")
	target := int64(1000)
	if err := db.Update(ctx, func(tx *Tx) error {
		if err := tx.UpsertCategoryGroups(plan, []CategoryGroup{
			{ID: "g-live", Name: "Savings"},
			{ID: "g-retired", Name: "Retired", Hidden: true},
			{ID: "g-gone", Name: "Gone", Deleted: true},
		}); err != nil {
			return err
		}
		return tx.UpsertCategories(plan, []Category{
			{ID: "c-live", CategoryGroupID: "g-live", Name: "Emergency Fund", GoalType: tb, GoalTarget: &target},
			{ID: "c-own-hidden", CategoryGroupID: "g-live", Name: "Hidden Goal", Hidden: true, GoalType: tb, GoalTarget: &target},
			{ID: "c-own-deleted", CategoryGroupID: "g-live", Name: "Deleted Goal", Deleted: true, GoalType: tb, GoalTarget: &target},
			{ID: "c-no-goal", CategoryGroupID: "g-live", Name: "No Goal"},
			{ID: "c-retired", CategoryGroupID: "g-retired", Name: "Old Trip", GoalType: tb, GoalTarget: &target},
			{ID: "c-gone", CategoryGroupID: "g-gone", Name: "Old Car", GoalType: tb, GoalTarget: &target},
			{ID: "c-orphan", CategoryGroupID: "g-missing", Name: "Orphan", GoalType: tb, GoalTarget: &target},
		})
	}); err != nil {
		t.Fatal(err)
	}
	goals, err := db.Goals(ctx, plan)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, g := range goals {
		s := g.Category + "/" + g.CategoryGroup
		if g.Hidden {
			s += "/hidden"
		}
		got = append(got, s)
	}
	// The orphan (no group row) sorts first under the empty group name; a
	// category's own hidden flag is reported, not filtered.
	if want := "Orphan/ Emergency Fund/Savings Hidden Goal/Savings/hidden"; strings.Join(got, " ") != want {
		t.Errorf("goals %q, want %q", strings.Join(got, " "), want)
	}
}
