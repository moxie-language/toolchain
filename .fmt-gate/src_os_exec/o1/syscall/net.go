package syscall

type RawConnAction interface {
	RawAction(fd uintptr) bool
}

type RawConnControlAction interface {
	RawControlAction(fd uintptr)
}

type RawConn interface {
	Control(f RawConnControlAction) error
	Read(f RawConnAction) error
	Write(f RawConnAction) error
}

type Conn interface {
	SyscallConn() (RawConn, error)
}
