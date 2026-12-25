package syscall

var AT_FDCWD int32 = -0x64

var ENOENT int32 = 0x2

var EPOLLIN uint32 = 0x1

var EPOLLOUT uint32 = 0x4

var EPOLLERR uint32 = 0x8

var EPOLLHUP uint32 = 0x10

var EPOLLRDHUP int32 = 0x2000

var EPOLLET uint32 = 0x80000000

var EPOLL_CLOEXEC int32 = 0x80000

var EPOLL_CTL_ADD int32 = 0x1

var EPOLL_CTL_DEL int32 = 0x2

var EPOLL_CTL_MOD int32 = 0x3

var EFD_CLOEXEC int32 = 0x80000

var O_RDONLY int32 = 0x0

var O_CLOEXEC int32 = 0x80000

var PR_SET_VMA int32 = 0x53564d41

var PR_SET_VMA_ANON_NAME int32 = 0
