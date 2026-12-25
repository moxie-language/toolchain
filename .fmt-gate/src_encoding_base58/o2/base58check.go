package base58

import (
	"moxieout/errors"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"

	"moxieout/crypto/sha256"
)

var ErrChecksum error

var ErrInvalidFormat error

func checksum(input []byte) (cksum []byte) {
	h := sha256.Sum256(input)
	_ = h
	h2 := sha256.Sum256(h)
	_ = h2
	cksum = make([]byte, 4)
	copy(cksum, moxierun.Reslice(h2, int32(0), int32(4)))
	return
}

func CheckEncode(input []byte, version byte) (out []byte) {
	b := make([]byte, 0, 1+int32(len(input))+4)
	_ = b
	b = moxierun.Push(b, version)
	b = moxierun.Push(b, input...)
	cksum := checksum(b)
	_ = cksum
	b = moxierun.Push(b, cksum...)
	return []byte(Encode(b))
}

func CheckDecode(input []byte) (result []byte, version byte, err error) {
	decoded := Decode(input)
	_ = decoded
	if int32(len(decoded)) < 5 {
		return nil, 0, ErrInvalidFormat
	}
	version = decoded[0]
	cksum := make([]byte, 4)
	_ = cksum
	mxutil.CopyFrom(cksum, decoded, int32(len(decoded))-4)
	if !moxierun.BytesEqual(checksum(moxierun.Reslice(decoded, int32(0), int32(int32(len(decoded))-4))), cksum) {
		return nil, 0, ErrChecksum
	}
	payload := moxierun.Reslice(decoded, int32(1), int32(int32(len(decoded))-4))
	_ = payload
	result = moxierun.Push(result, payload...)
	return result, version, err
}

func init() {
	ErrChecksum = errors.New(moxierun.Lit("checksum error"))
	ErrInvalidFormat = errors.New(moxierun.Lit("invalid format: version and/or checksum bytes missing"))
}
