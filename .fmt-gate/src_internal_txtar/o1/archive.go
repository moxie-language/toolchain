package txtar

import (
	"moxieout/bytes"
	"moxieout/fmt"
	"moxieout/moxierun"
	"moxieout/os"
)

type Archive struct {
	Comment []byte
	Files   []File
}

type File struct {
	Name []byte
	Data []byte
}

func Format(a *Archive) (out []byte) {
	var buf bytes.Buffer
	_ = buf
	buf.Write(fixNL(a.Comment))
	for _, f := range a.Files {
		_ = f
		fmt.Fprintf(&buf, moxierun.Lit("-- %s --\n"), f.Name)
		buf.Write(fixNL(f.Data))
	}
	return []byte(buf.Bytes())
}

func ParseFile(file []byte) (out *Archive, rerr error) {
	data, err := os.ReadFile(file)
	_ = data
	_ = err
	if err != nil {
		return nil, err
	}
	return Parse(data), nil
}

func Parse(data []byte) (out *Archive) {
	a := &Archive{}
	_ = a
	var name []byte
	_ = name
	a.Comment, name, data = findFileMarker(data)
	for int32(len(name)) != 0 {
		f := File{name, nil}
		_ = f
		f.Data, name, data = findFileMarker(data)
		a.Files = moxierun.Push(a.Files, f)
	}
	return a
}

var newlineMarker = moxierun.Lit("\n-- ")

var marker = moxierun.Lit("-- ")

var markerEnd = moxierun.Lit(" --")

func findFileMarker(data []byte) (before []byte, name []byte, after []byte) {
	var i int32
	_ = i
	for {
		if name, after = isMarker(moxierun.Reslice(data, int32(i), int32(len(data)))); int32(len(name)) != 0 {
			return []byte(moxierun.Reslice(data, int32(0), int32(i))), []byte(name), []byte(after)
		}
		j := bytes.Index(moxierun.Reslice(data, int32(i), int32(len(data))), newlineMarker)
		_ = j
		if j < 0 {
			return []byte(fixNL(data)), moxierun.Lit(""), nil
		}
		i += j + 1
	}
	panic("moxie: unreachable")
}

func isMarker(data []byte) (name []byte, after []byte) {
	if !bytes.HasPrefix(data, marker) {
		return moxierun.Lit(""), nil
	}
	if i := bytes.IndexByte(data, '\n'); i >= 0 {
		data, after = moxierun.Reslice(data, int32(0), int32(i)), moxierun.Reslice(data, int32(i+1), int32(len(data)))
	}
	if !(bytes.HasSuffix(data, markerEnd) && int32(len(data)) >= int32(len(marker))+int32(len(markerEnd))) {
		return moxierun.Lit(""), nil
	}
	return []byte(bytes.TrimSpace([]byte(moxierun.Reslice(data, int32(int32(len(marker))), int32(int32(len(data))-int32(len(markerEnd))))))), []byte(after)
}

func fixNL(data []byte) (out []byte) {
	if int32(len(data)) == 0 || data[int32(len(data))-1] == '\n' {
		return []byte(data)
	}
	d := make([]byte, int32(len(data))+1)
	_ = d
	copy(d, data)
	d[int32(len(data))] = '\n'
	return []byte(d)
}

//mxtogo:generated stringer
func (v Archive) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v File) String() string {
	return string(moxierun.Render(v))
}
