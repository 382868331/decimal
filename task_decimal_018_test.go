package decimal

import "testing"

func TestTaskDecimal018Primary(t *testing.T) {
 got:=RequireFromString("123.456").Truncate(0).String();want:="123";if got!=want{t.Fatalf("got=%v want=%v",got,want)}
}

func TestTaskDecimal018Boundary(t *testing.T) {
 got:=RequireFromString("-0.99").Truncate(0).String();want:="0";if got!=want{t.Fatalf("got=%v want=%v",got,want)}
}
