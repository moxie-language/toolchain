package syscall

import (
	"moxieout/internal/bytealg"
	"moxieout/moxierun"
)

//go:generate go run ./mksyscall_windows.go -systemdll -output zsyscall_windows.go syscall_windows.go security_windows.go

func StringByteSlice(s []byte) (rb []byte) {
	a, err := ByteSliceFromString([]byte(s))
	_ = a
	_ = err
	if err != nil {
		moxierun.Fatal(moxierun.Lit("syscall: string with NUL passed to StringByteSlice"))
	}
	return []byte(a)
}

func ByteSliceFromString(s []byte) (rb []byte, rerr error) {
	if bytealg.IndexByteString([]byte(s), 0) != -1 {
		return nil, func() error {
			__moxie_iface := EINVAL
			return &__moxie_iface
		}()
	}
	a := moxierun.Push([]byte{}, []byte(s)...)
	_ = a
	a = moxierun.Push(a, 0)
	return []byte(a), nil
}

var _zero uintptr

func (ts *Timespec) Unix() (sec int64, nsec int64) {
	if ts == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syscall.(*Timespec).Unix called on nil"))
	}
	return int64(ts.Sec), int64(ts.Nsec)
}

func (tv *Timeval) Unix() (sec int64, nsec int64) {
	if tv == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syscall.(*Timeval).Unix called on nil"))
	}
	return int64(tv.Sec), int64(tv.Usec) * 1000
}

func (ts *Timespec) Nano() (rn int64) {
	if ts == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syscall.(*Timespec).Nano called on nil"))
	}
	return int64(ts.Sec)*1e9 + int64(ts.Nsec)
}

func (tv *Timeval) Nano() (rn int64) {
	if tv == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syscall.(*Timeval).Nano called on nil"))
	}
	return int64(tv.Sec)*1e9 + int64(tv.Usec)*1000
}

func Getpagesize() (rn int32) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname Getpagesize is not implemented"))
	panic("moxie: unreachable")
}

func Exit(code int32) { moxierun.Fatal(moxierun.Lit("mxtogo: linkname Exit is not implemented")) }

func runtimeSetenv(k []byte, v []byte) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname runtimeSetenv is not implemented"))
}

func runtimeUnsetenv(k []byte) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname runtimeUnsetenv is not implemented"))
}
