package fs

import (
	"moxieout/moxierun"
	"moxieout/path"
)

type GlobFS interface {
	FS
	Glob(pattern []byte) ([][]byte, error)
}

func Glob(fsys FS, pattern []byte) (matches [][]byte, err error) {
	return globWithLimit(fsys, pattern, 0)
}

func globWithLimit(fsys FS, pattern []byte, depth int32) (matches [][]byte, err error) {

	var pathSeparatorsLimit int32 = 10000
	_ = pathSeparatorsLimit
	if depth > pathSeparatorsLimit {
		return nil, path.ErrBadPattern
	}
	if gfs, ok := fsys.(GlobFS); ok {
		return gfs.Glob(pattern)
	}

	if _, perr := path.Match(pattern, moxierun.Lit("")); perr != nil {
		return nil, perr
	}
	if !hasMeta(pattern) {
		if _, err = Stat(fsys, pattern); err != nil {
			return nil, nil
		}
		return moxierun.Clone([][]byte{pattern}), nil
	}
	dir, file := path.Split(pattern)
	_ = dir
	_ = file
	dir = cleanGlobPath(dir)
	if !hasMeta(dir) {
		return glob(fsys, dir, file, nil)
	}

	if moxierun.BytesEqual(dir, pattern) {
		return nil, path.ErrBadPattern
	}
	var m [][]byte
	_ = m
	m, err = globWithLimit(fsys, dir, depth+1)
	if err != nil {
		return nil, err
	}
	for _, d := range m {
		_ = d
		matches, err = glob(fsys, d, file, matches)
		if err != nil {
			return matches, err
		}
	}
	return matches, err
}

func cleanGlobPath(p []byte) (out []byte) {
	switch {
	case moxierun.BytesEqual(p, moxierun.Lit("")):
		return moxierun.Lit(".")
	default:
		return []byte(moxierun.Reslice(p, int32(0), int32(int32(len(p))-1)))
	}
	panic("moxie: unreachable")
}

func glob(fs FS, dir []byte, pattern []byte, matches [][]byte) (m [][]byte, e error) {
	m = matches
	infos, err := ReadDir(fs, dir)
	_ = infos
	_ = err
	if err != nil {
		return m, e
	}
	for _, info := range infos {
		_ = info
		n := []byte(info.Name())
		_ = n
		matched, merr := path.Match(pattern, n)
		_ = matched
		_ = merr
		if merr != nil {
			return moxierun.Clone(m), merr
		}
		if matched {
			m = moxierun.Push(m, path.Join(dir, n))
		}
	}
	return m, e
}

func hasMeta(p []byte) (found bool) {
	for i := int32(0); i < int32(len(p)); i++ {
		switch p[i] {
		case '*', '?', '[', '\\':
			return true
		}
	}
	return false
}
