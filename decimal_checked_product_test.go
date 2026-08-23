package decimal

import (
	"testing"
	"math"
)

func TestDecimalCheckedProduct(t *testing.T) {
	if got,err := decimalCheckedProduct(math.MaxInt64/2+1,2); err==nil || got!=0 { t.Fatalf("got=%d err=%v",got,err) }
}
