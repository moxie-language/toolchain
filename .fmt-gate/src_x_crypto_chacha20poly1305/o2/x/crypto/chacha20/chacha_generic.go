package chacha20

import (
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"

	"moxieout/encoding/binary"
	"moxieout/errors"
	"moxieout/math/bits"

	"moxieout/x/crypto/internal/alias"
)

var KeySize int32 = 32

var NonceSize int32 = 12

var NonceSizeX int32 = 24

type Cipher struct {
	key         []uint32
	counter     uint32
	nonce       []uint32
	buf         []byte
	len         int32
	overflow    bool
	precompDone bool
	p1          uint32
	p5          uint32
	p9          uint32
	p13         uint32
	p2          uint32
	p6          uint32
	p10         uint32
	p14         uint32
	p3          uint32
	p7          uint32
	p11         uint32
	p15         uint32
}

func NewUnauthenticatedCipher(key []byte, nonce []byte) (out *Cipher, res error) {

	c := &Cipher{buf: make([]byte, bufSize)}
	_ = c
	return newUnauthenticatedCipher(c, key, nonce)
}

func newUnauthenticatedCipher(c *Cipher, key []byte, nonce []byte) (out *Cipher, res error) {
	if int32(len(key)) != KeySize {
		return nil, errors.New(moxierun.Lit("chacha20: wrong key size"))
	}
	if int32(len(nonce)) == NonceSizeX {

		key, _ = HChaCha20(key, moxierun.Reslice(nonce, int32(0), int32(16)))
		cNonce := make([]byte, NonceSize)
		_ = cNonce
		mxutil.CopyRange(cNonce, 4, nonce, 16, 8)
		nonce = cNonce
	} else if int32(len(nonce)) != NonceSize {
		return nil, errors.New(moxierun.Lit("chacha20: wrong nonce size"))
	}
	key, nonce = moxierun.Reslice(key, int32(0), int32(KeySize)), moxierun.Reslice(nonce, int32(0), int32(NonceSize))
	c.key = make([]uint32, 8)
	for i := int32(0); i < 8; i++ {
		c.key[i] = func() uint32 {
			__moxie_recv := binary.LittleEndian()
			_ = __moxie_recv
			return __moxie_recv.Uint32At(key, i*4)
		}()
	}
	c.nonce = make([]uint32, 3)
	for i := int32(0); i < 3; i++ {
		c.nonce[i] = func() uint32 {
			__moxie_recv := binary.LittleEndian()
			_ = __moxie_recv
			return __moxie_recv.Uint32At(nonce, i*4)
		}()
	}
	return c, nil
}

var j0 uint32 = 0x61707865

var j1 uint32 = 0x3320646e

var j2 uint32 = 0x79622d32

var j3 uint32 = 0x6b206574

var blockSize int32 = 64

func quarterRound(a uint32, b uint32, c uint32, d uint32) (out uint32, res uint32, ret uint32, rv uint32) {
	a += b
	d ^= a
	d = bits.RotateLeft32(d, 16)
	c += d
	b ^= c
	b = bits.RotateLeft32(b, 12)
	a += b
	d ^= a
	d = bits.RotateLeft32(d, 8)
	c += d
	b ^= c
	b = bits.RotateLeft32(b, 7)
	return a, b, c, d
}

func (s *Cipher) SetCounter(counter uint32) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: chacha20.(*Cipher).SetCounter called on nil"))
	}

	outputCounter := s.counter - uint32(s.len)/uint32(blockSize)
	_ = outputCounter
	if s.overflow || counter < outputCounter {
		moxierun.Fatal(moxierun.Lit("chacha20: SetCounter attempted to rollback counter"))
	}

	if counter < s.counter {
		s.len = int32(s.counter-counter) * blockSize
	} else {
		s.counter = counter
		s.len = 0
	}
}

func (s *Cipher) XORKeyStream(dst []byte, src []byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: chacha20.(*Cipher).XORKeyStream called on nil"))
	}
	if int32(len(src)) == 0 {
		return
	}
	if int32(len(dst)) < int32(len(src)) {
		moxierun.Fatal(moxierun.Lit("chacha20: output smaller than input"))
	}
	if alias.InexactOverlapLen(dst, int32(len(src)), src, int32(len(src))) {
		moxierun.Fatal(moxierun.Lit("chacha20: invalid buffer overlap"))
	}

	pos := int32(0)
	_ = pos

	if s.len != 0 {
		n := int32(int32(len(src)))
		_ = n
		if avail := int32(bufSize) - s.len; n > avail {
			n = avail
		}
		for i := int32(0); i < n; i++ {
			dst[i] = src[i] ^ s.buf[int32(bufSize)-s.len+i]
		}
		s.len -= n
		pos = n
	}
	if pos == int32(int32(len(src))) {
		return
	}

	rem := int32(int32(len(src))) - pos
	_ = rem
	numBlocks2 := (uint64(rem) + uint64(blockSize) - 1) / uint64(blockSize)
	_ = numBlocks2
	if s.overflow || uint64(s.counter)+numBlocks2 > 1<<32 {
		moxierun.Fatal(moxierun.Lit("chacha20: counter overflow"))
	} else if uint64(s.counter)+numBlocks2 == 1<<32 {
		s.overflow = true
	}

	full := rem - rem%bufSize
	_ = full
	if full > 0 {
		s.xorKeyStreamBlocks(dst, pos, src, pos, full)
	}
	pos += full

	var blocksPerBuf int32 = bufSize / blockSize
	_ = blocksPerBuf
	if uint64(s.counter)+uint64(blocksPerBuf) > 1<<32 {
		zeroBytes(s.buf)
		rem1 := int32(int32(len(src))) - pos
		_ = rem1
		numBlocks1 := (rem1 + blockSize - 1) / blockSize
		_ = numBlocks1
		off := int32(bufSize) - numBlocks1*blockSize
		_ = off
		for i := int32(0); i < rem1; i++ {
			s.buf[off+i] = src[pos+i]
		}
		s.xorKeyStreamBlocksGeneric(s.buf, off, s.buf, off, numBlocks1*blockSize)
		for i := int32(0); i < rem1; i++ {
			dst[pos+i] = s.buf[off+i]
		}
		s.len = numBlocks1*blockSize - rem1
		return
	}

	if int32(int32(len(src))) > pos {
		zeroBytes(s.buf)
		rem2 := int32(int32(len(src))) - pos
		_ = rem2
		for i := int32(0); i < rem2; i++ {
			s.buf[i] = src[pos+i]
		}
		s.xorKeyStreamBlocks(s.buf, 0, s.buf, 0, bufSize)
		for i := int32(0); i < rem2; i++ {
			dst[pos+i] = s.buf[i]
		}
		s.len = int32(bufSize) - rem2
	}
}

func zeroBytes(b []byte) {
	for i := int32(0); i < int32(int32(len(b))); i++ {
		b[i] = 0
	}
}

func (s *Cipher) xorKeyStreamBlocksGeneric(dst []byte, dstOff int32, src []byte, srcOff int32, n int32) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: chacha20.(*Cipher).xorKeyStreamBlocksGeneric called on nil"))
	}
	if n%blockSize != 0 || n > int32(int32(len(dst)))-dstOff || n > int32(int32(len(src)))-srcOff {
		moxierun.Fatal(moxierun.Lit("chacha20: internal error: wrong dst and/or src length"))
	}

	var (
		c0, c1, c2, c3   = j0, j1, j2, j3
		c4, c5, c6, c7   = s.key[0], s.key[1], s.key[2], s.key[3]
		c8, c9, c10, c11 = s.key[4], s.key[5], s.key[6], s.key[7]
		_, c13, c14, c15 = s.counter, s.nonce[0], s.nonce[1], s.nonce[2]
	)
	_ = c0
	_ = c1
	_ = c2
	_ = c3
	_ = c4
	_ = c5
	_ = c6
	_ = c7
	_ = c8
	_ = c9
	_ = c10
	_ = c11
	_ = c13
	_ = c14
	_ = c15

	if !s.precompDone {
		s.p1, s.p5, s.p9, s.p13 = quarterRound(c1, c5, c9, c13)
		s.p2, s.p6, s.p10, s.p14 = quarterRound(c2, c6, c10, c14)
		s.p3, s.p7, s.p11, s.p15 = quarterRound(c3, c7, c11, c15)
		s.precompDone = true
	}

	var (
		fcr0, fcr4, fcr8, fcr12              uint32
		x0, x1, x2, x3, x4, x5, x6, x7       uint32
		x8, x9, x10, x11, x12, x13, x14, x15 uint32
	)
	_ = fcr0
	_ = fcr4
	_ = fcr8
	_ = fcr12
	_ = x0
	_ = x1
	_ = x2
	_ = x3
	_ = x4
	_ = x5
	_ = x6
	_ = x7
	_ = x8
	_ = x9
	_ = x10
	_ = x11
	_ = x12
	_ = x13
	_ = x14
	_ = x15

	pos := int32(0)
	_ = pos
	for pos < n {

		fcr0, fcr4, fcr8, fcr12 = quarterRound(c0, c4, c8, s.counter)

		x0, x5, x10, x15 = quarterRound(fcr0, s.p5, s.p10, s.p15)
		x1, x6, x11, x12 = quarterRound(s.p1, s.p6, s.p11, fcr12)
		x2, x7, x8, x13 = quarterRound(s.p2, s.p7, fcr8, s.p13)
		x3, x4, x9, x14 = quarterRound(s.p3, fcr4, s.p9, s.p14)

		for i := int32(0); i < 9; i++ {

			x0, x4, x8, x12 = quarterRound(x0, x4, x8, x12)
			x1, x5, x9, x13 = quarterRound(x1, x5, x9, x13)
			x2, x6, x10, x14 = quarterRound(x2, x6, x10, x14)
			x3, x7, x11, x15 = quarterRound(x3, x7, x11, x15)

			x0, x5, x10, x15 = quarterRound(x0, x5, x10, x15)
			x1, x6, x11, x12 = quarterRound(x1, x6, x11, x12)
			x2, x7, x8, x13 = quarterRound(x2, x7, x8, x13)
			x3, x4, x9, x14 = quarterRound(x3, x4, x9, x14)
		}

		addXor(dst, dstOff+pos+0, src, srcOff+pos+0, x0, c0)
		addXor(dst, dstOff+pos+4, src, srcOff+pos+4, x1, c1)
		addXor(dst, dstOff+pos+8, src, srcOff+pos+8, x2, c2)
		addXor(dst, dstOff+pos+12, src, srcOff+pos+12, x3, c3)
		addXor(dst, dstOff+pos+16, src, srcOff+pos+16, x4, c4)
		addXor(dst, dstOff+pos+20, src, srcOff+pos+20, x5, c5)
		addXor(dst, dstOff+pos+24, src, srcOff+pos+24, x6, c6)
		addXor(dst, dstOff+pos+28, src, srcOff+pos+28, x7, c7)
		addXor(dst, dstOff+pos+32, src, srcOff+pos+32, x8, c8)
		addXor(dst, dstOff+pos+36, src, srcOff+pos+36, x9, c9)
		addXor(dst, dstOff+pos+40, src, srcOff+pos+40, x10, c10)
		addXor(dst, dstOff+pos+44, src, srcOff+pos+44, x11, c11)
		addXor(dst, dstOff+pos+48, src, srcOff+pos+48, x12, s.counter)
		addXor(dst, dstOff+pos+52, src, srcOff+pos+52, x13, c13)
		addXor(dst, dstOff+pos+56, src, srcOff+pos+56, x14, c14)
		addXor(dst, dstOff+pos+60, src, srcOff+pos+60, x15, c15)
		s.counter += 1
		pos += blockSize
	}
}

func HChaCha20(key []byte, nonce []byte) (out []byte, res error) {

	out = make([]byte, 32)
	return hChaCha20(out, key, nonce)
}

func hChaCha20(dst []byte, key []byte, nonce []byte) (out []byte, res error) {
	if int32(len(key)) != KeySize {
		return nil, errors.New(moxierun.Lit("chacha20: wrong HChaCha20 key size"))
	}
	if int32(len(nonce)) != 16 {
		return nil, errors.New(moxierun.Lit("chacha20: wrong HChaCha20 nonce size"))
	}
	x0, x1, x2, x3 := j0, j1, j2, j3
	_ = x0
	_ = x1
	_ = x2
	_ = x3
	x4 := func() uint32 {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		return __moxie_recv.Uint32(moxierun.Reslice(key, int32(0), int32(4)))
	}()
	_ = x4
	x5 := func() uint32 {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		return __moxie_recv.Uint32(moxierun.Reslice(key, int32(4), int32(8)))
	}()
	_ = x5
	x6 := func() uint32 {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		return __moxie_recv.Uint32(moxierun.Reslice(key, int32(8), int32(12)))
	}()
	_ = x6
	x7 := func() uint32 {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		return __moxie_recv.Uint32(moxierun.Reslice(key, int32(12), int32(16)))
	}()
	_ = x7
	x8 := func() uint32 {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		return __moxie_recv.Uint32(moxierun.Reslice(key, int32(16), int32(20)))
	}()
	_ = x8
	x9 := func() uint32 {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		return __moxie_recv.Uint32(moxierun.Reslice(key, int32(20), int32(24)))
	}()
	_ = x9
	x10 := func() uint32 {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		return __moxie_recv.Uint32(moxierun.Reslice(key, int32(24), int32(28)))
	}()
	_ = x10
	x11 := func() uint32 {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		return __moxie_recv.Uint32(moxierun.Reslice(key, int32(28), int32(32)))
	}()
	_ = x11
	x12 := func() uint32 {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		return __moxie_recv.Uint32(moxierun.Reslice(nonce, int32(0), int32(4)))
	}()
	_ = x12
	x13 := func() uint32 {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		return __moxie_recv.Uint32(moxierun.Reslice(nonce, int32(4), int32(8)))
	}()
	_ = x13
	x14 := func() uint32 {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		return __moxie_recv.Uint32(moxierun.Reslice(nonce, int32(8), int32(12)))
	}()
	_ = x14
	x15 := func() uint32 {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		return __moxie_recv.Uint32(moxierun.Reslice(nonce, int32(12), int32(16)))
	}()
	_ = x15
	for i := int32(0); i < 10; i++ {

		x0, x4, x8, x12 = quarterRound(x0, x4, x8, x12)
		x1, x5, x9, x13 = quarterRound(x1, x5, x9, x13)
		x2, x6, x10, x14 = quarterRound(x2, x6, x10, x14)
		x3, x7, x11, x15 = quarterRound(x3, x7, x11, x15)

		x0, x5, x10, x15 = quarterRound(x0, x5, x10, x15)
		x1, x6, x11, x12 = quarterRound(x1, x6, x11, x12)
		x2, x7, x8, x13 = quarterRound(x2, x7, x8, x13)
		x3, x4, x9, x14 = quarterRound(x3, x4, x9, x14)
	}
	_ = dst[31]

	out = dst
	func() {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		__moxie_recv.PutUint32At(out, 0, x0)
	}()
	func() {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		__moxie_recv.PutUint32At(out, 4, x1)
	}()
	func() {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		__moxie_recv.PutUint32At(out, 8, x2)
	}()
	func() {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		__moxie_recv.PutUint32At(out, 12, x3)
	}()
	func() {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		__moxie_recv.PutUint32At(out, 16, x12)
	}()
	func() {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		__moxie_recv.PutUint32At(out, 20, x13)
	}()
	func() {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		__moxie_recv.PutUint32At(out, 24, x14)
	}()
	func() {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		__moxie_recv.PutUint32At(out, 28, x15)
	}()
	return []byte(dst), nil
}

//mxtogo:generated stringer
func (v Cipher) String() string {
	return string(moxierun.Render(v))
}
