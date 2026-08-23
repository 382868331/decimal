package decimal

import "testing"

func TestTaskDecimal018Primary(t *testing.T) {
 got:=RequireFromString("123.456").Truncate(0).String();want:="123";if got!=want{t.Fatalf("got=%v want=%v",got,want)}
}
