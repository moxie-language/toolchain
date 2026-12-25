package os

import (
	"moxieout/io/fs"
	"moxieout/moxierun"
)

type readdirMode int32

const (
	readdirName     readdirMode = 0
	readdirDirEntry             = readdirMode(1)
	readdirFileInfo             = readdirMode(2)
)

func (f *File) Readdir(n int32) (rfileInfo []FileInfo, rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*File).Readdir called on nil"))
	}
	if f == nil {
		return nil, ErrInvalid
	}
	_, _, infos, err := f.readdir(n, readdirFileInfo)
	_ = infos
	_ = err
	if infos == nil {

		infos = []FileInfo{}
	}
	return moxierun.Clone(infos), err
}

func (f *File) Readdirnames(n int32) (names [][]byte, err error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*File).Readdirnames called on nil"))
	}
	if f == nil {
		return nil, ErrInvalid
	}
	names, _, _, err = f.readdir(n, readdirName)
	if names == nil {

		names = [][]byte{}
	}
	return moxierun.Clone(names), err
}

type DirEntry = fs.DirEntry

func (f *File) ReadDir(n int32) (rdirEntry []DirEntry, rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*File).ReadDir called on nil"))
	}
	if f == nil {
		return nil, ErrInvalid
	}
	_, dirents, _, err := f.readdir(n, readdirDirEntry)
	_ = dirents
	_ = err
	if dirents == nil {

		dirents = []DirEntry{}
	}
	return moxierun.Clone(dirents), err
}

func ReadDir(name []byte) (rdirEntry []DirEntry, rerr error) {
	f, err := Open(name)
	_ = f
	_ = err
	if err != nil {
		return nil, err
	}
	defer f.Close()
	dirs, err := f.ReadDir(-1)
	_ = dirs
	_ = err

	for i := int32(1); i < int32(len(dirs)); i++ {
		for j := int32(i); j > 0 && moxierun.BytesLess([]byte(dirs[j].Name()), []byte(dirs[j-1].Name())); j-- {
			dirs[j], dirs[j-1] = dirs[j-1], dirs[j]
		}
	}
	return moxierun.Clone(dirs), err
}
