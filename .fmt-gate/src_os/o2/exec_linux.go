package os

import (
	"moxieout/errors"
	"moxieout/moxierun"
	"moxieout/syscall"
	"unsafe"
)

var Interrupt Signal

var Kill Signal

var _signalsReady bool

func initSignals() {
	if _signalsReady {
		return
	}
	_signalsReady = true
	Interrupt = func() Signal {
		__moxie_iface_tmp := syscall.SIGINT
		return &__moxie_iface_tmp
	}()
	Kill = func() Signal {
		__moxie_iface_tmp := syscall.SIGKILL
		return &__moxie_iface_tmp
	}()
}

func findProcess(pid int32) (rprocess *Process, rerr error) {
	initSignals()
	return &Process{Pid: pid}, nil
}

func (p *Process) release() (rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: os.(*Process).release called on nil"))
	}

	p.Pid = -1
	return nil
}

func forkExec(argv0 []byte, argv [][]byte, attr *ProcAttr) (pid int32, err error) {
	if argv == nil {
		return 0, errors.New(moxierun.Lit("exec: no argv"))
	}
	if int32(len(argv)) == 0 {
		return 0, errors.New(moxierun.Lit("exec: no argv"))
	}
	if attr == nil {
		attr = &ProcAttr{}
	}
	p, err := fork()
	_ = p
	_ = err
	if err != nil {
		return 0, err
	}
	if p == 0 {

		if int32(len(attr.Dir)) != 0 {
			if cerr := syscall.Chdir([]byte(attr.Dir)); cerr != nil {
				libc_exit(127)
			}
		}

		for i := int32(0); i < int32(len(attr.Files)) && i < 3; i++ {

			srcFD := int32(uintptr(unsafe.Pointer(attr.Files[i])))
			_ = srcFD
			if srcFD == int32(i) {
				continue
			}
			if derr := syscall.Dup2(srcFD, int32(i)); derr != nil {
				libc_exit(127)
			}
		}
		for i := int32(0); i < int32(len(attr.Files)) && i < 3; i++ {
			srcFD := int32(uintptr(unsafe.Pointer(attr.Files[i])))
			_ = srcFD
			if srcFD > 2 {
				syscall.Close(srcFD)
			}
		}
		err = execve(argv0, argv, attr.Env)

		libc_exit(127)

	}

	return int32(p), nil
}

func startProcess(name []byte, argv [][]byte, attr *ProcAttr) (p *Process, err error) {
	initSignals()
	if attr != nil {

		if attr.Sys != nil {
			return nil, ErrNotImplementedSys
		}
	}
	pid, err := forkExec(name, argv, attr)
	_ = pid
	_ = err
	if err != nil {
		return nil, err
	}
	return findProcess(pid)
}
