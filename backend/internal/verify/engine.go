// Package verify decides the outcome of a packing verification.
// It is pure: no database, network or clock. See vault note "Logika Verifikasi".
//
// Guiding rule: when in doubt, never answer MATCH.
package verify

import (
	"maps"
	"slices"

	"ptbji/internal/vision"
)

type Status string

const (
	Match      Status = "MATCH"
	Mismatch   Status = "MISMATCH"
	NeedReview Status = "NEED_REVIEW"
	Error      Status = "ERROR"
)

// Reason codes, one per rule.
const (
	ReasonVisionFailed   = "vision_failed"
	ReasonInvalidOrder   = "invalid_order"
	ReasonSKUNotInModel  = "sku_not_in_model"
	ReasonPoorQuality    = "poor_quality"
	ReasonClippedOverlap = "clipped_or_overlap"
	ReasonLowConfidence  = "low_confidence"
	ReasonFramesDisagree = "frames_disagree"
	ReasonQtyDiff        = "qty_diff"
	ReasonOK             = "ok"
)

const UnknownSKU = "unknown"

// Thresholds are starting values until calibrated with real test data.
type Thresholds struct {
	DetConf       float64 `json:"det_conf"`
	ClsConf       float64 `json:"cls_conf"`
	ClsMargin     float64 `json:"cls_margin"`
	MaxIoU        float64 `json:"max_iou"`
	MinGoodFrames int     `json:"min_good_frames"`
}

func DefaultThresholds() Thresholds {
	return Thresholds{DetConf: 0.50, ClsConf: 0.90, ClsMargin: 0.30, MaxIoU: 0.15, MinGoodFrames: 2}
}

type Input struct {
	Order      map[string]int  // SKU code -> expected quantity
	Known      map[string]bool // SKUs the active classifier recognises
	Frames     []vision.Frame
	Err        error // vision or camera failure
	Thresholds Thresholds
}

type Item struct {
	SKU      string `json:"sku"`
	Expected int    `json:"expected"`
	Detected int    `json:"detected"`
	Diff     int    `json:"diff"`
}

type Result struct {
	Status   Status         `json:"status"`
	Reason   string         `json:"reason"`
	Items    []Item         `json:"items"`
	Detected map[string]int `json:"detected"` // nil when no frame could be counted
}

// Evaluate applies the rules in order and stops at the first one that applies.
func Evaluate(in Input) Result {
	var good []vision.Frame
	for _, f := range in.Frames {
		if f.QualityOK {
			good = append(good, f)
		}
	}
	// Counts of the first usable frame, shown to the operator. Frames are
	// never summed.
	var detected map[string]int
	if in.Err == nil && len(good) > 0 {
		detected = count(good[0])
	}
	done := func(s Status, reason string) Result {
		return Result{Status: s, Reason: reason, Items: compare(in.Order, detected), Detected: detected}
	}

	if in.Err != nil {
		return done(Error, ReasonVisionFailed)
	}
	if len(in.Order) == 0 {
		return done(Error, ReasonInvalidOrder)
	}
	for sku, qty := range in.Order {
		if qty <= 0 {
			return done(Error, ReasonInvalidOrder)
		}
		if !in.Known[sku] {
			return done(NeedReview, ReasonSKUNotInModel)
		}
	}
	minGood := max(in.Thresholds.MinGoodFrames, 1)
	if len(good) < minGood {
		return done(NeedReview, ReasonPoorQuality)
	}
	for _, f := range good {
		for i, d := range f.Detections {
			if d.Clipped || !validBox(d.Box) {
				return done(NeedReview, ReasonClippedOverlap)
			}
			for _, other := range f.Detections[i+1:] {
				if iou(d.Box, other.Box) > in.Thresholds.MaxIoU {
					return done(NeedReview, ReasonClippedOverlap)
				}
			}
		}
	}
	th := in.Thresholds
	for _, f := range good {
		for _, d := range f.Detections {
			if d.SKU == UnknownSKU || !in.Known[d.SKU] ||
				d.DetConf < th.DetConf || d.ClsConf < th.ClsConf || d.ClsMargin < th.ClsMargin {
				return done(NeedReview, ReasonLowConfidence)
			}
		}
	}
	for _, f := range good[1:] {
		if !maps.Equal(count(f), detected) {
			return done(NeedReview, ReasonFramesDisagree)
		}
	}
	if maps.Equal(detected, in.Order) {
		return done(Match, ReasonOK)
	}
	return done(Mismatch, ReasonQtyDiff)
}

func count(f vision.Frame) map[string]int {
	m := map[string]int{}
	for _, d := range f.Detections {
		m[d.SKU]++
	}
	return m
}

// compare lists every SKU found in either the order or the detection.
func compare(order, detected map[string]int) []Item {
	skus := map[string]bool{}
	for k := range order {
		skus[k] = true
	}
	for k := range detected {
		skus[k] = true
	}
	items := make([]Item, 0, len(skus))
	for _, k := range slices.Sorted(maps.Keys(skus)) {
		items = append(items, Item{SKU: k, Expected: order[k], Detected: detected[k], Diff: detected[k] - order[k]})
	}
	return items
}

// Overlap is the intersection over union of two boxes, from 0 to 1.
func Overlap(a, b [4]float64) float64 { return iou(a, b) }

func validBox(b [4]float64) bool { return b[2] > b[0] && b[3] > b[1] }

func iou(a, b [4]float64) float64 {
	w := min(a[2], b[2]) - max(a[0], b[0])
	h := min(a[3], b[3]) - max(a[1], b[1])
	if w <= 0 || h <= 0 {
		return 0
	}
	inter := w * h
	union := (a[2]-a[0])*(a[3]-a[1]) + (b[2]-b[0])*(b[3]-b[1]) - inter
	return inter / union
}
