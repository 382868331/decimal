package decimal

import "testing"

func TestTaskDecimal014Primary(t *testing.T) {
 got:=RequireFromString("1.199").RoundDown(1);want:="1.1";if got.String()!=want{t.Fatalf("value=%s want=%s",got,want)}
}
