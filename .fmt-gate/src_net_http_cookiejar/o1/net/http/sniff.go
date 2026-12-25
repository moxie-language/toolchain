package http

import (
	"moxieout/bytes"
	"moxieout/encoding/binary"
	"moxieout/moxierun"
)

var sniffLen int32 = 512

func DetectContentType(data []byte) (rb []byte) {
	if int32(len(data)) > sniffLen {
		data = moxierun.Resize(data, sniffLen)
	}
	var firstNonWS int32 = 0
	_ = firstNonWS
	for ; firstNonWS < int32(len(data)) && isWS(data[firstNonWS]); firstNonWS++ {
	}
	for _, sig := range _sniffSignatures() {
		_ = sig
		if ct := sig.match(data, firstNonWS); int32(len(ct)) != 0 {
			return []byte(ct)
		}
	}
	return moxierun.Lit("application/octet-stream")
}

func isWS(b byte) (rok bool) {
	switch b {
	case '\t', '\n', '\x0c', '\r', ' ':
		return true
	}
	return false
}

func isTT(b byte) (rok bool) {
	switch b {
	case ' ', '>':
		return true
	}
	return false
}

type sniffSig interface {
	match(data []byte, firstNonWS int32) []byte
}

var _sniffSignaturesTable = []sniffSig{&htmlSig{pat: moxierun.Lit("<!DOCTYPE HTML")}, &htmlSig{pat: moxierun.Lit("<HTML")}, &htmlSig{pat: moxierun.Lit("<HEAD")}, &htmlSig{pat: moxierun.Lit("<SCRIPT")}, &htmlSig{pat: moxierun.Lit("<IFRAME")}, &htmlSig{pat: moxierun.Lit("<H1")}, &htmlSig{pat: moxierun.Lit("<DIV")}, &htmlSig{pat: moxierun.Lit("<FONT")}, &htmlSig{pat: moxierun.Lit("<TABLE")}, &htmlSig{pat: moxierun.Lit("<A")}, &htmlSig{pat: moxierun.Lit("<STYLE")}, &htmlSig{pat: moxierun.Lit("<TITLE")}, &htmlSig{pat: moxierun.Lit("<B")}, &htmlSig{pat: moxierun.Lit("<BODY")}, &htmlSig{pat: moxierun.Lit("<BR")}, &htmlSig{pat: moxierun.Lit("<P")}, &htmlSig{pat: moxierun.Lit("<!--")}, &maskedSig{mask: moxierun.Lit("\xFF\xFF\xFF\xFF\xFF"), pat: moxierun.Lit("<?xml"), skipWS: true, ct: moxierun.Lit("text/xml; charset=utf-8")}, &exactSig{moxierun.Lit("%PDF-"), moxierun.Lit("application/pdf")}, &exactSig{moxierun.Lit("%!PS-Adobe-"), moxierun.Lit("application/postscript")}, &maskedSig{mask: moxierun.Lit("\xFF\xFF\x00\x00"), pat: moxierun.Lit("\xFE\xFF\x00\x00"), ct: moxierun.Lit("text/plain; charset=utf-16be")}, &maskedSig{mask: moxierun.Lit("\xFF\xFF\x00\x00"), pat: moxierun.Lit("\xFF\xFE\x00\x00"), ct: moxierun.Lit("text/plain; charset=utf-16le")}, &maskedSig{mask: moxierun.Lit("\xFF\xFF\xFF\x00"), pat: moxierun.Lit("\xEF\xBB\xBF\x00"), ct: moxierun.Lit("text/plain; charset=utf-8")}, &exactSig{moxierun.Lit("\x00\x00\x01\x00"), moxierun.Lit("image/x-icon")}, &exactSig{moxierun.Lit("\x00\x00\x02\x00"), moxierun.Lit("image/x-icon")}, &exactSig{moxierun.Lit("BM"), moxierun.Lit("image/bmp")}, &exactSig{moxierun.Lit("GIF87a"), moxierun.Lit("image/gif")}, &exactSig{moxierun.Lit("GIF89a"), moxierun.Lit("image/gif")}, &maskedSig{mask: moxierun.Lit("\xFF\xFF\xFF\xFF\x00\x00\x00\x00\xFF\xFF\xFF\xFF\xFF\xFF"), pat: moxierun.Lit("RIFF\x00\x00\x00\x00WEBPVP"), ct: moxierun.Lit("image/webp")}, &exactSig{moxierun.Lit("\x89PNG\x0D\x0A\x1A\x0A"), moxierun.Lit("image/png")}, &exactSig{moxierun.Lit("\xFF\xD8\xFF"), moxierun.Lit("image/jpeg")}, &maskedSig{mask: moxierun.Lit("\xFF\xFF\xFF\xFF\x00\x00\x00\x00\xFF\xFF\xFF\xFF"), pat: moxierun.Lit("FORM\x00\x00\x00\x00AIFF"), ct: moxierun.Lit("audio/aiff")}, &maskedSig{mask: moxierun.Lit("\xFF\xFF\xFF"), pat: moxierun.Lit("ID3"), ct: moxierun.Lit("audio/mpeg")}, &maskedSig{mask: moxierun.Lit("\xFF\xFF\xFF\xFF\xFF"), pat: moxierun.Lit("OggS\x00"), ct: moxierun.Lit("application/ogg")}, &maskedSig{mask: moxierun.Lit("\xFF\xFF\xFF\xFF\xFF\xFF\xFF\xFF"), pat: moxierun.Lit("MThd\x00\x00\x00\x06"), ct: moxierun.Lit("audio/midi")}, &maskedSig{mask: moxierun.Lit("\xFF\xFF\xFF\xFF\x00\x00\x00\x00\xFF\xFF\xFF\xFF"), pat: moxierun.Lit("RIFF\x00\x00\x00\x00AVI "), ct: moxierun.Lit("video/avi")}, &maskedSig{mask: moxierun.Lit("\xFF\xFF\xFF\xFF\x00\x00\x00\x00\xFF\xFF\xFF\xFF"), pat: moxierun.Lit("RIFF\x00\x00\x00\x00WAVE"), ct: moxierun.Lit("audio/wave")}, &mp4Sig{}, &exactSig{moxierun.Lit("\x1A\x45\xDF\xA3"), moxierun.Lit("video/webm")}, &maskedSig{pat: moxierun.Lit("\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00LP"), mask: moxierun.Lit("\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\xFF\xFF"), ct: moxierun.Lit("application/vnd.ms-fontobject")}, &exactSig{moxierun.Lit("\x00\x01\x00\x00"), moxierun.Lit("font/ttf")}, &exactSig{moxierun.Lit("OTTO"), moxierun.Lit("font/otf")}, &exactSig{moxierun.Lit("ttcf"), moxierun.Lit("font/collection")}, &exactSig{moxierun.Lit("wOFF"), moxierun.Lit("font/woff")}, &exactSig{moxierun.Lit("wOF2"), moxierun.Lit("font/woff2")}, &exactSig{moxierun.Lit("\x1F\x8B\x08"), moxierun.Lit("application/x-gzip")}, &exactSig{moxierun.Lit("PK\x03\x04"), moxierun.Lit("application/zip")}, &exactSig{moxierun.Lit("Rar!\x1A\x07\x00"), moxierun.Lit("application/x-rar-compressed")}, &exactSig{moxierun.Lit("Rar!\x1A\x07\x01\x00"), moxierun.Lit("application/x-rar-compressed")}, &exactSig{moxierun.Lit("\x00\x61\x73\x6D"), moxierun.Lit("application/wasm")}, &textSig{}}

func _sniffSignatures() (rsniffSig []sniffSig) { return _sniffSignaturesTable }

type exactSig struct {
	sig []byte
	ct  []byte
}

func (e *exactSig) match(data []byte, firstNonWS int32) (rb []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*exactSig).match called on nil"))
	}
	if bytes.HasPrefix(data, e.sig) {
		return []byte(e.ct)
	}
	return moxierun.Lit("")
}

type maskedSig struct {
	mask   []byte
	pat    []byte
	skipWS bool
	ct     []byte
}

func (m *maskedSig) match(data []byte, firstNonWS int32) (rb []byte) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*maskedSig).match called on nil"))
	}

	if m.skipWS {
		data = moxierun.Reslice(data, int32(firstNonWS), int32(len(data)))
	}
	if int32(len(m.pat)) != int32(len(m.mask)) {
		return moxierun.Lit("")
	}
	if int32(len(data)) < int32(len(m.pat)) {
		return moxierun.Lit("")
	}
	for __moxie_i, pb := range m.pat {
		_ = __moxie_i
		_ = pb
		var i int32 = int32(__moxie_i)
		_ = i
		maskedData := data[i] & m.mask[i]
		_ = maskedData
		if maskedData != pb {
			return moxierun.Lit("")
		}
	}
	return []byte(m.ct)
}

type htmlSig struct {
	pat []byte
}

func (h *htmlSig) match(data []byte, firstNonWS int32) (rb []byte) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*htmlSig).match called on nil"))
	}
	data = moxierun.Reslice(data, int32(firstNonWS), int32(len(data)))
	if int32(len(data)) < int32(len(h.pat))+1 {
		return moxierun.Lit("")
	}
	for __moxie_i, b := range h.pat {
		_ = __moxie_i
		_ = b
		var i int32 = int32(__moxie_i)
		_ = i
		db := data[i]
		_ = db
		if 'A' <= b && b <= 'Z' {
			db &= 0xDF
		}
		if b != db {
			return moxierun.Lit("")
		}
	}

	if !isTT(data[int32(len(h.pat))]) {
		return moxierun.Lit("")
	}
	return moxierun.Lit("text/html; charset=utf-8")
}

var mp4ftype = moxierun.Lit("ftyp")

var mp4 = moxierun.Lit("mp4")

type mp4Sig struct {
}

func (x mp4Sig) match(data []byte, firstNonWS int32) (rb []byte) {

	if int32(len(data)) < 12 {
		return moxierun.Lit("")
	}
	boxSize := int32(func() uint32 {
		__moxie_recv := binary.BigEndian()
		_ = __moxie_recv
		return __moxie_recv.Uint32(moxierun.Reslice(data, int32(0), int32(4)))
	}())
	_ = boxSize
	if int32(len(data)) < boxSize || boxSize%4 != 0 {
		return moxierun.Lit("")
	}
	if !bytes.Equal(moxierun.Reslice(data, int32(4), int32(8)), mp4ftype) {
		return moxierun.Lit("")
	}
	for st := int32(8); st < boxSize; st += 4 {
		if st == 12 {

			continue
		}
		if bytes.Equal(moxierun.Reslice(data, int32(st), int32(st+3)), mp4) {
			return moxierun.Lit("video/mp4")
		}
	}
	return moxierun.Lit("")
}

type textSig struct {
}

func (x textSig) match(data []byte, firstNonWS int32) (rb []byte) {

	for _, b := range moxierun.Reslice(data, int32(firstNonWS), int32(len(data))) {
		_ = b
		switch {
		case b <= 0x08, b == 0x0B, 0x0E <= b && b <= 0x1A, 0x1C <= b && b <= 0x1F:
			return moxierun.Lit("")
		}
	}
	return moxierun.Lit("text/plain; charset=utf-8")
}

//mxtogo:generated stringer
func (v exactSig) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v maskedSig) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v htmlSig) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v mp4Sig) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v textSig) String() string {
	return string(moxierun.Render(v))
}
