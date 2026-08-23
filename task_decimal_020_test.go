package decimal

import "testing"

func TestTaskDecimal020Primary(t *testing.T) {
 var d Decimal;err:=d.UnmarshalBinary([]byte{1,2,3});got:=err!=nil;want:=true;if got!=want{t.Fatalf("got=%v want=%v",got,want)}
}

func TestTaskDecimal020Boundary(t *testing.T) {
 var d Decimal;err:=d.UnmarshalBinary(nil);got:=err!=nil;want:=true;if got!=want{t.Fatalf("got=%v want=%v",got,want)}
}
