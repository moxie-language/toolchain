package poll

import (
	"moxieout/moxierun"
	"moxieout/syscall"
)

func accept(s int32) (rfd int32, rsaddr syscall.Sockaddr, rname []byte, rerr error) {
	ns, sa, err := syscall.Accept4(s, syscall.SOCK_NONBLOCK|syscall.SOCK_CLOEXEC)
	_ = ns
	_ = sa
	_ = err
	if err != nil {
		return -1, nil, moxierun.Lit("accept4"), err
	}
	return ns, moxierun.Clone(sa), moxierun.Lit(""), nil
}
