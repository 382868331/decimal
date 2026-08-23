package decimal

import "testing"

func TestTaskDecimal014Primary(t *testing.T) {
	got := RequireFromString("1.199").RoundDown(1)
	want := "1.1"
	if got.String() != want {
		t.Fatalf("value=%s want=%s", got, want)
	}
}

func TestTaskDecimal014Boundary(t *testing.T) {
	got := RequireFromString("-12.999").RoundDown(2)
	want := "-12.99"
	if got.String() != want {
		t.Fatalf("value=%s want=%s", got, want)
	}
}
