package evloop

import (
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
	"moxieout/syscall"
)

var DefaultWBufLimit int32 = 4 << 20

type Conn struct {
	FD        int32
	Tag       int32
	State     int32
	WBufLimit int32
	wbufClose bool
	rbuf      []byte
	rpos      int32
	wbuf      []byte
	loop      *Loop
}

func (c *Conn) Read() (out []byte) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: evloop.(*Conn).Read called on nil"))
	}
	return []byte(moxierun.Reslice(c.rbuf, int32(c.rpos), int32(len(c.rbuf))))
}

func (c *Conn) Consume(n int32) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: evloop.(*Conn).Consume called on nil"))
	}
	var avail int32 = int32(len(c.rbuf)) - c.rpos
	_ = avail
	if n > avail {
		moxierun.Fatal(moxierun.Lit("evloop: Consume past end of read buffer"))
	}
	c.rpos += n

	if c.rpos > int32(len(c.rbuf))/2 {
		mxutil.CopyFrom(c.rbuf, c.rbuf, c.rpos)
		c.rbuf = moxierun.Resize(c.rbuf, int32(len(c.rbuf))-c.rpos)
		c.rpos = 0
	}
}

func (c *Conn) Write(data []byte) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: evloop.(*Conn).Write called on nil"))
	}
	if int32(len(data)) == 0 {
		return
	}
	if c.wbufClose {
		return
	}
	if moxierun.BytesEqual(c.wbuf, nil) {

		n, err := syscall.Write(c.FD, data)
		_ = n
		_ = err
		if n > 0 {
			data = moxierun.Reslice(data, int32(n), int32(len(data)))
		}
		if int32(len(data)) == 0 {
			return
		}
		if err != nil && err != syscall.EAGAIN {
			c.loop.closeConn(c)
			return
		}

		c.wbuf = make([]byte, int32(len(data)))
		copy(c.wbuf, data)
		c.loop.modWrite(c.FD)
		return
	}

	c.wbuf = moxierun.Push(c.wbuf, data...)
	limit := c.WBufLimit
	_ = limit
	if limit == 0 {
		limit = DefaultWBufLimit
	}
	if int32(len(c.wbuf)) > limit {
		c.wbufClose = true
	}
}

func (c *Conn) WriteAndClose(data []byte) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: evloop.(*Conn).WriteAndClose called on nil"))
	}
	c.Write(data)
	c.wbufClose = true
	if moxierun.BytesEqual(c.wbuf, nil) {

		c.loop.closeConn(c)
	}
}

func (c *Conn) Close() {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: evloop.(*Conn).Close called on nil"))
	}
	c.loop.closeConn(c)
}

func (c *Conn) WBufLen() (n int32) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: evloop.(*Conn).WBufLen called on nil"))
	}
	return int32(len(c.wbuf))
}

func (c *Conn) drainWrite() {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: evloop.(*Conn).drainWrite called on nil"))
	}

	var n int32
	_ = n
	var err error
	_ = err
	for int32(len(c.wbuf)) > 0 {
		n, err = syscall.Write(c.FD, c.wbuf)
		if n > 0 {
			c.wbuf = moxierun.Reslice(c.wbuf, int32(n), int32(len(c.wbuf)))
		}
		if err == syscall.EAGAIN {
			return
		}
		if err != nil {
			c.loop.closeConn(c)
			return
		}
	}

	c.wbuf = nil
	c.loop.modRead(c.FD)
	if c.wbufClose {
		c.loop.closeConn(c)
	}
}

func (c *Conn) appendRead(buf []byte) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: evloop.(*Conn).appendRead called on nil"))
	}
	c.rbuf = moxierun.Push(c.rbuf, buf...)
}

//mxtogo:generated stringer
func (v Conn) String() string {
	return string(moxierun.Render(v))
}
