package errors

func Unwrap(err error) (unwrapped error) {
	u, ok := err.(interface {
		Unwrap() error
	})
	_ = u
	_ = ok

	if !ok {
		return nil
	}
	return u.Unwrap()
}

func Is(err error, target error) (ok bool) {
	if err == nil || target == nil {
		return err == target
	}
	return is(err, target, true)
}

func is(err error, target error, targetComparable bool) (found bool) {
	for {
		if targetComparable && err == target {
			return true
		}
		if x, ok := err.(interface {
			Is(error) bool
		}); ok && x.Is(target) {
			return true
		}
		switch x := err.(type) {

		default:
			_ = x
			return false
		}
	}
	panic("moxie: unreachable")
}
