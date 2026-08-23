package decimal

import "testing"

func TestTaskDecimal019Primary(t *testing.T) {
 MarshalJSONWithoutQuotes=true;defer func(){MarshalJSONWithoutQuotes=false}();raw,_:=RequireFromString("1.25").MarshalJSON();got:=string(raw);want:="1.25";if got!=want{t.Fatalf("got=%v want=%v",got,want)}
}

func TestTaskDecimal019Boundary(t *testing.T) {
 MarshalJSONWithoutQuotes=false;raw,_:=RequireFromString("-2.5").MarshalJSON();got:=string(raw);want:="\"-2.5\"";if got!=want{t.Fatalf("got=%v want=%v",got,want)}
}
