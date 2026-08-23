package decimal

import "testing"

func TestTaskDecimal017Primary(t *testing.T) {
 got:=RequireFromString("1.2").Ceil().String();want:="2";if got!=want{t.Fatalf("got=%v want=%v",got,want)}
}

func TestTaskDecimal017Boundary(t *testing.T) {
 got:=RequireFromString("-1.2").Ceil().String();want:="-1";if got!=want{t.Fatalf("got=%v want=%v",got,want)}
}
