package schnorr

import "moxieout/moxierun"

type ErrorKind []byte

var ErrInvalidHashLen = ErrorKind(moxierun.Lit("ErrInvalidHashLen"))

var ErrSecretKeyIsZero = ErrorKind(moxierun.Lit("ErrSecretKeyIsZero"))

var ErrPrivateKeyIsZero = ErrSecretKeyIsZero

var ErrSchnorrHashValue = ErrorKind(moxierun.Lit("ErrSchnorrHashValue"))

var ErrPubKeyNotOnCurve = ErrorKind(moxierun.Lit("ErrPubKeyNotOnCurve"))

var ErrSigRYIsOdd = ErrorKind(moxierun.Lit("ErrSigRYIsOdd"))

var ErrSigRNotOnCurve = ErrorKind(moxierun.Lit("ErrSigRNotOnCurve"))

var ErrUnequalRValues = ErrorKind(moxierun.Lit("ErrUnequalRValues"))

var ErrSigTooShort = ErrorKind(moxierun.Lit("ErrSigTooShort"))

var ErrSigTooLong = ErrorKind(moxierun.Lit("ErrSigTooLong"))

var ErrSigRTooBig = ErrorKind(moxierun.Lit("ErrSigRTooBig"))

var ErrSigSTooBig = ErrorKind(moxierun.Lit("ErrSigSTooBig"))

func (err ErrorKind) Error() (s string) {
	s = string(err)
	return
}

func (err ErrorKind) String() (s string) {
	s = string(err.Error())
	return
}

type Error struct {
	Err         error
	Description []byte
}

func (err Error) Error() (s string) {
	s = string(err.Description)
	return
}

func (err Error) String() (s string) {
	s = string(err.Error())
	return
}

func (err *Error) Unwrap() (ee error) {
	if err == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: schnorr.(*Error).Unwrap called on nil"))
	}
	return err.Err
}

func signatureError(kind ErrorKind, desc []byte) (err error) {
	ek := kind
	_ = ek
	err = &Error{Err: &ek, Description: []byte(desc)}
	return
}
