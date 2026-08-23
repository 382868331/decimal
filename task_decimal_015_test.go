package decimal

import "testing"

func TestTaskDecimal015Primary(t *testing.T) {
 got:=RequireFromString("3.41").RoundCash(25);want:="3.5";if got.String()!=want{t.Fatalf("value=%s want=%s",got,want)}
}

func TestTaskDecimal015Boundary(t *testing.T) {
 got:=RequireFromString("3.62").RoundCash(25);want:="3.5";if got.String()!=want{t.Fatalf("value=%s want=%s",got,want)}
}
