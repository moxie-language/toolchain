package blake2b

import (
	"moxieout/encoding/binary"
	"moxieout/errors"
	"moxieout/hash"
	"moxieout/math/bits"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
)

var BlockSize int32 = 128

var Size int32 = 64

var Size384 int32 = 48

var Size256 int32 = 32

var ivTbl []uint64

var precomputedTbl [][]byte

func _ivCopy() (v []uint64) {
	v = make([]uint64, 8)
	copy(v, ivTbl)
	return v
}

func _ivTable() (iv []uint64) {
	return []uint64{0x6a09e667f3bcc908, 0xbb67ae8584caa73b, 0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1, 0x510e527fade682d1, 0x9b05688c2b3e6c1f, 0x1f83d9abfb41bd6b, 0x5be0cd19137e2179}
}

func _precomputedTable() (p [][]byte) {
	return [][]byte{{0, 2, 4, 6, 1, 3, 5, 7, 8, 10, 12, 14, 9, 11, 13, 15}, {14, 4, 9, 13, 10, 8, 15, 6, 1, 0, 11, 5, 12, 2, 7, 3}, {11, 12, 5, 15, 8, 0, 2, 13, 10, 3, 7, 9, 14, 6, 1, 4}, {7, 3, 13, 11, 9, 1, 12, 14, 2, 5, 4, 15, 6, 10, 0, 8}, {9, 5, 2, 10, 0, 7, 4, 15, 14, 11, 6, 3, 1, 12, 8, 13}, {2, 6, 0, 8, 12, 10, 11, 3, 4, 7, 15, 1, 13, 5, 14, 9}, {12, 1, 14, 4, 5, 15, 13, 10, 0, 6, 9, 8, 7, 3, 2, 11}, {13, 7, 12, 3, 11, 14, 1, 9, 5, 15, 8, 2, 0, 4, 6, 10}, {6, 14, 11, 0, 15, 9, 3, 8, 12, 13, 1, 10, 2, 7, 4, 5}, {10, 8, 7, 1, 2, 4, 6, 5, 15, 9, 3, 13, 11, 14, 12, 0}, {0, 2, 4, 6, 1, 3, 5, 7, 8, 10, 12, 14, 9, 11, 13, 15}, {14, 4, 9, 13, 10, 8, 15, 6, 1, 0, 11, 5, 12, 2, 7, 3}}
}

func Sum512(data []byte) (sum []byte) {
	sum = make([]byte, Size)
	checkSum(sum, Size, data)
	return
}

func Sum384(data []byte) (sum384 []byte) {
	sum := make([]byte, Size)
	_ = sum
	checkSum(sum, Size384, data)
	sum384 = moxierun.Reslice(sum, int32(0), int32(Size384))
	return
}

func Sum256(data []byte) (sum256 []byte) {
	sum := make([]byte, Size)
	_ = sum
	checkSum(sum, Size256, data)
	sum256 = moxierun.Reslice(sum, int32(0), int32(Size256))
	return
}

func New512(key []byte) (h hash.Hash, err error) { return newDigest(Size, key) }

func New384(key []byte) (h hash.Hash, err error) {
	return newDigest(Size384, key)
}

func New256(key []byte) (h hash.Hash, err error) {
	return newDigest(Size256, key)
}

func New(size int32, key []byte) (h hash.Hash, err error) {
	return newDigest(size, key)
}

func newDigest(hashSize int32, key []byte) (d *digest, err error) {
	if hashSize < 1 || hashSize > Size {
		return nil, errHashSize
	}
	if int32(len(key)) > Size {
		return nil, errKeySize
	}
	d = &digest{size: hashSize, keyLen: int32(len(key)), h: make([]uint64, 8), c: make([]uint64, 2), block: make([]byte, BlockSize), key: make([]byte, BlockSize)}
	copy(d.key, key)
	d.Reset()
	return d, err
}

func checkSum(sum []byte, hashSize int32, data []byte) {
	h := _ivCopy()
	_ = h
	h[0] ^= uint64(hashSize) | (1 << 16) | (1 << 24)
	c := make([]uint64, 2)
	_ = c
	if length := int32(int32(len(data))); length > BlockSize {
		var n int32 = length &^ (BlockSize - 1)
		_ = n
		if length == n {
			n -= BlockSize
		}
		hashBlocks(h, c, 0, moxierun.Reslice(data, int32(0), int32(n)))
		data = moxierun.Reslice(data, int32(n), int32(len(data)))
	}
	block := make([]byte, BlockSize)
	_ = block
	var offset int32 = int32(copy(block, data))
	_ = offset
	remaining := uint64(BlockSize - offset)
	_ = remaining
	if c[0] < remaining {
		c[1]--
	}
	c[0] -= remaining
	hashBlocks(h, c, 0xFFFFFFFFFFFFFFFF, block)
	for __moxie_i, v := range moxierun.Reslice(h, int32(0), int32((hashSize+7)/8)) {
		_ = __moxie_i
		_ = v
		var i int32 = int32(__moxie_i)
		_ = i
		func() {
			__moxie_recv := binary.LittleEndian()
			_ = __moxie_recv
			__moxie_recv.PutUint64At(sum, 8*i, v)
		}()
	}
}

type digest struct {
	h      []uint64
	c      []uint64
	size   int32
	block  []byte
	offset int32
	key    []byte
	keyLen int32
}

func (d *digest) BlockSize() (n int32) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: blake2b.(*digest).BlockSize called on nil"))
	}
	return BlockSize
}

func (d *digest) Size() (n int32) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: blake2b.(*digest).Size called on nil"))
	}
	return d.size
}

func (d *digest) Reset() {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: blake2b.(*digest).Reset called on nil"))
	}
	copy(d.h, ivTbl)
	d.h[0] ^= uint64(d.size) | (uint64(d.keyLen) << 8) | (1 << 16) | (1 << 24)
	d.offset, d.c[0], d.c[1] = 0, 0, 0
	if d.keyLen > 0 {
		copy(d.block, d.key)
		d.offset = BlockSize
	}
}

func (d *digest) Write(p []byte) (n int32, err error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: blake2b.(*digest).Write called on nil"))
	}
	n = int32(len(p))
	if d.offset > 0 {
		var remaining int32 = BlockSize - d.offset
		_ = remaining
		if n <= remaining {
			d.offset += mxutil.CopyAt(d.block, d.offset, p)
			return n, err
		}
		mxutil.CopyAt(d.block, d.offset, moxierun.Reslice(p, int32(0), int32(remaining)))
		hashBlocks(d.h, d.c, 0, d.block)
		d.offset = 0
		p = moxierun.Reslice(p, int32(remaining), int32(len(p)))
	}
	if length := int32(int32(len(p))); length > BlockSize {
		var nn int32 = length &^ (BlockSize - 1)
		_ = nn
		if length == nn {
			nn -= BlockSize
		}
		hashBlocks(d.h, d.c, 0, moxierun.Reslice(p, int32(0), int32(nn)))
		p = moxierun.Reslice(p, int32(nn), int32(len(p)))
	}
	if int32(len(p)) > 0 {
		d.offset += int32(copy(d.block, p))
	}
	return n, err
}

func (d *digest) Sum(sum []byte) (out []byte) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: blake2b.(*digest).Sum called on nil"))
	}
	hVal := make([]byte, Size)
	_ = hVal
	d.finalize(hVal)
	out = moxierun.Push(sum, moxierun.Reslice(hVal, int32(0), int32(d.size))...)
	return
}

func (d *digest) finalize(hVal []byte) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: blake2b.(*digest).finalize called on nil"))
	}
	block := make([]byte, BlockSize)
	_ = block
	copy(block, moxierun.Reslice(d.block, int32(0), int32(d.offset)))
	remaining := uint64(BlockSize - d.offset)
	_ = remaining
	c := make([]uint64, 2)
	_ = c
	copy(c, d.c)
	if c[0] < remaining {
		c[1]--
	}
	c[0] -= remaining
	h := make([]uint64, 8)
	_ = h
	copy(h, d.h)
	hashBlocks(h, c, 0xFFFFFFFFFFFFFFFF, block)
	for __moxie_i, v := range h {
		_ = __moxie_i
		_ = v
		var i int32 = int32(__moxie_i)
		_ = i
		func() {
			__moxie_recv := binary.LittleEndian()
			_ = __moxie_recv
			__moxie_recv.PutUint64At(hVal, 8*i, v)
		}()
	}
}

func hashBlocks(h []uint64, c []uint64, flag uint64, blocks []byte) {
	m := make([]uint64, 16)
	_ = m
	c0, c1 := c[0], c[1]
	_ = c0
	_ = c1
	for i := int32(0); i < int32(len(blocks)); {
		c0 += uint64(BlockSize)
		if c0 < uint64(BlockSize) {
			c1++
		}
		v0, v1, v2, v3, v4, v5, v6, v7 := h[0], h[1], h[2], h[3], h[4], h[5], h[6], h[7]
		_ = v0
		_ = v1
		_ = v2
		_ = v3
		_ = v4
		_ = v5
		_ = v6
		_ = v7
		v8, v9, v10, v11, v12, v13, v14, v15 := ivTbl[0], ivTbl[1], ivTbl[2], ivTbl[3], ivTbl[4], ivTbl[5], ivTbl[6], ivTbl[7]
		_ = v8
		_ = v9
		_ = v10
		_ = v11
		_ = v12
		_ = v13
		_ = v14
		_ = v15
		v12 ^= c0
		v13 ^= c1
		v14 ^= flag
		for __moxie_i := range m {
			_ = __moxie_i
			var j int32 = int32(__moxie_i)
			_ = j
			m[j] = func() uint64 {
				__moxie_recv := binary.LittleEndian()
				_ = __moxie_recv
				return __moxie_recv.Uint64(moxierun.Reslice(blocks, int32(i), int32(len(blocks))))
			}()
			i += 8
		}
		for __moxie_i := range precomputedTbl {
			_ = __moxie_i
			var j int32 = int32(__moxie_i)
			_ = j
			s := precomputedTbl[j]
			_ = s
			v0 += m[s[0]]
			v0 += v4
			v12 ^= v0
			v12 = bits.RotateLeft64(v12, -32)
			v8 += v12
			v4 ^= v8
			v4 = bits.RotateLeft64(v4, -24)
			v1 += m[s[1]]
			v1 += v5
			v13 ^= v1
			v13 = bits.RotateLeft64(v13, -32)
			v9 += v13
			v5 ^= v9
			v5 = bits.RotateLeft64(v5, -24)
			v2 += m[s[2]]
			v2 += v6
			v14 ^= v2
			v14 = bits.RotateLeft64(v14, -32)
			v10 += v14
			v6 ^= v10
			v6 = bits.RotateLeft64(v6, -24)
			v3 += m[s[3]]
			v3 += v7
			v15 ^= v3
			v15 = bits.RotateLeft64(v15, -32)
			v11 += v15
			v7 ^= v11
			v7 = bits.RotateLeft64(v7, -24)
			v0 += m[s[4]]
			v0 += v4
			v12 ^= v0
			v12 = bits.RotateLeft64(v12, -16)
			v8 += v12
			v4 ^= v8
			v4 = bits.RotateLeft64(v4, -63)
			v1 += m[s[5]]
			v1 += v5
			v13 ^= v1
			v13 = bits.RotateLeft64(v13, -16)
			v9 += v13
			v5 ^= v9
			v5 = bits.RotateLeft64(v5, -63)
			v2 += m[s[6]]
			v2 += v6
			v14 ^= v2
			v14 = bits.RotateLeft64(v14, -16)
			v10 += v14
			v6 ^= v10
			v6 = bits.RotateLeft64(v6, -63)
			v3 += m[s[7]]
			v3 += v7
			v15 ^= v3
			v15 = bits.RotateLeft64(v15, -16)
			v11 += v15
			v7 ^= v11
			v7 = bits.RotateLeft64(v7, -63)
			v0 += m[s[8]]
			v0 += v5
			v15 ^= v0
			v15 = bits.RotateLeft64(v15, -32)
			v10 += v15
			v5 ^= v10
			v5 = bits.RotateLeft64(v5, -24)
			v1 += m[s[9]]
			v1 += v6
			v12 ^= v1
			v12 = bits.RotateLeft64(v12, -32)
			v11 += v12
			v6 ^= v11
			v6 = bits.RotateLeft64(v6, -24)
			v2 += m[s[10]]
			v2 += v7
			v13 ^= v2
			v13 = bits.RotateLeft64(v13, -32)
			v8 += v13
			v7 ^= v8
			v7 = bits.RotateLeft64(v7, -24)
			v3 += m[s[11]]
			v3 += v4
			v14 ^= v3
			v14 = bits.RotateLeft64(v14, -32)
			v9 += v14
			v4 ^= v9
			v4 = bits.RotateLeft64(v4, -24)
			v0 += m[s[12]]
			v0 += v5
			v15 ^= v0
			v15 = bits.RotateLeft64(v15, -16)
			v10 += v15
			v5 ^= v10
			v5 = bits.RotateLeft64(v5, -63)
			v1 += m[s[13]]
			v1 += v6
			v12 ^= v1
			v12 = bits.RotateLeft64(v12, -16)
			v11 += v12
			v6 ^= v11
			v6 = bits.RotateLeft64(v6, -63)
			v2 += m[s[14]]
			v2 += v7
			v13 ^= v2
			v13 = bits.RotateLeft64(v13, -16)
			v8 += v13
			v7 ^= v8
			v7 = bits.RotateLeft64(v7, -63)
			v3 += m[s[15]]
			v3 += v4
			v14 ^= v3
			v14 = bits.RotateLeft64(v14, -16)
			v9 += v14
			v4 ^= v9
			v4 = bits.RotateLeft64(v4, -63)
		}
		h[0] ^= v0 ^ v8
		h[1] ^= v1 ^ v9
		h[2] ^= v2 ^ v10
		h[3] ^= v3 ^ v11
		h[4] ^= v4 ^ v12
		h[5] ^= v5 ^ v13
		h[6] ^= v6 ^ v14
		h[7] ^= v7 ^ v15
	}
	c[0], c[1] = c0, c1
}

var errHashSize error

var errKeySize error

func init() {
	errKeySize = errors.New(moxierun.Lit("blake2b: invalid key size"))
	errHashSize = errors.New(moxierun.Lit("blake2b: invalid hash size"))
	ivTbl = _ivTable()
	precomputedTbl = _precomputedTable()
}

//mxtogo:generated stringer
func (v digest) String() string {
	return string(moxierun.Render(v))
}
