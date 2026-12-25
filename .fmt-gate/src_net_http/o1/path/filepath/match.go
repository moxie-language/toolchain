package filepath

import (
	"moxieout/bytes"
	"moxieout/io/fs"
	"moxieout/moxierun"
	"moxieout/os"
	stdpath "moxieout/path"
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

			return bytes.IndexByteFrom(name, npos, byte(Separator)) < 0, nil
		}

		tpos, ok, cerr := matchChunk(pattern, cstart, cend, name, npos)
		_ = tpos
		_ = ok
		_ = cerr

		if ok && (tpos == int32(len(name)) || ppos < int32(len(pattern))) {
			npos = tpos
			continue
		}
		if cerr != nil {
			return false, cerr
		}
		if star {

			for i := npos; i < int32(len(name)) && name[i] != Separator; i++ {
				nt, nok, nerr := matchChunk(pattern, cstart, cend, name, i+1)
				_ = nt
				_ = nok
				_ = nerr
				if nok {

					if ppos == int32(len(pattern)) && nt < int32(len(name)) {
						continue
					}
					npos = nt
					continue Pattern
				}
				if nerr != nil {
					return false, nerr
				}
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
				if s[sp] == Separator {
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

func Glob(pattern []byte) (matches [][]byte, err error) {
	return globWithLimit(pattern, 0)
}

func globWithLimit(pattern []byte, depth int32) (matches [][]byte, err error) {

	var pathSeparatorsLimit int32 = 10000
	_ = pathSeparatorsLimit
	if depth == pathSeparatorsLimit {
		return nil, ErrBadPattern
	}

	if _, merr := Match(pattern, moxierun.Lit("")); merr != nil {
		return nil, merr
	}
	if !hasMeta(pattern) {
		if _, err = os.Lstat(pattern); err != nil {
			return nil, nil
		}
		return moxierun.Clone([][]byte{pattern}), nil
	}
	dir, file := Split(pattern)
	_ = dir
	_ = file
	var volumeLen int32 = 0
	_ = volumeLen
	dir = cleanGlobPath(dir)
	if !hasMeta(moxierun.Reslice(dir, int32(volumeLen), int32(len(dir)))) {
		return glob(dir, file, nil)
	}

	if moxierun.BytesEqual(dir, pattern) {
		return nil, ErrBadPattern
	}
	var m [][]byte
	_ = m
	m, err = globWithLimit(dir, depth+1)
	if err != nil {
		return matches, err
	}
	for _, d := range m {
		_ = d
		matches, err = glob(d, file, matches)
		if err != nil {
			return matches, err
		}
	}
	return matches, err
}

func cleanGlobPath(path []byte) (out []byte) {
	switch {
	case moxierun.BytesEqual(path, moxierun.Lit("")):
		return moxierun.Lit(".")
	case moxierun.BytesEqual(path,

		[]byte{byte(Separator)}):

		return []byte(path)
	default:
		return []byte(moxierun.Reslice(path, int32(0), int32(int32(len(path))-1)))
	}
	panic("moxie: unreachable")
}

func glob(dir []byte, pattern []byte, matches [][]byte) (m [][]byte, e error) {
	m = matches
	fi, err := os.Stat(dir)
	_ = fi
	_ = err
	if err != nil {
		return m, e
	}
	if !fi.IsDir() {
		return m, e
	}
	d, err := os.Open(dir)
	_ = d
	_ = err
	if err != nil {
		return m, e
	}
	defer d.Close()
	names, _ := d.Readdirnames(-1)
	_ = names
	for i := int32(1); i < int32(len(names)); i++ {
		for j := i; j > 0 && moxierun.BytesLess([]byte(names[j]), []byte(names[j-1])); j-- {
			names[j], names[j-1] = names[j-1], names[j]
		}
	}
	for _, n := range names {
		_ = n
		matched, merr := Match(pattern, n)
		_ = matched
		_ = merr
		if merr != nil {
			return moxierun.Clone(m), merr
		}
		if matched {
			m = moxierun.Push(m, Join(dir, n))
		}
	}
	return m, e
}

func hasMeta(path []byte) (ok bool) { return bytes.ContainsAny(path, moxierun.Lit(`*?[\`)) }

func init() {
	ErrBadPattern = stdpath.ErrBadPattern
	SkipDir = fs.SkipDir
	SkipAll = fs.SkipAll
}
