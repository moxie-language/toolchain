package tar

import (
	"moxieout/bytes"
	"moxieout/io"
	"moxieout/moxierun"
	"moxieout/strconv"
	"moxieout/time"
	"unsafe"
)

type Reader struct {
	r    io.Reader
	pad  int64
	curr fileReader
	blk  block
	err  error
}

type fileReader interface {
	io.Reader
	fileState
	WriteTo(io.Writer) (int64, error)
}

func NewReader(r io.Reader) (out *Reader) {
	return &Reader{r: r, curr: &regFileReader{r, 0}, blk: make(block, blockSize)}
}

func (tr *Reader) Next() (h *Header, rerr error) {
	if tr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*Reader).Next called on nil"))
	}
	if tr.err != nil {
		return nil, tr.err
	}
	hdr, err := tr.next()
	_ = hdr
	_ = err
	tr.err = err
	return hdr, err
}

func (tr *Reader) next() (h *Header, rerr error) {
	if tr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*Reader).next called on nil"))
	}
	var paxHdrs map[string][]byte
	_ = paxHdrs
	var gnuLongName, gnuLongLink []byte
	_ = gnuLongName
	_ = gnuLongLink
	var err error
	_ = err
	var hdr *Header
	_ = hdr
	var rawHdr block
	_ = rawHdr
	var realname []byte
	_ = realname
	var p parser
	_ = p

	format := FormatUSTAR | FormatPAX | FormatGNU
	_ = format
	for {

		err = discard(tr.r, tr.curr.physicalRemaining())
		if err != nil {
			return nil, err
		}
		_, err = tryReadFull(tr.r, unsafe.Slice(&tr.blk[0], tr.pad))
		if err != nil {
			return nil, err
		}
		tr.pad = 0
		hdr, rawHdr, err = tr.readHeader()
		if err != nil {
			return nil, err
		}
		err = tr.handleRegularFile(hdr)
		if err != nil {
			return nil, err
		}
		format.mayOnlyBe(hdr.Format)

		switch hdr.Typeflag {
		case TypeXHeader, TypeXGlobalHeader:
			format.mayOnlyBe(FormatPAX)
			paxHdrs, err = parsePAX(tr)
			if err != nil {
				return nil, err
			}
			if hdr.Typeflag == TypeXGlobalHeader {
				mergePAX(hdr, paxHdrs)
				return &Header{Name: hdr.Name, Typeflag: hdr.Typeflag, Xattrs: hdr.Xattrs, PAXRecords: hdr.PAXRecords, Format: format}, nil
			}
			continue
		case TypeGNULongName, TypeGNULongLink:
			format.mayOnlyBe(FormatGNU)
			realname, err = readSpecialFile(tr)
			if err != nil {
				return nil, err
			}
			switch hdr.Typeflag {
			case TypeGNULongName:
				gnuLongName = []byte(p.parseString(realname))
			case TypeGNULongLink:
				gnuLongLink = []byte(p.parseString(realname))
			}
			continue
		default:

			err = mergePAX(hdr, paxHdrs)
			if err != nil {
				return nil, err
			}
			if int32(len(gnuLongName)) != 0 {
				hdr.Name = gnuLongName
			}
			if int32(len(gnuLongLink)) != 0 {
				hdr.Linkname = gnuLongLink
			}
			if hdr.Typeflag == TypeRegA {
				if bytes.HasSuffix(hdr.Name, moxierun.Lit("/")) {
					hdr.Typeflag = TypeDir
				} else {
					hdr.Typeflag = TypeReg
				}
			}

			err = tr.handleRegularFile(hdr)
			if err != nil {
				return nil, err
			}

			err = tr.handleSparseFile(hdr, rawHdr)
			if err != nil {
				return nil, err
			}

			if format.has(FormatUSTAR) && format.has(FormatPAX) {
				format.mayOnlyBe(FormatUSTAR)
			}
			hdr.Format = format
			return hdr, nil
		}
	}
	panic("moxie: unreachable")
}

func (tr *Reader) handleRegularFile(hdr *Header) (rerr error) {
	if tr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*Reader).handleRegularFile called on nil"))
	}
	nb := hdr.Size
	_ = nb
	if isHeaderOnlyType(hdr.Typeflag) {
		nb = 0
	}
	if nb < 0 {
		return ErrHeader
	}
	tr.pad = blockPadding(nb)
	tr.curr = &regFileReader{r: tr.r, nb: nb}
	return nil
}

func (tr *Reader) handleSparseFile(hdr *Header, rawHdr block) (rerr error) {
	if tr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*Reader).handleSparseFile called on nil"))
	}
	var spd []sparseEntry
	_ = spd
	var err error
	_ = err
	if hdr.Typeflag == TypeGNUSparse {
		spd, err = tr.readOldGNUSparseMap(hdr, rawHdr)
	} else {
		spd, err = tr.readGNUSparsePAXHeaders(hdr)
	}

	if err == nil && spd != nil {
		if isHeaderOnlyType(hdr.Typeflag) || !validateSparseEntries(spd, hdr.Size) {
			return ErrHeader
		}
		sph := invertSparseEntries(spd, hdr.Size)
		_ = sph
		tr.curr = &sparseFileReader{tr.curr, sph, 0}
	}
	return err
}

func (tr *Reader) readGNUSparsePAXHeaders(hdr *Header) (spd []sparseEntry, rerr error) {
	if tr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*Reader).readGNUSparsePAXHeaders called on nil"))
	}

	var is1x0 bool
	_ = is1x0
	major, minor := hdr.PAXRecords[string(paxGNUSparseMajor)], hdr.PAXRecords[string(paxGNUSparseMinor)]
	_ = major
	_ = minor
	switch {
	case moxierun.BytesEqual(major, moxierun.Lit("0")) && (moxierun.BytesEqual(minor, moxierun.Lit("0")) || moxierun.BytesEqual(minor, moxierun.Lit("1"))):
		is1x0 = false
	case moxierun.BytesEqual(major, moxierun.Lit("1")) && moxierun.BytesEqual(minor, moxierun.Lit("0")):
		is1x0 = true
	case int32(len(major)) != 0 || int32(len(minor)) != 0:
		return nil, nil
	case !moxierun.BytesEqual(hdr.PAXRecords[string(paxGNUSparseMap)], moxierun.Lit("")):
		is1x0 = false
	default:
		return nil, nil
	}
	hdr.Format.mayOnlyBe(FormatPAX)

	if name := hdr.PAXRecords[string(paxGNUSparseName)]; int32(len(name)) != 0 {
		hdr.Name = name
	}
	size := hdr.PAXRecords[string(paxGNUSparseSize)]
	_ = size
	if int32(len(size)) == 0 {
		size = hdr.PAXRecords[string(paxGNUSparseRealSize)]
	}
	if int32(len(size)) != 0 {
		n, err := strconv.ParseInt(size, 10, 64)
		_ = n
		_ = err
		if err != nil {
			return nil, ErrHeader
		}
		hdr.Size = n
	}

	if is1x0 {
		return readGNUSparseMap1x0(tr.curr)
	}
	return readGNUSparseMap0x1(hdr.PAXRecords)
}

func mergePAX(hdr *Header, paxHdrs map[string][]byte) (err error) {
	for _, k := range moxierun.SortedKeys(paxHdrs) {
		_ = k
		v := paxHdrs[k]
		_ = v
		if int32(len(v)) == 0 {
			continue
		}
		var id64 int64
		_ = id64
		switch {
		case moxierun.BytesEqual([]byte(k), paxPath):
			hdr.Name = v
		case moxierun.BytesEqual([]byte(k), paxLinkpath):
			hdr.Linkname = v
		case moxierun.BytesEqual([]byte(k), paxUname):
			hdr.Uname = v
		case moxierun.BytesEqual([]byte(k), paxGname):
			hdr.Gname = v
		case moxierun.BytesEqual([]byte(k), paxUid):
			id64, err = strconv.ParseInt(v, 10, 64)
			hdr.Uid = int32(id64)
		case moxierun.BytesEqual([]byte(k), paxGid):
			id64, err = strconv.ParseInt(v, 10, 64)
			hdr.Gid = int32(id64)
		case moxierun.BytesEqual([]byte(k), paxAtime):
			hdr.AccessTime, err = parsePAXTime(v)
		case moxierun.BytesEqual([]byte(k), paxMtime):
			hdr.ModTime, err = parsePAXTime(v)
		case moxierun.BytesEqual([]byte(k), paxCtime):
			hdr.ChangeTime, err = parsePAXTime(v)
		case moxierun.BytesEqual([]byte(k), paxSize):
			hdr.Size, err = strconv.ParseInt(v, 10, 64)
		default:
			if bytes.HasPrefix([]byte(k), paxSchilyXattr) {
				if hdr.Xattrs == nil {
					hdr.Xattrs = map[string][]byte{}
				}
				hdr.Xattrs[string(k[int32(len(paxSchilyXattr)):])] = v
			}
		}
		if err != nil {
			return ErrHeader
		}
	}

	hdr.PAXRecords = paxHdrs
	return nil
}

func parsePAX(r io.Reader) (out map[string][]byte, rerr error) {
	buf, err := readSpecialFile(r)
	_ = buf
	_ = err
	if err != nil {
		return nil, err
	}
	sbuf := []byte(buf)
	_ = sbuf

	var sparseMap [][]byte
	_ = sparseMap
	paxHdrs := map[string][]byte{}
	_ = paxHdrs
	for int32(len(sbuf)) > 0 {
		var key, value, residual []byte
		_ = key
		_ = value
		_ = residual
		key, value, residual, err = parsePAXRecord(sbuf)
		if err != nil {
			return nil, ErrHeader
		}
		sbuf = residual
		switch {
		case moxierun.BytesEqual(key,
			paxGNUSparseOffset), moxierun.BytesEqual(key,
			paxGNUSparseNumBytes):

			if (int32(len(sparseMap))%2 == 0 && !moxierun.BytesEqual(key, paxGNUSparseOffset)) || (int32(len(sparseMap))%2 == 1 && !moxierun.BytesEqual(key, paxGNUSparseNumBytes)) || bytes.Contains(value, moxierun.Lit(",")) {
				return nil, ErrHeader
			}
			sparseMap = moxierun.Push(sparseMap, value)
		default:
			paxHdrs[string(key)] = value
		}
	}
	if int32(len(sparseMap)) > 0 {
		paxHdrs[string(paxGNUSparseMap)] = bytes.Join(sparseMap, moxierun.Lit(","))
	}
	return moxierun.Clone(paxHdrs), nil
}

func (tr *Reader) readHeader() (h *Header, raw block, rerr error) {
	if tr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*Reader).readHeader called on nil"))
	}

	if _, err := io.ReadFull(tr.r, unsafe.Slice(&tr.blk[0], blockSize)); err != nil {
		return nil, nil, err
	}
	if bytes.Equal(moxierun.Reslice(tr.blk, int32(0), int32(len(tr.blk))), _zeroBlock()) {
		if _, err := io.ReadFull(tr.r, unsafe.Slice(&tr.blk[0], blockSize)); err != nil {
			return nil, nil, err
		}
		if bytes.Equal(moxierun.Reslice(tr.blk, int32(0), int32(len(tr.blk))), _zeroBlock()) {
			return nil, nil, io.EOF
		}
		return nil, nil, ErrHeader
	}

	format := tr.blk.getFormat()
	_ = format
	if format == FormatUnknown {
		return nil, nil, ErrHeader
	}
	var p parser
	_ = p
	hdr := &Header{}
	_ = hdr

	v7 := tr.blk.toV7()
	_ = v7
	hdr.Typeflag = v7.typeFlag()[0]
	hdr.Name = []byte(p.parseString(v7.name()))
	hdr.Linkname = []byte(p.parseString(v7.linkName()))
	hdr.Size = p.parseNumeric(v7.size())
	hdr.Mode = p.parseNumeric(v7.mode())
	hdr.Uid = int32(p.parseNumeric(v7.uid()))
	hdr.Gid = int32(p.parseNumeric(v7.gid()))
	hdr.ModTime = time.Unix(p.parseNumeric(v7.modTime()), 0)

	if format > formatV7 {
		ustar := tr.blk.toUSTAR()
		_ = ustar
		hdr.Uname = []byte(p.parseString(ustar.userName()))
		hdr.Gname = []byte(p.parseString(ustar.groupName()))
		hdr.Devmajor = p.parseNumeric(ustar.devMajor())
		hdr.Devminor = p.parseNumeric(ustar.devMinor())
		var prefix []byte
		_ = prefix
		switch {
		case format.has(FormatUSTAR | FormatPAX):
			hdr.Format = format
			prefix = []byte(p.parseString(ustar.prefix()))

			if bytes.IndexFunc(moxierun.Reslice(tr.blk, int32(0), int32(len(tr.blk))), notASCII) >= 0 {
				hdr.Format = FormatUnknown
			}
			if !(nulTerminated(v7.size()) && nulTerminated(v7.mode()) && nulTerminated(v7.uid()) && nulTerminated(v7.gid()) && nulTerminated(v7.modTime()) && nulTerminated(ustar.devMajor()) && nulTerminated(ustar.devMinor())) {
				hdr.Format = FormatUnknown
			}
		case format.has(formatSTAR):
			star := tr.blk.toSTAR()
			prefix = []byte(p.parseString(star.prefix()))
			hdr.AccessTime = time.Unix(p.parseNumeric(star.accessTime()), 0)
			hdr.ChangeTime = time.Unix(p.parseNumeric(star.changeTime()), 0)
		case format.has(FormatGNU):
			hdr.Format = format
			var p2 parser
			gnu := tr.blk.toGNU()
			if b := gnu.accessTime(); b[0] != 0 {
				hdr.AccessTime = time.Unix(p2.parseNumeric(b), 0)
			}
			if b := gnu.changeTime(); b[0] != 0 {
				hdr.ChangeTime = time.Unix(p2.parseNumeric(b), 0)
			}

			if p2.err != nil {
				hdr.AccessTime, hdr.ChangeTime = time.Time{}, time.Time{}
				if s := []byte(p.parseString(ustar.prefix())); isASCII(s) {
					prefix = []byte(s)
				}
				hdr.Format = FormatUnknown
			}
		}
		if int32(len(prefix)) > 0 {
			hdr.Name = moxierun.ConcatN([][]byte{[]byte(prefix), moxierun.Lit("/"), []byte(hdr.Name)})
		}
	}
	return hdr, moxierun.Clone(tr.blk), p.err
}

func (tr *Reader) readOldGNUSparseMap(hdr *Header, blk block) (out []sparseEntry, rerr error) {
	if tr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*Reader).readOldGNUSparseMap called on nil"))
	}

	if blk.getFormat() != FormatGNU {
		return nil, ErrHeader
	}
	hdr.Format.mayOnlyBe(FormatGNU)
	var p parser
	_ = p
	hdr.Size = p.parseNumeric(func() []byte {
		__moxie_recv := blk.toGNU()
		_ = __moxie_recv
		return __moxie_recv.realSize()
	}())
	if p.err != nil {
		return nil, p.err
	}
	s := func() []byte {
		__moxie_recv := blk.toGNU()
		_ = __moxie_recv
		return __moxie_recv.sparse()
	}()
	_ = s
	spd := make([]sparseEntry, 0, sparseArrayMaxEntries(s))
	_ = spd
	for {
		for i := int32(0); i < sparseArrayMaxEntries(s); i++ {

			if sparseElemOffset(sparseArrayEntry(s, i))[0] == 0x00 {
				break
			}
			offset := p.parseNumeric(sparseElemOffset(sparseArrayEntry(s, i)))
			_ = offset
			length := p.parseNumeric(sparseElemLength(sparseArrayEntry(s, i)))
			_ = length
			if p.err != nil {
				return nil, p.err
			}
			spd = moxierun.Push(spd, sparseEntry{Offset: offset, Length: length})
		}
		if sparseArrayIsExtended(s)[0] > 0 {

			if _, err := mustReadFull(tr.r, unsafe.Slice(&blk[0], blockSize)); err != nil {
				return nil, err
			}
			s = blk.toSparse()
			continue
		}
		return moxierun.Clone(spd), nil
	}
	panic("moxie: unreachable")
}

type sparseMapReader struct {
	r          io.Reader
	cntNewline int64
	buf        bytes.Buffer
	blk        block
	totalSize  int32
}

func (sr *sparseMapReader) feedTokens(n int64) (rerr error) {
	if sr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*sparseMapReader).feedTokens called on nil"))
	}
	var err error
	_ = err
	for sr.cntNewline < n {
		sr.totalSize += int32(len(sr.blk))
		if sr.totalSize > maxSpecialFileSize {
			return errSparseTooLong
		}
		_, err = mustReadFull(sr.r, unsafe.Slice(&sr.blk[0], blockSize))
		if err != nil {
			return err
		}
		sr.buf.Write(moxierun.Reslice(sr.blk, int32(0), int32(len(sr.blk))))
		for _, c := range sr.blk {
			_ = c
			if c == '\n' {
				sr.cntNewline++
			}
		}
	}
	return nil
}

func (sr *sparseMapReader) nextToken() (tok []byte) {
	if sr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*sparseMapReader).nextToken called on nil"))
	}
	sr.cntNewline--
	tok, _ = sr.buf.ReadString('\n')
	return []byte(bytes.TrimRight(tok, moxierun.Lit("\n")))
}

func readGNUSparseMap1x0(r io.Reader) (out []sparseEntry, rerr error) {
	sr := sparseMapReader{blk: make(block, blockSize)}
	_ = sr
	sr.r = r

	if err := sr.feedTokens(1); err != nil {
		return nil, err
	}
	numEntries, perr := strconv.ParseInt(sr.nextToken(), 10, 0)
	_ = numEntries
	_ = perr
	if perr != nil || numEntries < 0 || int32(2*numEntries) < int32(numEntries) {
		return nil, ErrHeader
	}

	if err := sr.feedTokens(2 * numEntries); err != nil {
		return nil, err
	}
	spd := make([]sparseEntry, 0, numEntries)
	_ = spd
	for i := int64(0); i < numEntries; i++ {
		offset, err1 := strconv.ParseInt(sr.nextToken(), 10, 64)
		_ = offset
		_ = err1
		length, err2 := strconv.ParseInt(sr.nextToken(), 10, 64)
		_ = length
		_ = err2
		if err1 != nil || err2 != nil {
			return nil, ErrHeader
		}
		spd = moxierun.Push(spd, sparseEntry{Offset: offset, Length: length})
	}
	return moxierun.Clone(spd), nil
}

func readGNUSparseMap0x1(paxHdrs map[string][]byte) (out []sparseEntry, rerr error) {

	numEntriesStr := paxHdrs[string(paxGNUSparseNumBlocks)]
	_ = numEntriesStr
	numEntries, err := strconv.ParseInt(numEntriesStr, 10, 0)
	_ = numEntries
	_ = err
	if err != nil || numEntries < 0 || int32(2*numEntries) < int32(numEntries) {
		return nil, ErrHeader
	}

	sparseMap := bytes.Split(paxHdrs[string(paxGNUSparseMap)], moxierun.Lit(","))
	_ = sparseMap
	if int32(len(sparseMap)) == 1 && int32(len(sparseMap[0])) == 0 {
		sparseMap = moxierun.Resize(sparseMap, 0)
	}
	if int64(int32(len(sparseMap))) != 2*numEntries {
		return nil, ErrHeader
	}

	spd := make([]sparseEntry, 0, numEntries)
	_ = spd
	for int32(len(sparseMap)) >= 2 {
		offset, err1 := strconv.ParseInt(sparseMap[0], 10, 64)
		_ = offset
		_ = err1
		length, err2 := strconv.ParseInt(sparseMap[1], 10, 64)
		_ = length
		_ = err2
		if err1 != nil || err2 != nil {
			return nil, ErrHeader
		}
		spd = moxierun.Push(spd, sparseEntry{Offset: offset, Length: length})
		sparseMap = moxierun.Reslice(sparseMap, int32(2), int32(len(sparseMap)))
	}
	return moxierun.Clone(spd), nil
}

func (tr *Reader) Read(b []byte) (nn int32, rerr error) {
	if tr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*Reader).Read called on nil"))
	}
	if tr.err != nil {
		return 0, tr.err
	}
	n, err := tr.curr.Read(b)
	_ = n
	_ = err
	if err != nil && err != io.EOF {
		tr.err = err
	}
	return n, err
}

func (tr *Reader) writeTo(w io.Writer) (nn int64, rerr error) {
	if tr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*Reader).writeTo called on nil"))
	}
	if tr.err != nil {
		return 0, tr.err
	}
	n, err := tr.curr.WriteTo(w)
	_ = n
	_ = err
	if err != nil {
		tr.err = err
	}
	return n, err
}

type regFileReader struct {
	r  io.Reader
	nb int64
}

func (fr *regFileReader) Read(b []byte) (n int32, err error) {
	if fr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*regFileReader).Read called on nil"))
	}
	if int64(int32(len(b))) > fr.nb {
		b = moxierun.Resize(b, int32(fr.nb))
	}
	if int32(len(b)) > 0 {
		n, err = fr.r.Read(b)
		fr.nb -= int64(n)
	}
	switch {
	case err == io.EOF && fr.nb > 0:
		return n, io.ErrUnexpectedEOF
	case err == nil && fr.nb == 0:
		return n, io.EOF
	default:
		return n, err
	}
	panic("moxie: unreachable")
}

func (fr *regFileReader) WriteTo(w io.Writer) (n int64, rerr error) {
	if fr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*regFileReader).WriteTo called on nil"))
	}
	return io.Copy(w, struct {
		io.Reader
	}{fr})
}

func (fr *regFileReader) logicalRemaining() (n int64) {
	if fr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*regFileReader).logicalRemaining called on nil"))
	}
	return fr.nb
}

func (fr *regFileReader) physicalRemaining() (n int64) {
	if fr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*regFileReader).physicalRemaining called on nil"))
	}
	return fr.nb
}

type sparseFileReader struct {
	fr  fileReader
	sp  []sparseEntry
	pos int64
}

func (sr *sparseFileReader) Read(b []byte) (n int32, err error) {
	if sr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*sparseFileReader).Read called on nil"))
	}
	finished := int64(int32(len(b))) >= sr.logicalRemaining()
	_ = finished
	if finished {
		b = moxierun.Resize(b, int32(sr.logicalRemaining()))
	}
	b0 := b
	_ = b0
	_ = b0
	endPos := sr.pos + int64(int32(len(b)))
	_ = endPos
	var nf int32
	_ = nf
	var sp0 sparseEntry
	_ = sp0
	var holeStart, holeEnd int64
	_ = holeStart
	_ = holeEnd
	var bf []byte
	_ = bf

	var bo int32
	_ = bo
	var k int32
	_ = k
	for endPos > sr.pos && err == nil {
		sp0 = sr.sp[0]
		holeStart, holeEnd = sp0.Offset, sp0.endOffset()
		k = int32(len(b)) - bo
		if sr.pos < holeStart {

			if int64(k) > holeStart-sr.pos {
				k = int32(holeStart - sr.pos)
			}
			bf = moxierun.Reslice(b, int32(bo), int32(bo+k))
			nf, err = tryReadFull(sr.fr, bf)
		} else {

			if int64(k) > holeEnd-sr.pos {
				k = int32(holeEnd - sr.pos)
			}
			bf = moxierun.Reslice(b, int32(bo), int32(bo+k))
			nf, err = tryReadFull(&zeroReader{}, bf)
		}
		bo += nf
		sr.pos += int64(nf)
		if sr.pos >= holeEnd && int32(len(sr.sp)) > 1 {
			sr.sp = moxierun.Reslice(sr.sp, int32(1), int32(len(sr.sp)))
		}
	}
	n = bo
	switch {
	case err == io.EOF:
		return n, errMissData
	case err != nil:
		return n, err
	case sr.logicalRemaining() == 0 && sr.physicalRemaining() > 0:
		return n, errUnrefData
	case finished:
		return n, io.EOF
	default:
		return n, nil
	}
	panic("moxie: unreachable")
}

func (sr *sparseFileReader) WriteTo(w io.Writer) (n int64, err error) {
	if sr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*sparseFileReader).WriteTo called on nil"))
	}
	ws, ok := w.(io.WriteSeeker)
	_ = ws
	_ = ok
	if ok {
		if _, serr := ws.Seek(0, io.SeekCurrent); serr != nil {
			ok = false
		}
	}
	if !ok {
		return io.Copy(w, struct {
			io.Reader
		}{sr})
	}
	var writeLastByte bool
	_ = writeLastByte
	pos0 := sr.pos
	_ = pos0
	var nf int64
	_ = nf
	var sp0 sparseEntry
	_ = sp0
	var holeStart, holeEnd int64
	_ = holeStart
	_ = holeEnd
	for sr.logicalRemaining() > 0 && !writeLastByte && err == nil {
		sp0 = sr.sp[0]
		holeStart, holeEnd = sp0.Offset, sp0.endOffset()
		if sr.pos < holeStart {

			nf = holeStart - sr.pos
			nf, err = io.CopyN(ws, sr.fr, nf)
		} else {

			nf = holeEnd - sr.pos
			if sr.physicalRemaining() == 0 {
				writeLastByte = true
				nf--
			}
			_, err = ws.Seek(nf, io.SeekCurrent)
		}
		sr.pos += nf
		if sr.pos >= holeEnd && int32(len(sr.sp)) > 1 {
			sr.sp = moxierun.Reslice(sr.sp, int32(1), int32(len(sr.sp)))
		}
	}

	if writeLastByte && err == nil {
		_, err = ws.Write([]byte{0})
		sr.pos++
	}
	n = sr.pos - pos0
	switch {
	case err == io.EOF:
		return n, errMissData
	case err != nil:
		return n, err
	case sr.logicalRemaining() == 0 && sr.physicalRemaining() > 0:
		return n, errUnrefData
	default:
		return n, nil
	}
	panic("moxie: unreachable")
}

func (sr *sparseFileReader) logicalRemaining() (n int64) {
	if sr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*sparseFileReader).logicalRemaining called on nil"))
	}
	last := sr.sp[int32(len(sr.sp))-1]
	_ = last
	return last.endOffset() - sr.pos
}

func (sr *sparseFileReader) physicalRemaining() (n int64) {
	if sr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*sparseFileReader).physicalRemaining called on nil"))
	}
	return sr.fr.physicalRemaining()
}

type zeroReader struct {
}

func (zr zeroReader) Read(b []byte) (n int32, rerr error) {
	clear(b)
	return int32(len(b)), nil
}

func mustReadFull(r io.Reader, b []byte) (nn int32, rerr error) {
	n, err := tryReadFull(r, b)
	_ = n
	_ = err
	if err == io.EOF {
		err = io.ErrUnexpectedEOF
	}
	return n, err
}

func tryReadFull(r io.Reader, b []byte) (n int32, err error) {
	for int32(len(b)) > n && err == nil {
		var nn int32
		_ = nn

		nn, err = io.ReadIntoN(r, b, n)
		n += nn
	}
	if int32(len(b)) == n && err == io.EOF {
		err = nil
	}
	return n, err
}

func readSpecialFile(r io.Reader) (out []byte, rerr error) {
	buf, err := io.ReadAll(io.LimitReader(r, int64(maxSpecialFileSize)+1))
	_ = buf
	_ = err
	if int32(len(buf)) > maxSpecialFileSize {
		return nil, ErrFieldTooLong
	}
	return []byte(buf), err
}

func discard(r io.Reader, n int64) (rerr error) {

	var seekSkipped int64
	_ = seekSkipped
	if sr, ok := r.(io.Seeker); ok && n > 1 {

		pos1, serr := sr.Seek(0, io.SeekCurrent)
		_ = pos1
		_ = serr
		if pos1 >= 0 && serr == nil {

			pos2, serr2 := sr.Seek(n-1, io.SeekCurrent)
			_ = pos2
			_ = serr2
			if pos2 < 0 || serr2 != nil {
				return serr2
			}
			seekSkipped = pos2 - pos1
		}
	}
	copySkipped, cerr := io.CopyN(io.Discard(), r, n-seekSkipped)
	_ = copySkipped
	_ = cerr
	if cerr == io.EOF && seekSkipped+copySkipped < n {
		cerr = io.ErrUnexpectedEOF
	}
	return cerr
}

func notASCII(r rune) (ok bool) { return r >= 0x80 }

func nulTerminated(b []byte) (ok bool) { return int32(b[int32(len(b))-1]) == 0 }

//mxtogo:generated stringer
func (v Reader) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v sparseMapReader) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v regFileReader) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v sparseFileReader) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v zeroReader) String() string {
	return string(moxierun.Render(v))
}
