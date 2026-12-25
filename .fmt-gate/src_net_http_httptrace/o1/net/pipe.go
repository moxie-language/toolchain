package net

import (
	"moxieout/io"
	"moxieout/moxierun"
	"moxieout/os"
	"moxieout/time"
)

type pipeDeadline struct {
	timer  *time.Timer
	cancel chan struct {
	}
}

func makePipeDeadline() (rpipeDeadline pipeDeadline) {
	return pipeDeadline{cancel: make(chan struct {
	}, 1)}
}

var pipeTimerFire int32 = 0

func (d *pipeDeadline) OnTimer(kind int32) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*pipeDeadline).OnTimer called on nil"))
	}
	close(d.cancel)
}

func (d *pipeDeadline) set(t time.Time) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*pipeDeadline).set called on nil"))
	}
	if d.timer != nil && !d.timer.Stop() {
		<-d.cancel
	}
	d.timer = nil

	closed := isClosedChan(d.cancel)
	_ = closed
	if t.IsZero() {
		if closed {
			d.cancel = make(chan struct {
			}, 1)
		}
		return
	}

	if dur := time.Until(t); dur > 0 {
		if closed {
			d.cancel = make(chan struct {
			}, 1)
		}

		d.timer = time.AfterFuncOwner(dur, d, pipeTimerFire)
		return
	}

	if !closed {
		close(d.cancel)
	}
}

func (d *pipeDeadline) wait() (rstruct chan struct {
}) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*pipeDeadline).wait called on nil"))
	}
	return d.cancel
}

func isClosedChan(c <-chan struct {
}) (rok bool) {
	{
		__moxie_fired := false
		_ = __moxie_fired
		{
			select {
			case <-c:
				return true
				__moxie_fired = true
			default:
			}
			if !__moxie_fired {
				{

					return false
				}
			}
		}
	}
	panic("moxie: unreachable")

}

type pipeAddr struct {
}

func (x pipeAddr) Network() (rb []byte) { return moxierun.Lit("pipe") }

func (x pipeAddr) String() (rs string) { return string(moxierun.Lit("pipe")) }

type pipe struct {
	rdRx      <-chan []byte
	rdTx      chan<- int32
	wrTx      chan<- []byte
	wrRx      <-chan int32
	closeDone bool
	localDone chan struct {
	}
	remoteDone <-chan struct {
	}
	readDeadline  pipeDeadline
	writeDeadline pipeDeadline
}

func Pipe() (rconn Conn, rconn2 Conn) {
	cb1 := make(chan []byte, 1)
	_ = cb1
	cb2 := make(chan []byte, 1)
	_ = cb2
	cn1 := make(chan int32, 1)
	_ = cn1
	cn2 := make(chan int32, 1)
	_ = cn2
	done1 := make(chan struct {
	}, 1)
	_ = done1
	done2 := make(chan struct {
	}, 1)
	_ = done2
	p1 := &pipe{rdRx: cb1, rdTx: cn1, wrTx: cb2, wrRx: cn2, localDone: done1, remoteDone: done2, readDeadline: makePipeDeadline(), writeDeadline: makePipeDeadline()}
	_ = p1
	p2 := &pipe{rdRx: cb2, rdTx: cn2, wrTx: cb1, wrRx: cn1, localDone: done2, remoteDone: done1, readDeadline: makePipeDeadline(), writeDeadline: makePipeDeadline()}
	_ = p2
	return p1, p2
}

func (*pipe) LocalAddr() (raddr Addr) {
	return func() Addr {
		__moxie_iface_tmp := pipeAddr{}
		return &__moxie_iface_tmp
	}()
}

func (*pipe) RemoteAddr() (raddr Addr) {
	return func() Addr {
		__moxie_iface_tmp := pipeAddr{}
		return &__moxie_iface_tmp
	}()
}

func (p *pipe) Read(b []byte) (rn int32, rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*pipe).Read called on nil"))
	}
	n, err := p.read(b)
	_ = n
	_ = err
	if err != nil && err != io.EOF && err != io.ErrClosedPipe {
		err = &OpError{Op: moxierun.Lit("read"), Net: moxierun.Lit("pipe"), Err: err}
	}
	return n, err
}

func (p *pipe) read(b []byte) (n int32, err error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*pipe).read called on nil"))
	}
	switch {
	case isClosedChan(p.localDone):
		return 0, io.ErrClosedPipe
	case isClosedChan(p.remoteDone):
		return 0, io.EOF
	case isClosedChan(p.readDeadline.wait()):
		return 0, os.ErrDeadlineExceeded()
	}
	{
		__moxie_fired := false
		_ = __moxie_fired
		{
			select {
			case bw := <-p.rdRx:
				var nr int32 = int32(copy(b, bw))
				p.rdTx <- nr
				return nr, nil
				__moxie_fired = true
			default:
			}
			if !__moxie_fired {
				{
					select {
					case <-p.localDone:
						return 0, io.ErrClosedPipe
						__moxie_fired = true
					default:
					}
					if !__moxie_fired {
						{
							select {
							case <-p.remoteDone:
								return 0, io.EOF
								__moxie_fired = true
							default:
							}
							if !__moxie_fired {
								{
									select {
									case <-p.readDeadline.wait():
										return 0, os.ErrDeadlineExceeded()
										__moxie_fired = true
									default:
									}
									if !__moxie_fired {
										select {
										case bw := <-p.rdRx:
											var nr int32 = int32(copy(b, bw))
											p.rdTx <- nr
											return nr, nil
										case <-p.localDone:
											return 0, io.ErrClosedPipe
										case <-p.remoteDone:
											return 0, io.EOF
										case <-p.readDeadline.wait():
											return 0, os.ErrDeadlineExceeded()
										}
									}
								}
							}
						}
					}
				}
			}
		}
		panic("unreachable")
	}
	panic("moxie: unreachable")

}

func (p *pipe) Write(b []byte) (rn int32, rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*pipe).Write called on nil"))
	}
	n, err := p.write(b)
	_ = n
	_ = err
	if err != nil && err != io.ErrClosedPipe {
		err = &OpError{Op: moxierun.Lit("write"), Net: moxierun.Lit("pipe"), Err: err}
	}
	return n, err
}

func (p *pipe) write(b []byte) (n int32, err error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*pipe).write called on nil"))
	}
	switch {
	case isClosedChan(p.localDone):
		return 0, io.ErrClosedPipe
	case isClosedChan(p.remoteDone):
		return 0, io.ErrClosedPipe
	case isClosedChan(p.writeDeadline.wait()):
		return 0, os.ErrDeadlineExceeded()
	}
	for once := true; once || int32(len(b)) > 0; once = false {
		{
			__moxie_fired := false
			_ = __moxie_fired
			{
				select {
				case p.wrTx <- moxierun.Clone(b):
					nw := <-p.wrRx
					b = moxierun.Reslice(b, int32(nw), int32(len(b)))
					n += nw
					__moxie_fired = true
				default:
				}
				if !__moxie_fired {
					{
						select {
						case <-p.localDone:
							return n, io.ErrClosedPipe
							__moxie_fired = true
						default:
						}
						if !__moxie_fired {
							{
								select {
								case <-p.remoteDone:
									return n, io.ErrClosedPipe
									__moxie_fired = true
								default:
								}
								if !__moxie_fired {
									{
										select {
										case <-p.writeDeadline.wait():
											return n, os.ErrDeadlineExceeded()
											__moxie_fired = true
										default:
										}
										if !__moxie_fired {
											select {
											case p.wrTx <- moxierun.Clone(b):
												nw := <-p.wrRx
												b = moxierun.Reslice(b, int32(nw), int32(len(b)))
												n += nw
											case <-p.localDone:
												return n, io.ErrClosedPipe
											case <-p.remoteDone:
												return n, io.ErrClosedPipe
											case <-p.writeDeadline.wait():
												return n, os.ErrDeadlineExceeded()
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}

	}
	return n, nil
}

func (p *pipe) SetDeadline(t time.Time) (rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*pipe).SetDeadline called on nil"))
	}
	if isClosedChan(p.localDone) || isClosedChan(p.remoteDone) {
		return io.ErrClosedPipe
	}
	p.readDeadline.set(t)
	p.writeDeadline.set(t)
	return nil
}

func (p *pipe) SetReadDeadline(t time.Time) (rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*pipe).SetReadDeadline called on nil"))
	}
	if isClosedChan(p.localDone) || isClosedChan(p.remoteDone) {
		return io.ErrClosedPipe
	}
	p.readDeadline.set(t)
	return nil
}

func (p *pipe) SetWriteDeadline(t time.Time) (rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*pipe).SetWriteDeadline called on nil"))
	}
	if isClosedChan(p.localDone) || isClosedChan(p.remoteDone) {
		return io.ErrClosedPipe
	}
	p.writeDeadline.set(t)
	return nil
}

func (p *pipe) Close() (rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*pipe).Close called on nil"))
	}
	if !p.closeDone {
		p.closeDone = true
		close(p.localDone)
	}
	return nil
}

//mxtogo:generated stringer
func (v pipeDeadline) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v pipe) String() string {
	return string(moxierun.Render(v))
}
