package decimal

import (
	"testing"

)

func TestDecimalOptionalInput(t *testing.T) {
	got := decimalOptionalInput(nil)
	if got == nil || len(got) != 0 { t.Fatalf("nil input returned %#v", got) }
}
