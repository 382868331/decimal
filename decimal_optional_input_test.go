package decimal

import (
	"testing"

)

func TestDecimalOptionalInput(t *testing.T) {
	got := decimalOptionalInput(nil)
	if got == nil || len(got) != 0 { t.Fatalf("nil input returned %#v", got) }
}

func TestDecimalOptionalInputCopyIsIndependent(t *testing.T) {
	in := []string{"a", "b"}; got := decimalOptionalInput(&in); got[0] = "changed"
	if in[0] != "a" { t.Fatalf("copy aliases input: %#v", in) }
}
