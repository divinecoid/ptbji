package photos

import (
	"fmt"
	"testing"
)

func TestPlan(t *testing.T) {
	products := []Product{{"botol", 2}, {"rol", 3}, {"lem", 3}}
	plan := Plan(products)
	if len(plan) != TrainingTarget {
		t.Fatalf("shots = %d", len(plan))
	}
	series, mixed := map[string]int{}, map[string]bool{}
	for i, shot := range plan {
		if shot.N != i+1 || shot.Tip == "" || len(shot.Items)+len(shot.Leave) != len(products) {
			t.Fatalf("shot %d: %+v", i+1, shot)
		}
		series[shot.Series]++
		for _, item := range shot.Items {
			limit := 3
			if item.Name == "botol" {
				limit = 2
			}
			if item.Qty < 1 || item.Qty > limit {
				t.Fatalf("shot %d asks for %d %s", shot.N, item.Qty, item.Name)
			}
		}
		if shot.Series == seriesMixed {
			mixed[fmt.Sprint(shot.Items)] = true
		}
	}
	want := map[string]int{seriesSingle: 24, seriesPair: 25, seriesMixed: 46, seriesEmpty: 5, seriesCap: 16, seriesShadow: 16, seriesFull: 8}
	if fmt.Sprint(series) != fmt.Sprint(want) {
		t.Fatalf("series = %v", series)
	}
	if len(mixed) != 18 { // 2 x 3 x 3: every combination appears
		t.Fatalf("mixed combinations = %d", len(mixed))
	}
	// The second round keeps to the first: nothing changes before shot 101.
	if plan[BaseShots-1].Series != seriesEmpty || plan[BaseShots].Series != seriesCap {
		t.Fatalf("round boundary: %q then %q", plan[BaseShots-1].Series, plan[BaseShots].Series)
	}
	for _, shot := range plan[BaseShots : BaseShots+capShots] {
		if len(shot.Items) == 0 || shot.Items[0].Name != "botol" {
			t.Fatalf("cap shot %d must show the bottle first: %+v", shot.N, shot.Items)
		}
	}
	if empty := plan[TrainingTarget-ExtraShots+capShots+shadowShots-shadowEmpty : TrainingTarget-8]; len(empty) != shadowEmpty || len(empty[0].Items) != 0 {
		t.Fatalf("shadow-only shots: %+v", empty)
	}
}

func TestPlanEdges(t *testing.T) {
	if Plan(nil) != nil || Plan([]Product{{"x", 0}}) != nil {
		t.Fatal("no products, no plan")
	}
	for _, products := range [][]Product{{{"a", 1}}, {{"a", 1}, {"b", 1}}} {
		if got := len(Plan(products)); got != TrainingTarget {
			t.Fatalf("%v: %d shots", products, got)
		}
	}
}
