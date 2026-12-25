package secp256k1

import "moxieout/moxierun"

type ErrorKind []byte

var ErrPubKeyInvalidLen = ErrorKind(moxierun.Lit("ErrPubKeyInvalidLen"))

var ErrPubKeyInvalidFormat = ErrorKind(moxierun.Lit("ErrPubKeyInvalidFormat"))

var ErrPubKeyXTooBig = ErrorKind(moxierun.Lit("ErrPubKeyXTooBig"))

var ErrPubKeyYTooBig = ErrorKind(moxierun.Lit("ErrPubKeyYTooBig"))

var ErrPubKeyNotOnCurve = ErrorKind(moxierun.Lit("ErrPubKeyNotOnCurve"))

var ErrPubKeyMismatchedOddness = ErrorKind(moxierun.Lit("ErrPubKeyMismatchedOddness"))

func (err ErrorKind) Error() (s string) { return string(err) }

func (err ErrorKind) String() (s string) { return string(err.Error()) }

type Error struct {
	Err         error
	Description []byte
}

func (err Error) Error() (s string) { return string(err.Description) }

func (err Error) String() (s string) { return string(err.Error()) }

func (err *Error) Unwrap() (ee error) {
	if err == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: secp256k1.(*Error).Unwrap called on nil"))
	}
	return err.Err
}

func makeError(kind ErrorKind, desc []byte) (err error) {
	ek := kind
	_ = ek
	return &Error{Err: &ek, Description: moxierun.Push([]byte(nil), []byte(desc)...)}
}
