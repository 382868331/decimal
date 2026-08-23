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

func TestTaskDecimal004BigIntNegativeInputOwnership(t *testing.T) {
	coefficient := big.NewInt(-7)
	d := NewFromBigInt(coefficient, 1)
	coefficient.Neg(coefficient)
	if got, want := d.String(), "-70"; got != want {
		t.Fatalf("negative decimal changed after input mutation: got %s, want %s", got, want)
	}
}
