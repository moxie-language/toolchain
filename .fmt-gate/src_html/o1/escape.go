package html

import (
	"moxieout/bytes"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
	"moxieout/unicode/utf8"
)

func unescapeEntity(b []byte, dst int32, src int32, entity map[string]rune, entity2 map[string]entityPair) (dst1 int32, src1 int32) {
	var attribute = false
	_ = attribute
	var (
		i int32 = int32(1)
		s       = moxierun.Reslice(b, int32(src), int32(len(b)))
	)
	_ = i
	_ = s
	if int32(len(s)) <= 1 {
		b[dst] = b[src]
		return dst + 1, src + 1
	}
	if s[i] == '#' {
		if int32(len(s)) <= 3 {

			b[dst] = b[src]
			return dst + 1, src + 1
		}
		i++
		c := s[i]
		_ = c
		hex := false
		_ = hex
		if c == 'x' || c == 'X' {
			hex = true
			i++
		}
		x := '\x00'
		_ = x
		for i < int32(len(s)) {
			c = s[i]
			i++
			if hex {
				if '0' <= c && c <= '9' {
					x = 16*x + rune(c) - '0'
					continue
				} else if 'a' <= c && c <= 'f' {
					x = 16*x + rune(c) - 'a' + 10
					continue
				} else if 'A' <= c && c <= 'F' {
					x = 16*x + rune(c) - 'A' + 10
					continue
				}
			} else if '0' <= c && c <= '9' {
				x = 10*x + rune(c) - '0'
				continue
			}
			if c != ';' {
				i--
			}
			break
		}
		if i <= 3 {

			b[dst] = b[src]
			return dst + 1, src + 1
		}
		if 0x80 <= x && x <= 0x9F {

			rt := _replacementTable()
			_ = rt
			x = rt[x-0x80]
		} else if x == 0 || (0xD800 <= x && x <= 0xDFFF) || x > 0x10FFFF {

			x = '\uFFFD'
		}
		return dst + utf8.EncodeRuneAt(b, dst, x), src + i
	}

	for i < int32(len(s)) {
		c := s[i]
		_ = c
		i++

		if 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' {
			continue
		}
		if c != ';' {
			i--
		}
		break
	}
	entityName := moxierun.Reslice(s, int32(1), int32(i))
	_ = entityName
	if int32(len(entityName)) == 0 {

	} else if attribute && entityName[int32(len(entityName))-1] != ';' && int32(len(s)) > i && s[i] == '=' {

	} else if xv := entity[string([]byte(entityName))]; xv != 0 {
		return dst + utf8.EncodeRuneAt(b, dst, xv), src + i
	} else if x2 := entity2[string([]byte(entityName))]; x2.R0 != 0 {
		dst1 = dst + utf8.EncodeRuneAt(b, dst, x2.R0)
		return dst1 + utf8.EncodeRuneAt(b, dst1, x2.R1), src + i
	} else if !attribute {
		var maxLen int32 = int32(len(entityName)) - 1
		_ = maxLen
		if maxLen > longestEntityWithoutSemicolon {
			maxLen = longestEntityWithoutSemicolon
		}
		for j := int32(maxLen); j > 1; j-- {
			if xj := entity[string([]byte(moxierun.Reslice(entityName, int32(0), int32(j))))]; xj != 0 {
				return dst + utf8.EncodeRuneAt(b, dst, xj), src + j + 1
			}
		}
	}

	for k := int32(0); k < i; k++ {
		b[dst+k] = b[src+k]
	}
	return dst + i, src + i
}

func EscapeString(s []byte) (out []byte) {
	return []byte(func() []byte {
		__moxie_recv := bytes.NewReplacer(moxierun.Lit(`&`), moxierun.Lit("&amp;"), moxierun.Lit(`'`), moxierun.Lit("&#39;"), moxierun.Lit(`<`), moxierun.Lit("&lt;"), moxierun.Lit(`>`), moxierun.Lit("&gt;"), moxierun.Lit(`"`), moxierun.Lit("&#34;"))
		_ = __moxie_recv
		return __moxie_recv.Replace(s)
	}())

}

func UnescapeString(s []byte) (out []byte) {
	i := bytes.IndexByte(s, '&')
	_ = i
	if i < 0 {
		return []byte(s)
	}
	b := []byte(s)
	_ = b
	entity, entity2 := initEntityMaps()
	_ = entity
	_ = entity2
	dst, src := unescapeEntity(b, i, i, entity, entity2)
	_ = dst
	_ = src
	for int32(len(moxierun.Reslice(s, int32(src), int32(len(s))))) > 0 {
		if s[src] == '&' {
			i = 0
		} else {
			i = bytes.IndexByte(moxierun.Reslice(s, int32(src), int32(len(s))), '&')
		}
		if i < 0 {
			dst += mxutil.CopyAt(b, dst, moxierun.Reslice(s, int32(src), int32(len(s))))
			break
		}
		if i > 0 {
			mxutil.CopyAt(b, dst, moxierun.Reslice(s, int32(src), int32(src+i)))
		}
		dst, src = unescapeEntity(b, dst+i, src+i, entity, entity2)
	}
	return []byte([]byte(moxierun.Reslice(b, int32(0), int32(dst))))
}

var replacementTableTbl []rune

func init() {
	replacementTableTbl = []rune{'\u20AC', '\u0081', '\u201A', '\u0192', '\u201E', '\u2026', '\u2020', '\u2021', '\u02C6', '\u2030', '\u0160', '\u2039', '\u0152', '\u008D', '\u017D', '\u008F', '\u0090', '\u2018', '\u2019', '\u201C', '\u201D', '\u2022', '\u2013', '\u2014', '\u02DC', '\u2122', '\u0161', '\u203A', '\u0153', '\u009D', '\u017E', '\u0178'}

}

func _replacementTable() (r []rune) { return replacementTableTbl }
