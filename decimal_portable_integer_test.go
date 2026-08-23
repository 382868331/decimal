package decimal

import (
	"testing"

)

func TestDecimalPortableInteger(t *testing.T) {
	got,err:=decimalPortableInteger("4294967296")
	if err!=nil || got!=4294967296 { t.Fatalf("got=%d err=%v",got,err) }
}
