package decimal

import "testing"

func TestTaskDecimal011PositiveRoundCeil(t *testing.T) {
 got:=RequireFromString("1.1001").RoundCeil(2); if want:="1.11";got.String()!=want{t.Fatalf("value=%s want=%s",got,want)}
}
