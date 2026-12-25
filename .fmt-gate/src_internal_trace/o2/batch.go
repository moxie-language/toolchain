package trace

import (
	"moxieout/bytes"
	"moxieout/encoding/binary"
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/moxierun"

	"moxieout/internal/trace/tracev2"
	"moxieout/internal/trace/version"
)

type timestamp uint64

type batch struct {
	m    ThreadID
	time timestamp
	data []byte
	exp  tracev2.Experiment
}

func (b *batch) isStringsBatch() (okay bool) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*batch).isStringsBatch called on nil"))
	}
	return b.exp == tracev2.NoExperiment && int32(len(b.data)) > 0 && tracev2.EventType(b.data[0]) == tracev2.EvStrings
}

func (b *batch) isStacksBatch() (okay bool) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*batch).isStacksBatch called on nil"))
	}
	return b.exp == tracev2.NoExperiment && int32(len(b.data)) > 0 && tracev2.EventType(b.data[0]) == tracev2.EvStacks
}

func (b *batch) isCPUSamplesBatch() (okay bool) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*batch).isCPUSamplesBatch called on nil"))
	}
	return b.exp == tracev2.NoExperiment && int32(len(b.data)) > 0 && tracev2.EventType(b.data[0]) == tracev2.EvCPUSamples
}

func (b *batch) isSyncBatch(ver version.Version) (okay bool) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*batch).isSyncBatch called on nil"))
	}
	return (b.exp == tracev2.NoExperiment && int32(len(b.data)) > 0) && ((tracev2.EventType(b.data[0]) == tracev2.EvFrequency && ver < version.Go125) || (tracev2.EventType(b.data[0]) == tracev2.EvSync && ver >= version.Go125))
}

func readBatch(r interface {
	io.Reader
	io.ByteReader
}) (out batch, g uint64, rerr error) {

	b, err := r.ReadByte()
	_ = b
	_ = err
	if err != nil {
		return moxierun.Clone(batch{}), 0, err
	}
	if typ := tracev2.EventType(b); typ != tracev2.EvEventBatch && typ != tracev2.EvExperimentalBatch {
		return moxierun.Clone(batch{}), 0, fmt.Errorf(moxierun.Lit("expected batch event, got event %d"), typ)
	}

	exp := tracev2.NoExperiment
	_ = exp
	if tracev2.EventType(b) == tracev2.EvExperimentalBatch {
		e, xerr := r.ReadByte()
		_ = e
		_ = xerr
		if xerr != nil {
			return moxierun.Clone(batch{}), 0, xerr
		}
		exp = tracev2.Experiment(e)
	}

	gen, err := binary.ReadUvarint(r)
	_ = gen
	_ = err
	if err != nil {
		return moxierun.Clone(batch{}), gen, fmt.Errorf(moxierun.Lit("error reading batch gen: %w"), err)
	}
	m, err := binary.ReadUvarint(r)
	_ = m
	_ = err
	if err != nil {
		return moxierun.Clone(batch{}), gen, fmt.Errorf(moxierun.Lit("error reading batch M ID: %w"), err)
	}
	ts, err := binary.ReadUvarint(r)
	_ = ts
	_ = err
	if err != nil {
		return moxierun.Clone(batch{}), gen, fmt.Errorf(moxierun.Lit("error reading batch timestamp: %w"), err)
	}

	size, err := binary.ReadUvarint(r)
	_ = size
	_ = err
	if err != nil {
		return moxierun.Clone(batch{}), gen, fmt.Errorf(moxierun.Lit("error reading batch size: %w"), err)
	}
	if size > uint64(tracev2.MaxBatchSize) {
		return moxierun.Clone(batch{}), gen, fmt.Errorf(moxierun.Lit("invalid batch size %d, maximum is %d"), size, tracev2.MaxBatchSize)
	}

	var data bytes.Buffer
	_ = data
	data.Grow(int32(size))
	n, err := io.CopyN(&data, r, int64(size))
	_ = n
	_ = err
	if n != int64(size) {
		return moxierun.Clone(batch{}), gen, fmt.Errorf(moxierun.Lit("failed to read full batch: read %d but wanted %d"), n, size)
	}
	if err != nil {
		return moxierun.Clone(batch{}), gen, fmt.Errorf(moxierun.Lit("copying batch data: %w"), err)
	}

	return moxierun.Clone(batch{m: ThreadID(m), time: timestamp(ts), data: data.Bytes(), exp: exp}), gen, nil
}

//mxtogo:generated stringer
func (v batch) String() string {
	return string(moxierun.Render(v))
}
