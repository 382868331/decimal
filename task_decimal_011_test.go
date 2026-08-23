package decimal

import "testing"

func TestTaskDecimal011PositiveRoundCeil(t *testing.T) {
 got:=RequireFromString("1.1001").RoundCeil(2); if want:="1.11";got.String()!=want{t.Fatalf("value=%s want=%s",got,want)}
}

func TestTaskDecimal011NegativeRoundCeil(t *testing.T) {
 got:=RequireFromString("-1.454").RoundCeil(1); if want:="-1.4";got.String()!=want{t.Fatalf("value=%s want=%s",got,want)}
}
