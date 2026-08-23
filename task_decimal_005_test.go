package decimal

import "testing"

func TestTaskDecimal005CoefficientResultOwnership(t *testing.T) {
	d := RequireFromString("123.45")
	coefficient := d.Coefficient()
	coefficient.SetInt64(0)
	if got, want := d.String(), "123.45"; got != want {
		t.Fatalf("decimal changed after coefficient mutation: got %s, want %s", got, want)
	}
}

func TestTaskDecimal005NegativeCoefficientResultOwnership(t *testing.T) {
	d := RequireFromString("-0.0042")
	coefficient := d.Coefficient()
	coefficient.Abs(coefficient)
	if got, want := d.String(), "-0.0042"; got != want {
		t.Fatalf("negative decimal changed after coefficient mutation: got %s, want %s", got, want)
	}
}
