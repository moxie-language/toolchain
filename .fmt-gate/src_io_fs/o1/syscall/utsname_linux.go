package syscall

import "moxieout/moxierun"

var utsnameSize int32 = 390

var utsnameFieldLen int32 = 65

var utsnameSysname int32 = 0

var utsnameNodename int32 = 65

var utsnameRelease int32 = 130

var utsnameVersion int32 = 195

var utsnameMachine int32 = 260

var utsnameDomain int32 = 325

type Utsname struct {
	raw []byte
}

func NewUtsname() (u Utsname) {
	u.raw = make([]byte, utsnameSize)
	return u
}

func (u *Utsname) Sysname() (s []byte) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syscall.(*Utsname).Sysname called on nil"))
	}
	return []byte(abiWindow(u.raw, utsnameSysname, utsnameFieldLen))
}

func (u *Utsname) Nodename() (s []byte) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syscall.(*Utsname).Nodename called on nil"))
	}
	return []byte(abiWindow(u.raw, utsnameNodename, utsnameFieldLen))
}

func (u *Utsname) Release() (s []byte) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syscall.(*Utsname).Release called on nil"))
	}
	return []byte(abiWindow(u.raw, utsnameRelease, utsnameFieldLen))
}

func (u *Utsname) Version() (s []byte) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syscall.(*Utsname).Version called on nil"))
	}
	return []byte(abiWindow(u.raw, utsnameVersion, utsnameFieldLen))
}

func (u *Utsname) Machine() (s []byte) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syscall.(*Utsname).Machine called on nil"))
	}
	return []byte(abiWindow(u.raw, utsnameMachine, utsnameFieldLen))
}

func (u *Utsname) Domainname() (s []byte) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syscall.(*Utsname).Domainname called on nil"))
	}
	return []byte(abiWindow(u.raw, utsnameDomain, utsnameFieldLen))
}

func (u *Utsname) SysnameText() (s []byte) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syscall.(*Utsname).SysnameText called on nil"))
	}
	return []byte(abiCString(u.Sysname()))
}

func (u *Utsname) NodenameText() (s []byte) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syscall.(*Utsname).NodenameText called on nil"))
	}
	return []byte(abiCString(u.Nodename()))
}

func (u *Utsname) ReleaseText() (s []byte) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syscall.(*Utsname).ReleaseText called on nil"))
	}
	return []byte(abiCString(u.Release()))
}

func (u *Utsname) VersionText() (s []byte) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syscall.(*Utsname).VersionText called on nil"))
	}
	return []byte(abiCString(u.Version()))
}

func (u *Utsname) MachineText() (s []byte) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syscall.(*Utsname).MachineText called on nil"))
	}
	return []byte(abiCString(u.Machine()))
}

func (u *Utsname) DomainnameText() (s []byte) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syscall.(*Utsname).DomainnameText called on nil"))
	}
	return []byte(abiCString(u.Domainname()))
}

func Uname(u *Utsname) (err error) {
	if int32(len(u.raw)) != utsnameSize {
		u.raw = make([]byte, utsnameSize)
	}
	_, _, e1 := RawSyscall(SYS_UNAME, uintptr(abiBufferOf(u.raw)), 0, 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}
//mxtogo:generated stringer
func (v Utsname) String() string {
	return string(moxierun.Render(v))
}
