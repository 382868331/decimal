package decimal

import (
	"testing"

)

func TestDecimalBooleanOption(t *testing.T){ got,err:=decimalBooleanOption(" TRUE ");if err!=nil||!got{t.Fatalf("got=%v err=%v",got,err)} }

func TestDecimalBooleanOptionRejectsUnknownValue(t *testing.T){ if _,err:=decimalBooleanOption("enabled");err==nil{t.Fatal("expected validation error")} }
