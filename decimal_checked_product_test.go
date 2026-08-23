package decimal

import (
	"testing"
	"math"
)

func TestDecimalCheckedProduct(t *testing.T) {
	if got,err := decimalCheckedProduct(math.MaxInt64/2+1,2); err==nil || got!=0 { t.Fatalf("got=%d err=%v",got,err) }
}

func TestDecimalCheckedProductMultipliesSafeValues(t *testing.T) {
	if got,err := decimalCheckedProduct(12,11); err!=nil || got!=132 { t.Fatalf("got=%d err=%v",got,err) }
}
