package decimal

import (
	"testing"
	"reflect"
)

func TestDecimalStableUnique(t *testing.T){ want:=[]string{"b","a","c"};got:=decimalStableUnique([]string{"b","a","b","c"});if !reflect.DeepEqual(got,want){t.Fatalf("order=%v",got)} }

func TestDecimalStableUniqueHandlesEmptyInput(t *testing.T){ if got:=decimalStableUnique(nil);len(got)!=0{t.Fatalf("result=%v",got)} }
