package product

import "testing"

// Values from SCCS Notes of Guidance 12th revision (SCCS/1647/22,
// corrigendum 2), Table 3A, page 27.
func TestSCCSTable3A(t *testing.T) {
	want := map[string]Product{
		"shower-gel":          {18.67, 0.01},
		"shampoo":             {10.46, 0.01},
		"hair-styling":        {4.00, 0.10},
		"body-lotion":         {7.82, 1.00},
		"face-cream":          {1.54, 1.00},
		"hand-cream":          {2.16, 1.00},
		"liquid-foundation":   {0.51, 1.00},
		"lip-products":        {0.057, 1.00},
		"deodorant-non-spray": {1.50, 1.00},
		"deodorant-spray":     {6.54, 1.00},
	}
	if len(products) != len(want) {
		t.Fatalf("catalog has %d categories, want %d", len(products), len(want))
	}
	for k, w := range want {
		got, ok := GetProductUsage(k)
		if !ok {
			t.Errorf("%s: missing", k)
			continue
		}
		if got != w {
			t.Errorf("%s: got %+v, want %+v", k, got, w)
		}
	}
}
