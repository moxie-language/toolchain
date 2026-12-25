package os

import (
	"moxieout/moxierun"
	"moxieout/syscall"
	"moxieout/time"
	"unsafe"
)

type fileStat struct {
	name    []byte
	size    int64
	mode    FileMode
	modTime time.Time
	sys     syscall.Stat_t
}

func (st *fileStat) Size() (rn int64) {
	if st == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*fileStat).Size called on nil"))
	}
	return st.size
}

func (st *fileStat) Mode() (rfileMode FileMode) {
	if st == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*fileStat).Mode called on nil"))
	}
	return st.mode
}

func (st *fileStat) ModTime() (rtime time.Time) {
	if st == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*fileStat).ModTime called on nil"))
	}
	return st.modTime
}

func (st *fileStat) Sys() (rpointer unsafe.Pointer) {
	if st == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*fileStat).Sys called on nil"))
	}
	return unsafe.Pointer(&st.sys)
}

func sameFile(fs1 *fileStat, fs2 *fileStat) (rok bool) {
	return fs1.sys.Dev == fs2.sys.Dev && fs1.sys.Ino == fs2.sys.Ino
}

//mxtogo:generated stringer
func (v fileStat) String() string {
	return string(moxierun.Render(v))
}
