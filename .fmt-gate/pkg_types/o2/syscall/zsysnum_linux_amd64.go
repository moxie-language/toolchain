package syscall

var SYS_READ uintptr = 0

var SYS_WRITE uintptr = 1

var SYS_CLOSE uintptr = 3

var SYS_FSTAT uintptr = 5

var SYS_LSEEK uintptr = 8

var SYS_MMAP uintptr = 9

var SYS_MPROTECT uintptr = 10

var SYS_MUNMAP uintptr = 11

var SYS_IOCTL uintptr = 16

var SYS_PREAD64 uintptr = 17

var SYS_PWRITE64 uintptr = 18

var SYS_WRITEV uintptr = 20

var SYS_SELECT uintptr = 23

var SYS_MADVISE uintptr = 28

var SYS_DUP uintptr = 32

var SYS_DUP2 uintptr = 33

var SYS_PAUSE uintptr = 34

var SYS_NANOSLEEP uintptr = 35

var SYS_GETPID uintptr = 39

var SYS_SENDFILE uintptr = 40

var SYS_SOCKET uintptr = 41

var SYS_CONNECT uintptr = 42

var SYS_SENDTO uintptr = 44

var SYS_RECVFROM uintptr = 45

var SYS_SENDMSG uintptr = 46

var SYS_RECVMSG uintptr = 47

var SYS_SHUTDOWN uintptr = 48

var SYS_BIND uintptr = 49

var SYS_LISTEN uintptr = 50

var SYS_GETSOCKNAME uintptr = 51

var SYS_GETPEERNAME uintptr = 52

var SYS_SOCKETPAIR uintptr = 53

var SYS_SETSOCKOPT uintptr = 54

var SYS_GETSOCKOPT uintptr = 55

var SYS_CLONE uintptr = 56

var SYS_EXECVE uintptr = 59

var SYS_EXIT uintptr = 60

var SYS_WAIT4 uintptr = 61

var SYS_KILL uintptr = 62

var SYS_UNAME uintptr = 63

var SYS_FCNTL uintptr = 72

var SYS_FLOCK uintptr = 73

var SYS_FSYNC uintptr = 74

var SYS_FDATASYNC uintptr = 75

var SYS_TRUNCATE uintptr = 76

var SYS_FTRUNCATE uintptr = 77

var SYS_GETCWD uintptr = 79

var SYS_CHDIR uintptr = 80

var SYS_FCHDIR uintptr = 81

var SYS_FCHMOD uintptr = 91

var SYS_FCHOWN uintptr = 93

var SYS_UMASK uintptr = 95

var SYS_GETTIMEOFDAY uintptr = 96

var SYS_GETRUSAGE uintptr = 98

var SYS_SYSINFO uintptr = 99

var SYS_TIMES uintptr = 100

var SYS_PTRACE uintptr = 101

var SYS_GETUID uintptr = 102

var SYS_SYSLOG uintptr = 103

var SYS_GETGID uintptr = 104

var SYS_SETUID uintptr = 105

var SYS_SETGID uintptr = 106

var SYS_GETEUID uintptr = 107

var SYS_GETEGID uintptr = 108

var SYS_SETPGID uintptr = 109

var SYS_GETPPID uintptr = 110

var SYS_SETSID uintptr = 112

var SYS_SETREUID uintptr = 113

var SYS_SETREGID uintptr = 114

var SYS_GETGROUPS uintptr = 115

var SYS_SETGROUPS uintptr = 116

var SYS_SETRESUID uintptr = 117

var SYS_SETRESGID uintptr = 119

var SYS_GETPGID uintptr = 121

var SYS_SETFSUID uintptr = 122

var SYS_SETFSGID uintptr = 123

var SYS_CAPGET uintptr = 125

var SYS_CAPSET uintptr = 126

var SYS_UTIME uintptr = 132

var SYS_USTAT uintptr = 136

var SYS_STATFS uintptr = 137

var SYS_FSTATFS uintptr = 138

var SYS_GETPRIORITY uintptr = 140

var SYS_SETPRIORITY uintptr = 141

var SYS_MLOCK uintptr = 149

var SYS_MUNLOCK uintptr = 150

var SYS_MLOCKALL uintptr = 151

var SYS_MUNLOCKALL uintptr = 152

var SYS_PIVOT_ROOT uintptr = 155

var SYS_PRCTL uintptr = 157

var SYS_ADJTIMEX uintptr = 159

var SYS_CHROOT uintptr = 161

var SYS_SYNC uintptr = 162

var SYS_ACCT uintptr = 163

var SYS_SETTIMEOFDAY uintptr = 164

var SYS_MOUNT uintptr = 165

var SYS_UMOUNT2 uintptr = 166

var SYS_REBOOT uintptr = 169

var SYS_SETHOSTNAME uintptr = 170

var SYS_SETDOMAINNAME uintptr = 171

var SYS_IOPL uintptr = 172

var SYS_IOPERM uintptr = 173

var SYS_GETTID uintptr = 186

var SYS_SETXATTR uintptr = 188

var SYS_GETXATTR uintptr = 191

var SYS_LISTXATTR uintptr = 194

var SYS_REMOVEXATTR uintptr = 197

var SYS_GETDENTS64 uintptr = 217

var SYS_EXIT_GROUP uintptr = 231

var SYS_EPOLL_WAIT uintptr = 232

var SYS_EPOLL_CTL uintptr = 233

var SYS_TGKILL uintptr = 234

var SYS_UTIMES uintptr = 235

var SYS_WAITID uintptr = 247

var SYS_INOTIFY_INIT uintptr = 253

var SYS_INOTIFY_ADD_WATCH uintptr = 254

var SYS_INOTIFY_RM_WATCH uintptr = 255

var SYS_OPENAT uintptr = 257

var SYS_MKDIRAT uintptr = 258

var SYS_MKNODAT uintptr = 259

var SYS_FCHOWNAT uintptr = 260

var SYS_FUTIMESAT uintptr = 261

var SYS_NEWFSTATAT uintptr = 262

var SYS_UNLINKAT uintptr = 263

var SYS_RENAMEAT uintptr = 264

var SYS_LINKAT uintptr = 265

var SYS_SYMLINKAT uintptr = 266

var SYS_READLINKAT uintptr = 267

var SYS_FCHMODAT uintptr = 268

var SYS_FACCESSAT uintptr = 269

var SYS_PSELECT6 uintptr = 270

var SYS_PPOLL uintptr = 271

var SYS_UNSHARE uintptr = 272

var SYS_SPLICE uintptr = 275

var SYS_TEE uintptr = 276

var SYS_SYNC_FILE_RANGE uintptr = 277

var SYS_UTIMENSAT uintptr = 280

var SYS_EPOLL_PWAIT uintptr = 281

var SYS_FALLOCATE uintptr = 285

var SYS_ACCEPT4 uintptr = 288

var SYS_EPOLL_CREATE1 uintptr = 291

var SYS_DUP3 uintptr = 292

var SYS_PIPE2 uintptr = 293

var SYS_INOTIFY_INIT1 uintptr = 294

var SYS_PRLIMIT64 uintptr = 302
