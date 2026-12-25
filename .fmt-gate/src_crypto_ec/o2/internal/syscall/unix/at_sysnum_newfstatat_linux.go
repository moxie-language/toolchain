package unix

import "moxieout/syscall"

var fstatatTrap uintptr = syscall.SYS_NEWFSTATAT
