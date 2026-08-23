package decimal

import "testing"

func TestTaskDecimal013Primary(t *testing.T) {
 got:=RequireFromString("-1.454").RoundUp(1);want:="-1.5";if got.String()!=want{t.Fatalf("value=%s want=%s",got,want)}
}

func TestTaskDecimal013Boundary(t *testing.T) {
 got:=RequireFromString("1.1001").RoundUp(2);want:="1.11";if got.String()!=want{t.Fatalf("value=%s want=%s",got,want)}
}
