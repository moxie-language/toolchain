package flate

import "moxieout/moxierun"

type dictDecoder struct {
	hist  []byte
	wrPos int32
	rdPos int32
	full  bool
}

func (dd *dictDecoder) init(size int32, dict []byte) {
	if dd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*dictDecoder).init called on nil"))
	}
	*dd = dictDecoder{hist: dd.hist}
	if int32(cap(dd.hist)) < size {
		dd.hist = make([]byte, size)
	}
	dd.hist = moxierun.Resize(dd.hist, size)
	if int32(len(dict)) > int32(len(dd.hist)) {
		dict = moxierun.Reslice(dict, int32(int32(len(dict))-int32(len(dd.hist))), int32(len(dict)))
	}
	dd.wrPos = int32(copy(dd.hist, dict))
	if dd.wrPos == int32(len(dd.hist)) {
		dd.wrPos = 0
		dd.full = true
	}
	dd.rdPos = dd.wrPos
}

func (dd *dictDecoder) histSize() (n int32) {
	if dd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*dictDecoder).histSize called on nil"))
	}
	if dd.full {
		return int32(len(dd.hist))
	}
	return dd.wrPos
}

func (dd *dictDecoder) availRead() (n int32) {
	if dd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*dictDecoder).availRead called on nil"))
	}
	return dd.wrPos - dd.rdPos
}

func (dd *dictDecoder) availWrite() (n int32) {
	if dd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*dictDecoder).availWrite called on nil"))
	}
	return int32(len(dd.hist)) - dd.wrPos
}

func (dd *dictDecoder) writeSlice() (s []byte) {
	if dd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*dictDecoder).writeSlice called on nil"))
	}
	return []byte(moxierun.Reslice(dd.hist, int32(dd.wrPos), int32(len(dd.hist))))
}

func (dd *dictDecoder) writeMark(cnt int32) {
	if dd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*dictDecoder).writeMark called on nil"))
	}
	dd.wrPos += cnt
}

func (dd *dictDecoder) writeByte(c byte) {
	if dd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*dictDecoder).writeByte called on nil"))
	}
	dd.hist[dd.wrPos] = c
	dd.wrPos++
}

func (dd *dictDecoder) writeCopy(dist int32, length int32) (n int32) {
	if dd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*dictDecoder).writeCopy called on nil"))
	}
	dstBase := dd.wrPos
	_ = dstBase
	dstPos := dstBase
	_ = dstPos
	srcPos := dstPos - dist
	_ = srcPos
	endPos := dstPos + length
	_ = endPos
	if endPos > int32(len(dd.hist)) {
		endPos = int32(len(dd.hist))
	}

	if srcPos < 0 {
		srcPos += int32(len(dd.hist))
		for dstPos < endPos && srcPos < int32(len(dd.hist)) {
			dd.hist[dstPos] = dd.hist[srcPos]
			dstPos++
			srcPos++
		}
		srcPos = 0
	}

	for dstPos < endPos {

		dd.hist[dstPos] = dd.hist[srcPos]
		dstPos++
		srcPos++
	}
	dd.wrPos = dstPos
	return dstPos - dstBase
}

func (dd *dictDecoder) tryWriteCopy(dist int32, length int32) (n int32) {
	if dd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*dictDecoder).tryWriteCopy called on nil"))
	}
	dstPos := dd.wrPos
	_ = dstPos
	endPos := dstPos + length
	_ = endPos
	if dstPos < dist || endPos > int32(len(dd.hist)) {
		return 0
	}
	dstBase := dstPos
	_ = dstBase
	srcPos := dstPos - dist
	_ = srcPos

	for dstPos < endPos {
		dd.hist[dstPos] = dd.hist[srcPos]
		dstPos++
		srcPos++
	}
	dd.wrPos = dstPos
	return dstPos - dstBase
}

func (dd *dictDecoder) readFlush() (toReadOut []byte) {
	if dd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*dictDecoder).readFlush called on nil"))
	}
	toRead := moxierun.Reslice(dd.hist, int32(dd.rdPos), int32(dd.wrPos))
	_ = toRead
	dd.rdPos = dd.wrPos
	if dd.wrPos == int32(len(dd.hist)) {
		dd.wrPos, dd.rdPos = 0, 0
		dd.full = true
	}
	return []byte(toRead)
}
//mxtogo:generated stringer
func (v dictDecoder) String() string {
	return string(moxierun.Render(v))
}
