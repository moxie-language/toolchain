package tls13

import (
	"moxieout/crypto/internal/fips140/hkdf"
	"moxieout/crypto/internal/fips140deps/byteorder"
	"moxieout/hash"
	"moxieout/moxierun"
)

func ExpandLabel[H hash.Hash](hfn func() H, secret []byte, label []byte, context []byte, length int32) (ret0 []byte) {
	if int32(len(moxierun.Lit("tls13 ")))+int32(len(label)) > 255 || int32(len(context)) > 255 {
		moxierun.Fatal(moxierun.Lit("tls13: label or context too long"))
	}
	hkdfLabel := make([]byte, 0, 2+1+int32(len(moxierun.Lit("tls13 ")))+int32(len(label))+1+int32(len(context)))
	_ = hkdfLabel
	hkdfLabel = byteorder.BEAppendUint16(hkdfLabel, uint16(length))
	hkdfLabel = moxierun.Push(hkdfLabel, byte(int32(len(moxierun.Lit("tls13 ")))+int32(len(label))))
	hkdfLabel = moxierun.Push(hkdfLabel, moxierun.Lit("tls13 ")...)
	hkdfLabel = moxierun.Push(hkdfLabel, label...)
	hkdfLabel = moxierun.Push(hkdfLabel, byte(int32(len(context))))
	hkdfLabel = moxierun.Push(hkdfLabel, context...)
	return []byte(hkdf.Expand(hfn, secret, hkdfLabel, length))
}

func extract[H hash.Hash](hfn func() H, newSecret []byte, currentSecret []byte) (ret0 []byte) {
	if moxierun.BytesEqual(newSecret, nil) {
		newSecret = make([]byte, hfn().Size())
	}
	return []byte(hkdf.Extract(hfn, newSecret, currentSecret))
}

func deriveSecret[H hash.Hash](hfn func() H, secret []byte, label []byte, transcript hash.Hash) (ret0 []byte) {
	if transcript == nil {
		transcript = hfn()
	}
	return []byte(ExpandLabel(hfn, secret, label, transcript.Sum(nil), transcript.Size()))
}

var resumptionBinderLabel = moxierun.Lit("res binder")

var clientEarlyTrafficLabel = moxierun.Lit("c e traffic")

var clientHandshakeTrafficLabel = moxierun.Lit("c hs traffic")

var serverHandshakeTrafficLabel = moxierun.Lit("s hs traffic")

var clientApplicationTrafficLabel = moxierun.Lit("c ap traffic")

var serverApplicationTrafficLabel = moxierun.Lit("s ap traffic")

var earlyExporterLabel = moxierun.Lit("e exp master")

var exporterLabel = moxierun.Lit("exp master")

var resumptionLabel = moxierun.Lit("res master")

type EarlySecret struct {
	secret []byte
	hash   func() hash.Hash
}

func NewEarlySecret(h func() hash.Hash, psk []byte) (ret0 *EarlySecret) {
	return &EarlySecret{secret: extract(h, psk, nil), hash: h}
}

func (s *EarlySecret) ResumptionBinderKey() (ret0 []byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls13.(*EarlySecret).ResumptionBinderKey called on nil"))
	}
	return []byte(deriveSecret(s.hash, s.secret, resumptionBinderLabel, nil))
}

func (s *EarlySecret) ClientEarlyTrafficSecret(transcript hash.Hash) (ret0 []byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls13.(*EarlySecret).ClientEarlyTrafficSecret called on nil"))
	}
	return []byte(deriveSecret(s.hash, s.secret, clientEarlyTrafficLabel, transcript))
}

type HandshakeSecret struct {
	secret []byte
	hash   func() hash.Hash
}

func (s *EarlySecret) HandshakeSecret(sharedSecret []byte) (ret0 *HandshakeSecret) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls13.(*EarlySecret).HandshakeSecret called on nil"))
	}
	derived := deriveSecret(s.hash, s.secret, moxierun.Lit("derived"), nil)
	_ = derived
	return &HandshakeSecret{secret: extract(s.hash, sharedSecret, derived), hash: s.hash}
}

func (s *HandshakeSecret) ClientHandshakeTrafficSecret(transcript hash.Hash) (ret0 []byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls13.(*HandshakeSecret).ClientHandshakeTrafficSecret called on nil"))
	}
	return []byte(deriveSecret(s.hash, s.secret, clientHandshakeTrafficLabel, transcript))
}

func (s *HandshakeSecret) ServerHandshakeTrafficSecret(transcript hash.Hash) (ret0 []byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls13.(*HandshakeSecret).ServerHandshakeTrafficSecret called on nil"))
	}
	return []byte(deriveSecret(s.hash, s.secret, serverHandshakeTrafficLabel, transcript))
}

type MasterSecret struct {
	secret []byte
	hash   func() hash.Hash
}

func (s *HandshakeSecret) MasterSecret() (ret0 *MasterSecret) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls13.(*HandshakeSecret).MasterSecret called on nil"))
	}
	derived := deriveSecret(s.hash, s.secret, moxierun.Lit("derived"), nil)
	_ = derived
	return &MasterSecret{secret: extract(s.hash, nil, derived), hash: s.hash}
}

func (s *MasterSecret) ClientApplicationTrafficSecret(transcript hash.Hash) (ret0 []byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls13.(*MasterSecret).ClientApplicationTrafficSecret called on nil"))
	}
	return []byte(deriveSecret(s.hash, s.secret, clientApplicationTrafficLabel, transcript))
}

func (s *MasterSecret) ServerApplicationTrafficSecret(transcript hash.Hash) (ret0 []byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls13.(*MasterSecret).ServerApplicationTrafficSecret called on nil"))
	}
	return []byte(deriveSecret(s.hash, s.secret, serverApplicationTrafficLabel, transcript))
}

func (s *MasterSecret) ResumptionMasterSecret(transcript hash.Hash) (ret0 []byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls13.(*MasterSecret).ResumptionMasterSecret called on nil"))
	}
	return []byte(deriveSecret(s.hash, s.secret, resumptionLabel, transcript))
}

type ExporterMasterSecret struct {
	secret []byte
	hash   func() hash.Hash
}

func (s *MasterSecret) ExporterMasterSecret(transcript hash.Hash) (ret0 *ExporterMasterSecret) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls13.(*MasterSecret).ExporterMasterSecret called on nil"))
	}
	return &ExporterMasterSecret{secret: deriveSecret(s.hash, s.secret, exporterLabel, transcript), hash: s.hash}
}

func (s *EarlySecret) EarlyExporterMasterSecret(transcript hash.Hash) (ret0 *ExporterMasterSecret) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls13.(*EarlySecret).EarlyExporterMasterSecret called on nil"))
	}
	return &ExporterMasterSecret{secret: deriveSecret(s.hash, s.secret, earlyExporterLabel, transcript), hash: s.hash}
}

func (s *ExporterMasterSecret) Exporter(label []byte, context []byte, length int32) (ret0 []byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls13.(*ExporterMasterSecret).Exporter called on nil"))
	}
	secret := deriveSecret(s.hash, s.secret, label, nil)
	_ = secret
	h := s.hash()
	_ = h
	h.Write(context)
	return []byte(ExpandLabel(s.hash, secret, moxierun.Lit("exporter"), h.Sum(nil), length))
}

func TestingOnlyExporterSecret(s *ExporterMasterSecret) (ret0 []byte) {
	return []byte(s.secret)
}

//mxtogo:generated stringer
func (v EarlySecret) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v HandshakeSecret) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v MasterSecret) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v ExporterMasterSecret) String() string {
	return string(moxierun.Render(v))
}
