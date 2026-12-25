package tls

import (
	"moxieout/context"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/moxierun"
)

type QUICEncryptionLevel int32

const (
	QUICEncryptionLevelInitial     = QUICEncryptionLevel(0)
	QUICEncryptionLevelEarly       = QUICEncryptionLevel(1)
	QUICEncryptionLevelHandshake   = QUICEncryptionLevel(2)
	QUICEncryptionLevelApplication = QUICEncryptionLevel(3)
)

func (l QUICEncryptionLevel) String() (rs string) {
	v := l
	_ = v
	switch v {
	case QUICEncryptionLevelInitial:
		return string(moxierun.Lit("Initial"))
	case QUICEncryptionLevelEarly:
		return string(moxierun.Lit("Early"))
	case QUICEncryptionLevelHandshake:
		return string(moxierun.Lit("Handshake"))
	case QUICEncryptionLevelApplication:
		return string(moxierun.Lit("Application"))
	default:
		return string(fmt.Sprintf(moxierun.Lit("QUICEncryptionLevel(%v)"), int32(v)))
	}
	panic("moxie: unreachable")
}

type QUICConn struct {
	conn              *Conn
	sessionTicketSent bool
}

type QUICConfig struct {
	TLSConfig           *Config
	EnableSessionEvents bool
}

type QUICEventKind int32

const (
	QUICNoEvent QUICEventKind = 0

	QUICSetReadSecret  = QUICEventKind(1)
	QUICSetWriteSecret = QUICEventKind(2)

	QUICWriteData = QUICEventKind(3)

	QUICTransportParameters = QUICEventKind(4)

	QUICTransportParametersRequired = QUICEventKind(5)

	QUICRejectedEarlyData = QUICEventKind(6)

	QUICHandshakeDone = QUICEventKind(7)

	QUICResumeSession = QUICEventKind(8)

	QUICStoreSession = QUICEventKind(9)

	QUICErrorEvent = QUICEventKind(10)
)

type QUICEvent struct {
	Kind         QUICEventKind
	Level        QUICEncryptionLevel
	Data         []byte
	Suite        uint16
	SessionState *SessionState
	Err          error
}

type quicState struct {
	events    []QUICEvent
	nextEvent int32
	started   bool
	signalc   chan struct {
	}
	blockedc chan struct {
	}
	ctx                 context.Context
	cancel              context.CancelFunc
	waitingForDrain     bool
	errorReturned       bool
	readbuf             []byte
	transportParams     []byte
	enableSessionEvents bool
}

func QUICClient(config *QUICConfig) (rqUICConn *QUICConn) {
	return newQUICConn(Client(nil, config.TLSConfig), config)
}

func QUICServer(config *QUICConfig) (rqUICConn *QUICConn) {
	return newQUICConn(Server(nil, config.TLSConfig), config)
}

func newQUICConn(conn *Conn, config *QUICConfig) (rqUICConn *QUICConn) {
	conn.quic = &quicState{signalc: make(chan struct {
	}, 1), blockedc: make(chan struct {
	}, 1), enableSessionEvents: config.EnableSessionEvents}

	conn.quic.events = make([]QUICEvent, 0, 8)
	return &QUICConn{conn: conn}
}

func (q *QUICConn) Start(ctx context.Context) (rerr error) {
	if q == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*QUICConn).Start called on nil"))
	}
	if q.conn.quic.started {
		return quicError(errors.New(moxierun.Lit("tls: Start called more than once")))
	}
	q.conn.quic.started = true
	if q.conn.config.MinVersion < VersionTLS13 {
		return quicError(errors.New(moxierun.Lit("tls: Config MinVersion must be at least TLS 1.3")))
	}

	q.conn.HandshakeContext(ctx)
	if _, ok := <-q.conn.quic.blockedc; !ok {
		return q.conn.handshakeErr
	}
	return nil
}

func (q *QUICConn) NextEvent() (rqUICEvent QUICEvent) {
	if q == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*QUICConn).NextEvent called on nil"))
	}
	qs := q.conn.quic
	_ = qs
	if last := qs.nextEvent - 1; last >= 0 && int32(len(qs.events[last].Data)) > 0 {

		qs.events[last].Data[0] = 0
	}
	if qs.nextEvent >= int32(len(qs.events)) && qs.waitingForDrain {
		qs.waitingForDrain = false
		<-qs.signalc
		<-qs.blockedc
	}
	if err := q.conn.handshakeErr; err != nil {
		if qs.errorReturned {
			return QUICEvent{Kind: QUICNoEvent}
		}
		qs.errorReturned = true
		qs.events = nil
		qs.nextEvent = 0
		return QUICEvent{Kind: QUICErrorEvent, Err: q.conn.handshakeErr}
	}
	if qs.nextEvent >= int32(len(qs.events)) {
		qs.events = moxierun.Resize(qs.events, 0)
		qs.nextEvent = 0
		return QUICEvent{Kind: QUICNoEvent}
	}
	e := qs.events[qs.nextEvent]
	_ = e
	qs.events[qs.nextEvent] = QUICEvent{}
	qs.nextEvent++
	return e
}

func (q *QUICConn) Close() (rerr error) {
	if q == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*QUICConn).Close called on nil"))
	}
	if q.conn.quic.ctx == nil {
		return nil
	}
	q.conn.quic.cancel.Cancel()
	<-q.conn.quic.signalc
	for {
		_, ok := <-q.conn.quic.blockedc
		_ = ok
		if !ok {
			break
		}
	}
	return q.conn.handshakeErr
}

func (q *QUICConn) HandleData(level QUICEncryptionLevel, data []byte) (rerr error) {
	if q == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*QUICConn).HandleData called on nil"))
	}
	c := q.conn
	_ = c
	if c.in.level != level {
		return quicError(c.in.setErrorLocked(errors.New(moxierun.Lit("tls: handshake data received at wrong level"))))
	}
	c.quic.readbuf = data
	<-c.quic.signalc
	_, ok := <-c.quic.blockedc
	_ = ok
	if ok {

		return nil
	}

	c.hand.Write(c.quic.readbuf)
	c.quic.readbuf = nil
	var b []byte
	_ = b
	var n int32
	_ = n
	var err error
	_ = err
	for q.conn.hand.Len() >= 4 && q.conn.handshakeErr == nil {
		b = q.conn.hand.Bytes()
		n = int32(b[1])<<16 | int32(b[2])<<8 | int32(b[3])
		if n > maxHandshake {
			q.conn.handshakeErr = fmt.Errorf(moxierun.Lit("tls: handshake message of length %d bytes exceeds maximum of %d bytes"), n, maxHandshake)
			break
		}
		if int32(len(b)) < 4+n {
			return nil
		}
		if err = q.conn.handlePostHandshakeMessage(); err != nil {
			q.conn.handshakeErr = err
		}
	}
	if q.conn.handshakeErr != nil {
		return quicError(q.conn.handshakeErr)
	}
	return nil
}

type QUICSessionTicketOptions struct {
	EarlyData bool
	Extra     [][]byte
}

func (q *QUICConn) SendSessionTicket(opts QUICSessionTicketOptions) (rerr error) {
	if q == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*QUICConn).SendSessionTicket called on nil"))
	}
	c := q.conn
	_ = c
	if c.config.SessionTicketsDisabled {
		return nil
	}
	if !c.isHandshakeComplete {
		return quicError(errors.New(moxierun.Lit("tls: SendSessionTicket called before handshake completed")))
	}
	if c.isClient {
		return quicError(errors.New(moxierun.Lit("tls: SendSessionTicket called on the client")))
	}
	if q.sessionTicketSent {
		return quicError(errors.New(moxierun.Lit("tls: SendSessionTicket called multiple times")))
	}
	q.sessionTicketSent = true
	return quicError(c.sendSessionTicket(opts.EarlyData, opts.Extra))
}

func (q *QUICConn) StoreSession(session *SessionState) (rerr error) {
	if q == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*QUICConn).StoreSession called on nil"))
	}
	c := q.conn
	_ = c
	if !c.isClient {
		return quicError(errors.New(moxierun.Lit("tls: StoreSessionTicket called on the server")))
	}
	cacheKey := c.clientSessionCacheKey()
	_ = cacheKey
	if int32(len(cacheKey)) == 0 {
		return nil
	}
	cs := &ClientSessionState{session: session}
	_ = cs
	c.config.ClientSessionCache.Put(cacheKey, cs)
	return nil
}

func (q *QUICConn) ConnectionState() (rconnectionState ConnectionState) {
	if q == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*QUICConn).ConnectionState called on nil"))
	}
	return q.conn.ConnectionState()
}

func (q *QUICConn) SetTransportParameters(params []byte) {
	if q == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*QUICConn).SetTransportParameters called on nil"))
	}
	if moxierun.BytesEqual(params, nil) {
		params = []byte{}
	}
	q.conn.quic.transportParams = params
	if q.conn.quic.started {
		<-q.conn.quic.signalc
		<-q.conn.quic.blockedc
	}
}

func quicError(err error) (rerr error) {
	if err == nil {
		return nil
	}
	if _, ok2 := err.(*AlertError); ok2 {
		return err
	}
	a, ok1 := moxierun.AssertOK[alert](err)
	_ = a
	_ = ok1
	if !ok1 {
		a = alertInternalError
	}

	ae := AlertError(a)
	_ = ae
	return fmt.Errorf(moxierun.Lit("%w%.0w"), err, &ae)
}

func (c *Conn) quicReadHandshakeBytes(n int32) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).quicReadHandshakeBytes called on nil"))
	}
	for c.hand.Len() < n {
		if err := c.quicWaitForSignal(); err != nil {
			return err
		}
	}
	return nil
}

func (c *Conn) quicSetReadSecret(level QUICEncryptionLevel, suite uint16, secret []byte) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).quicSetReadSecret called on nil"))
	}

	if c.hand.Len() != 0 {
		c.sendAlert(alertUnexpectedMessage)
		return errors.New(moxierun.Lit("tls: handshake buffer not empty before setting read traffic secret"))
	}
	c.quic.events = moxierun.Push(c.quic.events, QUICEvent{Kind: QUICSetReadSecret, Level: level, Suite: suite, Data: secret})
	return nil
}

func (c *Conn) quicSetWriteSecret(level QUICEncryptionLevel, suite uint16, secret []byte) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).quicSetWriteSecret called on nil"))
	}
	c.quic.events = moxierun.Push(c.quic.events, QUICEvent{Kind: QUICSetWriteSecret, Level: level, Suite: suite, Data: secret})
}

func (c *Conn) quicWriteCryptoData(level QUICEncryptionLevel, data []byte) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).quicWriteCryptoData called on nil"))
	}
	var last *QUICEvent
	_ = last
	if int32(len(c.quic.events)) > 0 {
		last = &c.quic.events[int32(len(c.quic.events))-1]
	}
	if last == nil || last.Kind != QUICWriteData || last.Level != level {
		c.quic.events = moxierun.Push(c.quic.events, QUICEvent{Kind: QUICWriteData, Level: level})
		last = &c.quic.events[int32(len(c.quic.events))-1]
	}
	last.Data = moxierun.Push(last.Data, data...)
}

func (c *Conn) quicResumeSession(session *SessionState) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).quicResumeSession called on nil"))
	}
	c.quic.events = moxierun.Push(c.quic.events, QUICEvent{Kind: QUICResumeSession, SessionState: session})
	c.quic.waitingForDrain = true
	for c.quic.waitingForDrain {
		if err := c.quicWaitForSignal(); err != nil {
			return err
		}
	}
	return nil
}

func (c *Conn) quicStoreSession(session *SessionState) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).quicStoreSession called on nil"))
	}
	c.quic.events = moxierun.Push(c.quic.events, QUICEvent{Kind: QUICStoreSession, SessionState: session})
}

func (c *Conn) quicSetTransportParameters(params []byte) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).quicSetTransportParameters called on nil"))
	}
	c.quic.events = moxierun.Push(c.quic.events, QUICEvent{Kind: QUICTransportParameters, Data: params})
}

func (c *Conn) quicGetTransportParameters() (rb []byte, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).quicGetTransportParameters called on nil"))
	}
	if moxierun.BytesEqual(c.quic.transportParams, nil) {
		c.quic.events = moxierun.Push(c.quic.events, QUICEvent{Kind: QUICTransportParametersRequired})
	}
	for moxierun.BytesEqual(c.quic.transportParams, nil) {
		if err := c.quicWaitForSignal(); err != nil {
			return nil, err
		}
	}
	return []byte(c.quic.transportParams), nil
}

func (c *Conn) quicHandshakeComplete() {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).quicHandshakeComplete called on nil"))
	}
	c.quic.events = moxierun.Push(c.quic.events, QUICEvent{Kind: QUICHandshakeDone})
}

func (c *Conn) quicRejectedEarlyData() {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).quicRejectedEarlyData called on nil"))
	}
	c.quic.events = moxierun.Push(c.quic.events, QUICEvent{Kind: QUICRejectedEarlyData})
}

func (c *Conn) quicWaitForSignal() (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).quicWaitForSignal called on nil"))
	}

	c.quic.blockedc <- struct {
	}{}

	c.quic.signalc <- struct {
	}{}
	if c.quic.ctx.Err() != nil {

		return c.sendAlertLocked(alertCloseNotify)
	}
	c.hand.Write(c.quic.readbuf)
	c.quic.readbuf = nil
	return nil
}

//mxtogo:generated stringer
func (v QUICConn) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v QUICConfig) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v QUICEvent) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v quicState) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v QUICSessionTicketOptions) String() string {
	return string(moxierun.Render(v))
}
