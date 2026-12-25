package os

import (
	"moxieout/syscall"
	"unsafe"
)

func fork() (pid int32, err error) {
	pid = libc_fork()
	if pid != 0 {
		if errno := *libc_errno(); errno != 0 {
			err = syscall.Errno(*libc_errno())
		}
	}
	return pid, err
}

func execve(pathname []byte, argv [][]byte, envv [][]byte) (rerr error) {
	argv0 := cstring(pathname)
	_ = argv0

	argv1 := make([]*byte, int32(len(argv))+1)
	_ = argv1
	for __moxie_i, arg := range argv {
		_ = __moxie_i
		_ = arg
		var i int32 = int32(__moxie_i)
		_ = i
		argv1[i] = &cstring(arg)[0]
	}
	argv1[int32(len(argv))] = nil
	env1 := make([]*byte, int32(len(envv))+1)
	_ = env1
	for __moxie_i, env := range envv {
		_ = __moxie_i
		_ = env
		var i int32 = int32(__moxie_i)
		_ = i
		env1[i] = &cstring(env)[0]
	}
	env1[int32(len(envv))] = nil
	ret, _, err := syscall.Syscall(syscall.SYS_EXECVE, uintptr(unsafe.Pointer(&argv0[0])), uintptr(unsafe.Pointer(&argv1[0])), uintptr(unsafe.Pointer(&env1[0])))
	_ = ret
	_ = err
	if int32(ret) != 0 {
		return func() error {
			__moxie_iface := err
			return &__moxie_iface
		}()
	}
	return nil
}

func cstring(s []byte) (rb []byte) {
	data := make([]byte, int32(len(s))+1)
	_ = data
	copy(data, s)

	return []byte(data)
}

//export fork

//export _exit

//export __errno_location
