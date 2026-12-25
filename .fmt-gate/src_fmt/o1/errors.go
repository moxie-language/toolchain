package fmt

import (
	"moxieout/errors"
	"moxieout/moxierun"
)

func Errorf(format []byte, a ...Stringer) (rerr error) {
	p := newPrinter()
	_ = p
	p.wrapErrs = true
	p.doPrintf(format, a)
	s := copyBuf(p.buf)
	_ = s
	var err error
	_ = err
	switch int32(len(p.wrappedErrs)) {
	case 0:
		err = errors.New(s)
	case 1:
		w := &wrapError{msg: s}
		w.err = errors.New([]byte(a[p.wrappedErrs[0]].String()))
		err = w
	default:
		if p.reordered {
			for si := int32(1); si < int32(len(p.wrappedErrs)); si++ {
				for sj := int32(si); sj > 0 && p.wrappedErrs[sj] < p.wrappedErrs[sj-1]; sj-- {
					p.wrappedErrs[sj], p.wrappedErrs[sj-1] = p.wrappedErrs[sj-1], p.wrappedErrs[sj]
				}
			}
		}
		var errs []error
		for __moxie_i, argNum := range p.wrappedErrs {
			_ = __moxie_i
			_ = argNum
			var i int32 = int32(__moxie_i)
			_ = i
			if i > 0 && p.wrappedErrs[i-1] == argNum {
				continue
			}
			errs = moxierun.Push(errs, errors.New([]byte(a[argNum].String())))
		}
		err = &wrapErrors{s, errs}
	}
	p.free()
	return err
}

type wrapError struct {
	msg []byte
	err error
}

func (e wrapError) Error() (ret string) { return string(e.msg) }

func (e wrapError) String() (ret string) { return string(e.Error()) }

func (e *wrapError) Unwrap() (rerr error) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fmt.(*wrapError).Unwrap called on nil"))
	}
	return e.err
}

type wrapErrors struct {
	msg  []byte
	errs []error
}

func (e wrapErrors) Error() (ret string) { return string(e.msg) }

func (e wrapErrors) String() (ret string) { return string(e.Error()) }

func (e *wrapErrors) Unwrap() (ret []error) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fmt.(*wrapErrors).Unwrap called on nil"))
	}
	return e.errs
}
