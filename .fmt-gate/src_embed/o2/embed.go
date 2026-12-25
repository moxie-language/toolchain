package embed

import (
	"moxieout/errors"
	"moxieout/internal/bytealg"
	"moxieout/internal/stringslite"
	"moxieout/io"
	"moxieout/io/fs"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
	"moxieout/time"
	"unsafe"
)

type FS struct {
	files *[]file
}

func split(name []byte) (dir []byte, elem []byte, isDir bool) {
	name, isDir = stringslite.CutSuffix([]byte(name), moxierun.Lit("/"))
	i := bytealg.LastIndexByteString([]byte(name), '/')
	_ = i
	if i < 0 {
		return moxierun.Lit("."), []byte(name), isDir
	}
	return []byte(name[:i]), []byte(name[i+1:]), isDir
}

type file struct {
	name []byte
	data []byte
}

func (f *file) Name() (out []byte) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: embed.(*file).Name called on nil"))
	}
	_, elem, _ := split(f.name)
	_ = elem
	return []byte(elem)
}

func (f *file) Size() (out int64) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: embed.(*file).Size called on nil"))
	}
	return int64(int32(len(f.data)))
}

func (f *file) ModTime() (out time.Time) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: embed.(*file).ModTime called on nil"))
	}
	return time.Time{}
}

func (f *file) IsDir() (out bool) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: embed.(*file).IsDir called on nil"))
	}
	_, _, isDir := split(f.name)
	_ = isDir
	return isDir
}

func (f *file) Sys() (out unsafe.Pointer) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: embed.(*file).Sys called on nil"))
	}
	return nil
}

func (f *file) Type() (out fs.FileMode) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: embed.(*file).Type called on nil"))
	}
	mode := f.Mode()
	_ = mode
	return mode.Type()
}

func (f *file) Info() (out fs.FileInfo, err error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: embed.(*file).Info called on nil"))
	}
	return f, nil
}

func (f *file) Mode() (out fs.FileMode) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: embed.(*file).Mode called on nil"))
	}
	if f.IsDir() {
		return fs.ModeDir | 0555
	}
	return 0444
}

func (f *file) String() (out string) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: embed.(*file).String called on nil"))
	}
	return string(fs.FormatFileInfo(f))
}

func _dotFile() (out *file) { return &file{name: moxierun.Lit("./")} }

func (f *FS) lookup(name []byte) (out *file) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: embed.(*FS).lookup called on nil"))
	}
	if !fs.ValidPath([]byte(name)) {

		return nil
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit(".")) {
		return _dotFile()
	}
	if f.files == nil {
		return nil
	}

	dir, elem, _ := split(name)
	_ = dir
	_ = elem
	files := *f.files
	_ = files
	i, j := int32(0), int32(int32(len(files)))
	_ = i
	_ = j
	for i < j {
		h := int32(uint32(i+j) >> 1)
		_ = h
		idir, ielem, _ := split(files[h].name)
		_ = idir
		_ = ielem
		if moxierun.BytesLess([]byte(dir), []byte(idir)) || moxierun.BytesEqual([]byte(idir), []byte(dir)) && !moxierun.BytesLess([]byte(ielem), []byte(elem)) {
			j = h
		} else {
			i = h + 1
		}
	}
	if i < int32(int32(len(files))) && moxierun.BytesEqual(stringslite.TrimSuffix([]byte(files[i].name), moxierun.Lit("/")), []byte(name)) {
		return &files[i]
	}
	return nil
}

func (f *FS) readDir(dir []byte) (out []file) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: embed.(*FS).readDir called on nil"))
	}
	if f.files == nil {
		return nil
	}

	files := *f.files
	_ = files
	i, j := int32(0), int32(int32(len(files)))
	_ = i
	_ = j
	for i < j {
		h := int32(uint32(i+j) >> 1)
		_ = h
		idir, _, _ := split(files[h].name)
		_ = idir
		if !moxierun.BytesLess([]byte(idir), []byte(dir)) {
			j = h
		} else {
			i = h + 1
		}
	}
	k, l := int32(0), int32(int32(len(files)))
	_ = k
	_ = l
	for k < l {
		h := int32(uint32(k+l) >> 1)
		_ = h
		jdir, _, _ := split(files[h].name)
		_ = jdir
		if moxierun.BytesLess([]byte(dir), []byte(jdir)) {
			l = h
		} else {
			k = h + 1
		}
	}
	return moxierun.Reslice(files, int32(i), int32(k))
}

func (f *FS) Open(name []byte) (out fs.File, err error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: embed.(*FS).Open called on nil"))
	}
	entry := f.lookup(name)
	_ = entry
	if entry == nil {
		return nil, &fs.PathError{Op: moxierun.Lit("open"), Path: []byte(name), Err: fs.ErrNotExist}
	}
	if entry.IsDir() {
		return &openDir{entry, f.readDir(name), 0}, nil
	}
	return &openFile{entry, 0}, nil
}

func (f *FS) ReadDir(name []byte) (out []fs.DirEntry, err error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: embed.(*FS).ReadDir called on nil"))
	}
	entry, openErr := f.Open(name)
	_ = entry
	_ = openErr
	if openErr != nil {
		return nil, openErr
	}
	dir, ok := entry.(*openDir)
	_ = dir
	_ = ok
	if !ok {
		return nil, &fs.PathError{Op: moxierun.Lit("read"), Path: []byte(name), Err: errors.New(moxierun.Lit("not a directory"))}
	}
	list := make([]fs.DirEntry, int32(len(dir.files)))
	_ = list
	for __moxie_i := range list {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		list[i] = &dir.files[i]
	}
	return moxierun.Clone(list), nil
}

func (f *FS) ReadFile(name []byte) (out []byte, err error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: embed.(*FS).ReadFile called on nil"))
	}
	entry, openErr := f.Open(name)
	_ = entry
	_ = openErr
	if openErr != nil {
		return nil, openErr
	}
	ofile, ok := entry.(*openFile)
	_ = ofile
	_ = ok
	if !ok {
		return nil, &fs.PathError{Op: moxierun.Lit("read"), Path: []byte(name), Err: errors.New(moxierun.Lit("is a directory"))}
	}
	return []byte([]byte(ofile.f.data)), nil
}

type openFile struct {
	f      *file
	offset int64
}

func (f *openFile) Close() (out error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: embed.(*openFile).Close called on nil"))
	}
	return nil
}

func (f *openFile) Stat() (out fs.FileInfo, err error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: embed.(*openFile).Stat called on nil"))
	}
	return f.f, nil
}

func (f *openFile) Read(b []byte) (out int32, err error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: embed.(*openFile).Read called on nil"))
	}
	if f.offset >= int64(int32(len(f.f.data))) {
		return 0, io.EOF
	}
	if f.offset < 0 {
		return 0, &fs.PathError{Op: moxierun.Lit("read"), Path: []byte(f.f.name), Err: fs.ErrInvalid}
	}
	n := mxutil.CopyFrom(b, []byte(f.f.data), int32(f.offset))
	_ = n
	f.offset += int64(n)
	return n, nil
}

func (f *openFile) Seek(offset int64, whence int32) (out int64, err error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: embed.(*openFile).Seek called on nil"))
	}
	switch whence {
	case 0:

	case 1:
		offset += f.offset
	case 2:
		offset += int64(int32(len(f.f.data)))
	}
	if offset < 0 || offset > int64(int32(len(f.f.data))) {
		return 0, &fs.PathError{Op: moxierun.Lit("seek"), Path: []byte(f.f.name), Err: fs.ErrInvalid}
	}
	f.offset = offset
	return offset, nil
}

func (f *openFile) ReadAt(b []byte, offset int64) (out int32, err error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: embed.(*openFile).ReadAt called on nil"))
	}
	if offset < 0 || offset > int64(int32(len(f.f.data))) {
		return 0, &fs.PathError{Op: moxierun.Lit("read"), Path: []byte(f.f.name), Err: fs.ErrInvalid}
	}
	n := mxutil.CopyFrom(b, []byte(f.f.data), int32(offset))
	_ = n
	if n < int32(len(b)) {
		return n, io.EOF
	}
	return n, nil
}

type openDir struct {
	f      *file
	files  []file
	offset int32
}

func (d *openDir) Close() (out error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: embed.(*openDir).Close called on nil"))
	}
	return nil
}

func (d *openDir) Stat() (out fs.FileInfo, err error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: embed.(*openDir).Stat called on nil"))
	}
	return d.f, nil
}

func (d *openDir) Read(p []byte) (out int32, err error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: embed.(*openDir).Read called on nil"))
	}
	return 0, &fs.PathError{Op: moxierun.Lit("read"), Path: []byte(d.f.name), Err: errors.New(moxierun.Lit("is a directory"))}
}

func (d *openDir) ReadDir(count int32) (out []fs.DirEntry, err error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: embed.(*openDir).ReadDir called on nil"))
	}
	var n int32 = int32(len(d.files)) - d.offset
	_ = n
	if n == 0 {
		if count <= 0 {
			return nil, nil
		}
		return nil, io.EOF
	}
	if count > 0 && n > count {
		n = count
	}
	list := make([]fs.DirEntry, n)
	_ = list
	for __moxie_i := range list {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		list[i] = &d.files[d.offset+i]
	}
	d.offset += n
	return moxierun.Clone(list), nil
}

//mxtogo:generated stringer
func (v FS) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v openFile) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v openDir) String() string {
	return string(moxierun.Render(v))
}
