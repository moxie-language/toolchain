package mime

import (
	"moxieout/bytes"
	"moxieout/fmt"
	"moxieout/moxierun"
)

type mimeTypesStore struct {
	types      map[string][]byte
	typesLower map[string][]byte
	extensions map[string][][]byte
	inited     bool
}

var mimeStore *mimeTypesStore

func ownBytes(b []byte) (r []byte) {
	r = make([]byte, int32(len(b)))
	if int32(len(b)) == 0 {
		return []byte(r)
	}
	copy(r, b)
	return []byte(r)
}

func (m *mimeTypesStore) setTypes(lowerExt map[string][]byte, mixExt map[string][]byte) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mime.(*mimeTypesStore).setTypes called on nil"))
	}
	if m.types == nil {
		m.types = map[string][]byte{}
		m.typesLower = map[string][]byte{}
		m.extensions = map[string][][]byte{}
	}
	for _, k := range moxierun.SortedKeys(m.types) {
		_ = k
		delete(m.types, string(k))
	}
	for _, k := range moxierun.SortedKeys(m.typesLower) {
		_ = k
		delete(m.typesLower, string(k))
	}
	for _, k := range moxierun.SortedKeys(m.extensions) {
		_ = k
		delete(m.extensions, string(k))
	}
	for _, k := range moxierun.SortedKeys(lowerExt) {
		_ = k
		v := lowerExt[k]
		_ = v
		m.typesLower[string(ownBytes([]byte(k)))] = ownBytes(v)
	}
	for _, k := range moxierun.SortedKeys(mixExt) {
		_ = k
		v := mixExt[k]
		_ = v
		m.types[string(ownBytes([]byte(k)))] = ownBytes(v)
	}
	var justType []byte
	_ = justType
	var perr error
	_ = perr
	for _, k := range moxierun.SortedKeys(lowerExt) {
		_ = k
		v := lowerExt[k]
		_ = v
		justType, _, perr = ParseMediaType(v)
		if perr != nil {
			moxierun.Fatal(perr.Error())
		}
		m.extensions[string(justType)] = moxierun.Push(m.extensions[string(justType)], ownBytes([]byte(k)))
	}

}

func _builtinTypesLower() (rm map[string][]byte) {
	return map[string][]byte{".avif": moxierun.Lit("image/avif"), ".css": moxierun.Lit("text/css; charset=utf-8"), ".gif": moxierun.Lit("image/gif"), ".htm": moxierun.Lit("text/html; charset=utf-8"), ".html": moxierun.Lit("text/html; charset=utf-8"), ".jpeg": moxierun.Lit("image/jpeg"), ".jpg": moxierun.Lit("image/jpeg"), ".js": moxierun.Lit("text/javascript; charset=utf-8"), ".json": moxierun.Lit("application/json"), ".mjs": moxierun.Lit("text/javascript; charset=utf-8"), ".pdf": moxierun.Lit("application/pdf"), ".png": moxierun.Lit("image/png"), ".svg": moxierun.Lit("image/svg+xml"), ".wasm": moxierun.Lit("application/wasm"), ".webp": moxierun.Lit("image/webp"), ".xml": moxierun.Lit("text/xml; charset=utf-8")}
}

func (m *mimeTypesStore) init() {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mime.(*mimeTypesStore).init called on nil"))
	}
	b := _builtinTypesLower()
	_ = b
	m.setTypes(b, b)
	osInitMime(m)
}

func TypeByExtension(ext []byte) (rb []byte) {
	m := mimeStore
	_ = m
	if !m.inited {
		m.inited = true
		m.init()
	}

	if v, ok := m.types[string(ext)]; ok {
		return []byte(v)
	}

	lower := make([]byte, 0, 10)
	_ = lower
	var utf8RuneSelf byte = 0x80
	_ = utf8RuneSelf
	for i := int32(0); i < int32(len(ext)); i++ {
		c := ext[i]
		_ = c
		if c >= utf8RuneSelf {

			return []byte(m.typesLower[string(bytes.ToLower(ext))])
		}
		if 'A' <= c && c <= 'Z' {
			lower = moxierun.Push(lower, c+('a'-'A'))
		} else {
			lower = moxierun.Push(lower, c)
		}
	}
	return []byte(m.typesLower[string(lower)])
}

func ExtensionsByType(typ []byte) (rbyte [][]byte, rerr error) {
	justType, _, err := ParseMediaType(typ)
	_ = justType
	_ = err
	if err != nil {
		return nil, err
	}
	m := mimeStore
	_ = m
	if !m.inited {
		m.inited = true
		m.init()
	}
	s, ok := m.extensions[string(justType)]
	_ = s
	_ = ok
	if !ok {
		return nil, nil
	}
	ret := moxierun.Push([][]byte(nil), s...)
	_ = ret
	for i := int32(1); i < int32(len(ret)); i++ {
		for j := int32(i); j > 0 && bytes.Compare(ret[j], ret[j-1]) < 0; j-- {
			ret[j], ret[j-1] = ret[j-1], ret[j]
		}
	}
	return moxierun.Clone(ret), nil
}

func AddExtensionType(ext []byte, typ []byte) (rerr error) {
	if !bytes.HasPrefix(ext, moxierun.Lit(".")) {
		return fmt.Errorf(moxierun.Lit("mime: extension %q missing leading dot"), ext)
	}
	m := mimeStore
	_ = m
	if !m.inited {
		m.inited = true
		m.init()
	}
	return m.setExtensionType(ext, typ)
}

func (m *mimeTypesStore) setExtensionType(extension []byte, mimeType []byte) (rerr error) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mime.(*mimeTypesStore).setExtensionType called on nil"))
	}
	justType, param, err := ParseMediaType(mimeType)
	_ = justType
	_ = param
	_ = err
	if err != nil {
		return err
	}
	if bytes.HasPrefix(mimeType, moxierun.Lit("text/")) && int32(len(param[string("charset")])) == 0 {
		param[string("charset")] = moxierun.Lit("utf-8")
		mimeType = []byte(FormatMediaType(mimeType, param))
	}
	extLower := bytes.ToLower(extension)
	_ = extLower

	extension = ownBytes(extension)
	extLower = ownBytes(extLower)
	mimeType = ownBytes(mimeType)
	m.types[string(extension)] = mimeType
	m.typesLower[string(extLower)] = mimeType
	exts := m.extensions[string(justType)]
	_ = exts
	for _, v := range exts {
		_ = v
		if moxierun.BytesEqual(v, extLower) {
			return nil
		}
	}
	m.extensions[string(justType)] = moxierun.Push(exts, extLower)
	return nil
}

//mxtogo:generated stringer
func (v mimeTypesStore) String() string {
	return string(moxierun.Render(v))
}
