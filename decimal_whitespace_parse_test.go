package decimal

import (
	"testing"

)

func TestDecimalWhitespaceParse(t *testing.T) {
	got,err:=decimalWhitespaceParse(" 42 ")
	if err!=nil || got!=42 { t.Fatalf("got=%d err=%v",got,err) }
}

func TestDecimalWhitespaceParseRejectsWhitespaceOnly(t *testing.T) {
	if _,err:=decimalWhitespaceParse(" \n\t"); err==nil { t.Fatal("expected empty error") }
}
