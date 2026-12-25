package io

import "moxieout/moxierun"

type onceError struct {
	err error
}

func (a *onceError) Store(err error) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: io.(*onceError).Store called on nil"))
	}
	if a.err != nil {
		return
	}
	a.err = err
}

func (a *onceError) Load() (out error) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: io.(*onceError).Load called on nil"))
	}
	return a.err
}

var ErrClosedPipe error

type pipe struct {
	wrCh      chan []byte
	rdCh      chan int32
	closeDone bool
	done      chan struct {
	}
	rerr onceError
	werr onceError
}

func (p *pipe) read(b []byte) (n int32, err error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: io.(*pipe).read called on nil"))
	}
	{
		__moxie_fired := false
		_ = __moxie_fired
		{
			select {
			case <-p.done:
				return 0, p.readCloseError()
				__moxie_fired = true
			default:
			}
			if !__moxie_fired {
				{
				}
			}
		}
	}
	{
		__moxie_fired := false
		_ = __moxie_fired
		{
			select {
			case bw := <-p.wrCh:
				var nr int32 = int32(copy(b, bw))
				p.rdCh <- nr
				return nr, nil
				__moxie_fired = true
			default:
			}
			if !__moxie_fired {
				{
					select {
					case <-p.done:
						return 0, p.readCloseError()
						__moxie_fired = true
					default:
					}
					if !__moxie_fired {
						select {
						case bw := <-p.wrCh:
							var nr int32 = int32(copy(b, bw))
							p.rdCh <- nr
							return nr, nil
						case <-p.done:
							return 0, p.readCloseError()
						}
					}
				}
			}
		}
		panic("unreachable")
	}
	panic("moxie: unreachable")

}

func (p *pipe) closeRead(err error) (out error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: io.(*pipe).closeRead called on nil"))
	}
	if err == nil {
		err = ErrClosedPipe
	}
	p.rerr.Store(err)
	if !p.closeDone {
		p.closeDone = true
		close(p.done)
	}
	return nil
}

func (p *pipe) write(b []byte) (n int32, err error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: io.(*pipe).write called on nil"))
	}
	{
		__moxie_fired := false
		_ = __moxie_fired
		{
			select {
			case <-p.done:
				return 0, p.writeCloseError()
				__moxie_fired = true
			default:
			}
			if !__moxie_fired {
				{
				}
			}
		}
	}

	for once := true; once || int32(len(b)) > 0; once = false {
		{
			__moxie_fired := false
			_ = __moxie_fired
			{
				select {
				case p.wrCh <- moxierun.Clone(b):
					nw := <-p.rdCh
					b = moxierun.Reslice(b, int32(nw), int32(len(b)))
					n += nw
					__moxie_fired = true
				default:
				}
				if !__moxie_fired {
					{
						select {
						case <-p.done:
							return n, p.writeCloseError()
							__moxie_fired = true
						default:
						}
						if !__moxie_fired {
							select {
							case p.wrCh <- moxierun.Clone(b):
								nw := <-p.rdCh
								b = moxierun.Reslice(b, int32(nw), int32(len(b)))
								n += nw
							case <-p.done:
								return n, p.writeCloseError()
							}
						}
					}
				}
			}
		}

	}
	return n, nil
}

func (p *pipe) closeWrite(err error) (out error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: io.(*pipe).closeWrite called on nil"))
	}
	if err == nil {
		err = EOF
	}
	p.werr.Store(err)
	if !p.closeDone {
		p.closeDone = true
		close(p.done)
	}
	return nil
}

func (p *pipe) readCloseError() (out error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: io.(*pipe).readCloseError called on nil"))
	}
	rerr := p.rerr.Load()
	_ = rerr
	if werr := p.werr.Load(); rerr == nil && werr != nil {
		return werr
	}
	return ErrClosedPipe
}

func (p *pipe) writeCloseError() (out error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: io.(*pipe).writeCloseError called on nil"))
	}
	werr := p.werr.Load()
	_ = werr
	if rerr := p.rerr.Load(); werr == nil && rerr != nil {
		return rerr
	}
	return ErrClosedPipe
}

type PipeReader struct {
	pipe
}

func (r *PipeReader) Read(data []byte) (n int32, err error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: io.(*PipeReader).Read called on nil"))
	}
	return r.pipe.read(data)
}

func (r *PipeReader) Close() (err error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: io.(*PipeReader).Close called on nil"))
	}
	return r.CloseWithError(nil)
}

func (r *PipeReader) CloseWithError(err error) (out error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: io.(*PipeReader).CloseWithError called on nil"))
	}
	return r.pipe.closeRead(err)
}

type PipeWriter struct {
	r PipeReader
}

func (w *PipeWriter) Write(data []byte) (n int32, err error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: io.(*PipeWriter).Write called on nil"))
	}
	return w.r.pipe.write(data)
}

func (w *PipeWriter) Close() (err error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: io.(*PipeWriter).Close called on nil"))
	}
	return w.CloseWithError(nil)
}

func (w *PipeWriter) CloseWithError(err error) (out error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: io.(*PipeWriter).CloseWithError called on nil"))
	}
	return w.r.pipe.closeWrite(err)
}

func Pipe() (rd *PipeReader, wr *PipeWriter) {
	pw := &PipeWriter{r: PipeReader{pipe: pipe{wrCh: make(chan []byte, 1), rdCh: make(chan int32, 1), done: make(chan struct {
	}, 1)}}}
	_ = pw
	return &pw.r, pw
}
//mxtogo:generated stringer
func (v onceError) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v pipe) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v PipeReader) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v PipeWriter) String() string {
	return string(moxierun.Render(v))
}
