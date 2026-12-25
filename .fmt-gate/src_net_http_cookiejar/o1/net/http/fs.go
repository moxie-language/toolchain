package http

import (
	"moxieout/bytes"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/io/fs"
	"moxieout/mime"
	"moxieout/mime/multipart"
	"moxieout/moxierun"
	"moxieout/net/textproto"
	"moxieout/net/url"
	"moxieout/os"
	"moxieout/path"
	"moxieout/path/filepath"
	"moxieout/strconv"
	"moxieout/time"
)

type Dir struct {
	Root []byte
}

type pathStatter interface {
	statPath(p []byte) (fs.FileInfo, error)
}

type osPathStatter struct {
}

func (x osPathStatter) statPath(p []byte) (rfi fs.FileInfo, rerr error) {
	return os.Stat(p)
}

type fsPathStatter struct {
	fsys fs.FS
}

func (s *fsPathStatter) statPath(p []byte) (rfi fs.FileInfo, rerr error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*fsPathStatter).statPath called on nil"))
	}
	return fs.Stat(s.fsys, p)
}

func mapOpenError(originalErr error, name []byte, sep rune, stat pathStatter) (rerr error) {
	if errors.Is(originalErr, fs.ErrNotExist) || errors.Is(originalErr, fs.ErrPermission) {
		return originalErr
	}
	parts := bytes.Split(name, []byte{byte(sep)})
	_ = parts
	for __moxie_i := range parts {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		if int32(len(parts[i])) == 0 {
			continue
		}
		fi, err := stat.statPath(bytes.Join(moxierun.Reslice(parts, int32(0), int32(i+1)), []byte{byte(sep)}))
		_ = fi
		_ = err
		if err != nil {
			return originalErr
		}
		if !fi.IsDir() {
			return fs.ErrNotExist
		}
	}
	return originalErr
}

var errInvalidUnsafePath error

func (d *Dir) Open(name []byte) (rfile File, rerr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*Dir).Open called on nil"))
	}
	pat2 := moxierun.Reslice(path.Clean(moxierun.Concat(moxierun.Lit("/"), []byte(name))), int32(1), int32(len(path.Clean(moxierun.Concat(moxierun.Lit("/"), []byte(name))))))
	_ = pat2
	if int32(len(pat2)) == 0 {
		pat2 = moxierun.Lit(".")
	}
	pat3, err := filepath.Localize(pat2)
	_ = pat3
	_ = err
	if err != nil {
		return nil, errInvalidUnsafePath
	}
	dir := d.Root
	_ = dir
	if int32(len(dir)) == 0 {
		dir = moxierun.Lit(".")
	}
	fullName := filepath.Join(dir, pat3)
	_ = fullName
	f, err := os.Open(fullName)
	_ = f
	_ = err
	if err != nil {
		return nil, mapOpenError(err, fullName, rune(filepath.Separator), func() pathStatter {
			__moxie_iface_tmp := osPathStatter{}
			return &__moxie_iface_tmp
		}())
	}
	return f, nil
}

type FileSystem interface {
	Open(name []byte) (File, error)
}

type File interface {
	io.Closer
	io.Reader
	io.Seeker
	Readdir(count int32) ([]fs.FileInfo, error)
	Stat() (fs.FileInfo, error)
}

type anyDirs struct {
	entries    []fs.DirEntry
	infos      []fs.FileInfo
	useEntries bool
}

func (d *anyDirs) len() (rn int32) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*anyDirs).len called on nil"))
	}
	if d.useEntries {
		return int32(len(d.entries))
	}
	return int32(len(d.infos))
}

func (d *anyDirs) isDir(i int32) (rok bool) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*anyDirs).isDir called on nil"))
	}
	if d.useEntries {
		return d.entries[i].IsDir()
	}
	return d.infos[i].IsDir()
}

func (d *anyDirs) name(i int32) (rb []byte) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*anyDirs).name called on nil"))
	}
	if d.useEntries {
		return []byte(d.entries[i].Name())
	}
	return []byte(d.infos[i].Name())
}

func (d *anyDirs) swap(i int32, j int32) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*anyDirs).swap called on nil"))
	}
	if d.useEntries {
		d.entries[i], d.entries[j] = d.entries[j], d.entries[i]
		return
	}
	d.infos[i], d.infos[j] = d.infos[j], d.infos[i]
}

func dirList(w ResponseWriter, r *Request, f File) {

	var dirs anyDirs
	_ = dirs
	var err error
	_ = err
	if d, ok := f.(fs.ReadDirFile); ok {
		var list []fs.DirEntry
		_ = list
		list, err = d.ReadDir(-1)
		dirs = anyDirs{entries: list, useEntries: true}
	} else {
		var list []fs.FileInfo
		_ = list
		list, err = f.Readdir(-1)
		dirs = anyDirs{infos: list}
	}
	if err != nil {
		logf(r, moxierun.Lit("http: error reading directory: %v"), moxierun.AsErrorStringer(err))
		Error(w, moxierun.Lit("Error reading directory"), StatusInternalServerError)
		return
	}

	for si := int32(1); si < dirs.len(); si++ {
		for sj := int32(si); sj > 0 && moxierun.BytesLess(dirs.name(sj), dirs.name(sj-1)); sj-- {
			dirs.swap(sj, sj-1)
		}
	}
	func() {
		__moxie_recv := w.Header()
		_ = __moxie_recv
		__moxie_recv.Set(moxierun.Lit("Content-Type"), moxierun.Lit("text/html; charset=utf-8"))
	}()
	fmt.Fprintf(w, moxierun.Lit("<!doctype html>\n"))
	fmt.Fprintf(w, moxierun.Lit("<meta name=\"viewport\" content=\"width=device-width\">\n"))
	fmt.Fprintf(w, moxierun.Lit("<pre>\n"))
	for i, n := int32(0), dirs.len(); i < n; i++ {
		name := dirs.name(i)
		_ = name
		if dirs.isDir(i) {
			name = moxierun.Concat([]byte(name), moxierun.Lit("/"))
		}

		ur2 := url.URL{Path: name}
		_ = ur2
		fmt.Fprintf(w, moxierun.Lit("<a href=\"%s\">%s</a>\n"), ur2.String(), func() []byte {
			__moxie_recv := htmlEscapeReplacer()
			_ = __moxie_recv
			return __moxie_recv.Replace(name)
		}())
	}
	fmt.Fprintf(w, moxierun.Lit("</pre>\n"))
}

func serveError(w ResponseWriter, text []byte, code int32) {
	h := w.Header()
	_ = h
	for _, k := range [][]byte{moxierun.Lit("Cache-Control"), moxierun.Lit("Content-Encoding"), moxierun.Lit("Etag"), moxierun.Lit("Last-Modified")} {
		_ = k
		if headerHas(h, k) {
			h.Del(k)
		}
	}
	Error(w, text, code)
}

func ServeContent(w ResponseWriter, req *Request, name []byte, modtime time.Time, content io.ReadSeeker) {
	serveContent(w, req, name, modtime, &seekSizer{content: content}, content)
}

type contentSizer interface {
	contentSize() (int64, error)
}

type seekSizer struct {
	content io.ReadSeeker
}

func (s *seekSizer) contentSize() (rsize int64, rerr error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*seekSizer).contentSize called on nil"))
	}
	size, err := s.content.Seek(0, io.SeekEnd)
	_ = size
	_ = err
	if err != nil {
		return 0, errSeeker
	}
	_, err = s.content.Seek(0, io.SeekStart)
	if err != nil {
		return 0, errSeeker
	}
	return size, nil
}

type fileInfoSizer struct {
	fi fs.FileInfo
}

func (s *fileInfoSizer) contentSize() (rsize int64, rerr error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*fileInfoSizer).contentSize called on nil"))
	}
	return s.fi.Size(), nil
}

var errSeeker error

var errNoOverlap error

func writeMultiRange(pw *io.PipeWriter, mw *multipart.Writer, ranges []httpRange, content io.ReadSeeker, ctype []byte, size int64) {
	for _, ra := range ranges {
		_ = ra

		part, werr := mw.CreatePart(ra.mimeHeader(ctype, size))
		_ = part
		_ = werr
		if werr != nil {
			pw.CloseWithError(werr)
			return
		}
		if _, serr := content.Seek(ra.start, io.SeekStart); serr != nil {
			pw.CloseWithError(serr)
			return
		}
		if _, cerr := io.CopyN(part, content, ra.length); cerr != nil {
			pw.CloseWithError(cerr)
			return
		}
	}
	mw.Close()
	pw.Close()
}

func serveContent(w ResponseWriter, r *Request, name []byte, modtime time.Time, sizeFn contentSizer, content io.ReadSeeker) {
	setLastModified(w, modtime)
	done, rangeReq := checkPreconditions(w, r, modtime)
	_ = done
	_ = rangeReq
	if done {
		return
	}
	var code int32 = StatusOK
	_ = code

	ctypes, haveType := w.Header()[string("Content-Type")]
	_ = ctypes
	_ = haveType
	var ctype []byte
	_ = ctype
	if !haveType {
		ctype = mime.TypeByExtension(filepath.Ext(name))
		if int32(len(ctype)) == 0 {

			buf := make([]byte, sniffLen)
			_ = buf
			n, _ := io.ReadFull(content, buf)
			_ = n
			ctype = DetectContentType(moxierun.Reslice(buf, int32(0), int32(n)))
			_, er2 := content.Seek(0, io.SeekStart)
			_ = er2
			if er2 != nil {
				serveError(w, moxierun.Lit("seeker can't seek"), StatusInternalServerError)
				return
			}
		}
		func() {
			__moxie_recv := w.Header()
			_ = __moxie_recv
			__moxie_recv.Set(moxierun.Lit("Content-Type"), ctype)
		}()
	} else if int32(len(ctypes)) > 0 {
		ctype = ctypes[0]
	}
	size, err := sizeFn.contentSize()
	_ = size
	_ = err
	if err != nil {
		serveError(w, err.Error(), StatusInternalServerError)
		return
	}
	if size < 0 {

		serveError(w, moxierun.Lit("negative content size computed"), StatusInternalServerError)
		return
	}

	sendSize := size
	_ = sendSize
	var sendContent io.Reader = content
	_ = sendContent
	ranges, err := parseRange(rangeReq, size)
	_ = ranges
	_ = err
	switch err {
	case nil:
	case errNoOverlap:
		if size == 0 {

			ranges = nil
			break
		}
		func() {
			__moxie_recv := w.Header()
			_ = __moxie_recv
			__moxie_recv.Set(moxierun.Lit("Content-Range"), fmt.Sprintf(moxierun.Lit("bytes */%d"), size))
		}()
		serveError(w, err.Error(), StatusRequestedRangeNotSatisfiable)
		return
	default:
		serveError(w, err.Error(), StatusRequestedRangeNotSatisfiable)
		return
	}
	if sumRangesSize(ranges) > size {

		ranges = nil
	}
	switch {
	case int32(len(ranges)) == 1:

		ra := ranges[0]
		if _, er3 := content.Seek(ra.start, io.SeekStart); er3 != nil {
			serveError(w, er3.Error(), StatusRequestedRangeNotSatisfiable)
			return
		}
		sendSize = ra.length
		code = StatusPartialContent
		func() {
			__moxie_recv := w.Header()
			_ = __moxie_recv
			__moxie_recv.Set(moxierun.Lit("Content-Range"), ra.contentRange(size))
		}()
	case int32(len(ranges)) > 1:
		sendSize = rangesMIMESize(ranges, ctype, size)
		code = StatusPartialContent
		pr, pw := io.Pipe()
		mw := multipart.NewWriter(pw)
		func() {
			__moxie_recv := w.Header()
			_ = __moxie_recv
			__moxie_recv.Set(moxierun.Lit("Content-Type"), moxierun.Concat(moxierun.Lit("multipart/byteranges; boundary="), []byte(mw.Boundary())))
		}()
		sendContent = pr
		defer pr.Close()
		writeMultiRange(pw, mw, ranges, content, ctype, size)
	}
	func() {
		__moxie_recv := w.Header()
		_ = __moxie_recv
		__moxie_recv.Set(moxierun.Lit("Accept-Ranges"), moxierun.Lit("bytes"))
	}()

	if int32(len(ranges)) > 0 || int32(len(func() []byte {
		__moxie_recv := w.Header()
		_ = __moxie_recv
		return __moxie_recv.Get(moxierun.Lit("Content-Encoding"))
	}())) == 0 {
		func() {
			__moxie_recv := w.Header()
			_ = __moxie_recv
			__moxie_recv.Set(moxierun.Lit("Content-Length"), strconv.FormatInt(sendSize, 10))
		}()
	}
	w.WriteHeader(code)
	if !moxierun.BytesEqual([]byte(r.Method), moxierun.Lit("HEAD")) {
		io.CopyN(w, sendContent, sendSize)
	}
}

func scanETag(s []byte) (etag []byte, remain []byte) {
	s = textproto.TrimString(s)
	var start int32 = 0
	_ = start
	if bytes.HasPrefix(s, moxierun.Lit("W/")) {
		start = 2
	}
	if int32(len(moxierun.Reslice(s, int32(start), int32(len(s))))) < 2 || s[start] != '"' {
		return moxierun.Lit(""), moxierun.Lit("")
	}

	for i := int32(start + 1); i < int32(len(s)); i++ {
		c := s[i]
		_ = c
		switch {

		case c == 0x21 || c >= 0x23 && c <= 0x7E || c >= 0x80:
		case c == '"':
			return []byte(moxierun.Reslice(s, int32(0), int32(i+1))), []byte(moxierun.Reslice(s, int32(i+1), int32(len(s))))
		default:
			return moxierun.Lit(""), moxierun.Lit("")
		}
	}
	return moxierun.Lit(""), moxierun.Lit("")
}

func etagStrongMatch(a []byte, b []byte) (rok bool) {
	return moxierun.BytesEqual(a, b) && int32(len(a)) != 0 && a[0] == '"'
}

func etagWeakMatch(a []byte, b []byte) (rok bool) {
	return moxierun.BytesEqual(bytes.TrimPrefix(a, moxierun.Lit("W/")), bytes.TrimPrefix(b, moxierun.Lit("W/")))
}

type condResult int32

const (
	condNone  condResult = 0
	condTrue             = condResult(1)
	condFalse            = condResult(2)
)

func checkIfMatch(w ResponseWriter, r *Request) (rcondResult condResult) {
	im := []byte(r.Header.Get(moxierun.Lit("If-Match")))
	_ = im
	if int32(len(im)) == 0 {
		return condNone
	}
	for {
		im = textproto.TrimString([]byte(im))
		if int32(len(im)) == 0 {
			break
		}
		if im[0] == ',' {
			im = []byte(im[1:])
			continue
		}
		if im[0] == '*' {
			return condTrue
		}
		etag, remain := scanETag(im)
		_ = etag
		_ = remain
		if int32(len(etag)) == 0 {
			break
		}
		if etagStrongMatch(etag, headerGet(w.Header(), moxierun.Lit("Etag"))) {
			return condTrue
		}
		im = remain
	}
	return condFalse
}

func checkIfUnmodifiedSince(r *Request, modtime time.Time) (rcondResult condResult) {
	ius := []byte(r.Header.Get(moxierun.Lit("If-Unmodified-Since")))
	_ = ius
	if int32(len(ius)) == 0 || isZeroTime(modtime) {
		return condNone
	}
	t, err := ParseTime(ius)
	_ = t
	_ = err
	if err != nil {
		return condNone
	}

	modtime = modtime.Truncate(time.Second)
	if ret := modtime.Compare(t); ret <= 0 {
		return condTrue
	}
	return condFalse
}

func checkIfNoneMatch(w ResponseWriter, r *Request) (rcondResult condResult) {
	inm := []byte(headerGet(r.Header, moxierun.Lit("If-None-Match")))
	_ = inm
	if int32(len(inm)) == 0 {
		return condNone
	}
	buf := []byte(inm)
	_ = buf
	for {
		buf = textproto.TrimString([]byte(buf))
		if int32(len(buf)) == 0 {
			break
		}
		if buf[0] == ',' {
			buf = []byte(buf[1:])
			continue
		}
		if buf[0] == '*' {
			return condFalse
		}
		etag, remain := scanETag(buf)
		_ = etag
		_ = remain
		if int32(len(etag)) == 0 {
			break
		}
		if etagWeakMatch(etag, headerGet(w.Header(), moxierun.Lit("Etag"))) {
			return condFalse
		}
		buf = remain
	}
	return condTrue
}

func checkIfModifiedSince(r *Request, modtime time.Time) (rcondResult condResult) {
	if !moxierun.BytesEqual([]byte(r.Method), moxierun.Lit("GET")) && !moxierun.BytesEqual([]byte(r.Method), moxierun.Lit("HEAD")) {
		return condNone
	}
	ims := []byte(r.Header.Get(moxierun.Lit("If-Modified-Since")))
	_ = ims
	if int32(len(ims)) == 0 || isZeroTime(modtime) {
		return condNone
	}
	t, err := ParseTime(ims)
	_ = t
	_ = err
	if err != nil {
		return condNone
	}

	modtime = modtime.Truncate(time.Second)
	if ret := modtime.Compare(t); ret <= 0 {
		return condFalse
	}
	return condTrue
}

func checkIfRange(w ResponseWriter, r *Request, modtime time.Time) (rcondResult condResult) {
	if !moxierun.BytesEqual([]byte(r.Method), moxierun.Lit("GET")) && !moxierun.BytesEqual([]byte(r.Method), moxierun.Lit("HEAD")) {
		return condNone
	}
	ir := []byte(headerGet(r.Header, moxierun.Lit("If-Range")))
	_ = ir
	if int32(len(ir)) == 0 {
		return condNone
	}
	etag, _ := scanETag(ir)
	_ = etag
	if int32(len(etag)) != 0 {
		if etagStrongMatch(etag, func() []byte {
			__moxie_recv := w.Header()
			_ = __moxie_recv
			return __moxie_recv.Get(moxierun.Lit("Etag"))
		}()) {
			return condTrue
		} else {
			return condFalse
		}
	}

	if modtime.IsZero() {
		return condFalse
	}
	t, err := ParseTime(ir)
	_ = t
	_ = err
	if err != nil {
		return condFalse
	}
	if t.Unix() == modtime.Unix() {
		return condTrue
	}
	return condFalse
}

func _unixEpochTime() (rtime time.Time) { return time.Unix(0, 0) }

func isZeroTime(t time.Time) (rok bool) {
	return t.IsZero() || t.Equal(_unixEpochTime())
}

func setLastModified(w ResponseWriter, modtime time.Time) {
	if !isZeroTime(modtime) {
		func() {
			__moxie_recv := w.Header()
			_ = __moxie_recv
			__moxie_recv.Set(moxierun.Lit("Last-Modified"), func() []byte {
				__moxie_recv := modtime.UTC()
				return __moxie_recv.Format(TimeFormat)
			}())
		}()
	}
}

func writeNotModified(w ResponseWriter) {

	h := w.Header()
	_ = h
	delete(h, string(moxierun.Lit("Content-Type")))
	delete(h, string(moxierun.Lit("Content-Length")))
	delete(h, string(moxierun.Lit("Content-Encoding")))
	if int32(len(h.Get(moxierun.Lit("Etag")))) != 0 {
		delete(h, string(moxierun.Lit("Last-Modified")))
	}
	w.WriteHeader(StatusNotModified)
}

func checkPreconditions(w ResponseWriter, r *Request, modtime time.Time) (done bool, rangeHeader []byte) {

	ch := checkIfMatch(w, r)
	_ = ch
	if ch == condNone {
		ch = checkIfUnmodifiedSince(r, modtime)
	}
	if ch == condFalse {
		w.WriteHeader(StatusPreconditionFailed)
		return true, moxierun.Lit("")
	}
	switch checkIfNoneMatch(w, r) {
	case condFalse:
		if moxierun.BytesEqual([]byte(r.Method), moxierun.Lit("GET")) || moxierun.BytesEqual([]byte(r.Method), moxierun.Lit("HEAD")) {
			writeNotModified(w)
			return true, moxierun.Lit("")
		} else {
			w.WriteHeader(StatusPreconditionFailed)
			return true, moxierun.Lit("")
		}
	case condNone:
		if checkIfModifiedSince(r, modtime) == condFalse {
			writeNotModified(w)
			return true, moxierun.Lit("")
		}
	}
	rangeHeader = []byte(headerGet(r.Header, moxierun.Lit("Range")))
	if int32(len(rangeHeader)) != 0 && checkIfRange(w, r, modtime) == condFalse {
		rangeHeader = moxierun.Lit("")
	}
	return false, []byte(rangeHeader)
}

func serveFile(w ResponseWriter, r *Request, f2 FileSystem, name []byte, redirect bool) {
	var indexPage = moxierun.Lit("/index.html")
	_ = indexPage

	if bytes.HasSuffix([]byte(r.URL.Path), indexPage) {
		localRedirect(w, r, moxierun.Lit("./"))
		return
	}
	f, err := f2.Open(name)
	_ = f
	_ = err
	if err != nil {
		msg, code := toHTTPError(err)
		_ = msg
		_ = code
		serveError(w, msg, code)
		return
	}
	defer f.Close()
	d, err := f.Stat()
	_ = d
	_ = err
	if err != nil {
		msg, code := toHTTPError(err)
		_ = msg
		_ = code
		serveError(w, msg, code)
		return
	}
	if redirect {

		ur3 := []byte(r.URL.Path)
		_ = ur3
		if d.IsDir() {
			if ur3[int32(len(ur3))-1] != '/' {
				localRedirect(w, r, moxierun.Concat([]byte(path.Base([]byte(ur3))), moxierun.Lit("/")))
				return
			}
		} else if ur3[int32(len(ur3))-1] == '/' {
			base := path.Base([]byte(ur3))
			_ = base
			if moxierun.BytesEqual(base, moxierun.Lit("/")) || moxierun.BytesEqual(base, moxierun.Lit(".")) {

				msg := moxierun.Lit("http: attempting to traverse a non-directory")
				_ = msg
				serveError(w, msg, StatusInternalServerError)
				return
			}
			localRedirect(w, r, moxierun.Concat(moxierun.Lit("../"), []byte(base)))
			return
		}
	}
	if d.IsDir() {
		ur4 := []byte(r.URL.Path)
		_ = ur4

		if int32(len(ur4)) == 0 || ur4[int32(len(ur4))-1] != '/' {
			localRedirect(w, r, moxierun.Concat([]byte(path.Base([]byte(ur4))), moxierun.Lit("/")))
			return
		}

		index := moxierun.Concat([]byte(bytes.TrimSuffix(name, moxierun.Lit("/"))), []byte(indexPage))
		_ = index
		ff, er4 := f2.Open(index)
		_ = ff
		_ = er4
		if er4 == nil {
			defer ff.Close()
			dd, er5 := ff.Stat()
			_ = dd
			_ = er5
			if er5 == nil {
				d = dd
				f = ff
			}
		}
	}

	if d.IsDir() {
		if checkIfModifiedSince(r, d.ModTime()) == condFalse {
			writeNotModified(w)
			return
		}
		setLastModified(w, d.ModTime())
		dirList(w, r, f)
		return
	}

	serveContent(w, r, d.Name(), d.ModTime(), func() contentSizer {
		__moxie_iface_tmp := fileInfoSizer{fi: d}
		return &__moxie_iface_tmp
	}(), f)
}

func toHTTPError(err error) (msg []byte, httpStatus int32) {
	if errors.Is(err, fs.ErrNotExist) {
		return moxierun.Lit("404 page not found"), StatusNotFound
	}
	if errors.Is(err, fs.ErrPermission) {
		return moxierun.Lit("403 Forbidden"), StatusForbidden
	}
	if errors.Is(err, errInvalidUnsafePath) {
		return moxierun.Lit("404 page not found"), StatusNotFound
	}

	return moxierun.Lit("500 Internal Server Error"), StatusInternalServerError
}

func localRedirect(w ResponseWriter, r *Request, newPath []byte) {
	if q := []byte(r.URL.RawQuery); int32(len(q)) != 0 {
		newPath = moxierun.ConcatN([][]byte{[]byte(newPath), moxierun.Lit("?"), []byte(q)})
	}
	func() {
		__moxie_recv := w.Header()
		_ = __moxie_recv
		__moxie_recv.Set(moxierun.Lit("Location"), newPath)
	}()
	w.WriteHeader(StatusMovedPermanently)
}

func ServeFile(w ResponseWriter, r *Request, name []byte) {
	if containsDotDot(r.URL.Path) {

		serveError(w, moxierun.Lit("invalid URL path"), StatusBadRequest)
		return
	}
	dir, file := filepath.Split(name)
	_ = dir
	_ = file
	serveFile(w, r, &Dir{Root: dir}, file, false)
}

func ServeFileFS(w ResponseWriter, r *Request, fsys fs.FS, name []byte) {
	if containsDotDot(r.URL.Path) {

		serveError(w, moxierun.Lit("invalid URL path"), StatusBadRequest)
		return
	}
	serveFile(w, r, FS(fsys), name, false)
}

func containsDotDot(v []byte) (rok bool) {
	if !bytes.Contains(v, moxierun.Lit("..")) {
		return false
	}
	for _, ent := range bytes.FieldsFunc(v, isSlashRune) {
		_ = ent
		if moxierun.BytesEqual(ent, moxierun.Lit("..")) {
			return true
		}
	}
	return false
}

func isSlashRune(r rune) (rok bool) { return r == '/' || r == '\\' }

type fileHandler struct {
	root FileSystem
}

type ioFS struct {
	fsys fs.FS
}

type ioFile struct {
	file fs.File
}

func (f *ioFS) Open(name []byte) (rfile File, rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*ioFS).Open called on nil"))
	}
	if moxierun.BytesEqual(name, moxierun.Lit("/")) {
		name = moxierun.Lit(".")
	} else {
		name = bytes.TrimPrefix(name, moxierun.Lit("/"))
	}
	file, err := f.fsys.Open(name)
	_ = file
	_ = err
	if err != nil {
		return nil, mapOpenError(err, name, '/', &fsPathStatter{fsys: f.fsys})
	}
	return func() File {
		__moxie_iface := moxierun.Clone(ioFile{file})
		return &__moxie_iface
	}(), nil
}

func (f *ioFile) Close() (rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*ioFile).Close called on nil"))
	}
	return f.file.Close()
}

func (f *ioFile) Read(b []byte) (rn int32, rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*ioFile).Read called on nil"))
	}
	return f.file.Read(b)
}

func (f *ioFile) Stat() (rfileInfo fs.FileInfo, rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*ioFile).Stat called on nil"))
	}
	return f.file.Stat()
}

var errMissingSeek error

var errMissingReadDir error

func (f *ioFile) Seek(offset int64, whence int32) (rn int64, rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*ioFile).Seek called on nil"))
	}
	s, ok := f.file.(io.Seeker)
	_ = s
	_ = ok
	if !ok {
		return 0, errMissingSeek
	}
	return s.Seek(offset, whence)
}

func (f *ioFile) ReadDir(count int32) (rdirEntry []fs.DirEntry, rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*ioFile).ReadDir called on nil"))
	}
	d, ok := f.file.(fs.ReadDirFile)
	_ = d
	_ = ok
	if !ok {
		return nil, errMissingReadDir
	}
	return d.ReadDir(count)
}

func (f *ioFile) Readdir(count int32) (rfileInfo []fs.FileInfo, rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*ioFile).Readdir called on nil"))
	}
	d, ok := f.file.(fs.ReadDirFile)
	_ = d
	_ = ok
	if !ok {
		return nil, errMissingReadDir
	}
	var list []fs.FileInfo
	_ = list
	for {
		dirs, err := d.ReadDir(count - int32(len(list)))
		_ = dirs
		_ = err
		for _, dir := range dirs {
			_ = dir
			info, er6 := dir.Info()
			_ = info
			_ = er6
			if er6 != nil {

				continue
			}
			list = moxierun.Push(list, info)
		}
		if err != nil {
			return moxierun.Clone(list), err
		}
		if count < 0 || int32(len(list)) >= count {
			break
		}
	}
	return moxierun.Clone(list), nil
}

func FS(fsys fs.FS) (rfileSystem FileSystem) {
	return func() FileSystem {
		__moxie_iface_tmp := ioFS{fsys}
		return &__moxie_iface_tmp
	}()
}

func FileServer(root FileSystem) (rhandler Handler) {
	return &fileHandler{root}
}

func FileServerFS(root fs.FS) (rhandler Handler) { return FileServer(FS(root)) }

func (f *fileHandler) ServeHTTP(w ResponseWriter, r *Request) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*fileHandler).ServeHTTP called on nil"))
	}
	upath := []byte(r.URL.Path)
	_ = upath
	if !bytes.HasPrefix([]byte(upath), moxierun.Lit("/")) {
		upath = moxierun.Concat(moxierun.Lit("/"), []byte(upath))
		r.URL.Path = []byte(upath)
	}
	serveFile(w, r, f.root, path.Clean([]byte(upath)), true)
}

type httpRange struct {
	start  int64
	length int64
}

func (r *httpRange) contentRange(size int64) (rb []byte) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*httpRange).contentRange called on nil"))
	}
	return []byte(fmt.Sprintf(moxierun.Lit("bytes %d-%d/%d"), r.start, r.start+r.length-1, size))
}

func (r *httpRange) mimeHeader(contentType []byte, size int64) (rmIMEHeader textproto.MIMEHeader) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*httpRange).mimeHeader called on nil"))
	}
	return textproto.MIMEHeader{"Content-Range": {r.contentRange(size)}, "Content-Type": {contentType}}
}

func parseRange(s []byte, size int64) (rhttpRange []httpRange, rerr error) {
	if int32(len(s)) == 0 {
		return nil, nil
	}
	var b = moxierun.Lit("bytes=")
	_ = b
	if !bytes.HasPrefix(s, b) {
		return nil, errors.New(moxierun.Lit("invalid range"))
	}
	var ranges []httpRange
	_ = ranges
	noOverlap := false
	_ = noOverlap
	for _, ra := range bytes.Split(moxierun.Reslice(s, int32(int32(len(b))), int32(len(s))), moxierun.Lit(",")) {
		_ = ra
		ra = textproto.TrimString(ra)
		if int32(len(ra)) == 0 {
			continue
		}

		if int32(len(ranges)) >= 200 {
			return nil, errors.New(moxierun.Lit("invalid range: too many ranges"))
		}
		start, end, ok := bytes.Cut(ra, moxierun.Lit("-"))
		_ = start
		_ = end
		_ = ok
		if !ok {
			return nil, errors.New(moxierun.Lit("invalid range"))
		}
		start, end = textproto.TrimString(start), textproto.TrimString(end)
		var r httpRange
		_ = r
		if int32(len(start)) == 0 {

			if int32(len(end)) == 0 || end[0] == '-' {
				return nil, errors.New(moxierun.Lit("invalid range"))
			}
			i, err := strconv.ParseInt(end, 10, 64)
			_ = i
			_ = err
			if i < 0 || err != nil {
				return nil, errors.New(moxierun.Lit("invalid range"))
			}
			if i > size {
				i = size
			}
			r.start = size - i
			r.length = size - r.start
		} else {
			i, err := strconv.ParseInt(start, 10, 64)
			_ = i
			_ = err
			if err != nil || i < 0 {
				return nil, errors.New(moxierun.Lit("invalid range"))
			}
			if i >= size {

				noOverlap = true
				continue
			}
			r.start = i
			if int32(len(end)) == 0 {

				r.length = size - r.start
			} else {
				e, er7 := strconv.ParseInt(end, 10, 64)
				_ = e
				_ = er7
				if er7 != nil || r.start > e {
					return nil, errors.New(moxierun.Lit("invalid range"))
				}
				if e >= size {
					e = size - 1
				}
				r.length = e - r.start + 1
			}
		}
		ranges = moxierun.Push(ranges, r)
	}
	if noOverlap && int32(len(ranges)) == 0 {

		return nil, errNoOverlap
	}
	return moxierun.Clone(ranges), nil
}

type countingWriter int64

func (w countingWriter) Write(p []byte) (n int32, err error) {
	w += countingWriter(int32(len(p)))
	return int32(len(p)), nil
}

func rangesMIMESize(ranges []httpRange, contentType []byte, contentSize int64) (encSize int64) {
	var w countingWriter
	_ = w
	mw := multipart.NewWriter(&w)
	_ = mw
	for _, ra := range ranges {
		_ = ra
		mw.CreatePart(ra.mimeHeader(contentType, contentSize))
		encSize += ra.length
	}
	mw.Close()
	encSize += int64(w)
	return
}

func sumRangesSize(ranges []httpRange) (size int64) {
	for _, ra := range ranges {
		_ = ra
		size += ra.length
	}
	return
}

//mxtogo:generated stringer
func (v Dir) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v osPathStatter) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v fsPathStatter) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v anyDirs) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v seekSizer) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v fileInfoSizer) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v fileHandler) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v ioFS) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v ioFile) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v httpRange) String() string {
	return string(moxierun.Render(v))
}
