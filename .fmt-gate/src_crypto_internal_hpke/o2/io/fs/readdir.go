package fs

import (
	"moxieout/errors"
	"moxieout/moxierun"
)

type ReadDirFS interface {
	FS
	ReadDir(name []byte) ([]DirEntry, error)
}

func ReadDir(fsys FS, name []byte) (entries []DirEntry, rerr error) {
	if rfs, rok := fsys.(ReadDirFS); rok {
		return rfs.ReadDir(name)
	}
	file, err := fsys.Open(name)
	_ = file
	_ = err
	if err != nil {
		return nil, err
	}
	defer file.Close()
	dir, ok := file.(ReadDirFile)
	_ = dir
	_ = ok
	if !ok {
		return nil, &PathError{Op: moxierun.Lit("readdir"), Path: name, Err: errors.New(moxierun.Lit("not implemented"))}
	}
	list, err := dir.ReadDir(-1)
	_ = list
	_ = err
	for i := int32(1); i < int32(len(list)); i++ {
		for j := i; j > 0 && nameLess([]byte(list[j].Name()), []byte(list[j-1].Name())); j-- {
			list[j], list[j-1] = list[j-1], list[j]
		}
	}
	return moxierun.Clone(list), err
}

type dirInfo struct {
	fileInfo FileInfo
}

func (di *dirInfo) IsDir() (isDir bool) {
	if di == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fs.(*dirInfo).IsDir called on nil"))
	}
	return di.fileInfo.IsDir()
}

func (di *dirInfo) Type() (modeType FileMode) {
	if di == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fs.(*dirInfo).Type called on nil"))
	}
	fm := di.fileInfo.Mode()
	_ = fm
	return fm.Type()
}

func (di *dirInfo) Info() (info FileInfo, ierr error) {
	if di == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fs.(*dirInfo).Info called on nil"))
	}
	return moxierun.Clone(di.fileInfo), nil
}

func (di *dirInfo) Name() (name []byte) {
	if di == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fs.(*dirInfo).Name called on nil"))
	}
	return []byte(di.fileInfo.Name())
}

func (di *dirInfo) String() (s string) {
	if di == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fs.(*dirInfo).String called on nil"))
	}
	return string(FormatDirEntry(di))
}

func FileInfoToDirEntry(info FileInfo) (rdirEntry DirEntry) {
	if info == nil {
		return nil
	}
	return &dirInfo{fileInfo: info}
}

func nameLess(a []byte, b []byte) (less bool) {
	var n int32 = int32(len(a))
	_ = n
	if int32(len(b)) < n {
		n = int32(len(b))
	}
	for i := int32(0); i < n; i++ {
		if a[i] != b[i] {
			return a[i] < b[i]
		}
	}
	return int32(len(a)) < int32(len(b))
}
