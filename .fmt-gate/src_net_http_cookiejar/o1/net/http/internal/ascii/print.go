package ascii

import (
	"moxieout/bytes"
	"moxieout/moxierun"
	"moxieout/unicode"
)

func EqualFold(s []byte, t []byte) (rok bool) {
	if int32(len(s)) != int32(len(t)) {
		return false
	}
	for i := int32(0); i < int32(len(s)); i++ {
		if lower(s[i]) != lower(t[i]) {
			return false
		}
	}
	return true
}

func lower(b byte) (rn byte) {
	if 'A' <= b && b <= 'Z' {
		return b + ('a' - 'A')
	}
	return b
}

func IsPrint(s []byte) (rok bool) {
	for i := int32(0); i < int32(len(s)); i++ {
		if s[i] < ' ' || s[i] > '~' {
			return false
		}
	}
	return true
}

func Is(s []byte) (rok bool) {
	for i := int32(0); i < int32(len(s)); i++ {
		if s[i] > byte(unicode.MaxASCII) {
			return false
		}
	}
	return true
}

func ToLower(s []byte) (out []byte, ok bool) {
	if !IsPrint(s) {
		return moxierun.Lit(""), false
	}
	return []byte(bytes.ToLower(s)), true
}
