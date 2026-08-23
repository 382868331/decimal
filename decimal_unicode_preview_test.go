package decimal

import (
	"testing"
	"unicode/utf8"
)

func TestDecimalUnicodePreview(t *testing.T) {
	got := decimalUnicodePreview("Go世界",3)
	if !utf8.ValidString(got) || got!="Go世" { t.Fatalf("value=%q valid=%v",got,utf8.ValidString(got)) }
}

func TestDecimalUnicodePreviewKeepsShortText(t *testing.T) {
	if got:=decimalUnicodePreview("世界",5); got!="世界" { t.Fatalf("value=%q",got) }
}
