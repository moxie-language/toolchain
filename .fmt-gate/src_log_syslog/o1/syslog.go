package syslog

import (
	"moxieout/bytes"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/log"
	"moxieout/moxierun"
	"moxieout/net"
	"moxieout/os"
	"moxieout/time"
)

type Priority int32

var severityMask int32 = 0x07

var facilityMask int32 = 0xf8

const (
	LOG_EMERG   Priority = 0
	LOG_ALERT            = Priority(1)
	LOG_CRIT             = Priority(2)
	LOG_ERR              = Priority(3)
	LOG_WARNING          = Priority(4)
	LOG_NOTICE           = Priority(5)
	LOG_INFO             = Priority(6)
	LOG_DEBUG            = Priority(7)
)

const (
	LOG_KERN     Priority = 0 << 3
	LOG_USER              = Priority(1 << 3)
	LOG_MAIL              = Priority(2 << 3)
	LOG_DAEMON            = Priority(3 << 3)
	LOG_AUTH              = Priority(4 << 3)
	LOG_SYSLOG            = Priority(5 << 3)
	LOG_LPR               = Priority(6 << 3)
	LOG_NEWS              = Priority(7 << 3)
	LOG_UUCP              = Priority(8 << 3)
	LOG_CRON              = Priority(9 << 3)
	LOG_AUTHPRIV          = Priority(10 << 3)
	LOG_FTP               = Priority(11 << 3)
	_                     = Priority(12 << 3)
	_                     = Priority(13 << 3)
	_                     = Priority(14 << 3)
	_                     = Priority(15 << 3)
	LOG_LOCAL0            = Priority(16 << 3)
	LOG_LOCAL1            = Priority(17 << 3)
	LOG_LOCAL2            = Priority(18 << 3)
	LOG_LOCAL3            = Priority(19 << 3)
	LOG_LOCAL4            = Priority(20 << 3)
	LOG_LOCAL5            = Priority(21 << 3)
	LOG_LOCAL6            = Priority(22 << 3)
	LOG_LOCAL7            = Priority(23 << 3)
)

type Writer struct {
	priority Priority
	tag      []byte
	hostname []byte
	network  []byte
	raddr    []byte
	conn     serverConn
}

type serverConn interface {
	writeString(p Priority, hostname []byte, tag []byte, s []byte, nl []byte) error
	close() error
}

type netConn struct {
	local bool
	conn  net.Conn
}

func New(priority Priority, tag []byte) (rwriter *Writer, rerr error) {
	return Dial(moxierun.Lit(""), moxierun.Lit(""), priority, tag)
}

func Dial(network []byte, raddr []byte, priority Priority, tag []byte) (rwriter *Writer, rerr error) {
	if priority < 0 || priority > LOG_LOCAL7|LOG_DEBUG {
		return nil, errors.New(moxierun.Lit("log/syslog: invalid priority"))
	}
	if int32(len(tag)) == 0 {
		tag = []byte(os.Args[0])
	}
	hostname, _ := os.Hostname()
	_ = hostname
	w := &Writer{priority: priority, tag: tag, hostname: []byte(hostname), network: network, raddr: raddr}
	_ = w
	err := w.connect()
	_ = err
	if err != nil {
		return nil, err
	}
	return w, nil
}

func (w *Writer) connect() (err error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syslog.(*Writer).connect called on nil"))
	}
	if w.conn != nil {

		w.conn.close()
		w.conn = nil
	}
	if int32(len(w.network)) == 0 {
		w.conn, err = unixSyslog()
		if int32(len(w.hostname)) == 0 {
			w.hostname = moxierun.Lit("localhost")
		}
	} else {
		var c net.Conn
		_ = c
		c, err = net.Dial(w.network, w.raddr)
		if err == nil {
			w.conn = &netConn{conn: c, local: moxierun.BytesEqual(w.network, moxierun.Lit("unixgram")) || moxierun.BytesEqual(w.network, moxierun.Lit("unix"))}
			if int32(len(w.hostname)) == 0 {
				w.hostname = []byte(c.LocalAddr().String())
			}
		}
	}
	return
}

func (w *Writer) Write(b []byte) (rn int32, rerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syslog.(*Writer).Write called on nil"))
	}
	return w.writeAndRetry(w.priority, []byte(b))
}

func (w *Writer) Close() (rerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syslog.(*Writer).Close called on nil"))
	}
	if w.conn != nil {
		err := w.conn.close()
		_ = err
		w.conn = nil
		return err
	}
	return nil
}

func (w *Writer) Emerg(m []byte) (rerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syslog.(*Writer).Emerg called on nil"))
	}
	_, err := w.writeAndRetry(LOG_EMERG, m)
	_ = err
	return err
}

func (w *Writer) Alert(m []byte) (rerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syslog.(*Writer).Alert called on nil"))
	}
	_, err := w.writeAndRetry(LOG_ALERT, m)
	_ = err
	return err
}

func (w *Writer) Crit(m []byte) (rerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syslog.(*Writer).Crit called on nil"))
	}
	_, err := w.writeAndRetry(LOG_CRIT, m)
	_ = err
	return err
}

func (w *Writer) Err(m []byte) (rerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syslog.(*Writer).Err called on nil"))
	}
	_, err := w.writeAndRetry(LOG_ERR, m)
	_ = err
	return err
}

func (w *Writer) Warning(m []byte) (rerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syslog.(*Writer).Warning called on nil"))
	}
	_, err := w.writeAndRetry(LOG_WARNING, m)
	_ = err
	return err
}

func (w *Writer) Notice(m []byte) (rerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syslog.(*Writer).Notice called on nil"))
	}
	_, err := w.writeAndRetry(LOG_NOTICE, m)
	_ = err
	return err
}

func (w *Writer) Info(m []byte) (rerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syslog.(*Writer).Info called on nil"))
	}
	_, err := w.writeAndRetry(LOG_INFO, m)
	_ = err
	return err
}

func (w *Writer) Debug(m []byte) (rerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syslog.(*Writer).Debug called on nil"))
	}
	_, err := w.writeAndRetry(LOG_DEBUG, m)
	_ = err
	return err
}

func (w *Writer) writeAndRetry(p Priority, s []byte) (rn int32, rerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syslog.(*Writer).writeAndRetry called on nil"))
	}
	pr := (w.priority & Priority(facilityMask)) | (p & Priority(severityMask))
	_ = pr
	if w.conn != nil {
		if n, err := w.write(pr, s); err == nil {
			return n, nil
		}
	}
	if err := w.connect(); err != nil {
		return 0, err
	}
	return w.write(pr, s)
}

func (w *Writer) write(p Priority, msg []byte) (rn int32, rerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syslog.(*Writer).write called on nil"))
	}

	nl := moxierun.Lit("")
	_ = nl
	if !bytes.HasSuffix(msg, moxierun.Lit("\n")) {
		nl = moxierun.Lit("\n")
	}
	err := w.conn.writeString(p, w.hostname, w.tag, msg, nl)
	_ = err
	if err != nil {
		return 0, err
	}

	return int32(len(msg)), nil
}

func (n *netConn) writeString(p Priority, hostname []byte, tag []byte, msg []byte, nl []byte) (rerr error) {
	if n == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syslog.(*netConn).writeString called on nil"))
	}
	var stamp []byte
	_ = stamp
	if n.local {

		stamp = func() []byte {
			__moxie_recv := time.Now()
			_ = __moxie_recv
			return __moxie_recv.Format(time.Stamp)
		}()
		_, rerr = fmt.Fprintf(n.conn, moxierun.Lit("<%d>%s %s[%d]: %s%s"), p, stamp, tag, os.Getpid(), msg, nl)
		return rerr
	}
	stamp = func() []byte {
		__moxie_recv := time.Now()
		_ = __moxie_recv
		return __moxie_recv.Format(time.RFC3339)
	}()
	_, rerr = fmt.Fprintf(n.conn, moxierun.Lit("<%d>%s %s %s[%d]: %s%s"), p, stamp, hostname, tag, os.Getpid(), msg, nl)
	return rerr
}

func (n *netConn) close() (rerr error) {
	if n == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syslog.(*netConn).close called on nil"))
	}
	return n.conn.Close()
}

func NewLogger(p Priority, logFlag int32) (rlogger *log.Logger, rerr error) {
	s, err := New(p, moxierun.Lit(""))
	_ = s
	_ = err
	if err != nil {
		return nil, err
	}
	return log.New(s, moxierun.Lit(""), logFlag), nil
}

//mxtogo:generated stringer
func (v Writer) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v netConn) String() string {
	return string(moxierun.Render(v))
}
