package decimal

import (
	"testing"
	"reflect"
)

func TestDecimalStableUnique(t *testing.T){ want:=[]string{"b","a","c"};got:=decimalStableUnique([]string{"b","a","b","c"});if !reflect.DeepEqual(got,want){t.Fatalf("order=%v",got)} }
