package mime

var tspecialLo uint64 = 1<<'"' | 1<<'(' | 1<<')' | 1<<',' | 1<<'/' | 1<<':' | 1<<';' | 1<<'<' | 1<<'=' | 1<<'>' | 1<<'?'

var tspecialHi uint64 = 1<<('@'-64) | 1<<('['-64) | 1<<('\\'-64) | 1<<(']'-64)

func isTSpecial(c byte) (rok bool) {
	if c < 64 {
		return (uint64(1)<<c)&tspecialLo != 0
	}
	return (uint64(1)<<(c-64))&tspecialHi != 0
}

var isTokenCharLo uint64 = (1<<(10)-1)<<'0' | 1<<'!' | 1<<'#' | 1<<'$' | 1<<'%' | 1<<'&' | 1<<'\'' | 1<<'*' | 1<<'+' | 1<<'-' | 1<<'.'

var isTokenCharHi uint64 = (1<<(26)-1)<<('a'-64) | (1<<(26)-1)<<('A'-64) | 1<<('^'-64) | 1<<('_'-64) | 1<<('`'-64) | 1<<('|'-64) | 1<<('~'-64)

func isTokenChar(c byte) (rok bool) {

	if c < 64 {
		return isTokenCharLo&(uint64(1)<<c) != 0
	}
	if c < 128 {
		return isTokenCharHi&(uint64(1)<<(c-64)) != 0
	}
	return false
}

func isToken(s []byte) (rok bool) {
	if int32(len(s)) == 0 {
		return false
	}
	for _, c := range []byte(s) {
		_ = c
		if !isTokenChar(c) {
			return false
		}
	}
	return true
}
