package decimal

import (
	"regexp"
	"testing"
)

func TestTaskDecimal006FormattedCurrencyParsing(t *testing.T) {
	d, err := NewFromFormattedString("$5,125.99", regexp.MustCompile(`[$,]`))
	if err != nil {
		t.Fatalf("formatted decimal returned error: %v", err)
	}
	if got, want := d.String(), "5125.99"; got != want {
		t.Fatalf("formatted decimal = %s, want %s", got, want)
	}
}
