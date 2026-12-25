package pkix

import (
	"moxieout/encoding/asn1"
	"moxieout/encoding/hex"
	"moxieout/fmt"
	"moxieout/math/big"
	"moxieout/moxierun"
	"moxieout/time"
	"reflect"
	"unsafe"
)

type AlgorithmIdentifier struct {
	Algorithm  asn1.ObjectIdentifier
	Parameters asn1.RawValue `asn1:"optional"`
}

func _attributeTypeNames() (rm map[string][]byte) {
	return map[string][]byte{"2.5.4.6": moxierun.Lit("C"), "2.5.4.10": moxierun.Lit("O"), "2.5.4.11": moxierun.Lit("OU"), "2.5.4.3": moxierun.Lit("CN"), "2.5.4.5": moxierun.Lit("SERIALNUMBER"), "2.5.4.7": moxierun.Lit("L"), "2.5.4.8": moxierun.Lit("ST"), "2.5.4.9": moxierun.Lit("STREET"), "2.5.4.17": moxierun.Lit("POSTALCODE")}
}

func rdnSequenceString(r [][]AttributeTypeAndValue) (rs []byte) {
	s := moxierun.Lit("")
	_ = s
	for i := int32(0); i < int32(len(r)); i++ {
		rdn := r[int32(len(r))-1-i]
		_ = rdn
		if i > 0 {
			s = moxierun.Concat([]byte(s), moxierun.Lit(","))
		}
		for __moxie_i, tv := range rdn {
			_ = __moxie_i
			_ = tv
			var j int32 = int32(__moxie_i)
			_ = j
			if j > 0 {
				s = moxierun.Concat([]byte(s), moxierun.Lit("+"))
			}
			oidString := tv.Type.String()
			_ = oidString
			atn := _attributeTypeNames()
			_ = atn
			typeName, ok := atn[string(oidString)]
			_ = typeName
			_ = ok
			if !ok {
				derBytes, err := asn1.Marshal(moxierun.TypeDesc(reflect.TypeOf(tv.Value)), unsafe.Pointer(&tv.Value))
				_ = derBytes
				_ = err
				if err == nil {
					s = moxierun.ConcatN([][]byte{[]byte(s), []byte(oidString), moxierun.Lit("=#"), []byte(hex.EncodeToString(derBytes))})
					continue
				}
				typeName = []byte(oidString)
			}
			valueString := fmt.Sprint(moxierun.AsStringer(tv.Value))
			_ = valueString
			escaped := make([]byte, 0, int32(len(valueString)))
			_ = escaped
			for __moxie_i, c := range valueString {
				_ = __moxie_i
				_ = c
				var k int32 = int32(__moxie_i)
				_ = k
				escape := false
				_ = escape
				switch c {
				case ',', '+', '"', '\\', '<', '>', ';':
					escape = true
				case ' ':
					escape = k == 0 || k == int32(len(valueString))-1
				case '#':
					escape = k == 0
				}
				if escape {
					escaped = moxierun.Push(escaped, '\\', c)
				} else {
					escaped = moxierun.Push(escaped, c)
				}
			}
			s = moxierun.ConcatN([][]byte{[]byte(s), []byte(typeName), moxierun.Lit("="), []byte(escaped)})
		}
	}
	return []byte(s)
}

type AttributeTypeAndValue struct {
	Type  asn1.ObjectIdentifier
	Value []byte `asn1:"string"`
}

type AttributeTypeAndValueSET struct {
	Type  asn1.ObjectIdentifier
	Value [][]AttributeTypeAndValue `asn1:"set"`
}

type Extension struct {
	Id       asn1.ObjectIdentifier
	Critical bool `asn1:"optional"`
	Value    []byte
}

type Name struct {
	Country            [][]byte
	Organization       [][]byte
	OrganizationalUnit [][]byte
	Locality           [][]byte
	Province           [][]byte
	StreetAddress      [][]byte
	PostalCode         [][]byte
	SerialNumber       []byte
	CommonName         []byte
	Names              []AttributeTypeAndValue
	ExtraNames         []AttributeTypeAndValue
}

func (n *Name) FillFromRDNSequence(rdns *[][]AttributeTypeAndValue) {
	if n == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: pkix.(*Name).FillFromRDNSequence called on nil"))
	}

	var value []byte
	_ = value
	var t asn1.ObjectIdentifier
	_ = t
	for _, rdn := range *rdns {
		_ = rdn
		if int32(len(rdn)) == 0 {
			continue
		}
		for _, atv := range rdn {
			_ = atv
			n.Names = moxierun.Push(n.Names, atv)
			value = atv.Value
			t = atv.Type
			if int32(len(t)) == 4 && t[0] == 2 && t[1] == 5 && t[2] == 4 {
				switch t[3] {
				case 3:
					n.CommonName = value
				case 5:
					n.SerialNumber = value
				case 6:
					n.Country = moxierun.Push(n.Country, value)
				case 7:
					n.Locality = moxierun.Push(n.Locality, value)
				case 8:
					n.Province = moxierun.Push(n.Province, value)
				case 9:
					n.StreetAddress = moxierun.Push(n.StreetAddress, value)
				case 10:
					n.Organization = moxierun.Push(n.Organization, value)
				case 11:
					n.OrganizationalUnit = moxierun.Push(n.OrganizationalUnit, value)
				case 17:
					n.PostalCode = moxierun.Push(n.PostalCode, value)
				}
			}
		}
	}
}

func _oidCountry() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{2, 5, 4, 6}
}

func _oidOrganization() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{2, 5, 4, 10}
}

func _oidOrganizationalUnit() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{2, 5, 4, 11}
}

func _oidCommonName() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{2, 5, 4, 3}
}

func _oidSerialNumber() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{2, 5, 4, 5}
}

func _oidLocality() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{2, 5, 4, 7}
}

func _oidProvince() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{2, 5, 4, 8}
}

func _oidStreetAddress() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{2, 5, 4, 9}
}

func _oidPostalCode() (robjectIdentifier asn1.ObjectIdentifier) {
	return asn1.ObjectIdentifier{2, 5, 4, 17}
}

func (n *Name) appendRDNs(in [][]AttributeTypeAndValue, values [][]byte, oid asn1.ObjectIdentifier) (rrDNSequence [][]AttributeTypeAndValue) {
	if n == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: pkix.(*Name).appendRDNs called on nil"))
	}
	if int32(len(values)) == 0 || oidInAttributeTypeAndValue(oid, n.ExtraNames) {
		return in
	}
	s := make([]AttributeTypeAndValue, int32(len(values)))
	_ = s
	for __moxie_i, value := range values {
		_ = __moxie_i
		_ = value
		var i int32 = int32(__moxie_i)
		_ = i
		s[i].Type = oid
		s[i].Value = value
	}
	return moxierun.Push(in, s)
}

func (n *Name) ToRDNSequence() (ret [][]AttributeTypeAndValue) {
	if n == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: pkix.(*Name).ToRDNSequence called on nil"))
	}
	ret = n.appendRDNs(ret, n.Country, _oidCountry())
	ret = n.appendRDNs(ret, n.Province, _oidProvince())
	ret = n.appendRDNs(ret, n.Locality, _oidLocality())
	ret = n.appendRDNs(ret, n.StreetAddress, _oidStreetAddress())
	ret = n.appendRDNs(ret, n.PostalCode, _oidPostalCode())
	ret = n.appendRDNs(ret, n.Organization, _oidOrganization())
	ret = n.appendRDNs(ret, n.OrganizationalUnit, _oidOrganizationalUnit())
	if int32(len(n.CommonName)) > 0 {
		ret = n.appendRDNs(ret, [][]byte{[]byte(n.CommonName)}, _oidCommonName())
	}
	if int32(len(n.SerialNumber)) > 0 {
		ret = n.appendRDNs(ret, [][]byte{[]byte(n.SerialNumber)}, _oidSerialNumber())
	}
	for _, atv := range n.ExtraNames {
		_ = atv
		ret = moxierun.Push(ret, []AttributeTypeAndValue{atv})
	}
	return ret
}

func (n Name) String() (rs string) {
	var rdns [][]AttributeTypeAndValue
	_ = rdns

	if n.ExtraNames == nil {
		for _, atv := range n.Names {
			_ = atv
			t := atv.Type
			_ = t
			if int32(len(t)) == 4 && t[0] == 2 && t[1] == 5 && t[2] == 4 {
				switch t[3] {
				case 3, 5, 6, 7, 8, 9, 10, 11, 17:

					continue
				}
			}

			rdns = moxierun.Push(rdns, []AttributeTypeAndValue{atv})
		}
	}
	rdns = moxierun.Push(rdns, n.ToRDNSequence()...)
	return string(rdnSequenceString(rdns))
}

func oidInAttributeTypeAndValue(oid asn1.ObjectIdentifier, atv []AttributeTypeAndValue) (rok bool) {
	for _, a := range atv {
		_ = a
		if a.Type.Equal(oid) {
			return true
		}
	}
	return false
}

type CertificateList struct {
	TBSCertList        TBSCertificateList
	SignatureAlgorithm AlgorithmIdentifier
	SignatureValue     asn1.BitString
}

func (certList *CertificateList) HasExpired(now time.Time) (rok bool) {
	if certList == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: pkix.(*CertificateList).HasExpired called on nil"))
	}
	return !now.Before(certList.TBSCertList.NextUpdate)
}

type TBSCertificateList struct {
	Raw                 asn1.RawContent
	Version             int32 `asn1:"optional,default:0"`
	Signature           AlgorithmIdentifier
	Issuer              [][]AttributeTypeAndValue
	ThisUpdate          time.Time
	NextUpdate          time.Time            `asn1:"optional"`
	RevokedCertificates []RevokedCertificate `asn1:"optional"`
	Extensions          []Extension          `asn1:"tag:0,optional,explicit"`
}

type RevokedCertificate struct {
	SerialNumber   *big.Int
	RevocationTime time.Time
	Extensions     []Extension `asn1:"optional"`
}

//mxtogo:generated stringer
func (v AlgorithmIdentifier) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v AttributeTypeAndValue) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v AttributeTypeAndValueSET) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Extension) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v CertificateList) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v TBSCertificateList) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v RevokedCertificate) String() string {
	return string(moxierun.Render(v))
}
