package decimal

import "testing"

func TestTaskDecimal016Primary(t *testing.T) {
 got:=RequireFromString("-1.2").Floor();want:="-2";if got.String()!=want{t.Fatalf("value=%s want=%s",got,want)}
}

func TestTaskDecimal016Boundary(t *testing.T) {
 got:=RequireFromString("1.9").Floor();want:="1";if got.String()!=want{t.Fatalf("value=%s want=%s",got,want)}
}
