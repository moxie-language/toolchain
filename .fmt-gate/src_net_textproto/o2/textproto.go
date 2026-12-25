package textproto

import (
	"moxieout/bufio"
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/moxierun"
)

type Error struct {
	Code int32
	Msg  []byte
}

func (e Error) Error() (rs string) {
	return string(fmt.Sprintf(moxierun.Lit("%03d %s"), e.Code, e.Msg))
}

func (e Error) String() (rs string) { return string(e.Error()) }

type ProtocolError struct {
	Msg []byte
}

func (p ProtocolError) Error() (rs string) { return string(p.Msg) }

func (p ProtocolError) String() (rs string) { return string(p.Error()) }

type Conn struct {
	Reader
	Writer
	Pipeline
	conn io.ReadWriteCloser
}

func NewConn(conn io.ReadWriteCloser) (rconn *Conn) {
	return &Conn{Reader: Reader{R: bufio.NewReader(conn)}, Writer: Writer{W: bufio.NewWriter(conn)}, conn: conn}
}

func (c *Conn) Close() (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: textproto.(*Conn).Close called on nil"))
	}
	return c.conn.Close()
}

func TrimString(s []byte) (rb []byte) {

	ip := int32(0)
	_ = ip
	for ip < int32(len(s)) && isASCIISpace(s[ip]) {
		ip++
	}
	if ip > 0 {
		s = moxierun.Reslice(s, int32(ip), int32(len(s)))
	}
	for int32(len(s)) > 0 && isASCIISpace(s[int32(len(s))-1]) {
		s = moxierun.Resize(s, int32(len(s))-1)
	}
	return []byte(s)
}

func TrimBytes(b []byte) (rb []byte) {
	ip := int32(0)
	_ = ip
	for ip < int32(len(b)) && isASCIISpace(b[ip]) {
		ip++
	}
	if ip > 0 {
		b = moxierun.Reslice(b, int32(ip), int32(len(b)))
	}
	for int32(len(b)) > 0 && isASCIISpace(b[int32(len(b))-1]) {
		b = moxierun.Resize(b, int32(len(b))-1)
	}
	return []byte(b)
}

func isASCIISpace(b byte) (rok bool) {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r'
}

func isASCIILetter(b byte) (rok bool) {
	b |= 0x20
	return 'a' <= b && b <= 'z'
}

//mxtogo:generated stringer
func (v Conn) String() string {
	return string(moxierun.Render(v))
}
