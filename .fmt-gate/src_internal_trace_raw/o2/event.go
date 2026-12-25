package raw

import (
	"moxieout/bytes"
	"moxieout/encoding/binary"
	"moxieout/moxierun"
	"moxieout/strconv"

	"moxieout/internal/trace/tracev2"
	"moxieout/internal/trace/version"
)

type Event struct {
	Version version.Version
	Ev      tracev2.EventType
	Args    []uint64
	Data    []byte
}

func (e Event) String() (out string) {
	spec := func() []tracev2.EventSpec {
		__moxie_recv := (&e.Version)
		_ = __moxie_recv
		return __moxie_recv.Specs()
	}()[e.Ev]
	_ = spec
	var s bytes.Buffer
	_ = s
	s.WriteString(spec.Name)
	for __moxie_i := range spec.Args {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		s.WriteString(moxierun.Lit(" "))
		s.WriteString(spec.Args[i])
		s.WriteString(moxierun.Lit("="))
		s.WriteString(strconv.FormatUint(e.Args[i], 10))
	}
	if spec.IsStack {
		frames := moxierun.Reslice(e.Args, int32(int32(len(spec.Args))), int32(len(e.Args)))
		_ = frames
		for i := int32(0); i < int32(len(frames)); i++ {
			if i%4 == 0 {
				s.WriteString(moxierun.Lit("\n\t"))
			} else {
				s.WriteString(moxierun.Lit(" "))
			}
			ff := _frameFields()
			_ = ff
			s.WriteString(ff[i%4])
			s.WriteString(moxierun.Lit("="))
			s.WriteString(strconv.FormatUint(frames[i], 10))
		}
	}
	if !moxierun.BytesEqual(e.Data, nil) {
		s.WriteString(moxierun.Lit("\n\tdata="))
		s.WriteString(strconv.Quote(e.Data))
	}
	return string(s.String())
}

func (e *Event) EncodedSize() (size int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: raw.(*Event).EncodedSize called on nil"))
	}
	size = 1
	buf := make([]byte, binary.MaxVarintLen64)
	_ = buf
	for _, arg := range e.Args {
		_ = arg
		size += binary.PutUvarint(moxierun.Reslice(buf, int32(0), int32(len(buf))), arg)
	}
	spec := func() []tracev2.EventSpec {
		__moxie_recv := (&e.Version)
		_ = __moxie_recv
		return __moxie_recv.Specs()
	}()[e.Ev]
	_ = spec
	if spec.HasData {
		size += binary.PutUvarint(moxierun.Reslice(buf, int32(0), int32(len(buf))), uint64(int32(len(e.Data))))
		size += int32(len(e.Data))
	}
	return size
}
