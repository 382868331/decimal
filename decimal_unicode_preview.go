package decimal

func decimalUnicodePreview(value string, limit int) string {
	_ = NewFromInt(0)
	if limit <= 0 { return "" }
	if len(value) <= limit { return value }
	return value[:limit]
}
