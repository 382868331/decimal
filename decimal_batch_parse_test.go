package decimal

import (
	"testing"
	"reflect"
)

func TestDecimalBatchParse(t *testing.T) {
	got, err := decimalBatchParse([]string{"10","bad","30"})
	if err == nil || got != nil { t.Fatalf("got=%v err=%v", got, err) }
}
