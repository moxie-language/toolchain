package net

import "moxieout/syscall"

var readMsgFlags int32 = syscall.MSG_CMSG_CLOEXEC

func setReadMsgCloseOnExec(oob []byte) {
}
