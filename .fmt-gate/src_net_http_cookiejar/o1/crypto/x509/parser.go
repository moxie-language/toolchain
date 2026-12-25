package x509

import (
	"moxieout/bytes"
	"moxieout/crypto"
	"moxieout/crypto/dsa"
	"moxieout/crypto/ecdh"
	"moxieout/crypto/ecdsa"
	"moxieout/crypto/ed25519"
	"moxieout/crypto/elliptic"
	"moxieout/crypto/rsa"
	"moxieout/crypto/x509/pkix"
	"moxieout/encoding/asn1"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/math"
	"moxieout/math/big"
	"moxieout/moxierun"
	"moxieout/net"
	"moxieout/net/url"
	"moxieout/strconv"
	"moxieout/time"
	"moxieout/unicode/utf16"
	"moxieout/unicode/utf8"
	"reflect"
	"unsafe"

	"moxieout/x/crypto/cryptobyte"
	cryptobyte_asn1 "moxieout/x/crypto/cryptobyte/asn1"
)

func isPrintable(b byte) (rok bool) {
	return 'a' <= b && b <= 'z' || 'A' <= b && b <= 'Z' || '0' <= b && b <= '9' || '\'' <= b && b <= ')' || '+' <= b && b <= '/' || b == ' ' || b == ':' || b == '=' || b == '?' || b == '*' || b == '&'

}

func parseASN1String(tag cryptobyte_asn1.Tag, value []byte) (rs []byte, rerr error) {
	switch tag {
	case cryptobyte_asn1.T61String:

		buf := make([]byte, 0, int32(len(value)))
		for _, v := range value {
			_ = v

			buf = utf8.AppendRune(buf, rune(v))
		}
		return []byte(buf), nil
	case cryptobyte_asn1.PrintableString:
		for _, b := range value {
			_ = b
			if !isPrintable(b) {
				return moxierun.Lit(""), errors.New(moxierun.Lit("invalid PrintableString"))
			}
		}
		return []byte(value), nil
	case cryptobyte_asn1.UTF8String:
		if !utf8.Valid(value) {
			return moxierun.Lit(""), errors.New(moxierun.Lit("invalid UTF-8 string"))
		}
		return []byte(value), nil
	case cryptobyte_asn1.Tag(asn1.TagBMPString):

		if int32(len(value))%2 != 0 {
			return moxierun.Lit(""), errors.New(moxierun.Lit("invalid BMPString"))
		}

		if l := int32(int32(len(value))); l >= 2 && value[l-1] == 0 && value[l-2] == 0 {
			value = moxierun.Resize(value, l-2)
		}
		s := make([]uint16, 0, int32(len(value))/2)

		for off := int32(0); off < int32(len(value)); off += 2 {
			point := uint16(value[off])<<8 + uint16(value[off+1])
			_ = point

			if point == 0xfffe || point == 0xffff || (point >= 0xfdd0 && point <= 0xfdef) || (point >= 0xd800 && point <= 0xdfff) {
				return moxierun.Lit(""), errors.New(moxierun.Lit("invalid BMPString"))
			}
			s = moxierun.Push(s, point)
		}
		return []byte(string(utf16.Decode(s))), nil
	case cryptobyte_asn1.IA5String:
		s := value
		if isIA5String([]byte(s)) != nil {
			return moxierun.Lit(""), errors.New(moxierun.Lit("invalid IA5String"))
		}
		return []byte(s), nil
	case cryptobyte_asn1.Tag(asn1.TagNumericString):
		for _, b := range value {
			_ = b
			if !('0' <= b && b <= '9' || b == ' ') {
				return moxierun.Lit(""), errors.New(moxierun.Lit("invalid NumericString"))
			}
		}
		return []byte(value), nil
	}
	return moxierun.Lit(""), fmt.Errorf(moxierun.Lit("unsupported string type: %v"), tag)
}

func parseName(raw cryptobyte.String) (rrDNSequence *[][]pkix.AttributeTypeAndValue, rerr error) {
	if !raw.ReadASN1(&raw, cryptobyte_asn1.SEQUENCE) {
		return nil, errors.New(moxierun.Lit("x509: invalid RDNSequence"))
	}
	var rdnSeq [][]pkix.AttributeTypeAndValue
	_ = rdnSeq
	for !raw.Empty() {
		var rdnSet []pkix.AttributeTypeAndValue
		_ = rdnSet
		var set cryptobyte.String
		_ = set
		if !raw.ReadASN1(&set, cryptobyte_asn1.SET) {
			return nil, errors.New(moxierun.Lit("x509: invalid RDNSequence"))
		}
		for !set.Empty() {
			var atav cryptobyte.String
			_ = atav
			if !set.ReadASN1(&atav, cryptobyte_asn1.SEQUENCE) {
				return nil, errors.New(moxierun.Lit("x509: invalid RDNSequence: invalid attribute"))
			}
			var attr pkix.AttributeTypeAndValue
			_ = attr
			if !atav.ReadASN1ObjectIdentifier(&attr.Type) {
				return nil, errors.New(moxierun.Lit("x509: invalid RDNSequence: invalid attribute type"))
			}
			var rawValue cryptobyte.String
			_ = rawValue
			var valueTag cryptobyte_asn1.Tag
			_ = valueTag
			if !atav.ReadAnyASN1(&rawValue, &valueTag) {
				return nil, errors.New(moxierun.Lit("x509: invalid RDNSequence: invalid attribute value"))
			}
			var err error
			_ = err
			attr.Value, err = parseASN1String(valueTag, rawValue)
			if err != nil {
				return nil, fmt.Errorf(moxierun.Lit("x509: invalid RDNSequence: invalid attribute value: %s"), err)
			}
			rdnSet = moxierun.Push(rdnSet, attr)
		}
		rdnSeq = moxierun.Push(rdnSeq, rdnSet)
	}
	return &rdnSeq, nil
}

func parseAI(der cryptobyte.String) (ralgorithmIdentifier pkix.AlgorithmIdentifier, rerr error) {
	ai := pkix.AlgorithmIdentifier{}
	_ = ai
	if !der.ReadASN1ObjectIdentifier(&ai.Algorithm) {
		return moxierun.Clone(ai), errors.New(moxierun.Lit("x509: malformed OID"))
	}
	if der.Empty() {
		return moxierun.Clone(ai), nil
	}
	var params cryptobyte.String
	_ = params
	var tag cryptobyte_asn1.Tag
	_ = tag
	if !der.ReadAnyASN1Element(&params, &tag) {
		return moxierun.Clone(ai), errors.New(moxierun.Lit("x509: malformed parameters"))
	}
	ai.Parameters.Tag = int32(tag)
	ai.Parameters.FullBytes = params
	return moxierun.Clone(ai), nil
}

func parseTime(der *cryptobyte.String) (rtime time.Time, rerr error) {
	var t time.Time
	_ = t
	switch {
	case der.PeekASN1Tag(cryptobyte_asn1.UTCTime):
		if !der.ReadASN1UTCTime(&t) {
			return t, errors.New(moxierun.Lit("x509: malformed UTCTime"))
		}
	case der.PeekASN1Tag(cryptobyte_asn1.GeneralizedTime):
		if !der.ReadASN1GeneralizedTime(&t) {
			return t, errors.New(moxierun.Lit("x509: malformed GeneralizedTime"))
		}
	default:
		return t, errors.New(moxierun.Lit("x509: unsupported time format"))
	}
	return t, nil
}

func parseValidity(der cryptobyte.String) (rtime time.Time, rtime2 time.Time, rerr error) {
	notBefore, err := parseTime(&der)
	_ = notBefore
	_ = err
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	notAfter, err := parseTime(&der)
	_ = notAfter
	_ = err
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	return notBefore, notAfter, nil
}

func parseExtension(der cryptobyte.String) (rextension pkix.Extension, rerr error) {
	var ext pkix.Extension
	_ = ext
	if !der.ReadASN1ObjectIdentifier(&ext.Id) {
		return moxierun.Clone(ext), errors.New(moxierun.Lit("x509: malformed extension OID field"))
	}
	if der.PeekASN1Tag(cryptobyte_asn1.BOOLEAN) {
		if !der.ReadASN1Boolean(&ext.Critical) {
			return moxierun.Clone(ext), errors.New(moxierun.Lit("x509: malformed extension critical field"))
		}
	}
	var val cryptobyte.String
	_ = val
	if !der.ReadASN1(&val, cryptobyte_asn1.OCTET_STRING) {
		return moxierun.Clone(ext), errors.New(moxierun.Lit("x509: malformed extension value field"))
	}
	ext.Value = val
	return moxierun.Clone(ext), nil
}

func parsePublicKey(keyData *publicKeyInfo) (rpublicKey crypto.PublicKey, rerr error) {
	oid := keyData.Algorithm.Algorithm
	_ = oid
	params := keyData.Algorithm.Parameters
	_ = params
	der := cryptobyte.String(keyData.PublicKey.RightAlign())
	_ = der
	switch {
	case oid.Equal(_oidPublicKeyRSA()):

		if !bytes.Equal(params.FullBytes, asn1.NullBytes()) {
			return nil, errors.New(moxierun.Lit("x509: RSA key missing NULL parameters"))
		}
		p := &pkcs1PublicKey{N: &big.Int{}}
		if !der.ReadASN1(&der, cryptobyte_asn1.SEQUENCE) {
			return nil, errors.New(moxierun.Lit("x509: invalid RSA public key"))
		}
		if !der.ReadASN1Integer(moxierun.TypeDesc(reflect.TypeOf(*p.N)), unsafe.Pointer(p.N)) {
			return nil, errors.New(moxierun.Lit("x509: invalid RSA modulus"))
		}
		if !der.ReadASN1Integer(moxierun.TypeDesc(reflect.TypeOf(p.E)), unsafe.Pointer(&p.E)) {
			return nil, errors.New(moxierun.Lit("x509: invalid RSA public exponent"))
		}
		if p.N.Sign() <= 0 {
			return nil, errors.New(moxierun.Lit("x509: RSA modulus is not a positive number"))
		}
		if p.E <= 0 {
			return nil, errors.New(moxierun.Lit("x509: RSA public exponent is not a positive number"))
		}
		pub := &rsa.PublicKey{E: p.E, N: p.N}
		return pub, nil
	case oid.Equal(_oidPublicKeyECDSA()):
		paramsDer := cryptobyte.String(params.FullBytes)
		namedCurveOID := &asn1.ObjectIdentifier{}
		if !paramsDer.ReadASN1ObjectIdentifier(namedCurveOID) {
			return nil, errors.New(moxierun.Lit("x509: invalid ECDSA parameters"))
		}
		namedCurve := namedCurveFromOID(*namedCurveOID)
		if namedCurve == nil {
			return nil, errors.New(moxierun.Lit("x509: unsupported elliptic curve"))
		}
		x, y := elliptic.Unmarshal(namedCurve, der)
		if x == nil {
			return nil, errors.New(moxierun.Lit("x509: failed to unmarshal elliptic curve point"))
		}
		pub := &ecdsa.PublicKey{Curve: namedCurve, X: x, Y: y}
		return pub, nil
	case oid.Equal(_oidPublicKeyEd25519()):

		if int32(len(params.FullBytes)) != 0 {
			return nil, errors.New(moxierun.Lit("x509: Ed25519 key encoded with illegal parameters"))
		}
		if int32(len(der)) != ed25519.PublicKeySize {
			return nil, errors.New(moxierun.Lit("x509: wrong Ed25519 public key size"))
		}
		return func() crypto.PublicKey {
			__moxie_iface := moxierun.Clone(ed25519.PublicKey(der))
			return &__moxie_iface
		}(), nil
	case oid.Equal(_oidPublicKeyX25519()):

		if int32(len(params.FullBytes)) != 0 {
			return nil, errors.New(moxierun.Lit("x509: X25519 key encoded with illegal parameters"))
		}
		return ecdh.X25519().NewPublicKey(der)
	case oid.Equal(_oidPublicKeyDSA()):
		y := &big.Int{}
		if !der.ReadASN1Integer(moxierun.TypeDesc(reflect.TypeOf(*y)), unsafe.Pointer(y)) {
			return nil, errors.New(moxierun.Lit("x509: invalid DSA public key"))
		}
		pub := &dsa.PublicKey{Y: y, Parameters: dsa.Parameters{P: &big.Int{}, Q: &big.Int{}, G: &big.Int{}}}
		paramsDer := cryptobyte.String(params.FullBytes)
		if !paramsDer.ReadASN1(&paramsDer, cryptobyte_asn1.SEQUENCE) || !paramsDer.ReadASN1Integer(moxierun.TypeDesc(reflect.TypeOf(*pub.Parameters.P)), unsafe.Pointer(pub.Parameters.P)) || !paramsDer.ReadASN1Integer(moxierun.TypeDesc(reflect.TypeOf(*pub.Parameters.Q)), unsafe.Pointer(pub.Parameters.Q)) || !paramsDer.ReadASN1Integer(moxierun.TypeDesc(reflect.TypeOf(*pub.Parameters.G)), unsafe.Pointer(pub.Parameters.G)) {
			return nil, errors.New(moxierun.Lit("x509: invalid DSA parameters"))
		}
		if pub.Y.Sign() <= 0 || pub.Parameters.P.Sign() <= 0 || pub.Parameters.Q.Sign() <= 0 || pub.Parameters.G.Sign() <= 0 {
			return nil, errors.New(moxierun.Lit("x509: zero or negative DSA parameter"))
		}
		return pub, nil
	default:
		return nil, errors.New(moxierun.Lit("x509: unknown public key algorithm"))
	}
	panic("moxie: unreachable")
}

func parseKeyUsageExtension(der cryptobyte.String) (rkeyUsage KeyUsage, rerr error) {
	var usageBits asn1.BitString
	_ = usageBits
	if !der.ReadASN1BitString(&usageBits) {
		return 0, errors.New(moxierun.Lit("x509: invalid key usage"))
	}
	var usage int32
	_ = usage
	for i := int32(0); i < 9; i++ {
		if usageBits.At(i) != 0 {
			usage |= 1 << uint32(i)
		}
	}
	return KeyUsage(usage), nil
}

func parseBasicConstraintsExtension(der cryptobyte.String) (rok bool, rn int32, rerr error) {
	var isCA bool
	_ = isCA
	if !der.ReadASN1(&der, cryptobyte_asn1.SEQUENCE) {
		return false, 0, errors.New(moxierun.Lit("x509: invalid basic constraints"))
	}
	if der.PeekASN1Tag(cryptobyte_asn1.BOOLEAN) {
		if !der.ReadASN1Boolean(&isCA) {
			return false, 0, errors.New(moxierun.Lit("x509: invalid basic constraints"))
		}
	}
	var maxPathLen int32 = -1
	_ = maxPathLen
	if der.PeekASN1Tag(cryptobyte_asn1.INTEGER) {
		var mpl uint32
		_ = mpl
		if !der.ReadASN1Integer(moxierun.TypeDesc(reflect.TypeOf(mpl)), unsafe.Pointer(&mpl)) || mpl > uint32(math.MaxInt) {
			return false, 0, errors.New(moxierun.Lit("x509: invalid basic constraints"))
		}
		maxPathLen = int32(mpl)
	}
	return isCA, maxPathLen, nil
}

type sanEntry struct {
	tag  int32
	data []byte
}

func forEachSAN(der cryptobyte.String) (rentries []sanEntry, rerr error) {
	if !der.ReadASN1(&der, cryptobyte_asn1.SEQUENCE) {
		return nil, errors.New(moxierun.Lit("x509: invalid subject alternative names"))
	}
	for !der.Empty() {
		var san cryptobyte.String
		_ = san
		var tag cryptobyte_asn1.Tag
		_ = tag
		if !der.ReadAnyASN1(&san, &tag) {
			return nil, errors.New(moxierun.Lit("x509: invalid subject alternative name"))
		}
		data := make([]byte, int32(len(san)))
		_ = data
		copy(data, san)
		rentries = moxierun.Push(rentries, sanEntry{tag: int32(tag ^ 0x80), data: data})
	}
	return moxierun.Clone(rentries), nil
}

func parseSANExtension(der cryptobyte.String) (dnsNames [][]byte, emailAddresses [][]byte, ipAddresses []net.IP, uris []*url.URL, err error) {
	entries, err6 := forEachSAN(der)
	_ = entries
	_ = err6
	if err6 != nil {
		return nil, nil, nil, nil, err6
	}
	for _, entry := range entries {
		_ = entry
		tag := entry.tag
		_ = tag
		data := entry.data
		_ = data
		switch tag {
		case nameTypeEmail:
			email := data
			if err4 := isIA5String([]byte(email)); err4 != nil {
				return nil, nil, nil, nil, errors.New(moxierun.Lit("x509: SAN rfc822Name is malformed"))
			}
			emailAddresses = moxierun.Push(emailAddresses, []byte(email))
		case nameTypeDNS:
			name := data
			if err3 := isIA5String([]byte(name)); err3 != nil {
				return nil, nil, nil, nil, errors.New(moxierun.Lit("x509: SAN dNSName is malformed"))
			}
			dnsNames = moxierun.Push(dnsNames, []byte(name))
		case nameTypeURI:
			uriStr := data
			if err2 := isIA5String([]byte(uriStr)); err2 != nil {
				return nil, nil, nil, nil, errors.New(moxierun.Lit("x509: SAN uniformResourceIdentifier is malformed"))
			}
			uri, err1 := url.Parse(uriStr)
			if err1 != nil {
				return nil, nil, nil, nil, fmt.Errorf(moxierun.Lit("x509: cannot parse URI %q: %s"), uriStr, err1)
			}
			if int32(len(uri.Host)) > 0 && !domainNameValid([]byte(uri.Host), false) {
				return nil, nil, nil, nil, fmt.Errorf(moxierun.Lit("x509: cannot parse URI %q: invalid domain"), uriStr)
			}
			uris = moxierun.Push(uris, uri)
		case nameTypeIP:
			switch int32(len(data)) {
			case net.IPv4len, net.IPv6len:
				ipAddresses = moxierun.Push(ipAddresses, data)
			default:
				return nil, nil, nil, nil, errors.New(moxierun.Concat(moxierun.Lit("x509: cannot parse IP address of length "), []byte(strconv.Itoa(int32(len(data))))))
			}
		}
	}
	return moxierun.Clone(dnsNames), moxierun.Clone(emailAddresses), moxierun.Clone(ipAddresses), moxierun.Clone(uris), nil
}

func parseAuthorityKeyIdentifier(e pkix.Extension) (rb []byte, rerr error) {

	if e.Critical {

		return nil, errors.New(moxierun.Lit("x509: authority key identifier incorrectly marked critical"))
	}
	val := cryptobyte.String(e.Value)
	_ = val
	var akid cryptobyte.String
	_ = akid
	if !val.ReadASN1(&akid, cryptobyte_asn1.SEQUENCE) {
		return nil, errors.New(moxierun.Lit("x509: invalid authority key identifier"))
	}
	if akid.PeekASN1Tag(func() cryptobyte_asn1.Tag {
		__moxie_recv := cryptobyte_asn1.Tag(0)
		_ = __moxie_recv
		return __moxie_recv.ContextSpecific()
	}()) {
		if !akid.ReadASN1(&akid, func() cryptobyte_asn1.Tag {
			__moxie_recv := cryptobyte_asn1.Tag(0)
			_ = __moxie_recv
			return __moxie_recv.ContextSpecific()
		}()) {
			return nil, errors.New(moxierun.Lit("x509: invalid authority key identifier"))
		}
		return moxierun.Clone(akid), nil
	}
	return nil, nil
}

func parseExtKeyUsageExtension(der cryptobyte.String) (rextKeyUsage []ExtKeyUsage, robjectIdentifier []asn1.ObjectIdentifier, rerr error) {
	var extKeyUsages []ExtKeyUsage
	_ = extKeyUsages
	var unknownUsages []asn1.ObjectIdentifier
	_ = unknownUsages
	if !der.ReadASN1(&der, cryptobyte_asn1.SEQUENCE) {
		return nil, nil, errors.New(moxierun.Lit("x509: invalid extended key usages"))
	}
	for !der.Empty() {
		var eku asn1.ObjectIdentifier
		_ = eku
		if !der.ReadASN1ObjectIdentifier(&eku) {
			return nil, nil, errors.New(moxierun.Lit("x509: invalid extended key usages"))
		}
		if extKeyUsage, ok := extKeyUsageFromOID(eku); ok {
			extKeyUsages = moxierun.Push(extKeyUsages, extKeyUsage)
		} else {
			unknownUsages = moxierun.Push(unknownUsages, eku)
		}
	}
	return moxierun.Clone(extKeyUsages), moxierun.Clone(unknownUsages), nil
}

func parseCertificatePoliciesExtension(der cryptobyte.String) (roID []OID, rerr error) {
	var oids []OID
	_ = oids
	seenOIDs := map[string]bool{}
	_ = seenOIDs
	if !der.ReadASN1(&der, cryptobyte_asn1.SEQUENCE) {
		return nil, errors.New(moxierun.Lit("x509: invalid certificate policies"))
	}
	for !der.Empty() {
		var cp cryptobyte.String
		_ = cp
		var OIDBytes cryptobyte.String
		_ = OIDBytes
		if !der.ReadASN1(&cp, cryptobyte_asn1.SEQUENCE) || !cp.ReadASN1(&OIDBytes, cryptobyte_asn1.OBJECT_IDENTIFIER) {
			return nil, errors.New(moxierun.Lit("x509: invalid certificate policies"))
		}
		if seenOIDs[string(OIDBytes)] {
			return nil, errors.New(moxierun.Lit("x509: invalid certificate policies"))
		}
		seenOIDs[string(OIDBytes)] = true
		oid, ok := newOIDFromDER(OIDBytes)
		_ = oid
		_ = ok
		if !ok {
			return nil, errors.New(moxierun.Lit("x509: invalid certificate policies"))
		}
		oids = moxierun.Push(oids, oid)
	}
	return moxierun.Clone(oids), nil
}

func isValidIPMask(mask []byte) (rok bool) {
	seenZero := false
	_ = seenZero
	for _, b := range mask {
		_ = b
		if seenZero {
			if b != 0 {
				return false
			}
			continue
		}
		switch b {
		case 0x00, 0x80, 0xc0, 0xe0, 0xf0, 0xf8, 0xfc, 0xfe:
			seenZero = true
		case 0xff:
		default:
			return false
		}
	}
	return true
}

type nameConstraints struct {
	PermittedDNSDomains     [][]byte
	ExcludedDNSDomains      [][]byte
	PermittedIPRanges       []*net.IPNet
	ExcludedIPRanges        []*net.IPNet
	PermittedEmailAddresses [][]byte
	ExcludedEmailAddresses  [][]byte
	PermittedURIDomains     [][]byte
	ExcludedURIDomains      [][]byte
	Critical                bool
}

func parseNameConstraintsExtension(e pkix.Extension) (nc nameConstraints, unhandled bool, err error) {

	outer := cryptobyte.String(e.Value)
	_ = outer
	var toplevel, permitted, excluded cryptobyte.String
	_ = toplevel
	_ = permitted
	_ = excluded
	var havePermitted, haveExcluded bool
	_ = havePermitted
	_ = haveExcluded
	if !outer.ReadASN1(&toplevel, cryptobyte_asn1.SEQUENCE) || !outer.Empty() || !toplevel.ReadOptionalASN1(&permitted, &havePermitted, func() cryptobyte_asn1.Tag {
		__moxie_recv := func() cryptobyte_asn1.Tag {
			__moxie_recv := cryptobyte_asn1.Tag(0)
			return __moxie_recv.ContextSpecific()
		}()
		_ = __moxie_recv
		return __moxie_recv.Constructed()
	}()) || !toplevel.ReadOptionalASN1(&excluded, &haveExcluded, func() cryptobyte_asn1.Tag {
		__moxie_recv := func() cryptobyte_asn1.Tag {
			__moxie_recv := cryptobyte_asn1.Tag(1)
			return __moxie_recv.ContextSpecific()
		}()
		_ = __moxie_recv
		return __moxie_recv.Constructed()
	}()) || !toplevel.Empty() {
		return moxierun.Clone(nc), false, errors.New(moxierun.Lit("x509: invalid NameConstraints extension"))
	}
	if !havePermitted && !haveExcluded || int32(len(permitted)) == 0 && int32(len(excluded)) == 0 {

		return moxierun.Clone(nc), false, errors.New(moxierun.Lit("x509: empty name constraints extension"))
	}
	getValues := func(subtrees cryptobyte.String) (dnsNames [][]byte, ips []*net.IPNet, emails [][]byte, uriDomains [][]byte, err error) {
		for !subtrees.Empty() {
			var seq, value cryptobyte.String
			_ = seq
			_ = value
			var tag cryptobyte_asn1.Tag
			_ = tag
			if !subtrees.ReadASN1(&seq, cryptobyte_asn1.SEQUENCE) || !seq.ReadAnyASN1(&value, &tag) {
				return nil, nil, nil, nil, fmt.Errorf(moxierun.Lit("x509: invalid NameConstraints extension"))
			}
			var (
				dnsTag = func() cryptobyte_asn1.Tag {
					__moxie_recv := cryptobyte_asn1.Tag(2)
					return __moxie_recv.ContextSpecific()
				}()
				emailTag = func() cryptobyte_asn1.Tag {
					__moxie_recv := cryptobyte_asn1.Tag(1)
					return __moxie_recv.ContextSpecific()
				}()
				ipTag = func() cryptobyte_asn1.Tag {
					__moxie_recv := cryptobyte_asn1.Tag(7)
					return __moxie_recv.ContextSpecific()
				}()
				uriTag = func() cryptobyte_asn1.Tag {
					__moxie_recv := cryptobyte_asn1.Tag(6)
					return __moxie_recv.ContextSpecific()
				}()
			)
			_ = dnsTag
			_ = emailTag
			_ = ipTag
			_ = uriTag

			switch tag {
			case dnsTag:
				domain := value
				if err3 := isIA5String([]byte(domain)); err3 != nil {
					return nil, nil, nil, nil, errors.New(moxierun.Concat(moxierun.Lit("x509: invalid constraint value: "), []byte(err3.Error())))
				}
				if !domainNameValid([]byte(domain), true) {
					return nil, nil, nil, nil, fmt.Errorf(moxierun.Lit("x509: failed to parse dnsName constraint %q"), domain)
				}
				dnsNames = moxierun.Push(dnsNames, []byte(domain))
			case ipTag:
				var l int32 = int32(len(value))
				var ip, mask []byte
				switch l {
				case 8:
					ip = moxierun.Reslice(value, int32(0), int32(4))
					mask = moxierun.Reslice(value, int32(4), int32(len(value)))
				case 32:
					ip = moxierun.Reslice(value, int32(0), int32(16))
					mask = moxierun.Reslice(value, int32(16), int32(len(value)))
				default:
					return nil, nil, nil, nil, fmt.Errorf(moxierun.Lit("x509: IP constraint contained value of length %d"), l)
				}
				if !isValidIPMask(mask) {
					return nil, nil, nil, nil, fmt.Errorf(moxierun.Lit("x509: IP constraint contained invalid mask %x"), mask)
				}
				ips = moxierun.Push(ips, &net.IPNet{IP: net.IP(ip), Mask: net.IPMask(mask)})
			case emailTag:
				constraint := value
				if err2 := isIA5String([]byte(constraint)); err2 != nil {
					return nil, nil, nil, nil, errors.New(moxierun.Concat(moxierun.Lit("x509: invalid constraint value: "), []byte(err2.Error())))
				}

				if bytes.Contains([]byte(constraint), moxierun.Lit("@")) {
					if _, ok := parseRFC2821Mailbox([]byte(constraint)); !ok {
						return nil, nil, nil, nil, fmt.Errorf(moxierun.Lit("x509: failed to parse rfc822Name constraint %q"), constraint)
					}
				} else {
					if !domainNameValid([]byte(constraint), true) {
						return nil, nil, nil, nil, fmt.Errorf(moxierun.Lit("x509: failed to parse rfc822Name constraint %q"), constraint)
					}
				}
				emails = moxierun.Push(emails, []byte(constraint))
			case uriTag:
				domain := value
				if err1 := isIA5String([]byte(domain)); err1 != nil {
					return nil, nil, nil, nil, errors.New(moxierun.Concat(moxierun.Lit("x509: invalid constraint value: "), []byte(err1.Error())))
				}
				if !moxierun.BytesEqual(net.ParseIP(domain), nil) {
					return nil, nil, nil, nil, fmt.Errorf(moxierun.Lit("x509: failed to parse URI constraint %q: cannot be IP address"), domain)
				}
				if !domainNameValid([]byte(domain), true) {
					return nil, nil, nil, nil, fmt.Errorf(moxierun.Lit("x509: failed to parse URI constraint %q"), domain)
				}
				uriDomains = moxierun.Push(uriDomains, []byte(domain))
			default:
				unhandled = true
			}
		}
		return dnsNames, ips, emails, uriDomains, nil
	}
	_ = getValues
	if nc.PermittedDNSDomains, nc.PermittedIPRanges, nc.PermittedEmailAddresses, nc.PermittedURIDomains, err = getValues(permitted); err != nil {
		return moxierun.Clone(nc), false, err
	}
	if nc.ExcludedDNSDomains, nc.ExcludedIPRanges, nc.ExcludedEmailAddresses, nc.ExcludedURIDomains, err = getValues(excluded); err != nil {
		return moxierun.Clone(nc), false, err
	}
	nc.Critical = e.Critical
	return moxierun.Clone(nc), unhandled, nil
}

func processExtensions(out *Certificate) (rout *Certificate, rerr error) {
	work := *out
	_ = work
	p := &work
	_ = p
	var err error
	_ = err
	for _, e := range p.Extensions {
		_ = e
		unhandled := false
		_ = unhandled
		if int32(len(e.Id)) == 4 && e.Id[0] == 2 && e.Id[1] == 5 && e.Id[2] == 29 {
			switch e.Id[3] {
			case 15:
				p.KeyUsage, err = parseKeyUsageExtension(e.Value)
				if err != nil {
					return nil, err
				}
			case 19:
				p.IsCA, p.MaxPathLen, err = parseBasicConstraintsExtension(e.Value)
				if err != nil {
					return nil, err
				}
				p.BasicConstraintsValid = true
				p.MaxPathLenZero = p.MaxPathLen == 0
			case 17:
				p.DNSNames, p.EmailAddresses, p.IPAddresses, p.URIs, err = parseSANExtension(e.Value)
				if err != nil {
					return nil, err
				}
				if int32(len(p.DNSNames)) == 0 && int32(len(p.EmailAddresses)) == 0 && int32(len(p.IPAddresses)) == 0 && int32(len(p.URIs)) == 0 {

					unhandled = true
				}
			case 30:
				var nc nameConstraints
				nc, unhandled, err = parseNameConstraintsExtension(e)
				if err != nil {
					return nil, err
				}
				p.PermittedDNSDomains = nc.PermittedDNSDomains
				p.ExcludedDNSDomains = nc.ExcludedDNSDomains
				p.PermittedIPRanges = nc.PermittedIPRanges
				p.ExcludedIPRanges = nc.ExcludedIPRanges
				p.PermittedEmailAddresses = nc.PermittedEmailAddresses
				p.ExcludedEmailAddresses = nc.ExcludedEmailAddresses
				p.PermittedURIDomains = nc.PermittedURIDomains
				p.ExcludedURIDomains = nc.ExcludedURIDomains
				p.PermittedDNSDomainsCritical = nc.Critical
			case 31:

				val := cryptobyte.String(e.Value)
				if !val.ReadASN1(&val, cryptobyte_asn1.SEQUENCE) {
					return nil, errors.New(moxierun.Lit("x509: invalid CRL distribution points"))
				}
				for !val.Empty() {
					var dpDER cryptobyte.String
					_ = dpDER
					if !val.ReadASN1(&dpDER, cryptobyte_asn1.SEQUENCE) {
						return nil, errors.New(moxierun.Lit("x509: invalid CRL distribution point"))
					}
					var dpNameDER cryptobyte.String
					_ = dpNameDER
					var dpNamePresent bool
					_ = dpNamePresent
					if !dpDER.ReadOptionalASN1(&dpNameDER, &dpNamePresent, func() cryptobyte_asn1.Tag {
						__moxie_recv := func() cryptobyte_asn1.Tag {
							__moxie_recv := cryptobyte_asn1.Tag(0)
							return __moxie_recv.Constructed()
						}()
						_ = __moxie_recv
						return __moxie_recv.ContextSpecific()
					}()) {
						return nil, errors.New(moxierun.Lit("x509: invalid CRL distribution point"))
					}
					if !dpNamePresent {
						continue
					}
					if !dpNameDER.ReadASN1(&dpNameDER, func() cryptobyte_asn1.Tag {
						__moxie_recv := func() cryptobyte_asn1.Tag {
							__moxie_recv := cryptobyte_asn1.Tag(0)
							return __moxie_recv.Constructed()
						}()
						_ = __moxie_recv
						return __moxie_recv.ContextSpecific()
					}()) {
						return nil, errors.New(moxierun.Lit("x509: invalid CRL distribution point"))
					}
					for !dpNameDER.Empty() {
						if !dpNameDER.PeekASN1Tag(func() cryptobyte_asn1.Tag {
							__moxie_recv := cryptobyte_asn1.Tag(6)
							_ = __moxie_recv
							return __moxie_recv.ContextSpecific()
						}()) {
							break
						}
						var uri cryptobyte.String
						_ = uri
						if !dpNameDER.ReadASN1(&uri, func() cryptobyte_asn1.Tag {
							__moxie_recv := cryptobyte_asn1.Tag(6)
							_ = __moxie_recv
							return __moxie_recv.ContextSpecific()
						}()) {
							return nil, errors.New(moxierun.Lit("x509: invalid CRL distribution point"))
						}
						p.CRLDistributionPoints = moxierun.Push(p.CRLDistributionPoints, []byte(uri))
					}
				}
			case 35:
				p.AuthorityKeyId, err = parseAuthorityKeyIdentifier(e)
				if err != nil {
					return nil, err
				}
			case 36:
				val := cryptobyte.String(e.Value)
				if !val.ReadASN1(&val, cryptobyte_asn1.SEQUENCE) {
					return nil, errors.New(moxierun.Lit("x509: invalid policy constraints extension"))
				}
				if val.PeekASN1Tag(func() cryptobyte_asn1.Tag {
					__moxie_recv := cryptobyte_asn1.Tag(0)
					_ = __moxie_recv
					return __moxie_recv.ContextSpecific()
				}()) {
					var v int64
					_ = v
					if !val.ReadASN1Int64WithTag(&v, func() cryptobyte_asn1.Tag {
						__moxie_recv := cryptobyte_asn1.Tag(0)
						_ = __moxie_recv
						return __moxie_recv.ContextSpecific()
					}()) {
						return nil, errors.New(moxierun.Lit("x509: invalid policy constraints extension"))
					}
					p.RequireExplicitPolicy = int32(v)

					if int64(p.RequireExplicitPolicy) != v {
						return nil, errors.New(moxierun.Lit("x509: policy constraints requireExplicitPolicy field overflows int32"))
					}
					p.RequireExplicitPolicyZero = p.RequireExplicitPolicy == 0
				}
				if val.PeekASN1Tag(func() cryptobyte_asn1.Tag {
					__moxie_recv := cryptobyte_asn1.Tag(1)
					_ = __moxie_recv
					return __moxie_recv.ContextSpecific()
				}()) {
					var v int64
					_ = v
					if !val.ReadASN1Int64WithTag(&v, func() cryptobyte_asn1.Tag {
						__moxie_recv := cryptobyte_asn1.Tag(1)
						_ = __moxie_recv
						return __moxie_recv.ContextSpecific()
					}()) {
						return nil, errors.New(moxierun.Lit("x509: invalid policy constraints extension"))
					}
					p.InhibitPolicyMapping = int32(v)

					if int64(p.InhibitPolicyMapping) != v {
						return nil, errors.New(moxierun.Lit("x509: policy constraints inhibitPolicyMapping field overflows int32"))
					}
					p.InhibitPolicyMappingZero = p.InhibitPolicyMapping == 0
				}
			case 37:
				p.ExtKeyUsage, p.UnknownExtKeyUsage, err = parseExtKeyUsageExtension(e.Value)
				if int32(len(p.ExtKeyUsage)) > 0 {
				}
				if err != nil {
					return nil, err
				}
			case 14:
				if e.Critical {

					return nil, errors.New(moxierun.Lit("x509: subject key identifier incorrectly marked critical"))
				}
				val := cryptobyte.String(e.Value)
				var skid cryptobyte.String
				if !val.ReadASN1(&skid, cryptobyte_asn1.OCTET_STRING) {
					return nil, errors.New(moxierun.Lit("x509: invalid subject key identifier"))
				}
				p.SubjectKeyId = skid
			case 32:
				p.Policies, err = parseCertificatePoliciesExtension(e.Value)
				if err != nil {
					return nil, err
				}
				p.PolicyIdentifiers = make([]asn1.ObjectIdentifier, 0, int32(len(p.Policies)))
				for _, oid2 := range p.Policies {
					_ = oid2
					if oid1, ok := oid2.toASN1OID(); ok {
						p.PolicyIdentifiers = moxierun.Push(p.PolicyIdentifiers, oid1)
					}
				}
			case 33:
				val := cryptobyte.String(e.Value)
				if !val.ReadASN1(&val, cryptobyte_asn1.SEQUENCE) {
					return nil, errors.New(moxierun.Lit("x509: invalid policy mappings extension"))
				}
				for !val.Empty() {
					var s cryptobyte.String
					_ = s
					var issuer, subject cryptobyte.String
					_ = issuer
					_ = subject
					if !val.ReadASN1(&s, cryptobyte_asn1.SEQUENCE) || !s.ReadASN1(&issuer, cryptobyte_asn1.OBJECT_IDENTIFIER) || !s.ReadASN1(&subject, cryptobyte_asn1.OBJECT_IDENTIFIER) {
						return nil, errors.New(moxierun.Lit("x509: invalid policy mappings extension"))
					}
					p.PolicyMappings = moxierun.Push(p.PolicyMappings, PolicyMapping{OID{issuer}, OID{subject}})
				}
			case 54:
				val := cryptobyte.String(e.Value)
				if !val.ReadASN1Integer(moxierun.TypeDesc(reflect.TypeOf(p.InhibitAnyPolicy)), unsafe.Pointer(&p.InhibitAnyPolicy)) {
					return nil, errors.New(moxierun.Lit("x509: invalid inhibit any policy extension"))
				}
				p.InhibitAnyPolicyZero = p.InhibitAnyPolicy == 0
			default:

				unhandled = true
			}
		} else if e.Id.Equal(_oidExtensionAuthorityInfoAccess()) {

			if e.Critical {

				return nil, errors.New(moxierun.Lit("x509: authority info access incorrectly marked critical"))
			}
			val := cryptobyte.String(e.Value)
			_ = val
			if !val.ReadASN1(&val, cryptobyte_asn1.SEQUENCE) {
				return nil, errors.New(moxierun.Lit("x509: invalid authority info access"))
			}
			for !val.Empty() {
				var aiaDER cryptobyte.String
				_ = aiaDER
				if !val.ReadASN1(&aiaDER, cryptobyte_asn1.SEQUENCE) {
					return nil, errors.New(moxierun.Lit("x509: invalid authority info access"))
				}
				var method asn1.ObjectIdentifier
				_ = method
				if !aiaDER.ReadASN1ObjectIdentifier(&method) {
					return nil, errors.New(moxierun.Lit("x509: invalid authority info access"))
				}
				if !aiaDER.PeekASN1Tag(func() cryptobyte_asn1.Tag {
					__moxie_recv := cryptobyte_asn1.Tag(6)
					_ = __moxie_recv
					return __moxie_recv.ContextSpecific()
				}()) {
					continue
				}
				if !aiaDER.ReadASN1(&aiaDER, func() cryptobyte_asn1.Tag {
					__moxie_recv := cryptobyte_asn1.Tag(6)
					_ = __moxie_recv
					return __moxie_recv.ContextSpecific()
				}()) {
					return nil, errors.New(moxierun.Lit("x509: invalid authority info access"))
				}
				switch {
				case method.Equal(_oidAuthorityInfoAccessOcsp()):
					p.OCSPServer = moxierun.Push(p.OCSPServer, []byte(aiaDER))
				case method.Equal(_oidAuthorityInfoAccessIssuers()):
					p.IssuingCertificateURL = moxierun.Push(p.IssuingCertificateURL, []byte(aiaDER))
				}
			}
		} else {

			unhandled = true
		}
		if e.Critical && unhandled {
			p.UnhandledCriticalExtensions = moxierun.Push(p.UnhandledCriticalExtensions, e.Id)
		}
	}
	if int32(len(p.ExtKeyUsage)) > 0 {
	}
	return p, nil
}

func parseCertificate(der []byte) (rcertificate *Certificate, rerr error) {
	cert := &Certificate{}
	_ = cert
	input := cryptobyte.String(der)
	_ = input

	if !input.ReadASN1Element(&input, cryptobyte_asn1.SEQUENCE) {
		return nil, errors.New(moxierun.Lit("x509: malformed certificate"))
	}
	cert.Raw = input
	if !input.ReadASN1(&input, cryptobyte_asn1.SEQUENCE) {
		return nil, errors.New(moxierun.Lit("x509: malformed certificate"))
	}
	var tbs cryptobyte.String
	_ = tbs

	if !input.ReadASN1Element(&tbs, cryptobyte_asn1.SEQUENCE) {
		return nil, errors.New(moxierun.Lit("x509: malformed tbs certificate"))
	}
	cert.RawTBSCertificate = tbs
	if !tbs.ReadASN1(&tbs, cryptobyte_asn1.SEQUENCE) {
		return nil, errors.New(moxierun.Lit("x509: malformed tbs certificate"))
	}
	defaultVersion := int32(0)
	_ = defaultVersion
	if !tbs.ReadOptionalASN1Integer(moxierun.TypeDesc(reflect.TypeOf(cert.Version)), unsafe.Pointer(&cert.Version), func() cryptobyte_asn1.Tag {
		__moxie_recv := func() cryptobyte_asn1.Tag {
			__moxie_recv := cryptobyte_asn1.Tag(0)
			return __moxie_recv.Constructed()
		}()
		_ = __moxie_recv
		return __moxie_recv.ContextSpecific()
	}(), unsafe.Pointer(&defaultVersion)) {
		return nil, errors.New(moxierun.Lit("x509: malformed version"))
	}
	if cert.Version < 0 {
		return nil, errors.New(moxierun.Lit("x509: malformed version"))
	}

	cert.Version++
	if cert.Version > 3 {
		return nil, errors.New(moxierun.Lit("x509: invalid version"))
	}
	serial := &big.Int{}
	_ = serial
	if !tbs.ReadASN1Integer(moxierun.TypeDesc(reflect.TypeOf(*serial)), unsafe.Pointer(serial)) {
		return nil, errors.New(moxierun.Lit("x509: malformed serial number"))
	}
	if serial.Sign() == -1 {
		return nil, errors.New(moxierun.Lit("x509: negative serial number"))
	}
	cert.SerialNumber = serial
	var sigAISeq cryptobyte.String
	_ = sigAISeq
	if !tbs.ReadASN1(&sigAISeq, cryptobyte_asn1.SEQUENCE) {
		return nil, errors.New(moxierun.Lit("x509: malformed signature algorithm identifier"))
	}

	var outerSigAISeq cryptobyte.String
	_ = outerSigAISeq
	if !input.ReadASN1(&outerSigAISeq, cryptobyte_asn1.SEQUENCE) {
		return nil, errors.New(moxierun.Lit("x509: malformed algorithm identifier"))
	}
	if !bytes.Equal(outerSigAISeq, sigAISeq) {
		return nil, errors.New(moxierun.Lit("x509: inner and outer signature algorithm identifiers don't match"))
	}
	sigAI, err5 := parseAI(sigAISeq)
	_ = sigAI
	_ = err5
	if err5 != nil {
		return nil, err5
	}
	cert.SignatureAlgorithm = getSignatureAlgorithmFromAI(sigAI)
	var issuerSeq cryptobyte.String
	_ = issuerSeq
	if !tbs.ReadASN1Element(&issuerSeq, cryptobyte_asn1.SEQUENCE) {
		return nil, errors.New(moxierun.Lit("x509: malformed issuer"))
	}
	cert.RawIssuer = issuerSeq
	issuerRDNs, err4 := parseName(issuerSeq)
	_ = issuerRDNs
	_ = err4
	if err4 != nil {
		return nil, err4
	}
	cert.Issuer.FillFromRDNSequence(issuerRDNs)
	var validity1 cryptobyte.String
	_ = validity1
	if !tbs.ReadASN1(&validity1, cryptobyte_asn1.SEQUENCE) {
		return nil, errors.New(moxierun.Lit("x509: malformed validity"))
	}
	cert.NotBefore, cert.NotAfter, err4 = parseValidity(validity1)
	if err4 != nil {
		return nil, err4
	}
	var subjectSeq cryptobyte.String
	_ = subjectSeq
	if !tbs.ReadASN1Element(&subjectSeq, cryptobyte_asn1.SEQUENCE) {
		return nil, errors.New(moxierun.Lit("x509: malformed issuer"))
	}
	cert.RawSubject = subjectSeq
	subjectRDNs, err3 := parseName(subjectSeq)
	_ = subjectRDNs
	_ = err3
	if err3 != nil {
		return nil, err3
	}
	cert.Subject.FillFromRDNSequence(subjectRDNs)
	var spki cryptobyte.String
	_ = spki
	if !tbs.ReadASN1Element(&spki, cryptobyte_asn1.SEQUENCE) {
		return nil, errors.New(moxierun.Lit("x509: malformed spki"))
	}
	cert.RawSubjectPublicKeyInfo = spki
	if !spki.ReadASN1(&spki, cryptobyte_asn1.SEQUENCE) {
		return nil, errors.New(moxierun.Lit("x509: malformed spki"))
	}
	var pkAISeq cryptobyte.String
	_ = pkAISeq
	if !spki.ReadASN1(&pkAISeq, cryptobyte_asn1.SEQUENCE) {
		return nil, errors.New(moxierun.Lit("x509: malformed public key algorithm identifier"))
	}
	pkAI, err2 := parseAI(pkAISeq)
	_ = pkAI
	_ = err2
	if err2 != nil {
		return nil, err2
	}
	cert.PublicKeyAlgorithm = getPublicKeyAlgorithmFromOID(pkAI.Algorithm)
	var spk asn1.BitString
	_ = spk
	if !spki.ReadASN1BitString(&spk) {
		return nil, errors.New(moxierun.Lit("x509: malformed subjectPublicKey"))
	}
	if cert.PublicKeyAlgorithm != UnknownPublicKeyAlgorithm {
		cert.PublicKey, err2 = parsePublicKey(&publicKeyInfo{Algorithm: pkAI, PublicKey: spk})
		if err2 != nil {
			return nil, err2
		}
	}
	if cert.Version > 1 {
		if !tbs.SkipOptionalASN1(func() cryptobyte_asn1.Tag {
			__moxie_recv := cryptobyte_asn1.Tag(1)
			_ = __moxie_recv
			return __moxie_recv.ContextSpecific()
		}()) {
			return nil, errors.New(moxierun.Lit("x509: malformed issuerUniqueID"))
		}
		if !tbs.SkipOptionalASN1(func() cryptobyte_asn1.Tag {
			__moxie_recv := cryptobyte_asn1.Tag(2)
			_ = __moxie_recv
			return __moxie_recv.ContextSpecific()
		}()) {
			return nil, errors.New(moxierun.Lit("x509: malformed subjectUniqueID"))
		}
		if cert.Version == 3 {
			var extensions cryptobyte.String
			_ = extensions
			var present bool
			_ = present
			if !tbs.ReadOptionalASN1(&extensions, &present, func() cryptobyte_asn1.Tag {
				__moxie_recv := func() cryptobyte_asn1.Tag {
					__moxie_recv := cryptobyte_asn1.Tag(3)
					return __moxie_recv.Constructed()
				}()
				_ = __moxie_recv
				return __moxie_recv.ContextSpecific()
			}()) {
				return nil, errors.New(moxierun.Lit("x509: malformed extensions"))
			}
			if present {
				seenExts := map[string]bool{}
				_ = seenExts
				if !extensions.ReadASN1(&extensions, cryptobyte_asn1.SEQUENCE) {
					return nil, errors.New(moxierun.Lit("x509: malformed extensions"))
				}
				for !extensions.Empty() {
					var extension cryptobyte.String
					_ = extension
					if !extensions.ReadASN1(&extension, cryptobyte_asn1.SEQUENCE) {
						return nil, errors.New(moxierun.Lit("x509: malformed extension"))
					}
					ext, err1 := parseExtension(extension)
					_ = ext
					_ = err1
					if err1 != nil {
						return nil, err1
					}
					oidStr := ext.Id.String()
					_ = oidStr
					if seenExts[string(oidStr)] {
						return nil, fmt.Errorf(moxierun.Lit("x509: certificate contains duplicate extension with OID %q"), oidStr)
					}
					seenExts[string(oidStr)] = true
					cert.Extensions = moxierun.Push(cert.Extensions, ext)
				}
				cert, err2 = processExtensions(cert)
				if err2 != nil {
					return nil, err2
				}
			}
		}
	}
	var signature asn1.BitString
	_ = signature
	if !input.ReadASN1BitString(&signature) {
		return nil, errors.New(moxierun.Lit("x509: malformed signature"))
	}
	cert.Signature = signature.RightAlign()

	cert = dupCertBytes(cert)
	return cert, nil
}

func dupCertBytes(c *Certificate) (o *Certificate) {
	if c == nil {
		return nil
	}
	o = &Certificate{}
	*o = *c
	o.Raw = dupBytes(c.Raw)
	o.RawTBSCertificate = dupBytes(c.RawTBSCertificate)
	o.RawSubjectPublicKeyInfo = dupBytes(c.RawSubjectPublicKeyInfo)
	o.RawSubject = dupBytes(c.RawSubject)
	o.RawIssuer = dupBytes(c.RawIssuer)
	o.Signature = dupBytes(c.Signature)
	o.SubjectKeyId = dupBytes(c.SubjectKeyId)
	o.AuthorityKeyId = dupBytes(c.AuthorityKeyId)
	o.Subject = dupName(c.Subject)
	o.Issuer = dupName(c.Issuer)
	o.Extensions = dupExts(c.Extensions)
	o.DNSNames = dupBytesN(c.DNSNames)
	o.EmailAddresses = dupBytesN(c.EmailAddresses)
	o.IssuingCertificateURL = dupBytesN(c.IssuingCertificateURL)
	o.OCSPServer = dupBytesN(c.OCSPServer)
	o.CRLDistributionPoints = dupBytesN(c.CRLDistributionPoints)

	o.IPAddresses = dupIPs(c.IPAddresses)

	o.Policies = dupOIDs(c.Policies)
	o.PolicyMappings = dupPolicyMappings(c.PolicyMappings)
	return o
}

func dupIPs(ips []net.IP) (o []net.IP) {
	if int32(len(ips)) == 0 {
		return ips
	}
	o = make([]net.IP, int32(len(ips)))
	for i := int32(0); i < int32(int32(len(ips))); i++ {
		o[i] = dupBytes(ips[i])
	}
	return o
}

func dupOIDs(oids []OID) (o []OID) {
	if int32(len(oids)) == 0 {
		return oids
	}
	o = make([]OID, int32(len(oids)))
	for i := int32(0); i < int32(int32(len(oids))); i++ {
		o[i] = OID{der: dupBytes(oids[i].der)}
	}
	return o
}

func dupPolicyMappings(ms []PolicyMapping) (o []PolicyMapping) {
	if int32(len(ms)) == 0 {
		return ms
	}
	o = make([]PolicyMapping, int32(len(ms)))
	for i := int32(0); i < int32(int32(len(ms))); i++ {
		o[i] = PolicyMapping{IssuerDomainPolicy: OID{der: dupBytes(ms[i].IssuerDomainPolicy.der)}, SubjectDomainPolicy: OID{der: dupBytes(ms[i].SubjectDomainPolicy.der)}}
	}
	return o
}

func dupBytes(b []byte) (o []byte) {
	if int32(len(b)) == 0 {
		return []byte(b)
	}
	o = make([]byte, int32(len(b)))
	copy(o, b)
	return []byte(o)
}

func dupBytesN(bs [][]byte) (o [][]byte) {
	if int32(len(bs)) == 0 {
		return bs
	}
	o = make([][]byte, int32(len(bs)))
	for i := int32(0); i < int32(int32(len(bs))); i++ {
		o[i] = dupBytes(bs[i])
	}
	return o
}

func dupName(n pkix.Name) (o pkix.Name) {
	o = n
	o.CommonName = dupBytes([]byte(n.CommonName))
	o.SerialNumber = dupBytes([]byte(n.SerialNumber))
	o.Country = dupBytesN(n.Country)
	o.Organization = dupBytesN(n.Organization)
	o.OrganizationalUnit = dupBytesN(n.OrganizationalUnit)
	o.Locality = dupBytesN(n.Locality)
	o.Province = dupBytesN(n.Province)
	o.StreetAddress = dupBytesN(n.StreetAddress)
	o.PostalCode = dupBytesN(n.PostalCode)
	if int32(len(n.Names)) > 0 {
		o.Names = make([]pkix.AttributeTypeAndValue, int32(len(n.Names)))
		for i := int32(0); i < int32(int32(len(n.Names))); i++ {
			o.Names[i] = n.Names[i]
			o.Names[i].Value = dupBytes(n.Names[i].Value)
		}
	}
	return o
}

func dupExts(es []pkix.Extension) (o []pkix.Extension) {
	if int32(len(es)) == 0 {
		return es
	}
	o = make([]pkix.Extension, int32(len(es)))
	for i := int32(0); i < int32(int32(len(es))); i++ {
		o[i] = es[i]
		o[i].Value = dupBytes(es[i].Value)
	}
	return o
}

func ParseCertificate(der []byte) (rcertificate *Certificate, rerr error) {
	cert, err := parseCertificate(der)
	_ = cert
	_ = err
	if err == nil && int32(len(cert.ExtKeyUsage)) > 0 {
	}
	if err != nil {
		return nil, err
	}
	if int32(len(der)) != int32(len(cert.Raw)) {
		return nil, errors.New(moxierun.Lit("x509: trailing data"))
	}
	return cert, nil
}

func ParseCertificates(der []byte) (rcertificate []*Certificate, rerr error) {
	var certs []*Certificate
	_ = certs
	for int32(len(der)) > 0 {
		cert, err := parseCertificate(der)
		_ = cert
		_ = err
		if err != nil {
			return nil, err
		}
		certs = moxierun.Push(certs, cert)
		der = moxierun.Reslice(der, int32(int32(len(cert.Raw))), int32(len(der)))
	}
	return moxierun.Clone(certs), nil
}

var x509v2Version int32 = 1

func ParseRevocationList(der []byte) (rrevocationList *RevocationList, rerr error) {
	rl := &RevocationList{}
	_ = rl
	input := cryptobyte.String(der)
	_ = input

	if !input.ReadASN1Element(&input, cryptobyte_asn1.SEQUENCE) {
		return nil, errors.New(moxierun.Lit("x509: malformed crl"))
	}
	rl.Raw = input
	if !input.ReadASN1(&input, cryptobyte_asn1.SEQUENCE) {
		return nil, errors.New(moxierun.Lit("x509: malformed crl"))
	}
	var tbs cryptobyte.String
	_ = tbs

	if !input.ReadASN1Element(&tbs, cryptobyte_asn1.SEQUENCE) {
		return nil, errors.New(moxierun.Lit("x509: malformed tbs crl"))
	}
	rl.RawTBSRevocationList = tbs
	if !tbs.ReadASN1(&tbs, cryptobyte_asn1.SEQUENCE) {
		return nil, errors.New(moxierun.Lit("x509: malformed tbs crl"))
	}
	var version int32
	_ = version
	if !tbs.PeekASN1Tag(cryptobyte_asn1.INTEGER) {
		return nil, errors.New(moxierun.Lit("x509: unsupported crl version"))
	}
	if !tbs.ReadASN1Integer(moxierun.TypeDesc(reflect.TypeOf(version)), unsafe.Pointer(&version)) {
		return nil, errors.New(moxierun.Lit("x509: malformed crl"))
	}
	if version != x509v2Version {
		return nil, fmt.Errorf(moxierun.Lit("x509: unsupported crl version: %d"), version)
	}
	var sigAISeq cryptobyte.String
	_ = sigAISeq
	if !tbs.ReadASN1(&sigAISeq, cryptobyte_asn1.SEQUENCE) {
		return nil, errors.New(moxierun.Lit("x509: malformed signature algorithm identifier"))
	}

	var outerSigAISeq cryptobyte.String
	_ = outerSigAISeq
	if !input.ReadASN1(&outerSigAISeq, cryptobyte_asn1.SEQUENCE) {
		return nil, errors.New(moxierun.Lit("x509: malformed algorithm identifier"))
	}
	if !bytes.Equal(outerSigAISeq, sigAISeq) {
		return nil, errors.New(moxierun.Lit("x509: inner and outer signature algorithm identifiers don't match"))
	}
	sigAI, err4 := parseAI(sigAISeq)
	_ = sigAI
	_ = err4
	if err4 != nil {
		return nil, err4
	}
	rl.SignatureAlgorithm = getSignatureAlgorithmFromAI(sigAI)
	var signature asn1.BitString
	_ = signature
	if !input.ReadASN1BitString(&signature) {
		return nil, errors.New(moxierun.Lit("x509: malformed signature"))
	}
	rl.Signature = signature.RightAlign()
	var issuerSeq cryptobyte.String
	_ = issuerSeq
	if !tbs.ReadASN1Element(&issuerSeq, cryptobyte_asn1.SEQUENCE) {
		return nil, errors.New(moxierun.Lit("x509: malformed issuer"))
	}
	rl.RawIssuer = issuerSeq
	issuerRDNs, err3 := parseName(issuerSeq)
	_ = issuerRDNs
	_ = err3
	if err3 != nil {
		return nil, err3
	}
	rl.Issuer.FillFromRDNSequence(issuerRDNs)
	rl.ThisUpdate, err3 = parseTime(&tbs)
	if err3 != nil {
		return nil, err3
	}
	if tbs.PeekASN1Tag(cryptobyte_asn1.GeneralizedTime) || tbs.PeekASN1Tag(cryptobyte_asn1.UTCTime) {
		rl.NextUpdate, err3 = parseTime(&tbs)
		if err3 != nil {
			return nil, err3
		}
	}
	if tbs.PeekASN1Tag(cryptobyte_asn1.SEQUENCE) {
		var revokedSeq cryptobyte.String
		_ = revokedSeq
		if !tbs.ReadASN1(&revokedSeq, cryptobyte_asn1.SEQUENCE) {
			return nil, errors.New(moxierun.Lit("x509: malformed crl"))
		}
		for !revokedSeq.Empty() {
			rce := RevocationListEntry{}
			_ = rce
			var certSeq cryptobyte.String
			_ = certSeq
			if !revokedSeq.ReadASN1Element(&certSeq, cryptobyte_asn1.SEQUENCE) {
				return nil, errors.New(moxierun.Lit("x509: malformed crl"))
			}
			rce.Raw = certSeq
			if !certSeq.ReadASN1(&certSeq, cryptobyte_asn1.SEQUENCE) {
				return nil, errors.New(moxierun.Lit("x509: malformed crl"))
			}
			rce.SerialNumber = &big.Int{}
			if !certSeq.ReadASN1Integer(moxierun.TypeDesc(reflect.TypeOf(*rce.SerialNumber)), unsafe.Pointer(rce.SerialNumber)) {
				return nil, errors.New(moxierun.Lit("x509: malformed serial number"))
			}
			rce.RevocationTime, err3 = parseTime(&certSeq)
			if err3 != nil {
				return nil, err3
			}
			var extensions1 cryptobyte.String
			_ = extensions1
			var present1 bool
			_ = present1
			if !certSeq.ReadOptionalASN1(&extensions1, &present1, cryptobyte_asn1.SEQUENCE) {
				return nil, errors.New(moxierun.Lit("x509: malformed extensions"))
			}
			if present1 {
				for !extensions1.Empty() {
					var extension cryptobyte.String
					_ = extension
					if !extensions1.ReadASN1(&extension, cryptobyte_asn1.SEQUENCE) {
						return nil, errors.New(moxierun.Lit("x509: malformed extension"))
					}
					ext, err1 := parseExtension(extension)
					_ = ext
					_ = err1
					if err1 != nil {
						return nil, err1
					}
					if ext.Id.Equal(_oidExtensionReasonCode()) {
						val := cryptobyte.String(ext.Value)
						_ = val
						if !val.ReadASN1Enum(&rce.ReasonCode) {
							return nil, fmt.Errorf(moxierun.Lit("x509: malformed reasonCode extension"))
						}
					}
					rce.Extensions = moxierun.Push(rce.Extensions, ext)
				}
			}
			rl.RevokedCertificateEntries = moxierun.Push(rl.RevokedCertificateEntries, rce)
			rcDeprecated := pkix.RevokedCertificate{SerialNumber: rce.SerialNumber, RevocationTime: rce.RevocationTime, Extensions: rce.Extensions}
			_ = rcDeprecated
			rl.RevokedCertificates = moxierun.Push(rl.RevokedCertificates, rcDeprecated)
		}
	}
	var extensions2 cryptobyte.String
	_ = extensions2
	var present2 bool
	_ = present2
	if !tbs.ReadOptionalASN1(&extensions2, &present2, func() cryptobyte_asn1.Tag {
		__moxie_recv := func() cryptobyte_asn1.Tag {
			__moxie_recv := cryptobyte_asn1.Tag(0)
			return __moxie_recv.Constructed()
		}()
		_ = __moxie_recv
		return __moxie_recv.ContextSpecific()
	}()) {
		return nil, errors.New(moxierun.Lit("x509: malformed extensions"))
	}
	if present2 {
		if !extensions2.ReadASN1(&extensions2, cryptobyte_asn1.SEQUENCE) {
			return nil, errors.New(moxierun.Lit("x509: malformed extensions"))
		}
		for !extensions2.Empty() {
			var extension cryptobyte.String
			_ = extension
			if !extensions2.ReadASN1(&extension, cryptobyte_asn1.SEQUENCE) {
				return nil, errors.New(moxierun.Lit("x509: malformed extension"))
			}
			ext, err2 := parseExtension(extension)
			_ = ext
			_ = err2
			if err2 != nil {
				return nil, err2
			}
			if ext.Id.Equal(_oidExtensionAuthorityKeyId()) {
				rl.AuthorityKeyId, err2 = parseAuthorityKeyIdentifier(ext)
				if err2 != nil {
					return nil, err2
				}
			} else if ext.Id.Equal(_oidExtensionCRLNumber()) {
				value := cryptobyte.String(ext.Value)
				_ = value
				rl.Number = &big.Int{}
				if !value.ReadASN1Integer(moxierun.TypeDesc(reflect.TypeOf(*rl.Number)), unsafe.Pointer(rl.Number)) {
					return nil, errors.New(moxierun.Lit("x509: malformed crl number"))
				}
			}
			rl.Extensions = moxierun.Push(rl.Extensions, ext)
		}
	}
	return rl, nil
}

func domainNameValid(s []byte, constraint bool) (rok bool) {

	if int32(len(s)) == 0 {
		return true
	}

	if s[int32(len(s))-1] == '.' {
		return false
	}
	var lastDot int32 = -1
	_ = lastDot
	if constraint && s[0] == '.' {
		s = []byte(s[1:])
	}
	for i := int32(0); i <= int32(len(s)); i++ {
		if i < int32(len(s)) && (s[i] < 33 || s[i] > 126) {

			return false
		}
		if i == int32(len(s)) || s[i] == '.' {
			var labelLen int32 = i
			_ = labelLen
			if lastDot >= 0 {
				labelLen -= lastDot + 1
			}
			if labelLen == 0 {
				return false
			}

			lastDot = i
		}
	}
	return true
}

//mxtogo:generated stringer
func (v sanEntry) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v nameConstraints) String() string {
	return string(moxierun.Render(v))
}
