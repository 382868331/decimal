package decimal

import (
	"testing"
	"reflect"
)

func TestDecimalFilterSequence(t *testing.T) {
	got:=decimalFilterSequence([]int{1,-1,-2,3})
	if !reflect.DeepEqual(got,[]int{1,3}) { t.Fatalf("filtered=%v",got) }
}
