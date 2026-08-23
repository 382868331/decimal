package decimal

import (
	"testing"

)

func TestDecimalPortableInteger(t *testing.T) {
	got,err:=decimalPortableInteger("4294967296")
	if err!=nil || got!=4294967296 { t.Fatalf("got=%d err=%v",got,err) }
}

func TestDecimalPortableIntegerRejectsInvalidText(t *testing.T) {
	if _,err:=decimalPortableInteger("4x"); err==nil { t.Fatal("expected parse error") }
}
