package dwarf

import (
	"moxieout/encoding/binary"
	"moxieout/errors"
	"moxieout/moxierun"
)

type Data struct {
	abbrev      []byte
	aranges     []byte
	frame       []byte
	info        []byte
	line        []byte
	pubnames    []byte
	ranges      []byte
	str         []byte
	addr        []byte
	lineStr     []byte
	strOffsets  []byte
	rngLists    []byte
	abbrevCache map[uint64]map[uint32]abbrev
	bigEndian   bool
	order       binary.ByteOrder
	typeCache   map[Offset]Type
	typeSigs    map[uint64]*typeUnit
	unit        []unit
}

var errSegmentSelector error

func New(abbrevData []byte, aranges []byte, frame []byte, info []byte, line []byte, pubnames []byte, ranges []byte, str []byte) (_r0 *Data, _r1 error) {
	d := &Data{abbrev: abbrevData, aranges: aranges, frame: frame, info: info, line: line, pubnames: pubnames, ranges: ranges, str: str, abbrevCache: map[uint64]map[uint32]abbrev{}, typeCache: map[Offset]Type{}, typeSigs: map[uint64]*typeUnit{}}
	_ = d

	if int32(len(d.info)) < 6 {
		return nil, &DecodeError{moxierun.Lit("info"), Offset(int32(len(d.info))), moxierun.Lit("too short")}
	}
	var offset int32 = 4
	_ = offset
	if d.info[0] == 0xff && d.info[1] == 0xff && d.info[2] == 0xff && d.info[3] == 0xff {
		if int32(len(d.info)) < 14 {
			return nil, &DecodeError{moxierun.Lit("info"), Offset(int32(len(d.info))), moxierun.Lit("too short")}
		}
		offset = 12
	}

	x, y := d.info[offset], d.info[offset+1]
	_ = x
	_ = y
	switch {
	case x == 0 && y == 0:
		return nil, &DecodeError{moxierun.Lit("info"), 4, moxierun.Lit("unsupported version 0")}
	case x == 0:
		d.bigEndian = true
		d.order = binary.BigEndian()
	case y == 0:
		d.bigEndian = false
		d.order = binary.LittleEndian()
	default:
		return nil, &DecodeError{moxierun.Lit("info"), 4, moxierun.Lit("cannot determine byte order")}
	}
	u, err := d.parseUnits()
	_ = u
	_ = err
	if err != nil {
		return nil, err
	}
	d.unit = u
	return d, nil
}

func (d *Data) AddTypes(name []byte, types []byte) (_r0 error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*Data).AddTypes called on nil"))
	}
	return d.parseTypes(name, types)
}

func (d *Data) AddSection(name []byte, contents []byte) (_r0 error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: dwarf.(*Data).AddSection called on nil"))
	}
	var err error
	_ = err
	switch {
	case moxierun.BytesEqual(name, moxierun.Lit(".debug_addr")):
		d.addr = contents
	case moxierun.BytesEqual(name, moxierun.Lit(".debug_line_str")):
		d.lineStr = contents
	case moxierun.BytesEqual(name, moxierun.Lit(".debug_str_offsets")):
		d.strOffsets = contents
	case moxierun.BytesEqual(name, moxierun.Lit(".debug_rnglists")):
		d.rngLists = contents
	}

	return err
}

func init() {
	errSegmentSelector = errors.New(moxierun.Lit("non-zero segment_selector size not supported"))
	ErrUnknownPC = errors.New(moxierun.Lit("ErrUnknownPC"))
}

//mxtogo:generated stringer
func (v Data) String() string {
	return string(moxierun.Render(v))
}
