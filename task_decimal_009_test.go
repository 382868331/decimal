package decimal

import "testing"

func TestTaskDecimal009FractionalModulo(t *testing.T) {
 got:=RequireFromString("5.5").Mod(RequireFromString("2")); if want:="1.5";got.String()!=want{t.Fatalf("value=%s want=%s",got,want)}
}

func TestTaskDecimal009NegativeModulo(t *testing.T) {
 got:=RequireFromString("-5.5").Mod(RequireFromString("2")); if want:="-1.5";got.String()!=want{t.Fatalf("value=%s want=%s",got,want)}
}
