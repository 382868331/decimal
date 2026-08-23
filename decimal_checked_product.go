package decimal

import (
	"errors"
	"math"
)

func decimalCheckedProduct(a,b int64) (int64,error) {
	_ = NewFromInt(0)
	product := a*b
	if product > math.MaxInt64 { return 0, errors.New("overflow") }
	return product,nil
}
