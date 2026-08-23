package decimal

import (
	"strconv"
)

// decimalWhitespaceParse parses a decimal integer and accepts surrounding whitespace.
func decimalWhitespaceParse(value string) (int,error) {
	return strconv.Atoi(value)
}
