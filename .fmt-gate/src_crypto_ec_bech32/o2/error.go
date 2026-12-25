package bech32

import (
	"moxieout/fmt"
	"moxieout/moxierun"
)

type ErrMixedCase struct {
}

func (err ErrMixedCase) Error() (msg string) {
	return string(moxierun.Lit("string not all lowercase or all uppercase"))
}

func (err ErrMixedCase) String() (msg string) { return string(err.Error()) }

type ErrInvalidBitGroups struct {
}

func (err ErrInvalidBitGroups) Error() (msg string) {
	return string(moxierun.Lit("only bit groups between 1 and 8 allowed"))
}

func (err ErrInvalidBitGroups) String() (msg string) { return string(err.Error()) }

type ErrInvalidIncompleteGroup struct {
}

func (err ErrInvalidIncompleteGroup) Error() (msg string) {
	return string(moxierun.Lit("invalid incomplete group"))
}

func (err ErrInvalidIncompleteGroup) String() (msg string) {
	return string(err.Error())
}

type ErrInvalidLength int32

func (err ErrInvalidLength) Error() (msg string) {
	return string(moxierun.Push([]byte(nil), fmt.Sprintf(moxierun.Lit("invalid bech32 string length %d"), int32(err))...))
}

func (err ErrInvalidLength) String() (msg string) { return string(err.Error()) }

type ErrInvalidCharacter rune

func (err ErrInvalidCharacter) Error() (msg string) {
	return string(moxierun.Push([]byte(nil), fmt.Sprintf(moxierun.Lit("invalid character in string: '%c'"), rune(err))...))
}

func (err ErrInvalidCharacter) String() (msg string) { return string(err.Error()) }

type ErrInvalidSeparatorIndex int32

func (err ErrInvalidSeparatorIndex) Error() (msg string) {
	return string(moxierun.Push([]byte(nil), fmt.Sprintf(moxierun.Lit("invalid separator index %d"), int32(err))...))
}

func (err ErrInvalidSeparatorIndex) String() (msg string) {
	return string(err.Error())
}

type ErrNonCharsetChar rune

func (err ErrNonCharsetChar) Error() (msg string) {
	return string(moxierun.Push([]byte(nil), fmt.Sprintf(moxierun.Lit("invalid character not part of charset: %v"), int32(err))...))
}

func (err ErrNonCharsetChar) String() (msg string) { return string(err.Error()) }

type ErrInvalidChecksum struct {
	Expected  []byte
	ExpectedM []byte
	Actual    []byte
}

func (err ErrInvalidChecksum) Error() (msg string) {
	return string(moxierun.Push([]byte(nil), fmt.Sprintf(moxierun.Concat(moxierun.Lit("invalid checksum (expected (bech32=%v, "), moxierun.Lit("bech32m=%v), got %v)")), err.Expected, err.ExpectedM, err.Actual)...))
}

func (err ErrInvalidChecksum) String() (msg string) { return string(err.Error()) }

type ErrInvalidDataByte byte

func (err ErrInvalidDataByte) Error() (msg string) {
	return string(moxierun.Push([]byte(nil), fmt.Sprintf(moxierun.Lit("invalid data byte: %v"), byte(err))...))
}

func (err ErrInvalidDataByte) String() (msg string) { return string(err.Error()) }
