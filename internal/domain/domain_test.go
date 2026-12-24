package domain

import "testing"

func TestAPageHoldsAsManyRowsAsAsked(t *testing.T) {
	for size, want := range map[int]int32{
		0:         PageSize,
		-1:        PageSize,
		1:         1,
		5:         5,
		25:        25,
		100:       100,
		101:       PageSize,
		1_000_000: PageSize,
	} {
		if got := (Paging{Size: size}).Limit(); got != want {
			t.Errorf("%d rows asked for: %d", size, got)
		}
	}
	if got := (Paging{Page: 3, Size: 5}).Offset(); got != 10 {
		t.Errorf("the third page of 5 starts after %d", got)
	}
}
