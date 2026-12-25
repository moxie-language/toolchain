package fs

import (
	"moxieout/path"
)

var SkipDir error

var SkipAll error

type WalkDirFunc func(p []byte, d DirEntry, err error) error

func walkDir(fsys FS, name []byte, d DirEntry, walkDirFn WalkDirFunc) (rerr error) {
	if werr := walkDirFn(name, d, nil); werr != nil || !d.IsDir() {
		if werr == SkipDir && d.IsDir() {

			werr = nil
		}
		return werr
	}
	dirs, err := ReadDir(fsys, name)
	_ = dirs
	_ = err
	if err != nil {

		err = walkDirFn(name, d, err)
		if err != nil {
			if err == SkipDir && d.IsDir() {
				err = nil
			}
			return err
		}
	}
	for _, d1 := range dirs {
		_ = d1
		name1 := path.Join(name, d1.Name())
		_ = name1
		if derr := walkDir(fsys, name1, d1, walkDirFn); derr != nil {
			if derr == SkipDir {
				break
			}
			return derr
		}
	}
	return nil
}

func WalkDir(fsys FS, root []byte, fn WalkDirFunc) (rerr error) {
	info, err := Stat(fsys, root)
	_ = info
	_ = err
	if err != nil {
		err = fn(root, nil, err)
	} else {
		err = walkDir(fsys, root, FileInfoToDirEntry(info), fn)
	}
	if err == SkipDir || err == SkipAll {
		return nil
	}
	return err
}

//mxtogo:generated stringer
func (v WalkDirFunc) String() string {
	return string("func(p string, d DirEntry, err error) error")
}
