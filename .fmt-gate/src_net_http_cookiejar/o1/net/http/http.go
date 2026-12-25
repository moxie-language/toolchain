package http

import (
	"moxieout/bytes"
	"moxieout/io"
	"moxieout/moxierun"
	"moxieout/strconv"
	"moxieout/time"
	"moxieout/unicode/utf8"

	"moxieout/x/net/http/httpguts"
)

type Protocols struct {
	bits uint8
}

const (
	protoHTTP1            = 1 << 0
	protoHTTP2            = 1 << 1
	protoUnencryptedHTTP2 = 1 << 2
)

func (p *Protocols) HTTP1() (rok bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Protocols).HTTP1 called on nil"))
	}
	return p.bits&protoHTTP1 != 0
}

func (p *Protocols) SetHTTP1(ok bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Protocols).SetHTTP1 called on nil"))
	}
	p.setBit(protoHTTP1, ok)
}

func (p *Protocols) HTTP2() (rok bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Protocols).HTTP2 called on nil"))
	}
	return p.bits&protoHTTP2 != 0
}

func (p *Protocols) SetHTTP2(ok bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Protocols).SetHTTP2 called on nil"))
	}
	p.setBit(protoHTTP2, ok)
}

func (p *Protocols) UnencryptedHTTP2() (rok bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Protocols).UnencryptedHTTP2 called on nil"))
	}
	return p.bits&protoUnencryptedHTTP2 != 0
}

func (p *Protocols) SetUnencryptedHTTP2(ok bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Protocols).SetUnencryptedHTTP2 called on nil"))
	}
	p.setBit(protoUnencryptedHTTP2, ok)
}

func (p *Protocols) setBit(bit uint8, ok bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Protocols).setBit called on nil"))
	}
	if ok {
		p.bits |= bit
	} else {
		p.bits &^= bit
	}
}

func (p Protocols) String() (rs string) {
	var s [][]byte
	_ = s
	if p.HTTP1() {
		s = moxierun.Push(s, moxierun.Lit("HTTP1"))
	}
	if p.HTTP2() {
		s = moxierun.Push(s, moxierun.Lit("HTTP2"))
	}
	if p.UnencryptedHTTP2() {
		s = moxierun.Push(s, moxierun.Lit("UnencryptedHTTP2"))
	}
	return string(moxierun.ConcatN([][]byte{moxierun.Lit("{"), []byte(bytes.Join(s, moxierun.Lit(","))), moxierun.Lit("}")}))
}

var maxInt64 int64 = 1<<63 - 1

func _aLongTimeAgo() (rtime time.Time) { return time.Unix(1, 0) }

var omitBundledHTTP2 = false

func hasPort(s []byte) (rok bool) {
	return bytes.LastIndex([]byte(s), moxierun.Lit(":")) > bytes.LastIndex([]byte(s), moxierun.Lit("]"))
}

func removeEmptyPort(host []byte) (rs []byte) {
	if hasPort(host) {
		return []byte(bytes.TrimSuffix([]byte(host), moxierun.Lit(":")))
	}
	return []byte(host)
}

func isNotToken(r rune) (rok bool) { return !httpguts.IsTokenRune(r) }

func isToken(v []byte) (rok bool) {

	return httpguts.ValidHeaderFieldName([]byte(v))
}

func stringContainsCTLByte(s []byte) (rok bool) {
	for i := int32(0); i < int32(len(s)); i++ {
		b := s[i]
		_ = b
		if b < ' ' || b == 0x7f {
			return true
		}
	}
	return false
}

func hexEscapeNonASCII(s []byte) (rs []byte) {
	var newLen int32 = 0
	_ = newLen
	for i := int32(0); i < int32(len(s)); i++ {
		if s[i] >= utf8.RuneSelf {
			newLen += 3
		} else {
			newLen++
		}
	}
	if newLen == int32(len(s)) {
		return []byte(s)
	}
	b := make([]byte, 0, newLen)
	_ = b
	var pos int32
	_ = pos
	for i := int32(0); i < int32(len(s)); i++ {
		if s[i] >= utf8.RuneSelf {
			if pos < i {
				b = moxierun.Push(b, []byte(s[pos:i])...)
			}
			b = moxierun.Push(b, '%')
			b = strconv.AppendInt(b, int64(s[i]), 16)
			pos = i + 1
		}
	}
	if pos < int32(len(s)) {
		b = moxierun.Push(b, []byte(s[pos:])...)
	}
	return []byte(b)
}

var NoBody noBody

type noBody struct {
}

func (x noBody) Read([]byte) (rn int32, rerr error) { return 0, io.EOF }

func (x noBody) Close() (rerr error) { return nil }

func (x noBody) WriteTo(io.Writer) (rn int64, rerr error) { return 0, nil }

type PushOptions struct {
	Method []byte
	Header Header
}

type Pusher interface {
	Push(target []byte, opts *PushOptions) error
}

type HTTP2Config struct {
	MaxConcurrentStreams          int32
	MaxDecoderHeaderTableSize     int32
	MaxEncoderHeaderTableSize     int32
	MaxReadFrameSize              int32
	MaxReceiveBufferPerConnection int32
	MaxReceiveBufferPerStream     int32
	SendPingTimeout               time.Duration
	PingTimeout                   time.Duration
	WriteByteTimeout              time.Duration
	PermitProhibitedCipherSuites  bool
	CountError                    func(errType []byte)
}

//mxtogo:generated stringer
func (v noBody) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v PushOptions) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v HTTP2Config) String() string {
	return string(moxierun.Render(v))
}
