// Package gate decides whether a newly trained classifier may be activated.
// See vault note "Fitur Training di App". Pure functions only.
package gate

import (
	"fmt"
	"slices"

	"ptbji/internal/vision"
)

type Rules struct {
	MinTrain          int     `json:"min_train"`
	MinTest           int     `json:"min_test"`
	MinTrainSessions  int     `json:"min_train_sessions"`
	MinNewSKUAccuracy float64 `json:"min_new_sku_accuracy"`
}

func DefaultRules() Rules {
	return Rules{MinTrain: 200, MinTest: 50, MinTrainSessions: 2, MinNewSKUAccuracy: 0.999}
}

// Check returns the reasons to reject the candidate; none means it passed.
// skus are those the candidate was trained on, baselineSKUs those of the
// active model.
func Check(r Rules, skus, baselineSKUs []string, candidate, baseline vision.Evaluation) []string {
	reasons := []string{}
	for _, sku := range baselineSKUs {
		if !slices.Contains(skus, sku) {
			reasons = append(reasons, fmt.Sprintf("%s hilang dari model baru", sku))
		}
	}
	for _, sku := range skus {
		c, ok := candidate.PerSKU[sku]
		if !ok || c.Samples < r.MinTest {
			reasons = append(reasons, fmt.Sprintf("%s: data uji %d, minimal %d", sku, c.Samples, r.MinTest))
			continue
		}
		if !slices.Contains(baselineSKUs, sku) {
			if c.Accuracy < r.MinNewSKUAccuracy {
				reasons = append(reasons, fmt.Sprintf("%s (baru): akurasi %.2f%%, minimal %.2f%%", sku, c.Accuracy*100, r.MinNewSKUAccuracy*100))
			}
			continue
		}
		b, ok := baseline.PerSKU[sku]
		if !ok || b.Samples != c.Samples {
			reasons = append(reasons, fmt.Sprintf("%s: model aktif tidak diuji pada data yang sama", sku))
		} else if c.Accuracy < b.Accuracy {
			reasons = append(reasons, fmt.Sprintf("%s turun dari %.2f%% ke %.2f%%", sku, b.Accuracy*100, c.Accuracy*100))
		}
	}
	for _, c := range candidate.Confusions {
		if c.Count <= 0 {
			continue
		}
		known := slices.ContainsFunc(baseline.Confusions, func(b vision.Confusion) bool {
			return b.Actual == c.Actual && b.Predicted == c.Predicted && b.Count > 0
		})
		if !known {
			reasons = append(reasons, fmt.Sprintf("pasangan tertukar baru: %s terbaca %s (%dx)", c.Actual, c.Predicted, c.Count))
		}
	}
	return reasons
}
