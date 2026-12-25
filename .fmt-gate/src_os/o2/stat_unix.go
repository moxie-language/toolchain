package os

import "moxieout/moxierun"

func (f *File) Stat() (rfileInfo FileInfo, rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*File).Stat called on nil"))
	}
	var st fileStat
	_ = st
	err := fstatEINTR(int32(moxierun.Assert[unixFileHandle](f.handle)), &st.sys)
	_ = err
	if err != nil {
		return nil, &PathError{Op: moxierun.Lit("fstat"), Path: []byte(f.name), Err: err}
	}
	fillFileStatFromSys(&st, f.name)
	return &st, nil
}

func statNolog(name []byte) (rfileInfo FileInfo, rerr error) {
	var st fileStat
	_ = st
	err := statEINTR(name, &st.sys)
	_ = err
	if err != nil {
		return nil, &PathError{Op: moxierun.Lit("stat"), Path: []byte(name), Err: err}
	}
	fillFileStatFromSys(&st, name)
	return &st, nil
}

func lstatNolog(name []byte) (rfileInfo FileInfo, rerr error) {
	var st fileStat
	_ = st
	err := lstatEINTR(name, &st.sys)
	_ = err
	if err != nil {
		return nil, &PathError{Op: moxierun.Lit("lstat"), Path: []byte(name), Err: err}
	}
	fillFileStatFromSys(&st, name)
	return &st, nil
}
