package decimal

import (
	"testing"

)

func TestDecimalBooleanOption(t *testing.T){ got,err:=decimalBooleanOption(" TRUE ");if err!=nil||!got{t.Fatalf("got=%v err=%v",got,err)} }
