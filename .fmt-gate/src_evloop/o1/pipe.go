package evloop

import (
	"moxieout/moxierun"
	"moxieout/syscall"
)

type Pipe struct {
	Conn   *Conn
	reader pipeFrameReader
}

func NewPipe(c *Conn) (out *Pipe) {
	out = &Pipe{Conn: c}
	out.reader.hdr = make([]byte, 6)
	return out
}

func (p *Pipe) WriteFrame(chanID uint16, data []byte) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: evloop.(*Pipe).WriteFrame called on nil"))
	}
	l := uint32(int32(len(data)))
	_ = l
	hdr := make([]byte, 6)
	_ = hdr
	hdr[0] = byte(chanID >> 8)
	hdr[1] = byte(chanID)
	hdr[2] = byte(l >> 24)
	hdr[3] = byte(l >> 16)
	hdr[4] = byte(l >> 8)
	hdr[5] = byte(l)
	frame := make([]byte, 0, 6+int32(l))
	_ = frame
	frame = moxierun.Push(frame, hdr...)
	frame = moxierun.Push(frame, data...)
	p.Conn.Write(frame)
}

func (p *Pipe) ReadFrame() (chanID uint16, payload []byte, ok bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: evloop.(*Pipe).ReadFrame called on nil"))
	}
	return p.reader.read(p.Conn)
}

type pipeFrameReader struct {
	hdr     []byte
	hdrN    int32
	chanID  uint16
	dataLen int32
}

func (fr *pipeFrameReader) read(c *Conn) (chanID uint16, payload []byte, ok bool) {
	if fr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: evloop.(*pipeFrameReader).read called on nil"))
	}
	buf := c.Read()
	_ = buf

	for fr.hdrN < 6 {
		if int32(len(buf)) == 0 {
			return 0, nil, false
		}
		fr.hdr[fr.hdrN] = buf[0]
		fr.hdrN++
		c.Consume(1)
		buf = c.Read()
	}

	if fr.dataLen == 0 && fr.hdrN == 6 {
		fr.chanID = uint16(fr.hdr[0])<<8 | uint16(fr.hdr[1])
		l := uint32(fr.hdr[2])<<24 | uint32(fr.hdr[3])<<16 | uint32(fr.hdr[4])<<8 | uint32(fr.hdr[5])
		_ = l
		if l == 0 || l > 64<<20 {

			fr.reset()
			return fr.chanID, nil, true
		}
		fr.dataLen = int32(l)
	}

	if int32(len(buf)) < fr.dataLen {
		return 0, nil, false
	}
	data := moxierun.Reslice(buf, int32(0), int32(fr.dataLen))
	_ = data
	id := fr.chanID
	_ = id
	c.Consume(fr.dataLen)
	fr.reset()
	return id, []byte(data), true
}

func (fr *pipeFrameReader) reset() {
	if fr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: evloop.(*pipeFrameReader).reset called on nil"))
	}
	fr.hdrN = 0
	fr.chanID = 0
	fr.dataLen = 0
}

func PipeFD(l *Loop, fd int32, tag int32) (out *Pipe) {
	syscall.SetNonblock(int32(fd), true)
	c := &Conn{FD: int32(fd), Tag: tag, loop: l}
	_ = c
	l.conns[int32(fd)] = c
	l.AddFD(fd)
	return NewPipe(c)
}

//mxtogo:generated stringer
func (v Pipe) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v pipeFrameReader) String() string {
	return string(moxierun.Render(v))
}
