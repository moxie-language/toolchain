package http

import (
	"moxieout/bufio"
	"moxieout/fmt"
	"moxieout/moxierun"
	"moxieout/net"
	"moxieout/time"
)

type ResponseController struct {
	rw ResponseWriter
}

func NewResponseController(rw ResponseWriter) (rresponseController *ResponseController) {
	return &ResponseController{rw}
}

type rwUnwrapper interface {
	Unwrap() ResponseWriter
}

func (c *ResponseController) Flush() (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*ResponseController).Flush called on nil"))
	}
	rw := c.rw
	_ = rw
	for {
		switch t := rw.(type) {

		default:
			_ = t
			return errNotSupported()
		}
	}
	panic("moxie: unreachable")
}

func (c *ResponseController) Hijack() (rconn net.Conn, rreadWriter *bufio.ReadWriter, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*ResponseController).Hijack called on nil"))
	}
	rw := c.rw
	_ = rw
	for {
		switch t := rw.(type) {

		default:
			_ = t
			return nil, nil, errNotSupported()
		}
	}
	panic("moxie: unreachable")
}

func (c *ResponseController) SetReadDeadline(deadline time.Time) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*ResponseController).SetReadDeadline called on nil"))
	}
	rw := c.rw
	_ = rw
	for {
		switch t := rw.(type) {

		default:
			_ = t
			return errNotSupported()
		}
	}
	panic("moxie: unreachable")
}

func (c *ResponseController) SetWriteDeadline(deadline time.Time) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*ResponseController).SetWriteDeadline called on nil"))
	}
	rw := c.rw
	_ = rw
	for {
		switch t := rw.(type) {

		default:
			_ = t
			return errNotSupported()
		}
	}
	panic("moxie: unreachable")
}

func (c *ResponseController) EnableFullDuplex() (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*ResponseController).EnableFullDuplex called on nil"))
	}
	rw := c.rw
	_ = rw
	for {
		switch t := rw.(type) {

		default:
			_ = t
			return errNotSupported()
		}
	}
	panic("moxie: unreachable")
}

func errNotSupported() (rerr error) {
	initRequestOnce()
	return fmt.Errorf(moxierun.Lit("%w"), ErrNotSupported)
}

//mxtogo:generated stringer
func (v ResponseController) String() string {
	return string(moxierun.Render(v))
}
