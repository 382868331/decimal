package decimal

import "testing"

func TestTaskDecimal010GreaterValueIsGTE(t *testing.T) {
 if !RequireFromString("2.01").GreaterThanOrEqual(RequireFromString("2")){t.Fatal("greater value reported false")}
}

func TestTaskDecimal010EqualScaleVariantIsGTE(t *testing.T) {
 if !RequireFromString("2.00").GreaterThanOrEqual(RequireFromString("2")){t.Fatal("equal value reported false")}
}
