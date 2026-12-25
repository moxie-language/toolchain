package evloop

import (
	"moxieout/fmt"
	"moxieout/moxierun"
	"moxieout/syscall"
)

type Handler interface {
	OnAccept(c *Conn) bool
	OnRead(c *Conn)
	OnClose(c *Conn)
	OnFD(fd int32)
	OnTick()
}

type Loop struct {
	epfd     int32
	lnFD     int32
	conns    map[int32]*Conn
	extraFDs map[int32]bool
	handler  Handler
	readBuf  []byte
}

func New(h Handler) (out *Loop) {
	return &Loop{epfd: -1, lnFD: -1, conns: map[int32]*Conn{}, extraFDs: map[int32]bool{}, handler: h, readBuf: make([]byte, 32768)}
}

func (l *Loop) Run(lnFD int32) (rerr error) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: evloop.(*Loop).Run called on nil"))
	}
	epfd, err := syscall.EpollCreate1(syscall.EPOLL_CLOEXEC)
	_ = epfd
	_ = err
	if err != nil {
		return fmt.Errorf(moxierun.Lit("evloop: epoll_create1: %w"), err)
	}
	l.epfd = epfd
	l.lnFD = lnFD

	if listenErr := l.epollAdd(lnFD, uint32(syscall.EPOLLIN)); listenErr != nil {
		return fmt.Errorf(moxierun.Lit("evloop: epoll add listen: %w"), listenErr)
	}
	for _, fd := range moxierun.SortedKeys(l.extraFDs) {
		_ = fd
		if addErr := l.epollAdd(int32(fd), uint32(syscall.EPOLLIN)); addErr != nil {
			return fmt.Errorf(moxierun.Lit("evloop: epoll add fd %d: %w"), fd, addErr)
		}
	}

	events := make([]syscall.EpollEvent, 64)
	_ = events

	var n int32
	_ = n
	var werr error
	_ = werr
	var ev syscall.EpollEvent
	_ = ev
	var efd int32
	_ = efd
	var c *Conn
	_ = c
	for {
		n, werr = syscall.EpollWait(l.epfd, events, 5000)
		if werr != nil {
			if werr == syscall.EINTR {
				return nil
			}
			return fmt.Errorf(moxierun.Lit("evloop: epoll_wait: %w"), werr)
		}
		if n == 0 {
			l.handler.OnTick()
			continue
		}
		for i := int32(0); i < n; i++ {
			ev = events[i]
			efd = int32(ev.Fd)
			if efd == lnFD {
				l.acceptAll()
				continue
			}
			if l.extraFDs[int32(efd)] {
				l.handler.OnFD(int32(efd))
				continue
			}
			c = l.conns[efd]
			if c == nil {
				continue
			}
			if ev.Events&uint32(syscall.EPOLLERR|syscall.EPOLLHUP) != 0 {
				l.closeConn(c)
				continue
			}
			if ev.Events&uint32(syscall.EPOLLOUT) != 0 {
				c.drainWrite()

				if l.conns[efd] != nil && ev.Events&uint32(syscall.EPOLLIN) != 0 {
					l.readConn(c)
				}
				continue
			}
			l.readConn(c)
		}
	}
	panic("moxie: unreachable")
}

func (l *Loop) AddFD(fd int32) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: evloop.(*Loop).AddFD called on nil"))
	}
	syscall.SetNonblock(int32(fd), true)
	l.extraFDs[fd] = true
	if l.epfd >= 0 {
		l.epollAdd(int32(fd), uint32(syscall.EPOLLIN))
	}
}

func (l *Loop) RemoveFD(fd int32) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: evloop.(*Loop).RemoveFD called on nil"))
	}
	delete(l.extraFDs, fd)
	if l.epfd >= 0 {
		syscall.EpollCtl(l.epfd, syscall.EPOLL_CTL_DEL, int32(fd), nil)
	}
}

func (l *Loop) Conn(fd int32) (out *Conn) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: evloop.(*Loop).Conn called on nil"))
	}
	return l.conns[fd]
}

func (l *Loop) acceptAll() {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: evloop.(*Loop).acceptAll called on nil"))
	}
	var nfd int32
	_ = nfd
	var err error
	_ = err
	var c *Conn
	_ = c
	for {
		nfd, _, err = syscall.Accept4(l.lnFD, syscall.SOCK_NONBLOCK|syscall.SOCK_CLOEXEC)
		if err != nil {
			return
		}
		c = &Conn{FD: nfd, loop: l}
		if !l.handler.OnAccept(c) {
			syscall.Close(nfd)
			continue
		}
		if addErr := l.epollAdd(nfd, uint32(syscall.EPOLLIN)); addErr != nil {
			syscall.Close(nfd)
			continue
		}
		l.conns[nfd] = c
	}
}

func (l *Loop) readConn(c *Conn) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: evloop.(*Loop).readConn called on nil"))
	}
	n, err := syscall.Read(c.FD, l.readBuf)
	_ = n
	_ = err
	if n > 0 {
		c.appendRead(moxierun.Reslice(l.readBuf, int32(0), int32(n)))
		l.handler.OnRead(c)
	}
	if err != nil && err != syscall.EAGAIN && err != syscall.EINTR {
		l.closeConn(c)
	}
}

func (l *Loop) closeConn(c *Conn) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: evloop.(*Loop).closeConn called on nil"))
	}
	if l.conns[c.FD] == nil {
		return
	}
	l.handler.OnClose(c)
	syscall.EpollCtl(l.epfd, syscall.EPOLL_CTL_DEL, c.FD, nil)
	syscall.Close(c.FD)
	delete(l.conns, c.FD)
}

func (l *Loop) modWrite(fd int32) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: evloop.(*Loop).modWrite called on nil"))
	}
	ev := syscall.EpollEvent{Events: uint32(syscall.EPOLLIN) | uint32(syscall.EPOLLOUT), Fd: int32(fd)}
	_ = ev
	syscall.EpollCtl(l.epfd, syscall.EPOLL_CTL_MOD, fd, &ev)
}

func (l *Loop) modRead(fd int32) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: evloop.(*Loop).modRead called on nil"))
	}
	ev := syscall.EpollEvent{Events: uint32(syscall.EPOLLIN), Fd: int32(fd)}
	_ = ev
	syscall.EpollCtl(l.epfd, syscall.EPOLL_CTL_MOD, fd, &ev)
}

func (l *Loop) epollAdd(fd int32, events uint32) (aerr error) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: evloop.(*Loop).epollAdd called on nil"))
	}
	ev := syscall.EpollEvent{Events: events, Fd: int32(fd)}
	_ = ev
	return syscall.EpollCtl(l.epfd, syscall.EPOLL_CTL_ADD, fd, &ev)
}

//mxtogo:generated stringer
func (v Loop) String() string {
	return string(moxierun.Render(v))
}
