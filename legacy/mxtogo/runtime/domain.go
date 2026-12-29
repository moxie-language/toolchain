package moxierun

// Domain transport: frames carry channel traffic between isolated domains.
// The native backend writes them to a child's stdin and reads its stdout; the
// wasm backend will feed the same frames from MessageChannel ports.

import (
	"encoding/binary"
	"errors"
	"io"
	"reflect"
	"sync"
)

const (
	frameMagic   = 0x4d584348
	frameVersion = 1
	kindData     = 1
	kindClose    = 2
	kindStart    = 3
	kindCredit   = 4
)

type transport interface {
	sendFrame(kind uint16, id uint32, payload *[]byte) error
}

// Chan is the channel type of a domain-isolated build. A local channel uses a
// Go channel; a bound channel writes frames to its transport and receives
// frames through its domain's pump.
type Chan[T any] struct {
	local  chan T
	depth  int32
	id     uint32
	tx     transport
	dec    func(*[]byte) (T, error)
	mu     sync.Mutex
	closed bool
	out    int32
}

// NewChan makes a channel with the Moxie depth (one slot when depth <= 0).
func NewChan[T any](depth int32) *Chan[T] {
	if depth < 1 {
		depth = 1
	}
	return &Chan[T]{local: make(chan T, depth), depth: depth}
}

func (c *Chan[T]) bind(tx transport, id uint32) {
	c.tx = tx
	c.id = id
}

// Send writes one value. A transported channel honours the declared depth: a
// send waits while that many messages are outstanding.
func (c *Chan[T]) Send(v T) {
	if c.tx != nil {
		if creditWindow() {
			for {
				c.mu.Lock()
				room := c.out < c.depth
				if room {
					c.out++
				}
				closed := c.closed
				c.mu.Unlock()
				if closed {
					Fatal("send on closed channel")
				}
				if room {
					break
				}
				Yield()
			}
		}
		b, err := Encode(v)
		if err != nil {
			Fatal(err)
		}
		if err := c.tx.sendFrame(kindData, c.id, &b); err != nil {
			Fatal(err)
		}
		return
	}
	c.local <- cloneOf(v)
}

// TrySend is the non-blocking send a select arm uses.
func (c *Chan[T]) TrySend(v T) bool {
	if c.tx != nil {
		if creditWindow() {
			c.mu.Lock()
			if c.out >= c.depth || c.closed {
				c.mu.Unlock()
				return false
			}
			c.out++
			c.mu.Unlock()
		}
		b, err := Encode(v)
		if err != nil {
			return false
		}
		return c.tx.sendFrame(kindData, c.id, &b) == nil
	}
	select {
	case c.local <- cloneOf(v):
		return true
	default:
		return false
	}
}

// Recv reads one value. Polling with Yield is what lets the JS host deliver a
// frame to a goroutine that is waiting under wasm.
func (c *Chan[T]) Recv() T {
	for {
		if v, ok := c.TryRecv(); ok {
			return v
		}
		if c.Closed() {
			var zero T
			return zero
		}
		Yield()
	}
}

// RecvOK reads one value and reports whether the channel was still open.
func (c *Chan[T]) RecvOK() (T, bool) {
	for {
		if v, ok := c.TryRecv(); ok {
			return v, true
		}
		if c.Closed() {
			var zero T
			return zero, false
		}
		Yield()
	}
}

// Poll is the three-state receive a select arm uses: ready is false when the
// arm cannot fire, ok is the two-value receive result (false on close).
func (c *Chan[T]) Poll() (T, bool, bool) {
	select {
	case v, ok := <-c.local:
		return v, ok, true
	default:
		var zero T
		return zero, false, false
	}
}

// TryRecv is the non-blocking receive a select arm uses.
func (c *Chan[T]) TryRecv() (T, bool) {
	select {
	case v, ok := <-c.local:
		if ok {
			c.consumed()
		}
		return v, ok
	default:
		var zero T
		return zero, false
	}
}

// consumed returns one slot to the peer that sent the value.
func (c *Chan[T]) consumed() {
	if c.tx != nil && creditWindow() {
		_ = c.tx.sendFrame(kindCredit, c.id, nil)
	}
}

// credit is called when the peer consumed one of our messages.
func (c *Chan[T]) credit() {
	c.mu.Lock()
	if c.out > 0 {
		c.out--
	}
	c.mu.Unlock()
	wake()
}

// Close closes the channel.
func (c *Chan[T]) Close() {
	c.mu.Lock()
	already := c.closed
	c.closed = true
	c.mu.Unlock()
	if already {
		return
	}
	if c.tx != nil {
		_ = c.tx.sendFrame(kindClose, c.id, nil)
	}
	close(c.local)
	wake()
}

// Len and Cap report the local queue, which is what a domain can see.
func (c *Chan[T]) Len() int32 { return int32(len(c.local)) }
func (c *Chan[T]) Cap() int32 { return int32(cap(c.local)) }

// Closed reports whether Close was called locally or a close frame arrived.
func (c *Chan[T]) Closed() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.closed
}

func (c *Chan[T]) deliver(b_ *[]byte) {
	b := *b_
	if c.dec == nil {
		return
	}
	v, err := c.dec(&b)
	if err != nil {
		return
	}
	c.local <- v
}

// cloneOf gives a local channel Moxie's no-aliasing copy semantics: the value
// stored is a deep copy, not the sender's graph.
func cloneOf[T any](v T) T { return Clone(v) }

// codecOf returns the per-type decoder used by a bound channel.
func codecOf[T any](b_ *[]byte) (T, error) {
	b := *b_
	var zero T
	rv, err := decodeValue(&b, reflect.TypeOf(zero))
	if err != nil {
		return zero, err
	}
	return rv.Interface().(T), nil
}

func (c *Chan[T]) deliverClose() {
	c.mu.Lock()
	already := c.closed
	c.closed = true
	c.mu.Unlock()
	if !already {
		close(c.local)
	}
}

// Frame is one transport message.
type frame struct {
	kind uint16
	id   uint32
	data []byte
}

func writeFrame(w io.Writer, f frame) error {
	var h [16]byte
	binary.LittleEndian.PutUint32(h[0:4], frameMagic)
	binary.LittleEndian.PutUint16(h[4:6], frameVersion)
	binary.LittleEndian.PutUint16(h[6:8], f.kind)
	binary.LittleEndian.PutUint32(h[8:12], f.id)
	binary.LittleEndian.PutUint32(h[12:16], uint32(len(f.data)))
	if _, err := w.Write(h[:]); err != nil {
		return err
	}
	if len(f.data) > 0 {
		_, err := w.Write(f.data)
		return err
	}
	return nil
}

func readFrame(r io.Reader) (frame, error) {
	var h [16]byte
	if _, err := io.ReadFull(r, h[:]); err != nil {
		return frame{}, err
	}
	if binary.LittleEndian.Uint32(h[0:4]) != frameMagic {
		return frame{}, errors.New("moxie domain: bad frame magic")
	}
	if binary.LittleEndian.Uint16(h[4:6]) != frameVersion {
		return frame{}, errors.New("moxie domain: bad frame version")
	}
	f := frame{
		kind: binary.LittleEndian.Uint16(h[6:8]),
		id:   binary.LittleEndian.Uint32(h[8:12]),
	}
	n := binary.LittleEndian.Uint32(h[12:16])
	if n > 1<<24 {
		return frame{}, errors.New("moxie domain: frame too large")
	}
	if n > 0 {
		f.data = make([]byte, n)
		if _, err := io.ReadFull(r, f.data); err != nil {
			return frame{}, err
		}
	}
	return f, nil
}

// Arg is one spawn argument. Channels are handles: only their depth and order
// cross the boundary; the child creates its own endpoint. Values are encoded.
type Arg struct {
	Chan  bool
	Depth int32
	Data  []byte
	bind  func(tx transport, id uint32, d *Domain)
}

// ChanArg passes a channel endpoint. The id is assigned by SpawnDomain in
// argument order, so both sides agree without a type table.
func ChanArg[T any](c *Chan[T]) Arg {
	return Arg{Chan: true, Depth: c.depth, bind: func(tx transport, id uint32, d *Domain) {
		c.bind(tx, id)
		c.dec = codecOf[T]
		d.bind(id, c.deliver, c.deliverClose, c.credit)
	}}
}

// ValueArg passes a copy of a value.
func ValueArg[T any](v T) Arg {
	b, err := Encode(v)
	if err != nil {
		Fatal(err)
	}
	return Arg{Data: b}
}

// DomainStart is called by a domain entry. It reads the start frame and
// returns the domain whose channels the entry binds.
func DomainStart() *Domain {
	dom := newDomain(platformTransport())
	f, err := readStart()
	if err != nil {
		Fatal(err)
	}
	if f.kind != kindStart {
		Fatal("moxie domain: first frame is not start")
	}
	rv, err := decodeValue(&f.data, reflect.TypeOf([]wireArg{}))
	if err != nil {
		Fatal(err)
	}
	dom.args = rv.Interface().([]wireArg)
	dom.start()
	return dom
}

// BindChan creates the local endpoint for argument i and registers it with the
// domain's pump. The returned channel carries the declared depth.
func BindChan[T any](d *Domain, i int) *Chan[T] {
	if i < 0 || i >= len(d.args) || !d.args[i].Chan {
		Fatal("moxie domain: channel argument index out of range")
	}
	c := NewChan[T](d.args[i].Depth)
	c.dec = codecOf[T]
	c.bind(d.tx, uint32(i+1))
	d.bind(uint32(i+1), c.deliver, c.deliverClose, c.credit)
	return c
}

// BindValue decodes argument i as a value.
func BindValue[T any](d *Domain, i int) T {
	if i < 0 || i >= len(d.args) || d.args[i].Chan {
		Fatal("moxie domain: value argument index out of range")
	}
	rv, err := decodeValue(&d.args[i].Data, reflect.TypeOf((*T)(nil)).Elem())
	if err != nil {
		Fatal(err)
	}
	return rv.Interface().(T)
}

// wireArg is one spawn argument as it crosses the start frame. It is defined
// in the common file because both transports carry the same layout.
type wireArg struct {
	Chan  bool
	Depth int32
	Data  []byte
}

// Domain owns one transport and the channels bound on it.
type Domain struct {
	tx       transport
	mu       sync.Mutex
	reg      map[uint32]func(*[]byte)
	closeFn  map[uint32]func()
	creditFn map[uint32]func()
	args     []wireArg
	pending  map[uint32][]frame
}

func newDomain(tx transport) *Domain {
	return &Domain{tx: tx, reg: map[uint32]func(*[]byte){}, closeFn: map[uint32]func(){}, creditFn: map[uint32]func(){}, pending: map[uint32][]frame{}}
}

func (d *Domain) bind(id uint32, data func(*[]byte), closed func(), credit func()) {
	d.mu.Lock()
	d.reg[id] = data
	d.closeFn[id] = closed
	d.creditFn[id] = credit
	queued := d.pending[id]
	delete(d.pending, id)
	d.mu.Unlock()
	for _, f := range queued {
		if f.kind == kindClose {
			closed()
		} else {
			data(&f.data)
		}
	}
}

// dispatch delivers one frame to the channel bound to its id.
func (d *Domain) dispatch(f frame) {
	d.mu.Lock()
	var data func(*[]byte)
	var closed func()
	if f.kind == kindData {
		data = d.reg[f.id]
	} else if f.kind == kindClose {
		closed = d.closeFn[f.id]
	} else if f.kind == kindCredit {
		fn := d.creditFn[f.id]
		d.mu.Unlock()
		if fn != nil {
			fn()
		}
		return
	}
	d.mu.Unlock()
	if data != nil {
		data(&f.data)
		return
	}
	if closed != nil {
		closed()
		return
	}
	if f.kind == kindData || f.kind == kindClose {
		d.mu.Lock()
		d.pending[f.id] = append(d.pending[f.id], f)
		d.mu.Unlock()
	}
}

// closeAll closes every channel bound to the domain when its peer ends.
func (d *Domain) closeAll() {
	d.mu.Lock()
	fns := make([]func(), 0, len(d.closeFn))
	for _, fn := range d.closeFn {
		fns = append(fns, fn)
	}
	d.mu.Unlock()
	for _, fn := range fns {
		fn()
	}
}

// pump delivers frames until the transport ends.
func (d *Domain) pump(r io.Reader) {
	for {
		f, err := readFrame(r)
		if err != nil {
			return
		}
		d.dispatch(f)
	}
}
