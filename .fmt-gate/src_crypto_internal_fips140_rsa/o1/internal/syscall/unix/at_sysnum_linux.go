package unix

import "moxieout/syscall"

var unlinkatTrap uintptr = syscall.SYS_UNLINKAT

var openatTrap uintptr = syscall.SYS_OPENAT

var readlinkatTrap uintptr = syscall.SYS_READLINKAT

var mkdiratTrap uintptr = syscall.SYS_MKDIRAT

var fchmodatTrap uintptr = syscall.SYS_FCHMODAT

var fchownatTrap uintptr = syscall.SYS_FCHOWNAT

var linkatTrap uintptr = syscall.SYS_LINKAT

var symlinkatTrap uintptr = syscall.SYS_SYMLINKAT

var AT_EACCESS int32 = 0x200

var AT_FDCWD int32 = -0x64

var AT_REMOVEDIR int32 = 0x200

var AT_SYMLINK_NOFOLLOW int32 = 0x100

var UTIME_OMIT int32 = 0x3ffffffe
