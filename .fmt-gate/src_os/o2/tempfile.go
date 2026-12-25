package os

import (
	"moxieout/internal/itoa"
	"moxieout/moxierun"
	"moxieout/time"
)

type minrandState struct {
	previousValue uint32
	seeded        bool
}

var minrandHolder *minrandState

func (m *minrandState) ensure() {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*minrandState).ensure called on nil"))
	}
	if m.seeded {
		return
	}
	m.seeded = true
	now := time.Now()
	_ = now
	seed := uint32(Getpid()) ^ uint32(now.Nanosecond()) ^ uint32(now.Unix())
	_ = seed
	m.previousValue = seed | 1
}

func (m *minrandState) next() (rn uint32) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*minrandState).next called on nil"))
	}
	m.ensure()
	m.previousValue *= 48271
	return m.previousValue
}

func minrand() (rn uint32) { return minrandHolder.next() }

func nextRandom() (rs []byte) {

	return []byte(itoa.Uitoa(uint32(minrand() >> 4)))
}

func CreateTemp(dir []byte, pattern []byte) (rfile *File, rerr error) {
	if int32(len(dir)) == 0 {
		dir = []byte(TempDir())
	}
	prefix, suffix, err := prefixAndSuffix(pattern)
	_ = prefix
	_ = suffix
	_ = err
	if err != nil {
		return nil, &PathError{Op: moxierun.Lit("createtemp"), Path: []byte(pattern), Err: err}
	}
	prefix = []byte(joinPath(dir, prefix))
	var try int32 = 0
	_ = try
	for {
		name := moxierun.ConcatN([][]byte{[]byte(prefix), []byte(nextRandom()), []byte(suffix)})
		_ = name
		f, oerr := OpenFile(name, O_RDWR|O_CREATE|O_EXCL, 0600)
		_ = f
		_ = oerr
		if IsExist(oerr) {
			if try++; try < 10000 {
				continue
			}
			return nil, &PathError{Op: moxierun.Lit("createtemp"), Path: moxierun.ConcatN([][]byte{[]byte(dir), []byte(string(PathSeparator)), []byte(prefix), moxierun.Lit("*"), []byte(suffix)}), Err: ErrExist}
		}
		return f, oerr
	}
	panic("moxie: unreachable")
}

var errPatternHasSeparator error

func prefixAndSuffix(pattern []byte) (prefix []byte, suffix []byte, err error) {
	for i := int32(0); i < int32(len(pattern)); i++ {
		if IsPathSeparator(pattern[i]) {
			return moxierun.Lit(""), moxierun.Lit(""), errPatternHasSeparator
		}
	}
	if pos := lastIndex(pattern, '*'); pos != -1 {
		prefix, suffix = pattern[:pos], pattern[pos+1:]
	} else {
		prefix = []byte(pattern)
	}
	return []byte(prefix), []byte(suffix), nil
}

func MkdirTemp(dir []byte, pattern []byte) (rs []byte, rerr error) {
	if int32(len(dir)) == 0 {
		dir = []byte(TempDir())
	}
	prefix, suffix, err := prefixAndSuffix(pattern)
	_ = prefix
	_ = suffix
	_ = err
	if err != nil {
		return moxierun.Lit(""), &PathError{Op: moxierun.Lit("mkdirtemp"), Path: []byte(pattern), Err: err}
	}
	prefix = []byte(joinPath(dir, prefix))
	var try int32 = 0
	_ = try
	for {
		name := moxierun.ConcatN([][]byte{[]byte(prefix), []byte(nextRandom()), []byte(suffix)})
		_ = name
		merr := Mkdir(name, 0700)
		_ = merr
		if merr == nil {
			return []byte(name), nil
		}
		if IsExist(merr) {
			if try++; try < 10000 {
				continue
			}
			return moxierun.Lit(""), &PathError{Op: moxierun.Lit("mkdirtemp"), Path: moxierun.ConcatN([][]byte{[]byte(dir), []byte(string(PathSeparator)), []byte(prefix), moxierun.Lit("*"), []byte(suffix)}), Err: ErrExist}
		}
		if IsNotExist(merr) {
			if _, serr := Stat(dir); IsNotExist(serr) {
				return moxierun.Lit(""), serr
			}
		}
		return moxierun.Lit(""), merr
	}
	panic("moxie: unreachable")
}

func joinPath(dir []byte, name []byte) (rs []byte) {
	if int32(len(dir)) > 0 && IsPathSeparator(dir[int32(len(dir))-1]) {
		return []byte(moxierun.Concat([]byte(dir), []byte(name)))
	}
	return []byte(moxierun.ConcatN([][]byte{[]byte(dir), []byte(string(PathSeparator)), []byte(name)}))
}

func lastIndex(s []byte, sep byte) (rn int32) {
	for i := int32(int32(len(s)) - 1); i >= 0; i-- {
		if s[i] == sep {
			return i
		}
	}
	return -1
}

//mxtogo:generated stringer
func (v minrandState) String() string {
	return string(moxierun.Render(v))
}
