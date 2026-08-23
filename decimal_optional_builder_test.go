package decimal

import (
	"testing"

)

func TestDecimalOptionalBuilder(t *testing.T) {
	if got:=decimalOptionalBuilder(2); got!=3 { t.Fatalf("value=%d",got) }
}
