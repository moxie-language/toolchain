package tls

import (
	"moxieout/moxierun"
	"moxieout/strconv"
)

var _SignatureScheme_name_0 = moxierun.Lit("PKCS1WithSHA1")

var _SignatureScheme_name_1 = moxierun.Lit("ECDSAWithSHA1")

var _SignatureScheme_name_2 = moxierun.Lit("PKCS1WithSHA256")

var _SignatureScheme_name_3 = moxierun.Lit("ECDSAWithP256AndSHA256")

var _SignatureScheme_name_4 = moxierun.Lit("PKCS1WithSHA384")

var _SignatureScheme_name_5 = moxierun.Lit("ECDSAWithP384AndSHA384")

var _SignatureScheme_name_6 = moxierun.Lit("PKCS1WithSHA512")

var _SignatureScheme_name_7 = moxierun.Lit("ECDSAWithP521AndSHA512")

var _SignatureScheme_name_8 = moxierun.Lit("PSSWithSHA256PSSWithSHA384PSSWithSHA512Ed25519")

func __SignatureScheme_index_8() (ruint8 []uint8) {
	return []uint8{0, 13, 26, 39, 46}
}

func (i SignatureScheme) String() (rs string) {
	v := i
	_ = v
	switch {
	case v == 513:
		return string(_SignatureScheme_name_0)
	case v == 515:
		return string(_SignatureScheme_name_1)
	case v == 1025:
		return string(_SignatureScheme_name_2)
	case v == 1027:
		return string(_SignatureScheme_name_3)
	case v == 1281:
		return string(_SignatureScheme_name_4)
	case v == 1283:
		return string(_SignatureScheme_name_5)
	case v == 1537:
		return string(_SignatureScheme_name_6)
	case v == 1539:
		return string(_SignatureScheme_name_7)
	case 2052 <= v && v <= 2055:
		v -= 2052
		idx8 := __SignatureScheme_index_8()
		return string(moxierun.Reslice(_SignatureScheme_name_8, int32(idx8[v]), int32(idx8[v+1])))
	default:
		return string(moxierun.ConcatN([][]byte{moxierun.Lit("SignatureScheme("), []byte(strconv.FormatInt(int64(v), 10)), moxierun.Lit(")")}))
	}
	panic("moxie: unreachable")
}

var _CurveID_name_0 = moxierun.Lit("CurveP256CurveP384CurveP521")

var _CurveID_name_1 = moxierun.Lit("X25519")

var _CurveID_name_2 = moxierun.Lit("SecP256r1MLKEM768X25519MLKEM768SecP384r1MLKEM1024")

func __CurveID_index_0() (ruint8 []uint8) { return []uint8{0, 9, 18, 27} }

func __CurveID_index_2() (ruint8 []uint8) { return []uint8{0, 17, 31, 49} }

func (i CurveID) String() (rs string) {
	v := i
	_ = v
	switch {
	case 23 <= v && v <= 25:
		v -= 23
		idx0 := __CurveID_index_0()
		return string(moxierun.Reslice(_CurveID_name_0, int32(idx0[v]), int32(idx0[v+1])))
	case v == 29:
		return string(_CurveID_name_1)
	case 4587 <= v && v <= 4589:
		v -= 4587
		idx2 := __CurveID_index_2()
		return string(moxierun.Reslice(_CurveID_name_2, int32(idx2[v]), int32(idx2[v+1])))
	default:
		return string(moxierun.ConcatN([][]byte{moxierun.Lit("CurveID("), []byte(strconv.FormatInt(int64(v), 10)), moxierun.Lit(")")}))
	}
	panic("moxie: unreachable")
}

var _ClientAuthType_name = moxierun.Lit("NoClientCertRequestClientCertRequireAnyClientCertVerifyClientCertIfGivenRequireAndVerifyClientCert")

func __ClientAuthType_index() (ruint8 []uint8) {
	return []uint8{0, 12, 29, 49, 72, 98}
}

func (i ClientAuthType) String() (rs string) {
	v := i
	_ = v
	idx := __ClientAuthType_index()
	_ = idx
	if v < 0 || v >= ClientAuthType(int32(len(idx))-1) {
		return string(moxierun.ConcatN([][]byte{moxierun.Lit("ClientAuthType("), []byte(strconv.FormatInt(int64(v), 10)), moxierun.Lit(")")}))
	}
	return string(moxierun.Reslice(_ClientAuthType_name, int32(idx[v]), int32(idx[v+1])))
}
