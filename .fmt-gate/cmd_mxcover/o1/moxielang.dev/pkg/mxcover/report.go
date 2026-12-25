package mxcover

import (
	"moxieout/moxierun"
	"moxieout/os"

	"moxieout/moxielang.dev/pkg/mxutil"
)

type hitsByID struct {
	idx  mxutil.StrTab
	vals []uint64
	n    int32
}

func (t *hitsByID) get(k []byte) (v uint64) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxcover.(*hitsByID).get called on nil"))
	}
	if slot, ok := t.idx.Get([]byte(k)); ok {
		return t.vals[slot]
	}
	return 0
}

func (t *hitsByID) set(k []byte, v uint64) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxcover.(*hitsByID).set called on nil"))
	}
	slot, isNew := t.idx.Get([]byte(k))
	_ = slot
	_ = isNew
	if !isNew {
		slot = t.n
		t.idx.Set([]byte(k), slot)
		if t.n >= int32(int32(len(t.vals))) {
			growU64s(&t.vals, v)
		} else {
			t.vals[t.n] = v
		}
		t.n++
		return
	}
	t.vals[slot] = v
}

type rec struct {
	fn   []byte
	file []byte
	line int32
	hits uint64
}

func Report(sitesPath []byte, countsPath []byte, prefix []byte) (out []byte, errText []byte) {

	sitesData, serr := os.ReadFile(sitesPath)
	_ = sitesData
	_ = serr
	if serr != nil {
		return moxierun.Lit(""), []byte(moxierun.Concat(moxierun.Lit("cannot read "), []byte(sitesPath)))
	}
	countsData, cerr := os.ReadFile(countsPath)
	_ = countsData
	_ = cerr
	if cerr != nil {
		return moxierun.Lit(""), []byte(moxierun.Concat(moxierun.Lit("cannot read "), []byte(countsPath)))
	}
	recs := parseSites(sitesData, parseCounts(countsData), []byte(prefix))
	_ = recs
	if int32(len(recs)) == 0 {
		return moxierun.Lit(""), []byte(moxierun.Concat(moxierun.Lit("no sites"), []byte(prefixNote([]byte(prefix)))))
	}
	sortRecs(recs)
	var b buf
	_ = b
	covered := int32(0)
	_ = covered
	for _, r := range recs {
		_ = r
		if r.hits > 0 {
			covered++
		}
	}
	b.w(moxierun.ConcatN([][]byte{moxierun.Lit("sites: "), []byte(i32str(int32(int32(len(recs))))), moxierun.Lit(" covered: "), []byte(i32str(covered)), moxierun.Lit(" ("), []byte(pct(covered, int32(int32(len(recs))))), moxierun.Lit(")")}))
	b.nl()

	var curFile []byte
	_ = curFile
	var fileTotal, fileCov int32
	_ = fileTotal
	_ = fileCov
	for i := int32(0); i < int32(int32(len(recs))); i++ {
		r := recs[i]
		_ = r
		if !moxierun.BytesEqual([]byte(r.file), []byte(curFile)) {
			if int32(len(curFile)) != 0 {
				fileLine(&b, []byte(curFile), fileCov, fileTotal)
			}
			curFile = []byte(r.file)
			fileTotal = 0
			fileCov = 0
		}
		fileTotal++
		if r.hits > 0 {
			fileCov++
		}
	}
	if int32(len(curFile)) != 0 {
		fileLine(&b, []byte(curFile), fileCov, fileTotal)
	}
	uncovered := int32(0)
	_ = uncovered
	for _, r := range recs {
		_ = r
		if r.hits == 0 {
			uncovered++
		}
	}
	b.nl()
	b.w(moxierun.Concat(moxierun.Lit("uncovered sites: "), []byte(i32str(uncovered))))
	b.nl()
	for _, r := range recs {
		_ = r
		if r.hits == 0 {
			b.w(moxierun.ConcatN([][]byte{moxierun.Lit("  "), []byte(r.file), moxierun.Lit(":"), []byte(i32str(r.line)), moxierun.Lit("  "), []byte(r.fn)}))
			b.nl()
		}
	}
	return []byte(moxierun.Reslice(b.data, int32(0), int32(b.off))), moxierun.Lit("")
}

type buf struct {
	data []byte
	off  int32
}

func (b *buf) w(s []byte) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxcover.(*buf).w called on nil"))
	}
	need := b.off + int32(int32(len(s)))
	_ = need
	if need > int32(int32(len(b.data))) {
		newCap := int32(int32(len(b.data))) * 2
		_ = newCap
		if newCap < need {
			newCap = need + 1024
		}
		nd := make([]byte, newCap)
		_ = nd
		for i := int32(0); i < b.off; i++ {
			nd[i] = b.data[i]
		}
		b.data = nd
	}
	for i := int32(0); i < int32(int32(len(s))); i++ {
		b.data[b.off+i] = s[i]
	}
	b.off += int32(int32(len(s)))
}

func (b *buf) nl() {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxcover.(*buf).nl called on nil"))
	}
	b.w(moxierun.Lit("\n"))
}

func fileLine(b *buf, file []byte, cov int32, total int32) {
	b.w(moxierun.ConcatN([][]byte{[]byte(pct(cov, total)), moxierun.Lit("  "), []byte(i32str(cov)), moxierun.Lit("/"), []byte(i32str(total)), moxierun.Lit("  "), []byte(file)}))
	b.nl()
}

func pct(n int32, total int32) (s []byte) {
	if total == 0 {
		return moxierun.Lit("  0.0%")
	}
	tenths := (int64(n) * 1000) / int64(total)
	_ = tenths
	return []byte(moxierun.ConcatN([][]byte{[]byte(i64str(tenths / 10)), moxierun.Lit("."), []byte(i64str(tenths % 10)), moxierun.Lit("%")}))
}

func i32str(n int32) (s []byte) { return []byte(i64str(int64(n))) }

func i64str(n int64) (s []byte) {
	if n == 0 {
		return moxierun.Lit("0")
	}
	neg := n < 0
	_ = neg
	if neg {
		n = -n
	}
	digits := make([]byte, 24)
	_ = digits
	i := int32(24)
	_ = i
	for n > 0 {
		i--
		digits[i] = byte('0' + n%10)
		n = n / 10
	}
	if neg {
		i--
		digits[i] = '-'
	}
	return []byte(moxierun.Reslice(digits, int32(i), int32(len(digits))))
}

func prefixNote(prefix []byte) (s []byte) {
	if int32(len(prefix)) == 0 {
		return moxierun.Lit("")
	}
	return []byte(moxierun.Concat(moxierun.Lit(" under "), []byte(prefix)))
}

func parseCounts(data []byte) (m hitsByID) {
	for _, line := range mxutil.SplitLines([]byte(data)) {
		_ = line
		line = []byte(mxutil.TrimSpace([]byte(line)))
		if !mxutil.HasPrefix([]byte(line), moxierun.Lit("coversite ")) {
			continue
		}
		rest := []byte(line[int32(int32(len(moxierun.Lit("coversite ")))):])
		_ = rest
		idEnd := int32(0)
		_ = idEnd
		for idEnd < int32(int32(len(rest))) && rest[idEnd] != ' ' {
			idEnd++
		}
		if idEnd == 0 || idEnd == int32(int32(len(rest))) {
			continue
		}
		id := []byte(rest[:idEnd])
		_ = id
		rest = []byte(rest[idEnd+1:])
		if !mxutil.HasPrefix([]byte(rest), moxierun.Lit("count=")) {
			continue
		}
		m.set([]byte(id), parseU64([]byte(rest[int32(int32(len(moxierun.Lit("count=")))):])))
	}
	return
}

func parseU64(s []byte) (v uint64) {
	for i := int32(0); i < int32(int32(len(s))); i++ {
		if s[i] < '0' || s[i] > '9' {
			break
		}
		v = v*10 + uint64(s[i]-'0')
	}
	return
}

func parseSites(data []byte, hits hitsByID, prefix []byte) (rs []rec) {
	i := int32(0)
	_ = i
	for i < int32(int32(len(data))) {
		k := indexOf([]byte(data), i, moxierun.Lit("\"id\":"))
		_ = k
		if k < 0 {
			break
		}
		i = k + int32(int32(len(moxierun.Lit("\"id\":"))))
		id := []byte(scanNumber([]byte(data), i))
		_ = id
		i += int32(int32(len(id)))
		nk := indexOf([]byte(data), i, moxierun.Lit("\"name\":\""))
		_ = nk
		if nk < 0 {
			break
		}
		i = nk + int32(int32(len(moxierun.Lit("\"name\":\""))))
		end := indexOf([]byte(data), i, moxierun.Lit("\""))
		_ = end
		if end < 0 {
			break
		}
		name := []byte(data[i:end])
		_ = name
		i = end + 1
		r := rec{hits: hits.get([]byte(id))}
		_ = r
		at := lastIndexOf([]byte(name), '@')
		_ = at
		if at < 0 {
			continue
		}
		r.fn = []byte(name[:at])
		loc := []byte(name[at+1:])
		_ = loc
		colon := lastIndexOf([]byte(loc), ':')
		_ = colon
		if colon < 0 {
			continue
		}
		r.file = []byte(loc[:colon])
		r.line = parseInt32([]byte(loc[colon+1:]))
		if int32(len(r.file)) == 0 {

			continue
		}
		if int32(len(prefix)) != 0 && !mxutil.HasPrefix([]byte(r.file), []byte(prefix)) {
			continue
		}
		growRecs(&rs, r)
	}
	return
}

func indexOf(s []byte, from int32, needle []byte) (n int32) {
	if int32(len(needle)) == 0 || from < 0 {
		return -1
	}
	for i := from; i+int32(int32(len(needle))) <= int32(int32(len(s))); i++ {
		if moxierun.BytesEqual([]byte(s[i:i+int32(int32(len(needle)))]), []byte(needle)) {
			return i
		}
	}
	return -1
}

func lastIndexOf(s []byte, c byte) (n int32) {
	for i := int32(int32(len(s))) - 1; i >= 0; i-- {
		if s[i] == c {
			return i
		}
	}
	return -1
}

func scanNumber(s []byte, from int32) (n []byte) {
	i := from
	_ = i
	for i < int32(int32(len(s))) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	return []byte(s[from:i])
}

func parseInt32(s []byte) (v int32) {
	for i := int32(0); i < int32(int32(len(s))); i++ {
		if s[i] < '0' || s[i] > '9' {
			break
		}
		v = v*10 + int32(s[i]-'0')
	}
	return
}

func sortRecs(rs []rec) {
	for i := int32(1); i < int32(int32(len(rs))); i++ {
		for j := i; j > 0 && less(rs[j], rs[j-1]); j-- {
			rs[j], rs[j-1] = rs[j-1], rs[j]
		}
	}
}

func less(a rec, b rec) (ok bool) {
	if !moxierun.BytesEqual([]byte(a.file), []byte(b.file)) {
		return moxierun.BytesLess([]byte(a.file), []byte(b.file))
	}
	if a.line != b.line {
		return a.line < b.line
	}
	return moxierun.BytesLess([]byte(a.fn), []byte(b.fn))
}

//mxtogo:generated stringer
func (v hitsByID) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v rec) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v buf) String() string {
	return string(moxierun.Render(v))
}
