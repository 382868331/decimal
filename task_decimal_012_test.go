package decimal

import "testing"

func TestTaskDecimal012Primary(t *testing.T) {
	got := RequireFromString("-1.454").RoundFloor(1)
	want := "-1.5"
	if got.String() != want {
		t.Fatalf("value=%s want=%s", got, want)
	}
}

func TestTaskDecimal012Boundary(t *testing.T) {
	got := RequireFromString("1.454").RoundFloor(1)
	want := "1.4"
	if got.String() != want {
		t.Fatalf("value=%s want=%s", got, want)
	}
}
