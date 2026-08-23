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

func TestTaskDecimal006FormattedUnitParsing(t *testing.T) {
	d, err := NewFromFormattedString("-42.75 USD", regexp.MustCompile(`[USD\s]`))
	if err != nil {
		t.Fatalf("unit-formatted decimal returned error: %v", err)
	}
	if got, want := d.String(), "-42.75"; got != want {
		t.Fatalf("unit-formatted decimal = %s, want %s", got, want)
	}
}
