package fs

import "moxieout/moxierun"

type ReadLinkFS interface {
	FS
	ReadLink(name []byte) ([]byte, error)
	Lstat(name []byte) (FileInfo, error)
}

func ReadLink(fsys FS, name []byte) (target []byte, rerr error) {
	sym, ok := fsys.(ReadLinkFS)
	_ = sym
	_ = ok
	if !ok {
		return moxierun.Lit(""), &PathError{Op: moxierun.Lit("readlink"), Path: name, Err: ErrInvalid}
	}
	return sym.ReadLink(name)
}

func Lstat(fsys FS, name []byte) (info FileInfo, rerr error) {
	sym, ok := fsys.(ReadLinkFS)
	_ = sym
	_ = ok
	if !ok {
		return Stat(fsys, name)
	}
	return sym.Lstat(name)
}
