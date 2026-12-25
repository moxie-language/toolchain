package os

import (
	"moxieout/errors"
	"moxieout/io/fs"
	"moxieout/moxierun"
	"moxieout/syscall"
	"unsafe"
)

type Signal interface {
	String() string
	Signal()
}

var ErrNotImplementedDir error

var ErrNotImplementedSys error

var ErrNotImplementedFiles error

func Getpid() (rn int32) { return syscall.Getpid() }

func Getppid() (rn int32) { return syscall.Getppid() }

type ProcAttr struct {
	Dir   []byte
	Env   [][]byte
	Files []*File
	Sys   *syscall.SysProcAttr
}

var ErrProcessDone error

type ProcessState struct {
	status syscall.WaitStatus
	pid    int32
}

func (p *ProcessState) String() (rs string) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*ProcessState).String called on nil"))
	}
	if p == nil {
		return string(moxierun.Lit("process not started"))
	}
	if p.status.Exited() {
		code := p.status.ExitStatus()
		_ = code
		if code == 0 {
			return string(moxierun.Lit("exit status 0"))
		}
		return string(moxierun.Concat(moxierun.Lit("exit status "), []byte(moxierun.Text(code))))
	}
	if p.status.Signaled() {
		return string(moxierun.Concat(moxierun.Lit("signal "), []byte(func() string {
			__moxie_recv := p.status.Signal()
			_ = __moxie_recv
			return __moxie_recv.String()
		}())))
	}
	return string(moxierun.Lit("process state unknown"))
}

func (p *ProcessState) Success() (rok bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*ProcessState).Success called on nil"))
	}
	return p.status.Exited() && p.status.ExitStatus() == 0
}

func (p *ProcessState) Sys() (rpointer unsafe.Pointer) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*ProcessState).Sys called on nil"))
	}
	return unsafe.Pointer(&p.status)
}

func (p *ProcessState) Exited() (rok bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*ProcessState).Exited called on nil"))
	}
	return p.status.Exited()
}

func (p *ProcessState) ExitCode() (rn int32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*ProcessState).ExitCode called on nil"))
	}
	if !p.status.Exited() {
		return -1
	}
	return p.status.ExitStatus()
}

func (p *ProcessState) Pid() (rn int32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*ProcessState).Pid called on nil"))
	}
	return p.pid
}

type Process struct {
	Pid int32
}

func StartProcess(name []byte, argv [][]byte, attr *ProcAttr) (rprocess *Process, rerr error) {
	return startProcess(name, argv, attr)
}

func (p *Process) Wait() (rprocessState *ProcessState, rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*Process).Wait called on nil"))
	}
	if p.Pid == -1 {
		return nil, func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	pid := p.Pid
	_ = pid
	var st syscall.WaitStatus
	_ = st
	for {
		_, werr := syscall.Wait4(pid, &st, 0, nil)
		_ = werr
		if werr == syscall.EINTR {

			continue
		}
		if werr != nil {
			return nil, werr
		}
		break
	}
	p.Pid = -1
	return &ProcessState{status: st, pid: pid}, nil
}

func (p *Process) Kill() (rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*Process).Kill called on nil"))
	}
	return syscall.Kill(p.Pid, syscall.SIGKILL)
}

func (p *Process) Signal(sig Signal) (rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*Process).Signal called on nil"))
	}
	s, ok := moxierun.AssertOK[syscall.Signal](sig)
	_ = s
	_ = ok
	if !ok {
		return func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	return syscall.Kill(p.Pid, s)
}

func Ignore(sig ...Signal) {

	return
}

func (p *Process) Release() (rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*Process).Release called on nil"))
	}
	return p.release()
}

func FindProcess(pid int32) (rprocess *Process, rerr error) {
	return findProcess(pid)
}

func init() {
	mountsHolder = &mountTable{}
	minrandHolder = &minrandState{}
	ErrInvalid = fs.ErrInvalid
	ErrPermission = fs.ErrPermission
	ErrExist = fs.ErrExist
	ErrNotExist = fs.ErrNotExist
	ErrClosed = fs.ErrClosed
	ErrUnsupported = errors.New(moxierun.Lit("operation not supported"))
	ErrNotImplemented = errors.New(moxierun.Lit("operation not implemented"))
	ErrNoDeadline = errors.New(moxierun.Lit("file type does not support deadline"))
	ErrNotImplementedDir = errors.New(moxierun.Lit("directory setting not implemented"))
	ErrNotImplementedSys = errors.New(moxierun.Lit("sys setting not implemented"))
	ErrNotImplementedFiles = errors.New(moxierun.Lit("files setting not implemented"))
	ErrProcessDone = errors.New(moxierun.Lit("os: process already finished"))
	errNegativeOffset = errors.New(moxierun.Lit("negative offset"))
	errWriteAtInAppendMode = errors.New(moxierun.Lit("os: invalid use of WriteAt on file opened with O_APPEND"))
	errPatternHasSeparator = errors.New(moxierun.Lit("pattern contains path separator"))
}

//mxtogo:generated stringer
func (v ProcAttr) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Process) String() string {
	return string(moxierun.Render(v))
}
