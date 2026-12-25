package csv

import (
	"moxieout/bufio"
	"moxieout/bytes"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/moxierun"
	"moxieout/unicode"
	"moxieout/unicode/utf8"
)

type ParseError struct {
	StartLine int32
	Line      int32
	Column    int32
	Err       error
}

func (e ParseError) Error() (msg string) {
	if e.Err == ErrFieldCount {
		return string(fmt.Sprintf(moxierun.Lit("record on line %d: %v"), e.Line, e.Err))
	}
	if e.StartLine != e.Line {
		return string(fmt.Sprintf(moxierun.Lit("record on line %d; parse error on line %d, column %d: %v"), e.StartLine, e.Line, e.Column, e.Err))
	}
	return string(fmt.Sprintf(moxierun.Lit("parse error on line %d, column %d: %v"), e.Line, e.Column, e.Err))
}

func (e ParseError) String() (s string) { return string(e.Error()) }

func (e *ParseError) Unwrap() (uerr error) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: csv.(*ParseError).Unwrap called on nil"))
	}
	return e.Err
}

var errInvalidDelim error

func validDelim(r rune) (ok bool) {
	return r != 0 && r != '"' && r != '\r' && r != '\n' && utf8.ValidRune(r) && r != utf8.RuneError
}

type Reader struct {
	Comma            rune
	Comment          rune
	FieldsPerRecord  int32
	LazyQuotes       bool
	TrimLeadingSpace bool
	ReuseRecord      bool
	TrailingComma    bool
	r                *bufio.Reader
	numLine          int32
	offset           int64
	rawBuffer        []byte
	recordBuffer     []byte
	fieldIndexes     []int32
	fieldPositions   []position
	lastRecord       [][]byte
}

func NewReader(r io.Reader) (out *Reader) {
	return &Reader{Comma: ',', r: bufio.NewReader(r)}
}

func (r *Reader) Read() (record [][]byte, err error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: csv.(*Reader).Read called on nil"))
	}
	if r.ReuseRecord {
		record, err = r.readRecord(r.lastRecord)
		r.lastRecord = record
	} else {
		record, err = r.readRecord(nil)
	}
	return moxierun.Clone(record), err
}

func (r *Reader) FieldPos(field int32) (line int32, column int32) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: csv.(*Reader).FieldPos called on nil"))
	}
	if field < 0 || field >= int32(len(r.fieldPositions)) {
		moxierun.Fatal(moxierun.Lit("out of range index passed to FieldPos"))
	}
	p := &r.fieldPositions[field]
	_ = p
	return p.line, p.col
}

func (r *Reader) InputOffset() (off int64) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: csv.(*Reader).InputOffset called on nil"))
	}
	return r.offset
}

type position struct {
	line int32
	col  int32
}

func (r *Reader) ReadAll() (records [][][]byte, err error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: csv.(*Reader).ReadAll called on nil"))
	}
	var record [][]byte
	_ = record
	var rerr error
	_ = rerr
	for {
		record, rerr = r.readRecord(nil)
		if rerr == io.EOF {
			return moxierun.Clone(records), nil
		}
		if rerr != nil {
			return nil, rerr
		}
		records = moxierun.Push(records, record)
	}
	panic("moxie: unreachable")
}

func (r *Reader) readLine() (out []byte, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: csv.(*Reader).readLine called on nil"))
	}
	line, err := r.r.ReadSlice('\n')
	_ = line
	_ = err
	if err == bufio.ErrBufferFull {
		r.rawBuffer = moxierun.Push(moxierun.Resize(r.rawBuffer, 0), line...)
		for err == bufio.ErrBufferFull {
			line, err = r.r.ReadSlice('\n')
			r.rawBuffer = moxierun.Push(r.rawBuffer, line...)
		}
		line = r.rawBuffer
	}
	var readSize int32 = int32(len(line))
	_ = readSize
	if readSize > 0 && err == io.EOF {
		err = nil

		if line[readSize-1] == '\r' {
			line = moxierun.Resize(line, readSize-1)
		}
	}
	r.numLine++
	r.offset += int64(readSize)

	if n := int32(int32(len(line))); n >= 2 && line[n-2] == '\r' && line[n-1] == '\n' {
		line[n-2] = '\n'
		line = moxierun.Resize(line, n-1)
	}
	return []byte(line), err
}

func lengthNL(b []byte) (n int32) {
	if int32(len(b)) > 0 && b[int32(len(b))-1] == '\n' {
		return 1
	}
	return 0
}

func nextRune(b []byte) (out rune) {
	r, _ := utf8.DecodeRune(b)
	_ = r
	return r
}

func nextRuneAt(b []byte, i int32) (out rune) {
	r, _ := utf8.DecodeRuneInStringAt(b, i)
	_ = r
	return r
}

func lengthNLFrom(b []byte, off int32) (n int32) {
	if int32(len(b)) > off && b[int32(len(b))-1] == '\n' {
		return 1
	}
	return 0
}

func (r *Reader) readRecord(dst [][]byte) (out [][]byte, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: csv.(*Reader).readRecord called on nil"))
	}
	if r.Comma == r.Comment || !validDelim(r.Comma) || (r.Comment != 0 && !validDelim(r.Comment)) {
		return nil, errInvalidDelim
	}

	var line []byte
	_ = line
	var errRead error
	_ = errRead
	for errRead == nil {
		line, errRead = r.readLine()
		if r.Comment != 0 && nextRune(line) == r.Comment {
			line = nil
			continue
		}
		if errRead == nil && int32(len(line)) == lengthNL(line) {
			line = nil
			continue
		}
		break
	}
	if errRead == io.EOF {
		return nil, errRead
	}

	t := unicode.NewTables()
	_ = t
	var err error
	_ = err
	var quoteLen int32 = int32(len(moxierun.Lit(`"`)))
	_ = quoteLen
	commaLen := utf8.RuneLen(r.Comma)
	_ = commaLen
	recLine := r.numLine
	_ = recLine
	r.recordBuffer = moxierun.Resize(r.recordBuffer, 0)
	r.fieldIndexes = moxierun.Resize(r.fieldIndexes, 0)
	r.fieldPositions = moxierun.Resize(r.fieldPositions, 0)
	pos := position{line: r.numLine, col: 1}
	_ = pos

	var bidx int32
	_ = bidx
	var fend int32
	_ = fend
	var field []byte
	_ = field
	_ = field
	var col int32
	_ = col
	var fieldPos position
	_ = fieldPos
	var ch rune
	_ = ch
	var sz int32
	_ = sz

	lp := int32(0)
	_ = lp
parseField:
	for {
		if r.TrimLeadingSpace {
			bidx = 0
			for lp+bidx < int32(len(line)) {
				ch, sz = utf8.DecodeRuneInStringAt(line, lp+bidx)
				if !t.IsSpace(ch) {
					break
				}
				bidx += sz
			}
			if lp+bidx >= int32(len(line)) {
				bidx = int32(len(line)) - lp
				pos.col -= lengthNLFrom(line, lp)
			}
			lp += bidx
			pos.col += bidx
		}
		if lp == int32(len(line)) || line[lp] != '"' {

			bidx = bytes.IndexRuneFrom(line, lp, r.Comma)
			fend = int32(len(line)) - lengthNLFrom(line, lp)
			if bidx >= 0 {
				fend = bidx
			}

			if !r.LazyQuotes {
				if j := bytes.IndexByteFrom(line, lp, '"'); j >= 0 && j < fend {
					col = pos.col + (j - lp)
					err = &ParseError{StartLine: recLine, Line: r.numLine, Column: col, Err: ErrBareQuote}
					break parseField
				}
			}
			if fend > lp {
				r.recordBuffer = moxierun.Push(r.recordBuffer, moxierun.Reslice(line, int32(lp), int32(fend))...)
			}
			r.fieldIndexes = moxierun.Push(r.fieldIndexes, int32(len(r.recordBuffer)))
			r.fieldPositions = moxierun.Push(r.fieldPositions, pos)
			if bidx >= 0 {
				pos.col += (bidx - lp) + commaLen
				lp = bidx + commaLen
				continue parseField
			}
			break parseField
		} else {

			fieldPos = pos
			lp += quoteLen
			pos.col += quoteLen
			for {
				bidx = bytes.IndexByteFrom(line, lp, '"')
				if bidx >= 0 {

					if bidx > lp {
						r.recordBuffer = moxierun.Push(r.recordBuffer, moxierun.Reslice(line, int32(lp), int32(bidx))...)
					}
					pos.col += (bidx - lp) + quoteLen
					lp = bidx + quoteLen
					switch rn := nextRuneAt(line, lp); {
					case rn == '"':

						r.recordBuffer = moxierun.Push(r.recordBuffer, '"')
						lp += quoteLen
						pos.col += quoteLen
					case rn == r.Comma:

						lp += commaLen
						pos.col += commaLen
						r.fieldIndexes = moxierun.Push(r.fieldIndexes, int32(len(r.recordBuffer)))
						r.fieldPositions = moxierun.Push(r.fieldPositions, fieldPos)
						continue parseField
					case lengthNLFrom(line, lp) == int32(len(line))-lp:

						r.fieldIndexes = moxierun.Push(r.fieldIndexes, int32(len(r.recordBuffer)))
						r.fieldPositions = moxierun.Push(r.fieldPositions, fieldPos)
						break parseField
					case r.LazyQuotes:

						r.recordBuffer = moxierun.Push(r.recordBuffer, '"')
					default:

						err = &ParseError{StartLine: recLine, Line: r.numLine, Column: pos.col - quoteLen, Err: ErrQuote}
						break parseField
					}
				} else if lp < int32(len(line)) {

					r.recordBuffer = moxierun.Push(r.recordBuffer, moxierun.Reslice(line, int32(lp), int32(len(line)))...)
					if errRead != nil {
						break parseField
					}
					pos.col += int32(len(line)) - lp
					line, errRead = r.readLine()
					lp = 0
					if int32(len(line)) > 0 {
						pos.line++
						pos.col = 1
					}
					if errRead == io.EOF {
						errRead = nil
					}
				} else {

					if !r.LazyQuotes && errRead == nil {
						err = &ParseError{StartLine: recLine, Line: pos.line, Column: pos.col, Err: ErrQuote}
						break parseField
					}
					r.fieldIndexes = moxierun.Push(r.fieldIndexes, int32(len(r.recordBuffer)))
					r.fieldPositions = moxierun.Push(r.fieldPositions, fieldPos)
					break parseField
				}
			}
		}
	}
	if err == nil {
		err = errRead
	}

	str := []byte(r.recordBuffer)
	_ = str
	dst = moxierun.Resize(dst, 0)
	if int32(cap(dst)) < int32(len(r.fieldIndexes)) {
		dst = make([][]byte, int32(len(r.fieldIndexes)))
	}
	dst = moxierun.Resize(dst, int32(len(r.fieldIndexes)))
	var preIdx int32
	_ = preIdx
	for __moxie_i, idx := range r.fieldIndexes {
		_ = __moxie_i
		_ = idx
		var i int32 = int32(__moxie_i)
		_ = i
		dst[i] = moxierun.Reslice(str, int32(preIdx), int32(idx))
		preIdx = idx
	}

	if r.FieldsPerRecord > 0 {
		if int32(len(dst)) != r.FieldsPerRecord && err == nil {
			err = &ParseError{StartLine: recLine, Line: recLine, Column: 1, Err: ErrFieldCount}
		}
	} else if r.FieldsPerRecord == 0 {
		r.FieldsPerRecord = int32(len(dst))
	}
	return moxierun.Clone(dst), err
}

var ErrBareQuote error

var ErrFieldCount error

var ErrQuote error

var ErrTrailingComma error

func init() {
	ErrBareQuote = errors.New(moxierun.Lit("bare \" in non-quoted-field"))
	ErrQuote = errors.New(moxierun.Lit("extraneous or missing \" in quoted-field"))
	ErrFieldCount = errors.New(moxierun.Lit("wrong number of fields"))
	ErrTrailingComma = errors.New(moxierun.Lit("extra delimiter at end of line"))
	errInvalidDelim = errors.New(moxierun.Lit("csv: invalid field or comment delimiter"))
}

//mxtogo:generated stringer
func (v Reader) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v position) String() string {
	return string(moxierun.Render(v))
}
