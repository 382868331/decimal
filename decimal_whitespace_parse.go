package decimal

import (
	"errors"
	"strconv"
	"strings"
)

// decimalWhitespaceParse parses a decimal integer and accepts surrounding whitespace.
func decimalWhitespaceParse(value string) (int,error) {
	value=strings.TrimSpace(value)
	if value=="" { return 0,errors.New("empty integer") }
	return strconv.Atoi(value)
}
