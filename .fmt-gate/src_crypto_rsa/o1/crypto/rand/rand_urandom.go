package rand

import (
	"moxieout/io"
	"moxieout/moxierun"
	"moxieout/syscall"
)

func _reader() (r io.Reader) { return &reader{} }

type reader struct {
	fd int32
}

func (r *reader) Read(b []byte) (n int32, err error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*reader).Read called on nil"))
	}
	if int32(len(b)) == 0 {
		return n, err
	}

	if r.fd == 0 {
		fd, oerr := syscall.Open(moxierun.Lit("/dev/urandom"), syscall.O_RDONLY, 0)
		_ = fd
		_ = oerr
		if oerr != nil {
			return 0, oerr
		}
		r.fd = fd
	}

	return syscall.Read(r.fd, b)
}

//mxtogo:generated stringer
func (v reader) String() string {
	return string(moxierun.Render(v))
}
