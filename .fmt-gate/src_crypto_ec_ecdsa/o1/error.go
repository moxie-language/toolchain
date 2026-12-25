package ecdsa

import "moxieout/moxierun"

type ErrorKind []byte

var ErrSigTooShort = ErrorKind(moxierun.Lit("ErrSigTooShort"))

var ErrSigTooLong = ErrorKind(moxierun.Lit("ErrSigTooLong"))

var ErrSigInvalidSeqID = ErrorKind(moxierun.Lit("ErrSigInvalidSeqID"))

var ErrSigInvalidDataLen = ErrorKind(moxierun.Lit("ErrSigInvalidDataLen"))

var ErrSigMissingSTypeID = ErrorKind(moxierun.Lit("ErrSigMissingSTypeID"))

var ErrSigMissingSLen = ErrorKind(moxierun.Lit("ErrSigMissingSLen"))

var ErrSigInvalidSLen = ErrorKind(moxierun.Lit("ErrSigInvalidSLen"))

var ErrSigInvalidRIntID = ErrorKind(moxierun.Lit("ErrSigInvalidRIntID"))

var ErrSigZeroRLen = ErrorKind(moxierun.Lit("ErrSigZeroRLen"))

var ErrSigNegativeR = ErrorKind(moxierun.Lit("ErrSigNegativeR"))

var ErrSigTooMuchRPadding = ErrorKind(moxierun.Lit("ErrSigTooMuchRPadding"))

var ErrSigRIsZero = ErrorKind(moxierun.Lit("ErrSigRIsZero"))

var ErrSigRTooBig = ErrorKind(moxierun.Lit("ErrSigRTooBig"))

var ErrSigInvalidSIntID = ErrorKind(moxierun.Lit("ErrSigInvalidSIntID"))

var ErrSigZeroSLen = ErrorKind(moxierun.Lit("ErrSigZeroSLen"))

var ErrSigNegativeS = ErrorKind(moxierun.Lit("ErrSigNegativeS"))

var ErrSigTooMuchSPadding = ErrorKind(moxierun.Lit("ErrSigTooMuchSPadding"))

var ErrSigSIsZero = ErrorKind(moxierun.Lit("ErrSigSIsZero"))

var ErrSigSTooBig = ErrorKind(moxierun.Lit("ErrSigSTooBig"))

var ErrSigInvalidLen = ErrorKind(moxierun.Lit("ErrSigInvalidLen"))

var ErrSigInvalidRecoveryCode = ErrorKind(moxierun.Lit("ErrSigInvalidRecoveryCode"))

var ErrSigOverflowsPrime = ErrorKind(moxierun.Lit("ErrSigOverflowsPrime"))

var ErrPointNotOnCurve = ErrorKind(moxierun.Lit("ErrPointNotOnCurve"))

func (e ErrorKind) Error() (s string) { return string(e) }

func (e ErrorKind) String() (s string) { return string(e.Error()) }

type Error struct {
	Err         error
	Description []byte
}

func (e Error) Error() (s string) { return string(e.Description) }

func (e Error) String() (s string) { return string(e.Error()) }

func (e *Error) Unwrap() (derr error) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: ecdsa.(*Error).Unwrap called on nil"))
	}
	return e.Err
}

func signatureError(kind ErrorKind, desc []byte) (err error) {
	ek := kind
	_ = ek
	return &Error{Err: &ek, Description: moxierun.Push([]byte(nil), []byte(desc)...)}
}
