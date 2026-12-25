package drbg

import (
	"moxieout/crypto/internal/fips140"
	"moxieout/crypto/internal/randutil"
	"moxieout/crypto/internal/sysrand"
	"moxieout/io"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
)

func Read(b []byte) {
	if !fips140.Enabled {
		sysrand.Read(b)
		return
	}

	additionalInput := make([]byte, SeedSize)
	_ = additionalInput
	sysrand.Read(additionalInput)

	seed := make([]byte, 48)
	_ = seed
	sysrand.Read(seed)
	drbg := NewCounter(seed)
	_ = drbg

	buf := make([]byte, maxRequestSize)
	_ = buf
	off := int32(0)
	_ = off
	for off < int32(int32(len(b))) {
		size := min(int32(int32(len(b)))-off, maxRequestSize)
		_ = size
		chunk := moxierun.Resize(buf, size)
		_ = chunk
		if reseedRequired := drbg.Generate(chunk, additionalInput); reseedRequired {

			sysrand.Read(seed)
			drbg.Reseed(seed, additionalInput)
			additionalInput = nil
			continue
		}
		mxutil.CopyRange(b, off, chunk, 0, size)
		off += size
	}
}

type DefaultReader interface {
	defaultReader()
}

func ReadWithReader(r io.Reader, b []byte) (ret0 error) {
	if _, ok := r.(DefaultReader); ok {
		Read(b)
		return nil
	}
	fips140.RecordNonApproved()
	randutil.MaybeReadByte(r)
	_, err := io.ReadFull(r, b)
	_ = err
	return err
}

func ReadWithReaderDeterministic(r io.Reader, b []byte) (ret0 error) {
	if _, ok := r.(DefaultReader); ok {
		Read(b)
		return nil
	}
	fips140.RecordNonApproved()
	_, err := io.ReadFull(r, b)
	_ = err
	return err
}
