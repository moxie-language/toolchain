package os

import (
	"moxieout/moxierun"
	"moxieout/syscall"
)

func Getpagesize() (rn int32) { return syscall.Getpagesize() }

func (st *fileStat) Name() (rs []byte) {
	if st == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*fileStat).Name called on nil"))
	}
	return []byte(st.name)
}

func (st *fileStat) IsDir() (rok bool) {
	if st == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*fileStat).IsDir called on nil"))
	}
	m := st.Mode()
	_ = m
	return m.IsDir()
}

func SameFile(fi1 FileInfo, fi2 FileInfo) (rok bool) {
	fs1, ok1 := fi1.(*fileStat)
	_ = fs1
	_ = ok1
	fs2, ok2 := fi2.(*fileStat)
	_ = fs2
	_ = ok2
	if !ok1 || !ok2 {
		return false
	}
	return sameFile(fs1, fs2)
}
