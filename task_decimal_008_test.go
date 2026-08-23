package decimal

import "testing"

func TestTaskDecimal008NegativeDivisionTie(t *testing.T) {
 got:=RequireFromString("-5").DivRound(RequireFromString("2"),0); if want:="-3";got.String()!=want{t.Fatalf("value=%s want=%s",got,want)}
}

func TestTaskDecimal008PositiveDivisionTie(t *testing.T) {
 got:=RequireFromString("5").DivRound(RequireFromString("2"),0); if want:="3";got.String()!=want{t.Fatalf("value=%s want=%s",got,want)}
}
