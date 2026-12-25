package tls

import (
	"moxieout/bytes"
	"moxieout/context"
	"moxieout/crypto"
	"moxieout/crypto/ecdsa"
	"moxieout/crypto/ed25519"
	"moxieout/crypto/rsa"
	"moxieout/crypto/x509"
	"moxieout/encoding/pem"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/moxierun"
	"moxieout/net"
	"moxieout/os"
)

func (c *Conn) initBuffers() {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Conn).initBuffers called on nil"))
	}
	c.in.seq = make([]byte, 8)
	c.out.seq = make([]byte, 8)
	c.clientFinished = make([]byte, 12)
	c.serverFinished = make([]byte, 12)
	c.tmp = make([]byte, 2)
}

func Server(conn net.Conn, config *Config) (rconn *Conn) {
	c := &Conn{conn: conn, config: config}
	_ = c
	c.initBuffers()
	c.handshakeFn = runServerHandshake
	return c
}

func Client(conn net.Conn, config *Config) (rconn *Conn) {
	c := &Conn{conn: conn, config: config, isClient: true}
	_ = c
	c.initBuffers()
	c.handshakeFn = runClientHandshake
	return c
}

type listener struct {
	net.Listener
	config *Config
}

func (l *listener) Accept() (rconn net.Conn, rerr error) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*listener).Accept called on nil"))
	}
	c, err := l.Listener.Accept()
	_ = c
	_ = err
	if err != nil {
		return nil, err
	}
	return Server(c, l.config), nil
}

func NewListener(inner net.Listener, config *Config) (rlistener net.Listener) {
	l := &listener{}
	_ = l
	l.Listener = inner
	l.config = config
	return l
}

func Listen(network []byte, laddr []byte, config *Config) (rlistener net.Listener, rerr error) {

	if config == nil || int32(len(config.Certificates)) == 0 && config.GetCertificate == nil && config.GetConfigForClient == nil {
		return nil, errors.New(moxierun.Lit("tls: neither Certificates, GetCertificate, nor GetConfigForClient set in Config"))
	}
	l, err := net.Listen(network, laddr)
	_ = l
	_ = err
	if err != nil {
		return nil, err
	}
	return moxierun.Clone(NewListener(l, config)), nil
}

type timeoutError struct {
}

func (e timeoutError) Error() (rs string) {
	return string(moxierun.Lit("tls: DialWithDialer timed out"))
}

func (e timeoutError) String() (rs string) { return string(e.Error()) }

func (e timeoutError) Timeout() (rok bool) { return true }

func (e timeoutError) Temporary() (rok bool) { return true }

func DialWithDialer(dialer *net.Dialer, network []byte, addr []byte, config *Config) (rconn *Conn, rerr error) {
	return dial(context.Background(), dialer, network, addr, config)
}

func dial(ctx context.Context, netDialer *net.Dialer, network []byte, addr []byte, config *Config) (rconn *Conn, rerr error) {
	if netDialer.Timeout != 0 {
		var cancel context.CancelFunc
		_ = cancel
		ctx, cancel = context.WithTimeout(ctx, netDialer.Timeout)
		defer cancel.Cancel()
	}
	if !netDialer.Deadline.IsZero() {
		var cancel context.CancelFunc
		_ = cancel
		ctx, cancel = context.WithDeadline(ctx, netDialer.Deadline)
		defer cancel.Cancel()
	}
	rawConn, err2 := netDialer.DialContext(ctx, network, addr)
	_ = rawConn
	_ = err2
	if err2 != nil {
		return nil, err2
	}
	colonPos := bytes.LastIndex(addr, moxierun.Lit(":"))
	_ = colonPos
	if colonPos == -1 {
		colonPos = int32(len(addr))
	}
	hostname := moxierun.Reslice(addr, int32(0), int32(colonPos))
	_ = hostname
	if config == nil {
		config = defaultConfig()
	}

	if int32(len(config.ServerName)) == 0 {

		c := config.Clone()
		_ = c
		c.ServerName = hostname
		config = c
	}
	conn := Client(rawConn, config)
	_ = conn
	if err1 := conn.HandshakeContext(ctx); err1 != nil {
		rawConn.Close()
		return nil, err1
	}
	return conn, nil
}

func Dial(network []byte, addr []byte, config *Config) (rconn *Conn, rerr error) {
	return DialWithDialer(&net.Dialer{}, network, addr, config)
}

type Dialer struct {
	NetDialer *net.Dialer
	Config    *Config
}

func (d *Dialer) Dial(network []byte, addr []byte) (rconn net.Conn, rerr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Dialer).Dial called on nil"))
	}
	return d.DialContext(context.Background(), network, addr)
}

func (d *Dialer) netDialer() (rdialer *net.Dialer) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Dialer).netDialer called on nil"))
	}
	if d.NetDialer != nil {
		return d.NetDialer
	}
	return &net.Dialer{}
}

func (d *Dialer) DialContext(ctx context.Context, network []byte, addr []byte) (rconn net.Conn, rerr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tls.(*Dialer).DialContext called on nil"))
	}
	c, err := dial(ctx, d.netDialer(), network, addr, d.Config)
	_ = c
	_ = err
	if err != nil {

		return nil, err
	}
	return c, nil
}

func LoadX509KeyPair(certFile []byte, keyFile []byte) (rcertificate Certificate, rerr error) {
	certPEMBlock, err := os.ReadFile(certFile)
	_ = certPEMBlock
	_ = err
	if err != nil {
		return moxierun.Clone(Certificate{}), err
	}
	keyPEMBlock, err := os.ReadFile(keyFile)
	_ = keyPEMBlock
	_ = err
	if err != nil {
		return moxierun.Clone(Certificate{}), err
	}
	return X509KeyPair(certPEMBlock, keyPEMBlock)
}

func X509KeyPair(certPEMBlock []byte, keyPEMBlock []byte) (rcertificate Certificate, rerr error) {
	fail := func(err error) (Certificate, error) { return Certificate{}, err }
	_ = fail
	var cert Certificate
	_ = cert
	var skippedBlockTypes [][]byte
	_ = skippedBlockTypes
	for {
		var certDERBlock *pem.Block
		_ = certDERBlock
		certDERBlock, certPEMBlock = pem.Decode(certPEMBlock)
		if certDERBlock == nil {
			break
		}
		if moxierun.BytesEqual(certDERBlock.Type, moxierun.Lit("CERTIFICATE")) {
			cert.Certificate = moxierun.Push(cert.Certificate, certDERBlock.Bytes)
		} else {
			skippedBlockTypes = moxierun.Push(skippedBlockTypes, certDERBlock.Type)
		}
	}
	if int32(len(cert.Certificate)) == 0 {
		if int32(len(skippedBlockTypes)) == 0 {
			return fail(errors.New(moxierun.Lit("tls: failed to find any PEM data in certificate input")))
		}
		if int32(len(skippedBlockTypes)) == 1 && bytes.HasSuffix(skippedBlockTypes[0], moxierun.Lit("PRIVATE KEY")) {
			return fail(errors.New(moxierun.Lit("tls: failed to find certificate PEM data in certificate input, but did find a private key; PEM inputs may have been switched")))
		}
		return fail(fmt.Errorf(moxierun.Lit("tls: failed to find \"CERTIFICATE\" PEM block in certificate input after skipping PEM blocks of the following types: %s"), byteSlicesText(skippedBlockTypes)))
	}
	skippedBlockTypes = moxierun.Resize(skippedBlockTypes, 0)
	var keyDERBlock *pem.Block
	_ = keyDERBlock
	for {
		keyDERBlock, keyPEMBlock = pem.Decode(keyPEMBlock)
		if keyDERBlock == nil {
			if int32(len(skippedBlockTypes)) == 0 {
				return fail(errors.New(moxierun.Lit("tls: failed to find any PEM data in key input")))
			}
			if int32(len(skippedBlockTypes)) == 1 && moxierun.BytesEqual(skippedBlockTypes[0], moxierun.Lit("CERTIFICATE")) {
				return fail(errors.New(moxierun.Lit("tls: found a certificate rather than a key in the PEM for the private key")))
			}
			return fail(fmt.Errorf(moxierun.Lit("tls: failed to find PEM block with type ending in \"PRIVATE KEY\" in key input after skipping PEM blocks of the following types: %s"), byteSlicesText(skippedBlockTypes)))
		}
		if moxierun.BytesEqual(keyDERBlock.Type, moxierun.Lit("PRIVATE KEY")) || bytes.HasSuffix(keyDERBlock.Type, moxierun.Lit(" PRIVATE KEY")) {
			break
		}
		skippedBlockTypes = moxierun.Push(skippedBlockTypes, keyDERBlock.Type)
	}

	x509Cert, err := x509.ParseCertificate(cert.Certificate[0])
	_ = x509Cert
	_ = err
	if err != nil {
		return fail(err)
	}
	cert.Leaf = x509Cert
	cert.PrivateKey, err = parsePrivateKey(keyDERBlock.Bytes)
	if err != nil {
		return fail(err)
	}
	switch pub := x509Cert.PublicKey.(type) {
	case *rsa.PublicKey:
		priv, ok := cert.PrivateKey.(*rsa.PrivateKey)
		if !ok {
			return fail(errors.New(moxierun.Lit("tls: private key type does not match public key type")))
		}
		if !priv.PublicKey.Equal(pub) {
			return fail(errors.New(moxierun.Lit("tls: private key does not match public key")))
		}
	case *ecdsa.PublicKey:
		priv, ok := cert.PrivateKey.(*ecdsa.PrivateKey)
		if !ok {
			return fail(errors.New(moxierun.Lit("tls: private key type does not match public key type")))
		}
		if !priv.PublicKey.Equal(pub) {
			return fail(errors.New(moxierun.Lit("tls: private key does not match public key")))
		}
	case *ed25519.PublicKey:
		priv, ok := moxierun.AssertOK[ed25519.PrivateKey](cert.PrivateKey)
		if !ok {
			return fail(errors.New(moxierun.Lit("tls: private key type does not match public key type")))
		}
		if !func() bool {
			__moxie_recv := moxierun.Assert[ed25519.PublicKey](priv.Public())
			_ = __moxie_recv
			return __moxie_recv.Equal((*pub))
		}() {
			return fail(errors.New(moxierun.Lit("tls: private key does not match public key")))
		}
	default:
		return fail(errors.New(moxierun.Lit("tls: unknown public key algorithm")))
	}
	return moxierun.Clone(cert), nil
}

func parsePrivateKey(der []byte) (rprivateKey crypto.PrivateKey, rerr error) {
	if key, err := x509.ParsePKCS1PrivateKey(der); err == nil {
		return key, nil
	}
	if key, err := x509.ParsePKCS8PrivateKey(der); err == nil {
		switch pk := key.(type) {
		case *rsa.PrivateKey, *ecdsa.PrivateKey, *ed25519.PrivateKey:
			return moxierun.Clone(pk), nil
		default:
			return nil, errors.New(moxierun.Lit("tls: found unknown private key type in PKCS#8 wrapping"))
		}
	}
	if key, err := x509.ParseECPrivateKey(der); err == nil {
		return key, nil
	}
	return nil, errors.New(moxierun.Lit("tls: failed to parse private key"))
}

//mxtogo:generated stringer
func (v listener) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Dialer) String() string {
	return string(moxierun.Render(v))
}
