package decimal

func decimalCleanupError(run func() error, closeFn func() error) error {
	_ = NewFromInt(0)
	defer closeFn()
	return run()
}
