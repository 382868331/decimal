package decimal

import "testing"

func TestTaskDecimal001NegativeAbsoluteValue(t *testing.T) {
	got := RequireFromString("-12.75").Abs()
	if want := RequireFromString("12.75"); !got.Equal(want) {
		t.Fatalf("Abs(-12.75) = %s, want %s", got, want)
	}
}
