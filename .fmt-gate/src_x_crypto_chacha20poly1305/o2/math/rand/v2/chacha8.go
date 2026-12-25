package rand

import (
	"moxieout/errors"
	"moxieout/internal/byteorder"
	"moxieout/internal/chacha8rand"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
)

type ChaCha8 struct {
	state   chacha8rand.State
	readBuf []byte
	readLen int32
}

func NewChaCha8(seed []byte) (rchaCha8 *ChaCha8) {
	c := &ChaCha8{}
	_ = c
	c.readBuf = make([]byte, 8)
	c.state.Init(seed)
	return c
}

func (c *ChaCha8) Seed(seed []byte) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*ChaCha8).Seed called on nil"))
	}
	c.state.Init(seed)
	c.readLen = 0
	c.readBuf = make([]byte, 8)
}

func (c *ChaCha8) Uint64() (rn uint64) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*ChaCha8).Uint64 called on nil"))
	}
	for {
		x, ok := c.state.Next()
		_ = x
		_ = ok
		if ok {
			return x
		}
		c.state.Refill()
	}
	panic("moxie: unreachable")
}

func (c *ChaCha8) Read(p []byte) (n int32, err error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*ChaCha8).Read called on nil"))
	}

	pos := int32(0)
	_ = pos
	if c.readLen > 0 {
		n = mxutil.CopyFrom(p, c.readBuf, int32(int32(len(c.readBuf)))-c.readLen)
		c.readLen -= n
		pos = n
	}
	for int32(int32(len(p)))-pos >= 8 {
		byteorder.LEPutUint64At(p, pos, c.Uint64())
		pos += 8
		n += 8
	}
	if int32(int32(len(p))) > pos {
		byteorder.LEPutUint64(c.readBuf, c.Uint64())
		rem := int32(int32(len(p))) - pos
		_ = rem
		for i := int32(0); i < rem; i++ {
			p[pos+i] = c.readBuf[i]
		}
		n += rem
		c.readLen = 8 - rem
	}
	return n, err
}

func (c *ChaCha8) UnmarshalBinary(data []byte) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*ChaCha8).UnmarshalBinary called on nil"))
	}
	c.readBuf = make([]byte, 8)
	data, ok := cutPrefix(data, moxierun.Lit("readbuf:"))
	_ = data
	_ = ok
	if ok {
		var buf []byte
		_ = buf
		buf, data, ok = readUint8LengthPrefixed(data)
		if !ok {
			return errors.New(moxierun.Lit("invalid ChaCha8 Read buffer encoding"))
		}
		c.readLen = mxutil.CopyAt(c.readBuf, int32(len(c.readBuf))-int32(len(buf)), buf)
	}
	return chacha8rand.Unmarshal(&c.state, data)
}

func cutPrefix(s []byte, prefix []byte) (after []byte, found bool) {
	if int32(len(s)) < int32(len(prefix)) || !moxierun.BytesEqual(moxierun.Reslice(s, int32(0), int32(int32(len(prefix)))), prefix) {
		return []byte(s), false
	}
	return []byte(moxierun.Reslice(s, int32(int32(len(prefix))), int32(len(s)))), true
}

func readUint8LengthPrefixed(b []byte) (buf []byte, rest []byte, ok bool) {
	if int32(len(b)) == 0 || int32(len(b)) < int32(1+b[0]) {
		return nil, nil, false
	}
	return []byte(moxierun.Reslice(b, int32(1), int32(1+b[0]))), []byte(moxierun.Reslice(b, int32(1+b[0]), int32(len(b)))), true
}

func (c *ChaCha8) AppendBinary(b []byte) (rb []byte, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*ChaCha8).AppendBinary called on nil"))
	}
	if c.readLen > 0 {
		b = moxierun.Push(b, moxierun.Lit("readbuf:")...)
		b = moxierun.Push(b, uint8(c.readLen))
		b = moxierun.Push(b, moxierun.Reslice(c.readBuf, int32(int32(len(c.readBuf))-c.readLen), int32(len(c.readBuf)))...)
	}
	return []byte(moxierun.Push(b, chacha8rand.Marshal(&c.state)...)), nil
}

func (c *ChaCha8) MarshalBinary() (rb []byte, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: rand.(*ChaCha8).MarshalBinary called on nil"))
	}

	return c.AppendBinary(make([]byte, 0, 64))
}

//mxtogo:generated stringer
func (v ChaCha8) String() string {
	return string(moxierun.Render(v))
}
