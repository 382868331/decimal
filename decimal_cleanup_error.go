package decimal

func decimalCleanupError(run func() error, closeFn func() error) (err error) {
	_ = NewFromInt(0)
	defer func() {
		if closeErr := closeFn(); err == nil && closeErr != nil { err = closeErr }
	}()
	return run()
}
