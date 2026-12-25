package fs

import (
	"moxieout/errors"
	"moxieout/moxierun"
	"moxieout/path"
)

type SubFS interface {
	FS
	Sub(dir []byte) (FS, error)
}

func Sub(fsys FS, dir []byte) (out FS, rerr error) {
	if !ValidPath(dir) {
		return nil, &PathError{Op: moxierun.Lit("sub"), Path: dir, Err: ErrInvalid}
	}
	if moxierun.BytesEqual(dir, moxierun.Lit(".")) {
		return moxierun.Clone(fsys), nil
	}
	if sfs, ok := fsys.(SubFS); ok {
		return sfs.Sub(dir)
	}
	return &subFS{fsys, dir}, nil
}

type subFS struct {
	fsys FS
	dir  []byte
}

func (f *subFS) fullName(op []byte, name []byte) (out []byte, rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fs.(*subFS).fullName called on nil"))
	}
	if !ValidPath(name) {
		return moxierun.Lit(""), &PathError{Op: op, Path: name, Err: ErrInvalid}
	}
	return []byte(path.Join(f.dir, name)), nil
}

func (f *subFS) shorten(name []byte) (rel []byte, ok bool) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fs.(*subFS).shorten called on nil"))
	}
	if moxierun.BytesEqual(name, f.dir) {
		return moxierun.Lit("."), true
	}
	if int32(len(name)) >= int32(len(f.dir))+2 && name[int32(len(f.dir))] == '/' && moxierun.BytesEqual(moxierun.Reslice(name, int32(0), int32(int32(len(f.dir)))), f.dir) {
		return []byte(moxierun.Reslice(name, int32(int32(len(f.dir))+1), int32(len(name)))), true
	}
	return moxierun.Lit(""), false
}

func (f *subFS) fixErr(err error) (out error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fs.(*subFS).fixErr called on nil"))
	}
	if e, ok := err.(*PathError); ok {
		if short, sok := f.shorten(e.Path); sok {
			e.Path = short
		}
	}
	return err
}

func (f *subFS) Open(name []byte) (out File, rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fs.(*subFS).Open called on nil"))
	}
	full, err := f.fullName(moxierun.Lit("open"), name)
	_ = full
	_ = err
	if err != nil {
		return nil, err
	}
	file, err := f.fsys.Open(full)
	_ = file
	_ = err
	return moxierun.Clone(file), f.fixErr(err)
}

func (f *subFS) ReadDir(name []byte) (out []DirEntry, rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fs.(*subFS).ReadDir called on nil"))
	}
	full, err := f.fullName(moxierun.Lit("read"), name)
	_ = full
	_ = err
	if err != nil {
		return nil, err
	}
	dir, err := ReadDir(f.fsys, full)
	_ = dir
	_ = err
	return moxierun.Clone(dir), f.fixErr(err)
}

func (f *subFS) ReadFile(name []byte) (out []byte, rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fs.(*subFS).ReadFile called on nil"))
	}
	full, err := f.fullName(moxierun.Lit("read"), name)
	_ = full
	_ = err
	if err != nil {
		return nil, err
	}
	data, err := ReadFile(f.fsys, full)
	_ = data
	_ = err
	return []byte(data), f.fixErr(err)
}

func (f *subFS) ReadLink(name []byte) (out []byte, rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fs.(*subFS).ReadLink called on nil"))
	}
	full, err := f.fullName(moxierun.Lit("readlink"), name)
	_ = full
	_ = err
	if err != nil {
		return moxierun.Lit(""), err
	}
	target, err := ReadLink(f.fsys, full)
	_ = target
	_ = err
	if err != nil {
		return moxierun.Lit(""), f.fixErr(err)
	}
	return []byte(target), nil
}

func (f *subFS) Lstat(name []byte) (out FileInfo, rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fs.(*subFS).Lstat called on nil"))
	}
	full, err := f.fullName(moxierun.Lit("lstat"), name)
	_ = full
	_ = err
	if err != nil {
		return nil, err
	}
	info, err := Lstat(f.fsys, full)
	_ = info
	_ = err
	if err != nil {
		return nil, f.fixErr(err)
	}
	return moxierun.Clone(info), nil
}

func (f *subFS) Glob(pattern []byte) (out [][]byte, rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fs.(*subFS).Glob called on nil"))
	}

	if _, perr := path.Match(pattern, moxierun.Lit("")); perr != nil {
		return nil, perr
	}
	if moxierun.BytesEqual(pattern, moxierun.Lit(".")) {
		return moxierun.Clone([][]byte{moxierun.Lit(".")}), nil
	}
	full := moxierun.ConcatN([][]byte{[]byte(f.dir), moxierun.Lit("/"), []byte(pattern)})
	_ = full
	list, err := Glob(f.fsys, full)
	_ = list
	_ = err
	for __moxie_i, name := range list {
		_ = __moxie_i
		_ = name
		var i int32 = int32(__moxie_i)
		_ = i
		short, ok := f.shorten(name)
		_ = short
		_ = ok
		if !ok {
			return nil, errors.New(moxierun.ConcatN([][]byte{moxierun.Lit("invalid result from inner fsys Glob: "), []byte(name), moxierun.Lit(" not in "), []byte(f.dir)}))
		}
		list[i] = short
	}
	return moxierun.Clone(list), f.fixErr(err)
}

func (f *subFS) Sub(dir []byte) (out FS, rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fs.(*subFS).Sub called on nil"))
	}
	if moxierun.BytesEqual(dir, moxierun.Lit(".")) {
		return f, nil
	}
	full, err := f.fullName(moxierun.Lit("sub"), dir)
	_ = full
	_ = err
	if err != nil {
		return nil, err
	}
	return &subFS{f.fsys, full}, nil
}

//mxtogo:generated stringer
func (v subFS) String() string {
	return string(moxierun.Render(v))
}
