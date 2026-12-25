package httpguts

import (
	"moxieout/bytes"
	"moxieout/moxierun"
	"moxieout/net"
	"moxieout/unicode/utf8"

	"moxieout/x/net/idna"
)

func IsTokenRune(r rune) (out bool) {
	return r < rune(utf8.RuneSelf) && _isTokenTable()[byte(r)]
}

func HeaderValuesContainsToken(values [][]byte, token []byte) (out bool) {
	for _, v := range values {
		_ = v
		if headerValueContainsToken(v, token) {
			return true
		}
	}
	return false
}

func isOWS(b byte) (out bool) { return b == ' ' || b == '\t' }

func trimOWS(x []byte) (out []byte) {

	ip := int32(0)
	_ = ip
	for ip < int32(len(x)) && isOWS(x[ip]) {
		ip++
	}
	if ip > 0 {
		x = moxierun.Reslice(x, int32(ip), int32(len(x)))
	}
	for int32(len(x)) > 0 && isOWS(x[int32(len(x))-1]) {
		x = moxierun.Resize(x, int32(len(x))-1)
	}
	return []byte(x)
}

func headerValueContainsToken(v []byte, token []byte) (out bool) {

	off := int32(0)
	_ = off
	for comma := bytes.IndexByteFrom(v, off, ','); comma != -1; comma = bytes.IndexByteFrom(v, off, ',') {
		if tokenEqual(trimOWS(moxierun.Reslice(v, int32(off), int32(comma))), token) {
			return true
		}
		off = comma + 1
	}
	return tokenEqual(trimOWS(moxierun.Reslice(v, int32(off), int32(len(v)))), token)
}

func lowerASCII(b byte) (out byte) {
	if 'A' <= b && b <= 'Z' {
		return b + ('a' - 'A')
	}
	return b
}

func tokenEqual(t1 []byte, t2 []byte) (out bool) {
	if int32(len(t1)) != int32(len(t2)) {
		return false
	}
	for __moxie_i, b := range t1 {
		_ = __moxie_i
		_ = b
		var i int32 = int32(__moxie_i)
		_ = i
		if b >= utf8.RuneSelf {

			return false
		}
		if lowerASCII(byte(b)) != lowerASCII(t2[i]) {
			return false
		}
	}
	return true
}

func isLWS(b byte) (out bool) { return b == ' ' || b == '\t' }

func isCTL(b byte) (out bool) {
	var del byte = 0x7f
	_ = del
	return b < byte(' ') || b == del
}

func ValidHeaderFieldName(v []byte) (out bool) {
	if int32(len(v)) == 0 {
		return false
	}
	tt := _isTokenTable()
	_ = tt
	for i := int32(0); i < int32(len(v)); i++ {
		if !tt[v[i]] {
			return false
		}
	}
	return true
}

func ValidHostHeader(h []byte) (out bool) {

	vhb := _validHostByte()
	_ = vhb
	for i := int32(0); i < int32(len(h)); i++ {
		if !vhb[h[i]] {
			return false
		}
	}
	return true
}

func ValidHeaderFieldValue(v []byte) (out bool) {
	for i := int32(0); i < int32(len(v)); i++ {
		b := v[i]
		_ = b
		if isCTL(b) && !isLWS(b) {
			return false
		}
	}
	return true
}

func isASCII(s []byte) (out bool) {
	for i := int32(0); i < int32(len(s)); i++ {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

func PunycodeHostPort(v []byte) (out []byte, res error) {
	if isASCII(v) {
		return []byte(v), nil
	}
	host, port, err := net.SplitHostPort(v)
	_ = host
	_ = port
	_ = err
	if err != nil {

		host = v
		port = moxierun.Lit("")
	}
	host, err = idna.ToASCII(host)
	if err != nil {

		return moxierun.Lit(""), err
	}
	if int32(len(port)) == 0 {
		return []byte(host), nil
	}
	return []byte(net.JoinHostPort(host, port)), nil
}

var isTokenTableTbl []bool

var validHostByteTbl []bool

func init() {
	isTokenTableTbl = []bool{'!': true, '#': true, '$': true, '%': true, '&': true, '\'': true, '*': true, '+': true, '-': true, '.': true, '0': true, '1': true, '2': true, '3': true, '4': true, '5': true, '6': true, '7': true, '8': true, '9': true, 'A': true, 'B': true, 'C': true, 'D': true, 'E': true, 'F': true, 'G': true, 'H': true, 'I': true, 'J': true, 'K': true, 'L': true, 'M': true, 'N': true, 'O': true, 'P': true, 'Q': true, 'R': true, 'S': true, 'T': true, 'U': true, 'W': true, 'V': true, 'X': true, 'Y': true, 'Z': true, '^': true, '_': true, '`': true, 'a': true, 'b': true, 'c': true, 'd': true, 'e': true, 'f': true, 'g': true, 'h': true, 'i': true, 'j': true, 'k': true, 'l': true, 'm': true, 'n': true, 'o': true, 'p': true, 'q': true, 'r': true, 's': true, 't': true, 'u': true, 'v': true, 'w': true, 'x': true, 'y': true, 'z': true, '|': true, '~': true}
	validHostByteTbl = []bool{'0': true, '1': true, '2': true, '3': true, '4': true, '5': true, '6': true, '7': true, '8': true, '9': true, 'a': true, 'b': true, 'c': true, 'd': true, 'e': true, 'f': true, 'g': true, 'h': true, 'i': true, 'j': true, 'k': true, 'l': true, 'm': true, 'n': true, 'o': true, 'p': true, 'q': true, 'r': true, 's': true, 't': true, 'u': true, 'v': true, 'w': true, 'x': true, 'y': true, 'z': true, 'A': true, 'B': true, 'C': true, 'D': true, 'E': true, 'F': true, 'G': true, 'H': true, 'I': true, 'J': true, 'K': true, 'L': true, 'M': true, 'N': true, 'O': true, 'P': true, 'Q': true, 'R': true, 'S': true, 'T': true, 'U': true, 'V': true, 'W': true, 'X': true, 'Y': true, 'Z': true, '!': true, '$': true, '%': true, '&': true, '(': true, ')': true, '*': true, '+': true, ',': true, '-': true, '.': true, ':': true, ';': true, '=': true, '[': true, '\'': true, ']': true, '_': true, '~': true}

}

func _isTokenTable() (r []bool) { return isTokenTableTbl }

func _validHostByte() (r []bool) { return validHostByteTbl }
