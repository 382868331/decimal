package decimal

import (
	"testing"

)

func TestDecimalOrderedBounds(t *testing.T) {
	min,max:=decimalOrderedBounds(9,2)
	if min!=2 || max!=9 { t.Fatalf("range=(%d,%d)",min,max) }
}

func TestDecimalOrderedBoundsKeepsAscendingRange(t *testing.T) {
	min,max:=decimalOrderedBounds(2,9); if min!=2 || max!=9 { t.Fatalf("range=(%d,%d)",min,max) }
}
