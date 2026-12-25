package unix

import (
	"moxieout/moxierun"
	"moxieout/syscall"
)

var is64bit int32 = 0

type SiginfoChild struct {
	Signo int32
	siErrnoCode
	Pid    int32
	Uid    uint32
	Status int32
	_      uint64
	_      uint64
	_      uint64
	_      uint64
	_      uint64
	_      uint64
	_      uint64
	_      uint64
	_      uint64
	_      uint64
	_      uint64
	_      uint64
	_      uint64
}

var _CLD_EXITED int32 = 1

var _CLD_KILLED int32 = 2

var _CLD_DUMPED int32 = 3

var _CLD_TRAPPED int32 = 4

var _CLD_STOPPED int32 = 5

var _CLD_CONTINUED int32 = 6

var core int32 = 0x80

var stopped int32 = 0x7f

var continued int32 = 0xffff

func (s *SiginfoChild) WaitStatus() (ws syscall.WaitStatus) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: unix.(*SiginfoChild).WaitStatus called on nil"))
	}
	switch s.Code {
	case _CLD_EXITED:
		ws = syscall.WaitStatus(s.Status << 8)
	case _CLD_DUMPED:
		ws = syscall.WaitStatus(s.Status) | syscall.WaitStatus(core)
	case _CLD_KILLED:
		ws = syscall.WaitStatus(s.Status)
	case _CLD_TRAPPED, _CLD_STOPPED:
		ws = syscall.WaitStatus(s.Status<<8) | syscall.WaitStatus(stopped)
	case _CLD_CONTINUED:
		ws = syscall.WaitStatus(continued)
	}
	return
}

//mxtogo:generated stringer
func (v SiginfoChild) String() string {
	return string(moxierun.Render(v))
}
