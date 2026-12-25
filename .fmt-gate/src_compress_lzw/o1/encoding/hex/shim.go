// Package hex is the Moxie encoding/hex surface: text in, text out, int32
// counts.
package hex

import ghex "encoding/hex"

func EncodeToString(src []byte) []byte {
	return []byte(ghex.EncodeToString(src))
}

func DecodeString(s []byte) ([]byte, error) {
	return ghex.DecodeString(string(s))
}

func EncodedLen(n int32) int32 { return int32(ghex.EncodedLen(int(n))) }

func DecodedLen(n int32) int32 { return int32(ghex.DecodedLen(int(n))) }

func Encode(dst, src []byte) int32 {
	return int32(ghex.Encode(dst, src))
}

func Decode(dst, src []byte) (int32, error) {
	n, err := ghex.Decode(dst, src)
	return int32(n), err
}
