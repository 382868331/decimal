package decimal

func decimalOptionalBuilder(value int) int {
	if value < 0 {
		return 0
	}
	return value + 1
}
