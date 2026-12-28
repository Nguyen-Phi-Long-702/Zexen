package feed

import "testing"

func TestPartialReceipt(t *testing.T) {
	r := Receipt{Accepted: 2, Duplicates: 1, CountedViews: 1, Rejected: []Rejection{{Code: "INVALID_DURATION"}}}
	if !r.valid(4) || r.valid(3) || r.valid(5) {
		t.Fatal("receipt size")
	}
	r.CountedViews = 3
	if r.valid(4) {
		t.Fatal("duplicate counted")
	}
}
