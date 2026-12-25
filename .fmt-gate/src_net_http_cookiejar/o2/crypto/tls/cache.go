package tls

import (
	"moxieout/crypto/x509"
	"moxieout/moxierun"
)

type weakCertCache struct {
	m map[string]*x509.Certificate
}

func (wcc *weakCertCache) newCert(der []byte) (rcertificate *x509.Certificate, rerr error) {
	if wcc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*weakCertCache).newCert called on nil"))
	}
	key := der
	_ = key
	if entry, ok := wcc.m[string(key)]; ok {
		return entry, nil
	}
	cert, err := x509.ParseCertificate(der)
	_ = cert
	_ = err
	if err != nil {
		return nil, err
	}
	wcc.m[string(key)] = cert
	return cert, nil
}

var _globalCertCacheDone bool

var _globalCertCacheVal *weakCertCache

func _globalCertCache() (rweakCertCache *weakCertCache) {
	initGlobalCertCache()
	return _globalCertCacheVal
}

func initGlobalCertCache() {
	if !_globalCertCacheDone {
		_globalCertCacheDone = true
		_globalCertCacheVal = &weakCertCache{m: map[string]*x509.Certificate{}}
	}
}

//mxtogo:generated stringer
func (v weakCertCache) String() string {
	return string(moxierun.Render(v))
}
