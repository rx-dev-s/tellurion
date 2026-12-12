package metrics

import "testing"

// TestBasisForInitialCapital 钉住口径标签与分母判据同源：
// 有初始资金 = init_capital_v2，缺省（<=0）= first_equity_fallback_v1。
// 标签是证据的一部分（ODR-078 D2），错标比不标更糟。
func TestBasisForInitialCapital(t *testing.T) {
	cases := []struct {
		name     string
		capital  float64
		expected string
	}{
		{"positive capital", 1_000_000, BasisInitCapital},
		{"tiny positive capital", 0.01, BasisInitCapital},
		{"zero falls back", 0, BasisFirstEquity},
		{"negative falls back", -1, BasisFirstEquity},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := BasisForInitialCapital(tc.capital); got != tc.expected {
				t.Fatalf("BasisForInitialCapital(%v) = %q, want %q", tc.capital, got, tc.expected)
			}
		})
	}
}

// TestBasisLabelsAreDistinct 防「两种口径标成同一个值」——那等于没标。
func TestBasisLabelsAreDistinct(t *testing.T) {
	if BasisInitCapital == BasisFirstEquity {
		t.Fatalf("basis labels must differ, both are %q", BasisInitCapital)
	}
}
