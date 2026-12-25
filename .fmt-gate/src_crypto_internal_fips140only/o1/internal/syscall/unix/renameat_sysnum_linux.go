package unix

import "moxieout/syscall"

var renameatTrap uintptr = syscall.SYS_RENAMEAT
