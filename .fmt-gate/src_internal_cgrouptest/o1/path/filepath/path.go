package filepath

import (
	"moxieout/errors"
	"moxieout/internal/bytealg"
	"moxieout/internal/filepathlite"
	"moxieout/io/fs"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
	"moxieout/os"
)

var Separator = os.PathSeparator

var ListSeparator = os.PathListSeparator

func Clean(path []byte) (out []byte) { return []byte(filepathlite.Clean(path)) }

func IsLocal(path []byte) (ok bool) { return filepathlite.IsLocal(path) }

func Localize(path []byte) (out []byte, lerr error) {
	return filepathlite.Localize(path)
}

func ToSlash(path []byte) (out []byte) { return []byte(filepathlite.ToSlash(path)) }

func FromSlash(path []byte) (out []byte) { return []byte(filepathlite.FromSlash(path)) }

func SplitList(path []byte) (out [][]byte) { return splitList(path) }

func Split(path []byte) (dir []byte, file []byte) {
	return filepathlite.Split(path)
}

func Join(elem ...[]byte) (out []byte) { return []byte(join(elem)) }

func Ext(path []byte) (out []byte) { return []byte(filepathlite.Ext(path)) }

func EvalSymlinks(path []byte) (out []byte, eerr error) {
	return evalSymlinks(path)
}

func IsAbs(path []byte) (ok bool) { return filepathlite.IsAbs(path) }

func Abs(path []byte) (out []byte, aerr error) { return abs(path) }

func unixAbs(path []byte) (out []byte, uerr error) {
	if IsAbs(path) {
		return []byte(Clean(path)), nil
	}
	wd, err := os.Getwd()
	_ = wd
	_ = err
	if err != nil {
		return moxierun.Lit(""), err
	}
	return []byte(Join(wd, path)), nil
}

func Rel(basepath []byte, targpath []byte) (out []byte, rerr error) {
	baseVol := VolumeName(basepath)
	_ = baseVol
	targVol := VolumeName(targpath)
	_ = targVol
	base := Clean(basepath)
	_ = base
	targ := Clean(targpath)
	_ = targ
	if sameWord(targ, base) {
		return moxierun.Lit("."), nil
	}
	base = moxierun.Reslice(base, int32(int32(len(baseVol))), int32(len(base)))
	targ = moxierun.Reslice(targ, int32(int32(len(targVol))), int32(len(targ)))
	if moxierun.BytesEqual(base, moxierun.Lit(".")) {
		base = moxierun.Lit("")
	} else if int32(len(base)) == 0 && filepathlite.VolumeNameLen(baseVol) > 2 {

		base = []byte{byte(Separator)}
	}

	baseSlashed := int32(len(base)) > 0 && base[0] == Separator
	_ = baseSlashed
	targSlashed := int32(len(targ)) > 0 && targ[0] == Separator
	_ = targSlashed
	if baseSlashed != targSlashed || !sameWord(baseVol, targVol) {
		return moxierun.Lit(""), errors.New(moxierun.ConcatN([][]byte{moxierun.Lit("Rel: can't make "), []byte(targpath), moxierun.Lit(" relative to "), []byte(basepath)}))
	}
	var bl int32 = int32(len(base))
	_ = bl
	var tl int32 = int32(len(targ))
	_ = tl
	var b0, bi, t0, ti int32
	_ = b0
	_ = bi
	_ = t0
	_ = ti
	for {
		for bi < bl && base[bi] != Separator {
			bi++
		}
		for ti < tl && targ[ti] != Separator {
			ti++
		}
		if !sameWord(moxierun.Reslice(targ, int32(t0), int32(ti)), moxierun.Reslice(base, int32(b0), int32(bi))) {
			break
		}
		if bi < bl {
			bi++
		}
		if ti < tl {
			ti++
		}
		b0 = bi
		t0 = ti
	}
	if moxierun.BytesEqual(moxierun.Reslice(base, int32(b0), int32(bi)), moxierun.Lit("..")) {
		return moxierun.Lit(""), errors.New(moxierun.ConcatN([][]byte{moxierun.Lit("Rel: can't make "), []byte(targpath), moxierun.Lit(" relative to "), []byte(basepath)}))
	}
	if b0 != bl {

		seps := bytealg.CountString(moxierun.Reslice(base, int32(b0), int32(bl)), Separator)
		_ = seps
		size := 2 + seps*3
		_ = size
		if tl != t0 {
			size += 1 + tl - t0
		}
		buf := make([]byte, size)
		_ = buf
		var n int32 = int32(copy(buf, moxierun.Lit("..")))
		_ = n
		for i := int32(0); i < seps; i++ {
			buf[n] = Separator
			mxutil.CopyAt(buf, n+1, moxierun.Lit(".."))
			n += 3
		}
		if t0 != tl {
			buf[n] = Separator
			mxutil.CopyAt(buf, n+1, moxierun.Reslice(targ, int32(t0), int32(len(targ))))
		}
		return []byte([]byte(buf)), nil
	}
	return []byte(moxierun.Reslice(targ, int32(t0), int32(len(targ)))), nil
}

var SkipDir error

var SkipAll error

type WalkFunc func(path []byte, info fs.FileInfo, err error) error

func walkDir(path []byte, d fs.DirEntry, walkDirFn fs.WalkDirFunc) (derr error) {
	if werr := walkDirFn(path, d, nil); werr != nil || !d.IsDir() {
		if werr == SkipDir && d.IsDir() {

			werr = nil
		}
		return werr
	}
	dirs, err := os.ReadDir(path)
	_ = dirs
	_ = err
	if err != nil {

		err = walkDirFn(path, d, err)
		if err != nil {
			if err == SkipDir && d.IsDir() {
				err = nil
			}
			return err
		}
	}
	for _, d1 := range dirs {
		_ = d1
		path1 := Join(path, d1.Name())
		_ = path1
		if werr := walkDir(path1, d1, walkDirFn); werr != nil {
			if werr == SkipDir {
				break
			}
			return werr
		}
	}
	return nil
}

func walk(path []byte, info fs.FileInfo, walkFn WalkFunc) (out error) {
	if !info.IsDir() {
		return walkFn(path, info, nil)
	}
	names, err := readDirNames(path)
	_ = names
	_ = err
	err1 := walkFn(path, info, err)
	_ = err1

	if err != nil || err1 != nil {

		return err1
	}
	for _, name := range names {
		_ = name
		filename := Join(path, name)
		_ = filename
		fileInfo, lerr := os.Lstat(filename)
		_ = fileInfo
		_ = lerr
		if lerr != nil {
			if werr := walkFn(filename, fileInfo, lerr); werr != nil && werr != SkipDir {
				return werr
			}
		} else {
			err = walk(filename, fileInfo, walkFn)
			if err != nil {
				if !fileInfo.IsDir() || err != SkipDir {
					return err
				}
			}
		}
	}
	return nil
}

func WalkDir(root []byte, fn fs.WalkDirFunc) (out error) {
	info, err := os.Lstat(root)
	_ = info
	_ = err
	if err != nil {
		err = fn(root, nil, err)
	} else {
		err = walkDir(root, fs.FileInfoToDirEntry(info), fn)
	}
	if err == SkipDir || err == SkipAll {
		return nil
	}
	return err
}

func Walk(root []byte, fn WalkFunc) (out error) {
	info, err := os.Lstat(root)
	_ = info
	_ = err
	if err != nil {
		err = fn(root, nil, err)
	} else {
		err = walk(root, info, fn)
	}
	if err == SkipDir || err == SkipAll {
		return nil
	}
	return err
}

func readDirNames(dirname []byte) (out [][]byte, rerr error) {
	f, err := os.Open(dirname)
	_ = f
	_ = err
	if err != nil {
		return nil, err
	}
	snames, err := f.Readdirnames(-1)
	_ = snames
	_ = err
	f.Close()
	if err != nil {
		return nil, err
	}
	names := make([][]byte, int32(len(snames)))
	_ = names
	for __moxie_i, s := range snames {
		_ = __moxie_i
		_ = s
		var i int32 = int32(__moxie_i)
		_ = i
		names[i] = []byte(s)
	}
	for i := int32(1); i < int32(len(names)); i++ {
		for j := i; j > 0 && moxierun.BytesLess(names[j], names[j-1]); j-- {
			names[j], names[j-1] = names[j-1], names[j]
		}
	}
	return moxierun.Clone(names), nil
}

func Base(path []byte) (out []byte) { return []byte(filepathlite.Base(path)) }

func Dir(path []byte) (out []byte) { return []byte(filepathlite.Dir(path)) }

func VolumeName(path []byte) (out []byte) {
	return []byte(filepathlite.VolumeName(path))
}

//mxtogo:generated stringer
func (v WalkFunc) String() string {
	return string("func(path string, info fs.FileInfo, err error) error")
}
