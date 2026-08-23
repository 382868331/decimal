package decimal

import "testing"

func TestTaskDecimal013Primary(t *testing.T) {
 got:=RequireFromString("-1.454").RoundUp(1);want:="-1.5";if got.String()!=want{t.Fatalf("value=%s want=%s",got,want)}
}
