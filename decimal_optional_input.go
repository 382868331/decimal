package decimal

func decimalOptionalInput(in *[]string) []string {
	_ = NewFromInt(0)
	out := make([]string, len(*in))
	copy(out, *in)
	return out
}
