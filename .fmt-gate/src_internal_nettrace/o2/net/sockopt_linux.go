package net

import (
	"moxieout/moxierun"
	"moxieout/os"
	"moxieout/syscall"
)

func setDefaultSockopts(s int32, family int32, sotype int32, ipv6only bool) (rerr error) {
	if family == syscall.AF_INET6 && sotype != syscall.SOCK_RAW {

		syscall.SetsockoptInt(s, syscall.IPPROTO_IPV6, syscall.IPV6_V6ONLY, boolint(ipv6only))
	}
	if (sotype == syscall.SOCK_DGRAM || sotype == syscall.SOCK_RAW) && family != syscall.AF_UNIX {

		return os.NewSyscallError(moxierun.Lit("setsockopt"), syscall.SetsockoptInt(s, syscall.SOL_SOCKET, syscall.SO_BROADCAST, 1))
	}
	return nil
}

func setDefaultListenerSockopts(s int32) (rerr error) {

	return os.NewSyscallError(moxierun.Lit("setsockopt"), syscall.SetsockoptInt(s, syscall.SOL_SOCKET, syscall.SO_REUSEADDR, 1))
}

func setDefaultMulticastSockopts(s int32) (rerr error) {

	return os.NewSyscallError(moxierun.Lit("setsockopt"), syscall.SetsockoptInt(s, syscall.SOL_SOCKET, syscall.SO_REUSEADDR, 1))
}
