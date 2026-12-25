package argon2

import (
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"

	"moxieout/encoding/binary"
	"moxieout/hash"

	"moxieout/x/crypto/blake2b"
)

func blake2bHash(out []byte, in []byte) {
	var b2 hash.Hash
	_ = b2
	if n := int32(int32(len(out))); n < blake2b.Size {
		b2, _ = blake2b.New(int32(n), nil)
	} else {
		b2, _ = blake2b.New512(nil)
	}
	buffer := make([]byte, blake2b.Size)
	_ = buffer
	func() {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		__moxie_recv.PutUint32At(buffer, 0, uint32(int32(len(out))))
	}()
	b2.Write(moxierun.Reslice(buffer, int32(0), int32(4)))
	b2.Write(in)
	if int32(len(out)) <= blake2b.Size {
		b2.Sum(moxierun.Resize(out, 0))
		return
	}
	var outLen int32 = int32(len(out))
	_ = outLen
	b2.Sum(moxierun.Resize(buffer, 0))
	b2.Reset()
	mxutil.CopyAt(out, 0, moxierun.Reslice(buffer, int32(0), int32(32)))

	written := int32(32)
	_ = written
	for outLen-written > blake2b.Size {
		b2.Write(buffer)
		b2.Sum(moxierun.Resize(buffer, 0))
		mxutil.CopyAt(out, written, moxierun.Reslice(buffer, int32(0), int32(32)))
		written += 32
		b2.Reset()
	}
	if outLen%blake2b.Size > 0 {
		var r int32 = ((outLen + 31) / 32) - 2
		_ = r
		b2, _ = blake2b.New(int32(outLen-32*r), nil)
	}
	b2.Write(buffer)
	b2.Sum(moxierun.Resize(out, written))
}
