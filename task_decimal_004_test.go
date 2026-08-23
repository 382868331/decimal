package decimal

import (
	"math/big"
	"testing"
)

func TestTaskDecimal004BigIntInputOwnership(t *testing.T) {
	coefficient := big.NewInt(1250)
	d := NewFromBigInt(coefficient, -2)
	coefficient.SetInt64(9900)
	if got, want := d.String(), "12.5"; got != want {
		t.Fatalf("decimal changed after input mutation: got %s, want %s", got, want)
	}
}
