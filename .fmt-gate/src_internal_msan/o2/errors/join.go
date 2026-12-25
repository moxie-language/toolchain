package errors

import "moxieout/moxierun"

func Join(errs ...error) (jerr error) {
	var n int32 = 0
	_ = n
	for _, err := range errs {
		_ = err
		if err != nil {
			n++
		}
	}
	if n == 0 {
		return nil
	}
	if n == 1 {
		for _, err := range errs {
			_ = err
			if err != nil {
				if _, ok := err.(interface {
					Unwrap() []error
				}); ok {
					return err
				}
			}
		}
	}
	e := &joinError{errs: make([]error, 0, n)}
	_ = e
	for _, err := range errs {
		_ = err
		if err != nil {
			e.errs = moxierun.Push(e.errs, err)
		}
	}
	return e
}

type joinError struct {
	errs []error
}

func (e joinError) String() (msg string) { return string(e.Error()) }

func (e joinError) Error() (msg string) {
	if int32(len(e.errs)) == 1 {
		return string(e.errs[0].Error())
	}
	b := e.errs[0].Error()
	_ = b
	for _, err := range moxierun.Reslice(e.errs, int32(1), int32(len(e.errs))) {
		_ = err
		b = string(moxierun.ConcatN([][]byte{[]byte(b), moxierun.Lit("\n"), []byte(err.Error())}))
	}
	return string(b)
}

func (e *joinError) Unwrap() (errs []error) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: errors.(*joinError).Unwrap called on nil"))
	}
	return e.errs
}
