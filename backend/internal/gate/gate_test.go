package gate

import (
	"testing"

	"ptbji/internal/vision"
)

func eval(acc map[string]float64, conf ...vision.Confusion) vision.Evaluation {
	e := vision.Evaluation{PerSKU: map[string]vision.SKUMetric{}, Confusions: conf}
	for k, v := range acc {
		e.PerSKU[k] = vision.SKUMetric{Accuracy: v, Samples: 50}
	}
	return e
}

func TestCheck(t *testing.T) {
	r := DefaultRules()
	base := eval(map[string]float64{"A": 0.999, "B": 0.999})
	ab, abc := []string{"A", "B"}, []string{"A", "B", "C"}
	good := map[string]float64{"A": 1, "B": 0.999, "C": 1}

	cases := []struct {
		name string
		skus []string
		cand vision.Evaluation
		pass bool
	}{
		{"new sku passes", abc, eval(good), true},
		{"old sku regresses", abc, eval(map[string]float64{"A": 0.98, "B": 1, "C": 1}), false},
		{"new sku too weak", abc, eval(map[string]float64{"A": 1, "B": 1, "C": 0.98}), false},
		{"old sku dropped", []string{"A", "C"}, eval(good), false},
		{"new confusion", abc, eval(good, vision.Confusion{Actual: "A", Predicted: "C", Count: 1}), false},
		{"no test data", abc, eval(map[string]float64{"A": 1, "B": 1}), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			reasons := Check(r, tc.skus, ab, tc.cand, base)
			if (len(reasons) == 0) != tc.pass {
				t.Fatalf("pass = %v, reasons = %v", len(reasons) == 0, reasons)
			}
		})
	}
}
