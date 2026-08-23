package decimal

import (
	"testing"

)

func TestDecimalVersionOrder(t *testing.T) {
	if got:=decimalVersionOrder("1.10","1.9"); got<=0 { t.Fatalf("comparison=%d",got) }
}

func TestDecimalVersionOrderTreatsMissingSegmentsAsZero(t *testing.T) {
	if got:=decimalVersionOrder("2.0","2"); got!=0 { t.Fatalf("comparison=%d",got) }
}
