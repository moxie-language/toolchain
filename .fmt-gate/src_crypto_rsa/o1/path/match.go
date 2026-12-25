package path

import (
	"moxieout/errors"
	"moxieout/internal/bytealg"
	"moxieout/moxierun"
	"moxieout/unicode/utf8"
)

var ErrBadPattern error

func Match(pattern []byte, name []byte) (matched bool, err error) {

	var ppos, npos int32
	_ = ppos
	_ = npos
Pattern:
	for ppos < int32(len(pattern)) {
		var star bool
		_ = star
		var cstart, cend int32
		_ = cstart
		_ = cend
		star, cstart, cend, ppos = scanChunk(pattern, ppos)
		if star && cend == cstart {

			return bytealg.IndexByteFrom(name, npos, '/') < 0, nil
		}

		tpos, ok, merr := matchChunk(pattern, cstart, cend, name, npos)
		_ = tpos
		_ = ok
		_ = merr

		if ok && (tpos == int32(len(name)) || ppos < int32(len(pattern))) {
			npos = tpos
			continue
		}
		if merr != nil {
			return false, merr
		}
		if star {

			for i := npos; i < int32(len(name)) && name[i] != '/'; i++ {
				tt, okk, err2 := matchChunk(pattern, cstart, cend, name, i+1)
				_ = tt
				_ = okk
				_ = err2
				if okk {

					if ppos == int32(len(pattern)) && tt < int32(len(name)) {
						continue
					}
					npos = tt
					continue Pattern
				}
				if err2 != nil {
					return false, err2
				}
			}
		}

		for ppos < int32(len(pattern)) {
			var vstart, vend int32
			_ = vstart
			_ = vend
			_, vstart, vend, ppos = scanChunk(pattern, ppos)
			if _, _, cerr := matchChunk(pattern, vstart, vend, nil, 0); cerr != nil {
				return false, cerr
			}
		}
		return false, nil
	}
	return npos == int32(len(name)), nil
}

func scanChunk(pattern []byte, pos int32) (star bool, cstart int32, cend int32, rest int32) {
	for pos < int32(len(pattern)) && pattern[pos] == '*' {
		pos++
		star = true
	}
	inrange := false
	_ = inrange
	var i int32
	_ = i
	cstart = pos
Scan:
	for i = pos; i < int32(len(pattern)); i++ {
		switch pattern[i] {
		case '\\':

			if i+1 < int32(len(pattern)) {
				i++
			}
		case '[':
			inrange = true
		case ']':
			inrange = false
		case '*':
			if !inrange {
				break Scan
			}
		}
	}
	return star, cstart, i, i
}

func matchChunk(pattern []byte, pstart int32, pend int32, s []byte, spos int32) (rest int32, ok bool, err error) {

	failed := false
	_ = failed
	cp, sp := pstart, spos
	_ = cp
	_ = sp
	for cp < pend {
		if !failed && sp == int32(len(s)) {
			failed = true
		}
		switch pattern[cp] {
		case '[':

			var r rune
			if !failed {
				var n int32
				_ = n
				r, n = utf8.DecodeRuneInStringAt(s, sp)
				sp += n
			}
			cp++

			negated := false
			if cp < pend && pattern[cp] == '^' {
				negated = true
				cp++
			}

			match := false
			var nrange int32 = 0
			for {
				if cp < pend && pattern[cp] == ']' && nrange > 0 {
					cp++
					break
				}
				var lo, hi rune
				_ = lo
				_ = hi
				if lo, cp, err = getEsc(pattern, cp, pend); err != nil {
					return 0, false, err
				}
				hi = lo
				if pattern[cp] == '-' {
					if hi, cp, err = getEsc(pattern, cp+1, pend); err != nil {
						return 0, false, err
					}
				}
				if lo <= r && r <= hi {
					match = true
				}
				nrange++
			}
			if match == negated {
				failed = true
			}
		case '?':
			if !failed {
				if s[sp] == '/' {
					failed = true
				}
				_, n := utf8.DecodeRuneInStringAt(s, sp)
				_ = n
				sp += n
			}
			cp++
		case '\\':
			cp++
			if cp == pend {
				return 0, false, ErrBadPattern
			}
			if !failed {
				if pattern[cp] != s[sp] {
					failed = true
				}
				sp++
			}
			cp++
		default:
			if !failed {
				if pattern[cp] != s[sp] {
					failed = true
				}
				sp++
			}
			cp++
		}
	}
	if failed {
		return 0, false, nil
	}
	return sp, true, nil
}

func getEsc(pattern []byte, pos int32, end int32) (r rune, npos int32, err error) {
	if pos == end || pattern[pos] == '-' || pattern[pos] == ']' {
		err = ErrBadPattern
		return r, npos, err
	}
	if pattern[pos] == '\\' {
		pos++
		if pos == end {
			err = ErrBadPattern
			return r, npos, err
		}
	}
	r, n := utf8.DecodeRuneInStringAt(pattern, pos)
	_ = r
	_ = n
	if r == utf8.RuneError && n == 1 {
		err = ErrBadPattern
	}
	npos = pos + n
	if npos == end {
		err = ErrBadPattern
	}
	return r, npos, err
}

func init() { ErrBadPattern = errors.New(moxierun.Lit("syntax error in pattern")) }
