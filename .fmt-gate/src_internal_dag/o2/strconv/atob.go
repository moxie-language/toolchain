package strconv

import "moxieout/moxierun"

func ParseBool(str []byte) (okay bool, rerr error) {
	switch {
	case moxierun.BytesEqual(str, moxierun.Lit("1")), moxierun.BytesEqual(str, moxierun.Lit("t")), moxierun.BytesEqual(str, moxierun.Lit("T")), moxierun.BytesEqual(str, moxierun.Lit("true")), moxierun.BytesEqual(str, moxierun.Lit("TRUE")), moxierun.BytesEqual(str, moxierun.Lit("True")):
		return true, nil
	case moxierun.BytesEqual(str, moxierun.Lit("0")), moxierun.BytesEqual(str, moxierun.Lit("f")), moxierun.BytesEqual(str, moxierun.Lit("F")), moxierun.BytesEqual(str, moxierun.Lit("false")), moxierun.BytesEqual(str, moxierun.Lit("FALSE")), moxierun.BytesEqual(str, moxierun.Lit("False")):
		return false, nil
	}
	return false, syntaxError(moxierun.Lit("ParseBool"), str)
}

func FormatBool(b bool) (ret []byte) {
	if b {
		return moxierun.Lit("true")
	}
	return moxierun.Lit("false")
}

func AppendBool(dst []byte, b bool) (ret []byte) {
	if b {
		return []byte(moxierun.Push(dst, moxierun.Lit("true")...))
	}
	return []byte(moxierun.Push(dst, moxierun.Lit("false")...))
}
