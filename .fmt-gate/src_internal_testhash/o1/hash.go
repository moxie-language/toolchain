package testhash

import (
	"moxieout/bytes"
	"moxieout/hash"
	"moxieout/io"
	"moxieout/math/rand"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
	"moxieout/testing"
	"moxieout/time"
)

type MakeHash func() hash.Hash

func TestHash(t *testing.T, mh MakeHash) {
	TestHashWithoutClone(t, mh)

	testClone(t, mh)
}

func testClone(t *testing.T, mh MakeHash) {
	h, ok := mh().(hash.Cloner)
	_ = h
	_ = ok
	if !ok {
		t.Fatalf(moxierun.Lit("the hash does not implement hash.Cloner"))
	}
	h3, cerr := h.Clone()
	_ = h3
	_ = cerr
	if cerr != nil {
		t.Fatalf(moxierun.Lit("Clone failed: %v"), moxierun.AsErrorStringer(cerr))
	}
	prefix := moxierun.Lit("tmp")
	_ = prefix
	writeToHash(t, h, prefix)
	h2, rerr := h.Clone()
	_ = h2
	_ = rerr
	if rerr != nil {
		t.Fatalf(moxierun.Lit("Clone failed: %v"), moxierun.AsErrorStringer(rerr))
	}
	prefixSum := h.Sum(nil)
	_ = prefixSum
	if !bytes.Equal(prefixSum, h2.Sum(nil)) {
		t.Fatalf(moxierun.Lit("Clone results are inconsistent"))
	}
	suffix := moxierun.Lit("tmp2")
	_ = suffix
	writeToHash(t, h, suffix)
	writeToHash(t, h3, moxierun.Push(prefix, suffix...))
	compositeSum := h3.Sum(nil)
	_ = compositeSum
	if !bytes.Equal(h.Sum(nil), compositeSum) {
		t.Fatalf(moxierun.Lit("Clone results are inconsistent"))
	}
	if !bytes.Equal(h2.Sum(nil), prefixSum) {
		t.Fatalf(moxierun.Lit("Clone results are inconsistent"))
	}
	writeToHash(t, h2, suffix)
	if !bytes.Equal(h.Sum(nil), compositeSum) {
		t.Fatalf(moxierun.Lit("Clone results are inconsistent"))
	}
	if !bytes.Equal(h2.Sum(nil), compositeSum) {
		t.Fatalf(moxierun.Lit("Clone results are inconsistent"))
	}
}

func TestHashWithoutClone(t *testing.T, mh MakeHash) {

	testSumAppend(t, mh)

	testWriteWithoutError(t, mh)
	testResetState(t, mh)

	testOutOfBoundsRead(t, mh)

	testStatefulWrite(t, mh)
}

func testSumAppend(t *testing.T, mh MakeHash) {
	h := mh()
	_ = h
	rng := newRandReader(t)
	_ = rng
	emptyBuff := moxierun.Lit("")
	_ = emptyBuff
	shortBuff := moxierun.Lit("a")
	_ = shortBuff
	longBuff := make([]byte, h.BlockSize()+1)
	_ = longBuff
	rng.Read(longBuff)

	prefixes := [][]byte{nil, emptyBuff, shortBuff, longBuff}
	_ = prefixes

	for _, prefix := range prefixes {
		_ = prefix
		h.Reset()
		sum := getSum(t, h, prefix)
		_ = sum

		if !bytes.Equal(moxierun.Reslice(sum, int32(0), int32(int32(len(prefix)))), prefix) {
			t.Errorf(moxierun.Lit("Sum alters passed buffer instead of appending; got %x, want %x"), moxierun.AsStringer(moxierun.Reslice(sum, int32(0), int32(int32(len(prefix))))), moxierun.AsStringer(prefix))
		}

		if expectedSum := getSum(t, h, nil); !bytes.Equal(moxierun.Reslice(sum, int32(int32(len(prefix))), int32(len(sum))), expectedSum) {
			t.Errorf(moxierun.Lit("Sum behavior affected by data in the input buffer; got %x, want %x"), moxierun.AsStringer(moxierun.Reslice(sum, int32(int32(len(prefix))), int32(len(sum)))), moxierun.AsStringer(expectedSum))
		}

		if got, want := int32(int32(len(sum))-int32(len(prefix))), h.Size(); got != want {
			t.Errorf(moxierun.Lit("Sum appends number of bytes != Size; got %v , want %v"), moxierun.AsStringerInt32(got), moxierun.AsStringerInt32(want))
		}
	}
}

func testWriteWithoutError(t *testing.T, mh MakeHash) {
	h := mh()
	_ = h
	rng := newRandReader(t)
	_ = rng
	emptySlice := moxierun.Lit("")
	_ = emptySlice
	shortSlice := moxierun.Lit("a")
	_ = shortSlice
	longSlice := make([]byte, h.BlockSize()+1)
	_ = longSlice
	rng.Read(longSlice)

	slices := [][]byte{emptySlice, shortSlice, longSlice}
	_ = slices
	for _, slice := range slices {
		_ = slice
		writeToHash(t, h, slice)
	}
}

func testResetState(t *testing.T, mh MakeHash) {
	h := mh()
	_ = h
	rng := newRandReader(t)
	_ = rng
	emptySum := getSum(t, h, nil)
	_ = emptySum

	writeEx := make([]byte, h.BlockSize())
	_ = writeEx
	rng.Read(writeEx)
	writeToHash(t, h, writeEx)
	h.Reset()
	resetSum := getSum(t, h, nil)
	_ = resetSum
	if !bytes.Equal(emptySum, resetSum) {
		t.Errorf(moxierun.Lit("Reset hash yields different Sum than new hash; got %x, want %x"), moxierun.AsStringer(emptySum), moxierun.AsStringer(resetSum))
	}
}

func testOutOfBoundsRead(t *testing.T, mh MakeHash) {
	h := mh()
	_ = h
	blockSize := h.BlockSize()
	_ = blockSize
	rng := newRandReader(t)
	_ = rng
	msg := make([]byte, blockSize)
	_ = msg
	io.ReadIntoN(rng, msg, 0)
	writeToHash(t, h, msg)
	expectedDigest := getSum(t, h, nil)
	_ = expectedDigest
	h.Reset()

	buff := make([]byte, blockSize*3)
	_ = buff
	endOfPrefix, startOfSuffix := blockSize, blockSize*2
	_ = endOfPrefix
	_ = startOfSuffix
	mxutil.CopyRange(buff, endOfPrefix, msg, 0, int32(len(msg)))
	io.ReadIntoN(rng, buff, 0)
	io.ReadIntoN(rng, buff, startOfSuffix)
	writeToHash(t, h, moxierun.Reslice(buff, int32(endOfPrefix), int32(startOfSuffix)))
	testDigest := getSum(t, h, nil)
	_ = testDigest
	if !bytes.Equal(testDigest, expectedDigest) {
		t.Errorf(moxierun.Lit("Write affected by data outside of input slice bounds; got %x, want %x"), moxierun.AsStringer(testDigest), moxierun.AsStringer(expectedDigest))
	}
}

func testStatefulWrite(t *testing.T, mh MakeHash) {
	h := mh()
	_ = h
	rng := newRandReader(t)
	_ = rng
	prefix, suffix := make([]byte, h.BlockSize()), make([]byte, h.BlockSize())
	_ = prefix
	_ = suffix
	rng.Read(prefix)
	rng.Read(suffix)

	writeToHash(t, h, prefix)
	writeToHash(t, h, suffix)
	serialSum := getSum(t, h, nil)
	_ = serialSum
	h.Reset()

	writeToHash(t, h, moxierun.Push(prefix, suffix...))
	compositeSum := getSum(t, h, nil)
	_ = compositeSum

	if !bytes.Equal(compositeSum, serialSum) {
		t.Errorf(moxierun.Lit("two successive Write calls resulted in a different Sum than a single one; got %x, want %x"), moxierun.AsStringer(compositeSum), moxierun.AsStringer(serialSum))
	}
}

func writeToHash(t *testing.T, h hash.Hash, p []byte) {
	t.Helper()
	before := make([]byte, int32(len(p)))
	_ = before
	copy(before, p)
	n, err := h.Write(p)
	_ = n
	_ = err
	if err != nil || n != int32(len(p)) {
		t.Errorf(moxierun.Lit("Write returned error; got (%v, %v), want (nil, %v)"), moxierun.AsErrorStringer(err), moxierun.AsStringerInt32(n), int32(len(p)))
	}
	if !bytes.Equal(p, before) {
		t.Errorf(moxierun.Lit("Write modified input slice; got %x, want %x"), moxierun.AsStringer(p), moxierun.AsStringer(before))
	}
}

func getSum(t *testing.T, h hash.Hash, buff []byte) (out []byte) {
	t.Helper()
	testBuff := make([]byte, int32(len(buff)))
	_ = testBuff
	copy(testBuff, buff)
	sum := h.Sum(buff)
	_ = sum
	testSum := h.Sum(testBuff)
	_ = testSum

	if !bytes.Equal(sum, testSum) {
		t.Errorf(moxierun.Lit("successive calls to Sum yield different results; got %x, want %x"), moxierun.AsStringer(sum), moxierun.AsStringer(testSum))
	}
	return []byte(sum)
}

func newRandReader(t *testing.T) (r io.Reader) {
	seed := func() int64 {
		__moxie_recv := time.Now()
		_ = __moxie_recv
		return __moxie_recv.UnixNano()
	}()
	_ = seed
	t.Logf(moxierun.Lit("Deterministic RNG seed: 0x%x"), moxierun.AsStringerInt64(seed))
	return rand.New(rand.NewSource(seed))
}

//mxtogo:generated stringer
func (v MakeHash) String() string {
	return string("func() hash.Hash")
}
