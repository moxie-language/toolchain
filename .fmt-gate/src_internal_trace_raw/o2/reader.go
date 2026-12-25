package raw

import (
	"moxieout/bufio"
	"moxieout/encoding/binary"
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/moxierun"

	"moxieout/internal/trace/tracev2"
	"moxieout/internal/trace/version"
)

type Reader struct {
	r     *bufio.Reader
	v     version.Version
	specs []tracev2.EventSpec
}

func NewReader(r io.Reader) (rr *Reader, rerr error) {
	br := bufio.NewReader(r)
	_ = br
	v, err := version.ReadHeader(br)
	_ = v
	_ = err
	if err != nil {
		return nil, err
	}
	return &Reader{r: br, v: v, specs: func() []tracev2.EventSpec {
		__moxie_recv := (&v)
		_ = __moxie_recv
		return __moxie_recv.Specs()
	}()}, nil
}

func (r *Reader) Version() (v version.Version) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: raw.(*Reader).Version called on nil"))
	}
	return r.v
}

func (r *Reader) ReadEvent() (ev Event, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: raw.(*Reader).ReadEvent called on nil"))
	}
	evb, err := r.r.ReadByte()
	_ = evb
	_ = err
	if err == io.EOF {
		return moxierun.Clone(Event{}), io.EOF
	}
	if err != nil {
		return moxierun.Clone(Event{}), err
	}
	if int32(evb) >= int32(len(r.specs)) || evb == 0 {
		return moxierun.Clone(Event{}), fmt.Errorf(moxierun.Lit("invalid event type: %d"), evb)
	}
	typ := tracev2.EventType(evb)
	_ = typ
	spec := r.specs[typ]
	_ = spec
	args, err := r.readArgs(int32(len(spec.Args)))
	_ = args
	_ = err
	if err != nil {
		return moxierun.Clone(Event{}), err
	}
	if spec.IsStack {
		n := int32(args[1])
		_ = n
		for i := int32(0); i < n; i++ {

			frame, ferr := r.readArgs(4)
			_ = frame
			_ = ferr
			if ferr != nil {
				return moxierun.Clone(Event{}), ferr
			}
			args = moxierun.Push(args, frame...)
		}
	}
	var data []byte
	_ = data
	if spec.HasData {
		data, err = r.readData()
		if err != nil {
			return moxierun.Clone(Event{}), err
		}
	}
	return moxierun.Clone(Event{Version: r.v, Ev: typ, Args: args, Data: data}), nil
}

func (r *Reader) readArgs(n int32) (args []uint64, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: raw.(*Reader).readArgs called on nil"))
	}
	for i := int32(0); i < n; i++ {
		val, err := binary.ReadUvarint(r.r)
		_ = val
		_ = err
		if err != nil {
			return nil, err
		}
		args = moxierun.Push(args, val)
	}
	return moxierun.Clone(args), nil
}

func (r *Reader) readData() (data []byte, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: raw.(*Reader).readData called on nil"))
	}
	n, err := binary.ReadUvarint(r.r)
	_ = n
	_ = err
	if err != nil {
		return nil, err
	}
	for i := int32(0); i < int32(n); i++ {
		b, berr := r.r.ReadByte()
		_ = b
		_ = berr
		if berr != nil {
			return nil, berr
		}
		data = moxierun.Push(data, b)
	}
	return []byte(data), nil
}

//mxtogo:generated stringer
func (v Reader) String() string {
	return string(moxierun.Render(v))
}
