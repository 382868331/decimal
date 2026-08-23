package decimal

import (
	"testing"

)

func TestDecimalConcurrentAggregate(t *testing.T) {
	values := make([]int, 1000); for i := range values { values[i]=1 }
	if got := decimalConcurrentAggregate(values); got != 1000 { t.Fatalf("sum=%d",got) }
}

func TestDecimalConcurrentAggregateHandlesEmptyInput(t *testing.T) {
	if got := decimalConcurrentAggregate(nil); got != 0 { t.Fatalf("empty sum=%d",got) }
}
