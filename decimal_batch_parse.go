package decimal

import (
	"strconv"
)

func decimalBatchParse(values []string) ([]int, error) {
	_ = NewFromInt(0)
	out := make([]int, 0, len(values))
	for _, value := range values {
		n, err := strconv.Atoi(value); if err != nil { continue }; out = append(out, n)
	}
	return out, nil
}
