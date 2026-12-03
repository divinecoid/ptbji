package verify

import (
	"errors"
	"testing"

	"ptbji/internal/vision"
)

// frame lays out qty packages per SKU in a grid without overlap.
func frame(counts map[string]int) vision.Frame {
	f := vision.Frame{QualityOK: true}
	n := 0
	for sku, qty := range counts {
		for range qty {
			x, y := float64(n%8*110), float64(n/8*110)
			f.Detections = append(f.Detections, vision.Detection{
				Box: [4]float64{x, y, x + 100, y + 100}, DetConf: 0.98, SKU: sku, ClsConf: 0.99, ClsMargin: 0.97,
			})
			n++
		}
	}
	return f
}

func input(order, table map[string]int) Input {
	return Input{
		Order:      order,
		Known:      map[string]bool{"A": true, "B": true, "C": true},
		Frames:     []vision.Frame{frame(table), frame(table), frame(table)},
		Thresholds: DefaultThresholds(),
	}
}

func TestEvaluate(t *testing.T) {
	order := map[string]int{"A": 10, "B": 11}
	edit := func(fn func(*Input)) Input {
		in := input(order, order)
		fn(&in)
		return in
	}
	cases := []struct {
		name   string
		in     Input
		status Status
		reason string
	}{
		{"exact", input(order, order), Match, ReasonOK},
		{"swapped quantities, same total", input(order, map[string]int{"A": 11, "B": 10}), Mismatch, ReasonQtyDiff},
		{"one short", input(order, map[string]int{"A": 9, "B": 11}), Mismatch, ReasonQtyDiff},
		{"one extra", input(order, map[string]int{"A": 10, "B": 12}), Mismatch, ReasonQtyDiff},
		{"sku outside order", input(order, map[string]int{"A": 10, "B": 11, "C": 1}), Mismatch, ReasonQtyDiff},
		{"nothing on table", input(order, nil), Mismatch, ReasonQtyDiff},
		{"foreign object", input(order, map[string]int{"A": 10, "B": 11, UnknownSKU: 1}), NeedReview, ReasonLowConfidence},
		{"empty order", input(nil, nil), Error, ReasonInvalidOrder},
		{"zero quantity", input(map[string]int{"A": 0}, nil), Error, ReasonInvalidOrder},
		{"vision down", edit(func(in *Input) { in.Err = errors.New("boom") }), Error, ReasonVisionFailed},
		{"sku not in model", edit(func(in *Input) { delete(in.Known, "B") }), NeedReview, ReasonSKUNotInModel},
		{"no frames", edit(func(in *Input) { in.Frames = nil }), NeedReview, ReasonPoorQuality},
		{"only one good frame", edit(func(in *Input) {
			in.Frames[0].QualityOK, in.Frames[1].QualityOK = false, false
		}), NeedReview, ReasonPoorQuality},
		{"one bad frame is ignored", edit(func(in *Input) { in.Frames[0].QualityOK = false }), Match, ReasonOK},
		{"clipped", edit(func(in *Input) { in.Frames[1].Detections[0].Clipped = true }), NeedReview, ReasonClippedOverlap},
		{"overlap", edit(func(in *Input) {
			d := in.Frames[2].Detections
			d[1].Box = d[0].Box
		}), NeedReview, ReasonClippedOverlap},
		{"degenerate box", edit(func(in *Input) { in.Frames[0].Detections[0].Box = [4]float64{} }), NeedReview, ReasonClippedOverlap},
		{"one low classifier score", edit(func(in *Input) { in.Frames[2].Detections[3].ClsConf = 0.6 }), NeedReview, ReasonLowConfidence},
		{"one low margin", edit(func(in *Input) { in.Frames[0].Detections[3].ClsMargin = 0.1 }), NeedReview, ReasonLowConfidence},
		{"one low detector score", edit(func(in *Input) { in.Frames[0].Detections[3].DetConf = 0.3 }), NeedReview, ReasonLowConfidence},
		{"frames disagree", edit(func(in *Input) {
			in.Frames[1] = frame(map[string]int{"A": 11, "B": 10})
		}), NeedReview, ReasonFramesDisagree},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Evaluate(tc.in)
			if got.Status != tc.status || got.Reason != tc.reason {
				t.Fatalf("got %s/%s, want %s/%s", got.Status, got.Reason, tc.status, tc.reason)
			}
		})
	}
}

func TestSwapDiffs(t *testing.T) {
	got := Evaluate(input(map[string]int{"A": 10, "B": 11}, map[string]int{"A": 11, "B": 10}))
	want := []Item{{"A", 10, 11, 1}, {"B", 11, 10, -1}}
	if len(got.Items) != 2 || got.Items[0] != want[0] || got.Items[1] != want[1] {
		t.Fatalf("items = %+v", got.Items)
	}
}
