package multipart

import (
	"moxieout/bytes"
	"moxieout/errors"
	"moxieout/io"
	"moxieout/math"
	"moxieout/moxierun"
	"moxieout/net/textproto"
	"moxieout/os"
)

var ErrMessageTooLarge error

type formCleanup struct {
	form         *Form
	file         *os.File
	combineFiles bool
	numDiskFiles int32
	err          *error
}

func formCleanupRun(c *formCleanup) {
	if c.file != nil {
		if cerr := c.file.Close(); *c.err == nil {
			*c.err = cerr
		}
	}
	if c.combineFiles && c.numDiskFiles > 1 {
		for _, __moxie_key := range moxierun.SortedKeys(c.form.File) {
			_ = __moxie_key
			fhs := c.form.File[__moxie_key]
			_ = fhs
			for _, fh := range fhs {
				_ = fh
				fh.tmpshared = true
			}
		}

	}
	if *c.err != nil {
		c.form.RemoveAll()
		if c.file != nil {
			os.Remove(c.file.Name())
		}
	}
}

func (r *Reader) ReadForm(maxMemory int64) (rform *Form, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: multipart.(*Reader).ReadForm called on nil"))
	}
	return r.readForm(maxMemory)
}

func (r *Reader) readForm(maxMemory int64) (_ *Form, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: multipart.(*Reader).readForm called on nil"))
	}
	form := &Form{map[string][][]byte{}, map[string][]*FileHeader{}}
	_ = form
	var fileOff int64
	_ = fileOff
	cleanup := &formCleanup{form: form, combineFiles: true, err: &rerr}
	_ = cleanup
	var maxParts int32 = 1000
	_ = maxParts
	maxHeaders := defaultMaxMIMEHeaders()
	_ = maxHeaders
	defer formCleanupRun(cleanup)

	maxFileMemoryBytes := maxMemory
	_ = maxFileMemoryBytes
	if maxFileMemoryBytes == math.MaxInt64 {
		maxFileMemoryBytes--
	}
	maxMemoryBytes := maxMemory + int64(10<<20)
	_ = maxMemoryBytes
	if maxMemoryBytes <= 0 {
		if maxMemory < 0 {
			maxMemoryBytes = 0
		} else {
			maxMemoryBytes = math.MaxInt64
		}
	}
	var copyBuf []byte
	_ = copyBuf

	var fh *FileHeader
	_ = fh
	for {
		p, err := r.nextPart(false, maxMemoryBytes, maxHeaders)
		_ = p
		_ = err
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if maxParts <= 0 {
			return nil, ErrMessageTooLarge
		}
		maxParts--
		name := p.FormName()
		_ = name
		if int32(len(name)) == 0 {
			continue
		}
		filename := p.FileName()
		_ = filename

		var mapEntryOverhead int64 = 200
		_ = mapEntryOverhead
		maxMemoryBytes -= int64(int32(len(name)))
		maxMemoryBytes -= mapEntryOverhead
		if maxMemoryBytes < 0 {

			return nil, ErrMessageTooLarge
		}
		var b bytes.Buffer
		_ = b
		if int32(len(filename)) == 0 {

			valN, perr := io.CopyN(&b, p, maxMemoryBytes+1)
			_ = valN
			_ = perr
			if perr != nil && perr != io.EOF {
				return nil, perr
			}
			maxMemoryBytes -= valN
			if maxMemoryBytes < 0 {
				return nil, ErrMessageTooLarge
			}
			form.Value[string(name)] = moxierun.Push(form.Value[string(name)], []byte(b.String()))
			continue
		}

		var fileHeaderSize int64 = 100
		_ = fileHeaderSize
		maxMemoryBytes -= mimeHeaderSize(p.Header)
		maxMemoryBytes -= mapEntryOverhead
		maxMemoryBytes -= fileHeaderSize
		if maxMemoryBytes < 0 {
			return nil, ErrMessageTooLarge
		}
		for _, __moxie_key := range moxierun.SortedKeys(p.Header) {
			_ = __moxie_key
			v := p.Header[__moxie_key]
			_ = v
			maxHeaders -= int64(int32(len(v)))
		}
		fh = &FileHeader{Filename: filename, Header: p.Header}
		n, err := io.CopyN(&b, p, maxFileMemoryBytes+1)
		_ = n
		_ = err
		if err != nil && err != io.EOF {
			return nil, err
		}
		if n > maxFileMemoryBytes {
			if cleanup.file == nil {
				cleanup.file, err = os.CreateTemp(r.tempDir, moxierun.Lit("multipart-"))
				if err != nil {
					return nil, err
				}
			}
			cleanup.numDiskFiles++
			if _, qerr := cleanup.file.Write(b.Bytes()); qerr != nil {
				return nil, qerr
			}
			if moxierun.BytesEqual(copyBuf, nil) {
				copyBuf = make([]byte, 32*1024)
			}

			type writerOnly struct {
				io.Writer
			}

			remainingSize, serr := io.CopyBuffer(writerOnly{cleanup.file}, p, copyBuf)
			_ = remainingSize
			_ = serr
			if serr != nil {
				return nil, serr
			}
			fh.tmpfile = []byte(cleanup.file.Name())
			fh.Size = int64(b.Len()) + remainingSize
			fh.tmpoff = fileOff
			fileOff += fh.Size
			if !cleanup.combineFiles {
				if terr := cleanup.file.Close(); terr != nil {
					return nil, terr
				}
				cleanup.file = nil
			}
		} else {
			fh.content = b.Bytes()
			fh.Size = int64(int32(len(fh.content)))
			maxFileMemoryBytes -= n
			maxMemoryBytes -= n
		}
		form.File[string(name)] = moxierun.Push(form.File[string(name)], fh)
	}
	return form, nil
}

func mimeHeaderSize(h textproto.MIMEHeader) (size int64) {
	size = 400
	for _, k := range moxierun.SortedKeys(h) {
		_ = k
		vs := h[k]
		_ = vs
		size += int64(int32(len(k)))
		size += 200
		for _, v := range vs {
			_ = v
			size += int64(int32(len(v)))
		}
	}

	return size
}

type Form struct {
	Value map[string][][]byte
	File  map[string][]*FileHeader
}

func (f *Form) RemoveAll() (rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: multipart.(*Form).RemoveAll called on nil"))
	}
	var err error
	_ = err
	for _, __moxie_key := range moxierun.SortedKeys(f.File) {
		_ = __moxie_key
		fhs := f.File[__moxie_key]
		_ = fhs
		for _, fh := range fhs {
			_ = fh
			if int32(len(fh.tmpfile)) != 0 {
				e := os.Remove(fh.tmpfile)
				_ = e
				if e != nil && !errors.Is(e, os.ErrNotExist) && err == nil {
					err = e
				}
			}
		}
	}

	return err
}

type FileHeader struct {
	Filename  []byte
	Header    textproto.MIMEHeader
	Size      int64
	content   []byte
	tmpfile   []byte
	tmpoff    int64
	tmpshared bool
}

func (fh *FileHeader) Open() (rfile File, rerr error) {
	if fh == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: multipart.(*FileHeader).Open called on nil"))
	}
	if b := fh.content; !moxierun.BytesEqual(b, nil) {
		r := io.NewSectionReader(bytes.NewReader(b), 0, int64(int32(len(b))))
		_ = r
		return &sectionReadCloser{r, nil}, nil
	}
	if fh.tmpshared {
		f, err := os.Open(fh.tmpfile)
		_ = f
		_ = err
		if err != nil {
			return nil, err
		}
		r := io.NewSectionReader(f, fh.tmpoff, fh.Size)
		_ = r
		return &sectionReadCloser{r, f}, nil
	}
	return os.Open(fh.tmpfile)
}

type File interface {
	io.Reader
	io.ReaderAt
	io.Seeker
	io.Closer
}

type sectionReadCloser struct {
	*io.SectionReader
	io.Closer
}

func (rc *sectionReadCloser) Close() (rerr error) {
	if rc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: multipart.(*sectionReadCloser).Close called on nil"))
	}
	if rc.Closer != nil {
		return rc.Closer.Close()
	}
	return nil
}

func init() { ErrMessageTooLarge = errors.New(moxierun.Lit("multipart: message too large")) }

//mxtogo:generated stringer
func (v formCleanup) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Form) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v FileHeader) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v sectionReadCloser) String() string {
	return string(moxierun.Render(v))
}
