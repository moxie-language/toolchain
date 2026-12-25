package metrics

import "moxieout/moxierun"

type Description struct {
	Name        []byte
	Description []byte
	Kind        ValueKind
	Cumulative  bool
}

func All() (out []Description) { return nil }

type Float64Histogram struct {
	Counts  []uint64
	Buckets []float64
}

type Sample struct {
	Name  []byte
	Value Value
}

func Read(m []Sample) {
}

type Value struct {
}

func (v Value) Float64() (out float64) { return 0 }

func (v Value) Float64Histogram() (out *Float64Histogram) { return nil }

func (v Value) Kind() (out ValueKind) { return KindBad }

func (v Value) Uint64() (out uint64) { return 0 }

type ValueKind int32

const (
	KindBad              ValueKind = 0
	KindUint64                     = ValueKind(1)
	KindFloat64                    = ValueKind(2)
	KindFloat64Histogram           = ValueKind(3)
)
//mxtogo:generated stringer
func (v Description) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v Float64Histogram) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v Sample) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v Value) String() string {
	return string(moxierun.Render(v))
}
