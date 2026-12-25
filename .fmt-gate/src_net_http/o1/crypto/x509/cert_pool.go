package x509

import (
	"moxieout/bytes"
	"moxieout/crypto/sha256"
	"moxieout/encoding/pem"
	"moxieout/moxierun"
)

type sum224 string

func sum224Of(b []byte) (s sum224) { return sum224(moxierun.Reslice(b, int32(0), int32(28))) }

type CertPool struct {
	byName     map[string][]int32
	lazyCerts  []lazyCert
	haveSum    map[sum224]bool
	systemPool bool
}

type certGetter interface {
	get() (*Certificate, error)
}

type certConstraint interface {
	constrain(chain []*Certificate) error
}

type funcConstraint func([]*Certificate) error

func (f *funcConstraint) constrain(chain []*Certificate) (out error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*funcConstraint).constrain called on nil"))
	}
	return (*f)(chain)
}

type lazyCert struct {
	rawSubject []byte
	constraint certConstraint
	getCert    certGetter
}

type certGetterDirect struct {
	cert *Certificate
}

func (g *certGetterDirect) get() (rcertificate *Certificate, rerr error) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*certGetterDirect).get called on nil"))
	}
	return g.cert, nil
}

type certGetterLazy struct {
	done bool
	cert *Certificate
	der  []byte
}

func (g *certGetterLazy) get() (rcertificate *Certificate, rerr error) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*certGetterLazy).get called on nil"))
	}
	if !g.done {
		g.done = true

		g.cert, _ = ParseCertificate(g.der)
		g.der = nil
	}
	return g.cert, nil
}

func NewCertPool() (rcertPool *CertPool) {
	return &CertPool{byName: map[string][]int32{}, haveSum: map[sum224]bool{}}
}

func (s *CertPool) len() (rn int32) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*CertPool).len called on nil"))
	}
	if s == nil {
		return 0
	}
	return int32(len(s.lazyCerts))
}

func (s *CertPool) cert(n int32) (rcertificate *Certificate, rconstraint certConstraint, rerr error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*CertPool).cert called on nil"))
	}
	cert, err := s.lazyCerts[n].getCert.get()
	_ = cert
	_ = err
	return cert, moxierun.Clone(s.lazyCerts[n].constraint), err
}

func (s *CertPool) Clone() (rcertPool *CertPool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*CertPool).Clone called on nil"))
	}
	p := &CertPool{byName: map[string][]int32{}, lazyCerts: make([]lazyCert, int32(len(s.lazyCerts))), haveSum: map[sum224]bool{}, systemPool: s.systemPool}
	_ = p
	for _, k := range moxierun.SortedKeys(s.byName) {
		_ = k
		v := s.byName[k]
		_ = v
		indexes := make([]int32, int32(len(v)))
		_ = indexes
		copy(indexes, v)
		p.byName[string(k)] = indexes
	}
	for _, k := range moxierun.SortedKeys(s.haveSum) {
		_ = k
		p.haveSum[k] = true
	}
	copy(p.lazyCerts, s.lazyCerts)
	return p
}

func SystemCertPool() (rcertPool *CertPool, rerr error) {
	if sysRoots := systemRootsPool(); sysRoots != nil {
		return sysRoots.Clone(), nil
	}
	return loadSystemRoots()
}

type potentialParent struct {
	cert       *Certificate
	constraint certConstraint
}

func (s *CertPool) findPotentialParents(cert *Certificate) (rpotentialParent []potentialParent) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*CertPool).findPotentialParents called on nil"))
	}
	if s == nil {
		return nil
	}

	var matchingKeyID, oneKeyID, mismatchKeyID []potentialParent
	_ = matchingKeyID
	_ = oneKeyID
	_ = mismatchKeyID
	for _, c := range s.byName[string(cert.RawIssuer)] {
		_ = c
		candidate, constraint, err := s.cert(c)
		_ = candidate
		_ = constraint
		_ = err
		if err != nil {
			continue
		}
		kidMatch := bytes.Equal(candidate.SubjectKeyId, cert.AuthorityKeyId)
		_ = kidMatch
		switch {
		case kidMatch:
			matchingKeyID = moxierun.Push(matchingKeyID, potentialParent{candidate, constraint})
		case (int32(len(candidate.SubjectKeyId)) == 0 && int32(len(cert.AuthorityKeyId)) > 0) || (int32(len(candidate.SubjectKeyId)) > 0 && int32(len(cert.AuthorityKeyId)) == 0):
			oneKeyID = moxierun.Push(oneKeyID, potentialParent{candidate, constraint})
		default:
			mismatchKeyID = moxierun.Push(mismatchKeyID, potentialParent{candidate, constraint})
		}
	}
	var found int32 = int32(len(matchingKeyID)) + int32(len(oneKeyID)) + int32(len(mismatchKeyID))
	_ = found
	if found == 0 {
		return nil
	}
	candidates := make([]potentialParent, 0, found)
	_ = candidates
	candidates = moxierun.Push(candidates, matchingKeyID...)
	candidates = moxierun.Push(candidates, oneKeyID...)
	candidates = moxierun.Push(candidates, mismatchKeyID...)
	return candidates
}

func (s *CertPool) contains(cert *Certificate) (rok bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*CertPool).contains called on nil"))
	}
	if s == nil {
		return false
	}
	return s.haveSum[sum224Of(sha256.Sum224(cert.Raw))]
}

func (s *CertPool) AddCert(cert *Certificate) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*CertPool).AddCert called on nil"))
	}
	if cert == nil {
		moxierun.Fatal(moxierun.Lit("adding nil Certificate to CertPool"))
	}
	s.addCertFunc(sum224(string(sum224Of(sha256.Sum224(cert.Raw)))), cert.RawSubject, &certGetterDirect{cert: cert}, nil)
}

func (s *CertPool) addCertFunc(rawSum224 sum224, rawSubject []byte, getCert certGetter, constraint certConstraint) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*CertPool).addCertFunc called on nil"))
	}
	if getCert == nil {
		moxierun.Fatal(moxierun.Lit("getCert can't be nil"))
	}

	if s.haveSum[rawSum224] {
		return
	}
	s.haveSum[rawSum224] = true
	s.lazyCerts = moxierun.Push(s.lazyCerts, lazyCert{rawSubject: []byte(rawSubject), getCert: getCert, constraint: constraint})
	s.byName[string(rawSubject)] = moxierun.Push(s.byName[string(rawSubject)], int32(len(s.lazyCerts))-1)
}

func (s *CertPool) AppendCertsFromPEM(pemCerts []byte) (ok bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*CertPool).AppendCertsFromPEM called on nil"))
	}

	var block *pem.Block
	_ = block
	var certBytes []byte
	_ = certBytes
	var cert *Certificate
	_ = cert
	var err error
	_ = err
	for int32(len(pemCerts)) > 0 {
		block, pemCerts = pem.Decode(pemCerts)
		if block == nil {
			break
		}
		if !moxierun.BytesEqual(block.Type, moxierun.Lit("CERTIFICATE")) || int32(len(block.Headers)) != 0 {
			continue
		}
		certBytes = block.Bytes
		cert, err = ParseCertificate(certBytes)
		if err != nil {
			continue
		}
		s.addCertFunc(sum224(string(sum224Of(sha256.Sum224(cert.Raw)))), cert.RawSubject, &certGetterLazy{der: certBytes}, nil)
		ok = true
	}
	return ok
}

func (s *CertPool) Subjects() (rbyte [][]byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*CertPool).Subjects called on nil"))
	}
	res := make([][]byte, s.len())
	_ = res
	for __moxie_i, lc := range s.lazyCerts {
		_ = __moxie_i
		_ = lc
		var i int32 = int32(__moxie_i)
		_ = i
		res[i] = lc.rawSubject
	}
	return res
}

func (s *CertPool) Equal(other *CertPool) (rok bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*CertPool).Equal called on nil"))
	}
	if s == nil || other == nil {
		return s == other
	}
	if s.systemPool != other.systemPool || int32(len(s.haveSum)) != int32(len(other.haveSum)) {
		return false
	}
	for _, h := range moxierun.SortedKeys(s.haveSum) {
		_ = h
		if !other.haveSum[h] {
			return false
		}
	}

	return true
}

func (s *CertPool) AddCertWithConstraint(cert *Certificate, constraint func([]*Certificate) error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*CertPool).AddCertWithConstraint called on nil"))
	}
	if cert == nil {
		moxierun.Fatal(moxierun.Lit("adding nil Certificate to CertPool"))
	}
	var c certConstraint
	_ = c
	if constraint != nil {
		c = func() certConstraint {
			__moxie_iface_tmp := funcConstraint(constraint)
			return &__moxie_iface_tmp
		}()
	}
	s.addCertFunc(sum224(string(sum224Of(sha256.Sum224(cert.Raw)))), cert.RawSubject, &certGetterDirect{cert: cert}, c)
}

//mxtogo:generated stringer
func (v CertPool) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v funcConstraint) String() string {
	return string("func([]*Certificate) error")
}

//mxtogo:generated stringer
func (v lazyCert) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v certGetterDirect) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v certGetterLazy) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v potentialParent) String() string {
	return string(moxierun.Render(v))
}
