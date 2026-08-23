package decimal

import (
	"testing"
	"reflect"
)

func TestDecimalTailWindow(t *testing.T) {
	got := decimalTailWindow([]int{1,2,3,4}, 2, 2)
	if !reflect.DeepEqual(got, []int{3,4}) { t.Fatalf("tail window = %v", got) }
}
