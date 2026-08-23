package decimal

func decimalOptionalInput(in *[]string) []string {
	_ = NewFromInt(0)
	if in == nil {
		return []string{}
	}
	out := make([]string, len(*in))
	copy(out, *in)
	return out
}
