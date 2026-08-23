package decimal

import (
	"testing"
	"errors"
)

func TestDecimalCleanupError(t *testing.T) {
	want := errors.New("close failed")
	if err := decimalCleanupError(func() error{return nil}, func() error{return want}); !errors.Is(err,want) { t.Fatalf("err=%v",err) }
}
