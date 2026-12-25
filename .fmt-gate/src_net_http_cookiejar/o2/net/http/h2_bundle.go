package http

import (
	"moxieout/bufio"
	"moxieout/bytes"
	"moxieout/compress/gzip"
	"moxieout/context"
	"moxieout/crypto/rand"
	"moxieout/crypto/tls"
	"moxieout/encoding/binary"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/io/fs"
	"moxieout/log"
	"moxieout/math"
	mathrand "moxieout/math/rand"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
	"moxieout/net"
	"moxieout/net/http/httptrace"
	"moxieout/net/http/internal"
	"moxieout/net/http/internal/httpcommon"
	"moxieout/net/textproto"
	"moxieout/net/url"
	"moxieout/os"
	"moxieout/runtime"
	"moxieout/slices"
	"moxieout/sort"
	"moxieout/strconv"
	"moxieout/syscall"
	"moxieout/time"

	"moxieout/x/net/http/httpguts"
	"moxieout/x/net/http2/hpack"
	"moxieout/x/net/idna"
)

func http2asciiEqualFold(s []byte, t []byte) (rok bool) {
	if int32(len(s)) != int32(len(t)) {
		return false
	}
	for i := int32(0); i < int32(len(s)); i++ {
		if http2lower(s[i]) != http2lower(t[i]) {
			return false
		}
	}
	return true
}

func http2lower(b byte) (rn byte) {
	if 'A' <= b && b <= 'Z' {
		return b + ('a' - 'A')
	}
	return b
}

func http2isASCIIPrint(s []byte) (rok bool) {
	for i := int32(0); i < int32(len(s)); i++ {
		if s[i] < ' ' || s[i] > '~' {
			return false
		}
	}
	return true
}

func http2asciiToLower(s []byte) (lower []byte, ok bool) {
	if !http2isASCIIPrint(s) {
		return moxierun.Lit(""), false
	}
	return []byte(bytes.ToLower([]byte(s))), true
}

var http2cipher_TLS_NULL_WITH_NULL_NULL uint16 = 0x0000

var http2cipher_TLS_RSA_WITH_NULL_MD5 uint16 = 0x0001

var http2cipher_TLS_RSA_WITH_NULL_SHA uint16 = 0x0002

var http2cipher_TLS_RSA_EXPORT_WITH_RC4_40_MD5 uint16 = 0x0003

var http2cipher_TLS_RSA_WITH_RC4_128_MD5 uint16 = 0x0004

var http2cipher_TLS_RSA_WITH_RC4_128_SHA uint16 = 0x0005

var http2cipher_TLS_RSA_EXPORT_WITH_RC2_CBC_40_MD5 uint16 = 0x0006

var http2cipher_TLS_RSA_WITH_IDEA_CBC_SHA uint16 = 0x0007

var http2cipher_TLS_RSA_EXPORT_WITH_DES40_CBC_SHA uint16 = 0x0008

var http2cipher_TLS_RSA_WITH_DES_CBC_SHA uint16 = 0x0009

var http2cipher_TLS_RSA_WITH_3DES_EDE_CBC_SHA uint16 = 0x000A

var http2cipher_TLS_DH_DSS_EXPORT_WITH_DES40_CBC_SHA uint16 = 0x000B

var http2cipher_TLS_DH_DSS_WITH_DES_CBC_SHA uint16 = 0x000C

var http2cipher_TLS_DH_DSS_WITH_3DES_EDE_CBC_SHA uint16 = 0x000D

var http2cipher_TLS_DH_RSA_EXPORT_WITH_DES40_CBC_SHA uint16 = 0x000E

var http2cipher_TLS_DH_RSA_WITH_DES_CBC_SHA uint16 = 0x000F

var http2cipher_TLS_DH_RSA_WITH_3DES_EDE_CBC_SHA uint16 = 0x0010

var http2cipher_TLS_DHE_DSS_EXPORT_WITH_DES40_CBC_SHA uint16 = 0x0011

var http2cipher_TLS_DHE_DSS_WITH_DES_CBC_SHA uint16 = 0x0012

var http2cipher_TLS_DHE_DSS_WITH_3DES_EDE_CBC_SHA uint16 = 0x0013

var http2cipher_TLS_DHE_RSA_EXPORT_WITH_DES40_CBC_SHA uint16 = 0x0014

var http2cipher_TLS_DHE_RSA_WITH_DES_CBC_SHA uint16 = 0x0015

var http2cipher_TLS_DHE_RSA_WITH_3DES_EDE_CBC_SHA uint16 = 0x0016

var http2cipher_TLS_DH_anon_EXPORT_WITH_RC4_40_MD5 uint16 = 0x0017

var http2cipher_TLS_DH_anon_WITH_RC4_128_MD5 uint16 = 0x0018

var http2cipher_TLS_DH_anon_EXPORT_WITH_DES40_CBC_SHA uint16 = 0x0019

var http2cipher_TLS_DH_anon_WITH_DES_CBC_SHA uint16 = 0x001A

var http2cipher_TLS_DH_anon_WITH_3DES_EDE_CBC_SHA uint16 = 0x001B

var http2cipher_TLS_KRB5_WITH_DES_CBC_SHA uint16 = 0x001E

var http2cipher_TLS_KRB5_WITH_3DES_EDE_CBC_SHA uint16 = 0x001F

var http2cipher_TLS_KRB5_WITH_RC4_128_SHA uint16 = 0x0020

var http2cipher_TLS_KRB5_WITH_IDEA_CBC_SHA uint16 = 0x0021

var http2cipher_TLS_KRB5_WITH_DES_CBC_MD5 uint16 = 0x0022

var http2cipher_TLS_KRB5_WITH_3DES_EDE_CBC_MD5 uint16 = 0x0023

var http2cipher_TLS_KRB5_WITH_RC4_128_MD5 uint16 = 0x0024

var http2cipher_TLS_KRB5_WITH_IDEA_CBC_MD5 uint16 = 0x0025

var http2cipher_TLS_KRB5_EXPORT_WITH_DES_CBC_40_SHA uint16 = 0x0026

var http2cipher_TLS_KRB5_EXPORT_WITH_RC2_CBC_40_SHA uint16 = 0x0027

var http2cipher_TLS_KRB5_EXPORT_WITH_RC4_40_SHA uint16 = 0x0028

var http2cipher_TLS_KRB5_EXPORT_WITH_DES_CBC_40_MD5 uint16 = 0x0029

var http2cipher_TLS_KRB5_EXPORT_WITH_RC2_CBC_40_MD5 uint16 = 0x002A

var http2cipher_TLS_KRB5_EXPORT_WITH_RC4_40_MD5 uint16 = 0x002B

var http2cipher_TLS_PSK_WITH_NULL_SHA uint16 = 0x002C

var http2cipher_TLS_DHE_PSK_WITH_NULL_SHA uint16 = 0x002D

var http2cipher_TLS_RSA_PSK_WITH_NULL_SHA uint16 = 0x002E

var http2cipher_TLS_RSA_WITH_AES_128_CBC_SHA uint16 = 0x002F

var http2cipher_TLS_DH_DSS_WITH_AES_128_CBC_SHA uint16 = 0x0030

var http2cipher_TLS_DH_RSA_WITH_AES_128_CBC_SHA uint16 = 0x0031

var http2cipher_TLS_DHE_DSS_WITH_AES_128_CBC_SHA uint16 = 0x0032

var http2cipher_TLS_DHE_RSA_WITH_AES_128_CBC_SHA uint16 = 0x0033

var http2cipher_TLS_DH_anon_WITH_AES_128_CBC_SHA uint16 = 0x0034

var http2cipher_TLS_RSA_WITH_AES_256_CBC_SHA uint16 = 0x0035

var http2cipher_TLS_DH_DSS_WITH_AES_256_CBC_SHA uint16 = 0x0036

var http2cipher_TLS_DH_RSA_WITH_AES_256_CBC_SHA uint16 = 0x0037

var http2cipher_TLS_DHE_DSS_WITH_AES_256_CBC_SHA uint16 = 0x0038

var http2cipher_TLS_DHE_RSA_WITH_AES_256_CBC_SHA uint16 = 0x0039

var http2cipher_TLS_DH_anon_WITH_AES_256_CBC_SHA uint16 = 0x003A

var http2cipher_TLS_RSA_WITH_NULL_SHA256 uint16 = 0x003B

var http2cipher_TLS_RSA_WITH_AES_128_CBC_SHA256 uint16 = 0x003C

var http2cipher_TLS_RSA_WITH_AES_256_CBC_SHA256 uint16 = 0x003D

var http2cipher_TLS_DH_DSS_WITH_AES_128_CBC_SHA256 uint16 = 0x003E

var http2cipher_TLS_DH_RSA_WITH_AES_128_CBC_SHA256 uint16 = 0x003F

var http2cipher_TLS_DHE_DSS_WITH_AES_128_CBC_SHA256 uint16 = 0x0040

var http2cipher_TLS_RSA_WITH_CAMELLIA_128_CBC_SHA uint16 = 0x0041

var http2cipher_TLS_DH_DSS_WITH_CAMELLIA_128_CBC_SHA uint16 = 0x0042

var http2cipher_TLS_DH_RSA_WITH_CAMELLIA_128_CBC_SHA uint16 = 0x0043

var http2cipher_TLS_DHE_DSS_WITH_CAMELLIA_128_CBC_SHA uint16 = 0x0044

var http2cipher_TLS_DHE_RSA_WITH_CAMELLIA_128_CBC_SHA uint16 = 0x0045

var http2cipher_TLS_DH_anon_WITH_CAMELLIA_128_CBC_SHA uint16 = 0x0046

var http2cipher_TLS_DHE_RSA_WITH_AES_128_CBC_SHA256 uint16 = 0x0067

var http2cipher_TLS_DH_DSS_WITH_AES_256_CBC_SHA256 uint16 = 0x0068

var http2cipher_TLS_DH_RSA_WITH_AES_256_CBC_SHA256 uint16 = 0x0069

var http2cipher_TLS_DHE_DSS_WITH_AES_256_CBC_SHA256 uint16 = 0x006A

var http2cipher_TLS_DHE_RSA_WITH_AES_256_CBC_SHA256 uint16 = 0x006B

var http2cipher_TLS_DH_anon_WITH_AES_128_CBC_SHA256 uint16 = 0x006C

var http2cipher_TLS_DH_anon_WITH_AES_256_CBC_SHA256 uint16 = 0x006D

var http2cipher_TLS_RSA_WITH_CAMELLIA_256_CBC_SHA uint16 = 0x0084

var http2cipher_TLS_DH_DSS_WITH_CAMELLIA_256_CBC_SHA uint16 = 0x0085

var http2cipher_TLS_DH_RSA_WITH_CAMELLIA_256_CBC_SHA uint16 = 0x0086

var http2cipher_TLS_DHE_DSS_WITH_CAMELLIA_256_CBC_SHA uint16 = 0x0087

var http2cipher_TLS_DHE_RSA_WITH_CAMELLIA_256_CBC_SHA uint16 = 0x0088

var http2cipher_TLS_DH_anon_WITH_CAMELLIA_256_CBC_SHA uint16 = 0x0089

var http2cipher_TLS_PSK_WITH_RC4_128_SHA uint16 = 0x008A

var http2cipher_TLS_PSK_WITH_3DES_EDE_CBC_SHA uint16 = 0x008B

var http2cipher_TLS_PSK_WITH_AES_128_CBC_SHA uint16 = 0x008C

var http2cipher_TLS_PSK_WITH_AES_256_CBC_SHA uint16 = 0x008D

var http2cipher_TLS_DHE_PSK_WITH_RC4_128_SHA uint16 = 0x008E

var http2cipher_TLS_DHE_PSK_WITH_3DES_EDE_CBC_SHA uint16 = 0x008F

var http2cipher_TLS_DHE_PSK_WITH_AES_128_CBC_SHA uint16 = 0x0090

var http2cipher_TLS_DHE_PSK_WITH_AES_256_CBC_SHA uint16 = 0x0091

var http2cipher_TLS_RSA_PSK_WITH_RC4_128_SHA uint16 = 0x0092

var http2cipher_TLS_RSA_PSK_WITH_3DES_EDE_CBC_SHA uint16 = 0x0093

var http2cipher_TLS_RSA_PSK_WITH_AES_128_CBC_SHA uint16 = 0x0094

var http2cipher_TLS_RSA_PSK_WITH_AES_256_CBC_SHA uint16 = 0x0095

var http2cipher_TLS_RSA_WITH_SEED_CBC_SHA uint16 = 0x0096

var http2cipher_TLS_DH_DSS_WITH_SEED_CBC_SHA uint16 = 0x0097

var http2cipher_TLS_DH_RSA_WITH_SEED_CBC_SHA uint16 = 0x0098

var http2cipher_TLS_DHE_DSS_WITH_SEED_CBC_SHA uint16 = 0x0099

var http2cipher_TLS_DHE_RSA_WITH_SEED_CBC_SHA uint16 = 0x009A

var http2cipher_TLS_DH_anon_WITH_SEED_CBC_SHA uint16 = 0x009B

var http2cipher_TLS_RSA_WITH_AES_128_GCM_SHA256 uint16 = 0x009C

var http2cipher_TLS_RSA_WITH_AES_256_GCM_SHA384 uint16 = 0x009D

var http2cipher_TLS_DHE_RSA_WITH_AES_128_GCM_SHA256 uint16 = 0x009E

var http2cipher_TLS_DHE_RSA_WITH_AES_256_GCM_SHA384 uint16 = 0x009F

var http2cipher_TLS_DH_RSA_WITH_AES_128_GCM_SHA256 uint16 = 0x00A0

var http2cipher_TLS_DH_RSA_WITH_AES_256_GCM_SHA384 uint16 = 0x00A1

var http2cipher_TLS_DHE_DSS_WITH_AES_128_GCM_SHA256 uint16 = 0x00A2

var http2cipher_TLS_DHE_DSS_WITH_AES_256_GCM_SHA384 uint16 = 0x00A3

var http2cipher_TLS_DH_DSS_WITH_AES_128_GCM_SHA256 uint16 = 0x00A4

var http2cipher_TLS_DH_DSS_WITH_AES_256_GCM_SHA384 uint16 = 0x00A5

var http2cipher_TLS_DH_anon_WITH_AES_128_GCM_SHA256 uint16 = 0x00A6

var http2cipher_TLS_DH_anon_WITH_AES_256_GCM_SHA384 uint16 = 0x00A7

var http2cipher_TLS_PSK_WITH_AES_128_GCM_SHA256 uint16 = 0x00A8

var http2cipher_TLS_PSK_WITH_AES_256_GCM_SHA384 uint16 = 0x00A9

var http2cipher_TLS_DHE_PSK_WITH_AES_128_GCM_SHA256 uint16 = 0x00AA

var http2cipher_TLS_DHE_PSK_WITH_AES_256_GCM_SHA384 uint16 = 0x00AB

var http2cipher_TLS_RSA_PSK_WITH_AES_128_GCM_SHA256 uint16 = 0x00AC

var http2cipher_TLS_RSA_PSK_WITH_AES_256_GCM_SHA384 uint16 = 0x00AD

var http2cipher_TLS_PSK_WITH_AES_128_CBC_SHA256 uint16 = 0x00AE

var http2cipher_TLS_PSK_WITH_AES_256_CBC_SHA384 uint16 = 0x00AF

var http2cipher_TLS_PSK_WITH_NULL_SHA256 uint16 = 0x00B0

var http2cipher_TLS_PSK_WITH_NULL_SHA384 uint16 = 0x00B1

var http2cipher_TLS_DHE_PSK_WITH_AES_128_CBC_SHA256 uint16 = 0x00B2

var http2cipher_TLS_DHE_PSK_WITH_AES_256_CBC_SHA384 uint16 = 0x00B3

var http2cipher_TLS_DHE_PSK_WITH_NULL_SHA256 uint16 = 0x00B4

var http2cipher_TLS_DHE_PSK_WITH_NULL_SHA384 uint16 = 0x00B5

var http2cipher_TLS_RSA_PSK_WITH_AES_128_CBC_SHA256 uint16 = 0x00B6

var http2cipher_TLS_RSA_PSK_WITH_AES_256_CBC_SHA384 uint16 = 0x00B7

var http2cipher_TLS_RSA_PSK_WITH_NULL_SHA256 uint16 = 0x00B8

var http2cipher_TLS_RSA_PSK_WITH_NULL_SHA384 uint16 = 0x00B9

var http2cipher_TLS_RSA_WITH_CAMELLIA_128_CBC_SHA256 uint16 = 0x00BA

var http2cipher_TLS_DH_DSS_WITH_CAMELLIA_128_CBC_SHA256 uint16 = 0x00BB

var http2cipher_TLS_DH_RSA_WITH_CAMELLIA_128_CBC_SHA256 uint16 = 0x00BC

var http2cipher_TLS_DHE_DSS_WITH_CAMELLIA_128_CBC_SHA256 uint16 = 0x00BD

var http2cipher_TLS_DHE_RSA_WITH_CAMELLIA_128_CBC_SHA256 uint16 = 0x00BE

var http2cipher_TLS_DH_anon_WITH_CAMELLIA_128_CBC_SHA256 uint16 = 0x00BF

var http2cipher_TLS_RSA_WITH_CAMELLIA_256_CBC_SHA256 uint16 = 0x00C0

var http2cipher_TLS_DH_DSS_WITH_CAMELLIA_256_CBC_SHA256 uint16 = 0x00C1

var http2cipher_TLS_DH_RSA_WITH_CAMELLIA_256_CBC_SHA256 uint16 = 0x00C2

var http2cipher_TLS_DHE_DSS_WITH_CAMELLIA_256_CBC_SHA256 uint16 = 0x00C3

var http2cipher_TLS_DHE_RSA_WITH_CAMELLIA_256_CBC_SHA256 uint16 = 0x00C4

var http2cipher_TLS_DH_anon_WITH_CAMELLIA_256_CBC_SHA256 uint16 = 0x00C5

var http2cipher_TLS_EMPTY_RENEGOTIATION_INFO_SCSV uint16 = 0x00FF

var http2cipher_TLS_FALLBACK_SCSV uint16 = 0x5600

var http2cipher_TLS_ECDH_ECDSA_WITH_NULL_SHA uint16 = 0xC001

var http2cipher_TLS_ECDH_ECDSA_WITH_RC4_128_SHA uint16 = 0xC002

var http2cipher_TLS_ECDH_ECDSA_WITH_3DES_EDE_CBC_SHA uint16 = 0xC003

var http2cipher_TLS_ECDH_ECDSA_WITH_AES_128_CBC_SHA uint16 = 0xC004

var http2cipher_TLS_ECDH_ECDSA_WITH_AES_256_CBC_SHA uint16 = 0xC005

var http2cipher_TLS_ECDHE_ECDSA_WITH_NULL_SHA uint16 = 0xC006

var http2cipher_TLS_ECDHE_ECDSA_WITH_RC4_128_SHA uint16 = 0xC007

var http2cipher_TLS_ECDHE_ECDSA_WITH_3DES_EDE_CBC_SHA uint16 = 0xC008

var http2cipher_TLS_ECDHE_ECDSA_WITH_AES_128_CBC_SHA uint16 = 0xC009

var http2cipher_TLS_ECDHE_ECDSA_WITH_AES_256_CBC_SHA uint16 = 0xC00A

var http2cipher_TLS_ECDH_RSA_WITH_NULL_SHA uint16 = 0xC00B

var http2cipher_TLS_ECDH_RSA_WITH_RC4_128_SHA uint16 = 0xC00C

var http2cipher_TLS_ECDH_RSA_WITH_3DES_EDE_CBC_SHA uint16 = 0xC00D

var http2cipher_TLS_ECDH_RSA_WITH_AES_128_CBC_SHA uint16 = 0xC00E

var http2cipher_TLS_ECDH_RSA_WITH_AES_256_CBC_SHA uint16 = 0xC00F

var http2cipher_TLS_ECDHE_RSA_WITH_NULL_SHA uint16 = 0xC010

var http2cipher_TLS_ECDHE_RSA_WITH_RC4_128_SHA uint16 = 0xC011

var http2cipher_TLS_ECDHE_RSA_WITH_3DES_EDE_CBC_SHA uint16 = 0xC012

var http2cipher_TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA uint16 = 0xC013

var http2cipher_TLS_ECDHE_RSA_WITH_AES_256_CBC_SHA uint16 = 0xC014

var http2cipher_TLS_ECDH_anon_WITH_NULL_SHA uint16 = 0xC015

var http2cipher_TLS_ECDH_anon_WITH_RC4_128_SHA uint16 = 0xC016

var http2cipher_TLS_ECDH_anon_WITH_3DES_EDE_CBC_SHA uint16 = 0xC017

var http2cipher_TLS_ECDH_anon_WITH_AES_128_CBC_SHA uint16 = 0xC018

var http2cipher_TLS_ECDH_anon_WITH_AES_256_CBC_SHA uint16 = 0xC019

var http2cipher_TLS_SRP_SHA_WITH_3DES_EDE_CBC_SHA uint16 = 0xC01A

var http2cipher_TLS_SRP_SHA_RSA_WITH_3DES_EDE_CBC_SHA uint16 = 0xC01B

var http2cipher_TLS_SRP_SHA_DSS_WITH_3DES_EDE_CBC_SHA uint16 = 0xC01C

var http2cipher_TLS_SRP_SHA_WITH_AES_128_CBC_SHA uint16 = 0xC01D

var http2cipher_TLS_SRP_SHA_RSA_WITH_AES_128_CBC_SHA uint16 = 0xC01E

var http2cipher_TLS_SRP_SHA_DSS_WITH_AES_128_CBC_SHA uint16 = 0xC01F

var http2cipher_TLS_SRP_SHA_WITH_AES_256_CBC_SHA uint16 = 0xC020

var http2cipher_TLS_SRP_SHA_RSA_WITH_AES_256_CBC_SHA uint16 = 0xC021

var http2cipher_TLS_SRP_SHA_DSS_WITH_AES_256_CBC_SHA uint16 = 0xC022

var http2cipher_TLS_ECDHE_ECDSA_WITH_AES_128_CBC_SHA256 uint16 = 0xC023

var http2cipher_TLS_ECDHE_ECDSA_WITH_AES_256_CBC_SHA384 uint16 = 0xC024

var http2cipher_TLS_ECDH_ECDSA_WITH_AES_128_CBC_SHA256 uint16 = 0xC025

var http2cipher_TLS_ECDH_ECDSA_WITH_AES_256_CBC_SHA384 uint16 = 0xC026

var http2cipher_TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA256 uint16 = 0xC027

var http2cipher_TLS_ECDHE_RSA_WITH_AES_256_CBC_SHA384 uint16 = 0xC028

var http2cipher_TLS_ECDH_RSA_WITH_AES_128_CBC_SHA256 uint16 = 0xC029

var http2cipher_TLS_ECDH_RSA_WITH_AES_256_CBC_SHA384 uint16 = 0xC02A

var http2cipher_TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256 uint16 = 0xC02B

var http2cipher_TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384 uint16 = 0xC02C

var http2cipher_TLS_ECDH_ECDSA_WITH_AES_128_GCM_SHA256 uint16 = 0xC02D

var http2cipher_TLS_ECDH_ECDSA_WITH_AES_256_GCM_SHA384 uint16 = 0xC02E

var http2cipher_TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256 uint16 = 0xC02F

var http2cipher_TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384 uint16 = 0xC030

var http2cipher_TLS_ECDH_RSA_WITH_AES_128_GCM_SHA256 uint16 = 0xC031

var http2cipher_TLS_ECDH_RSA_WITH_AES_256_GCM_SHA384 uint16 = 0xC032

var http2cipher_TLS_ECDHE_PSK_WITH_RC4_128_SHA uint16 = 0xC033

var http2cipher_TLS_ECDHE_PSK_WITH_3DES_EDE_CBC_SHA uint16 = 0xC034

var http2cipher_TLS_ECDHE_PSK_WITH_AES_128_CBC_SHA uint16 = 0xC035

var http2cipher_TLS_ECDHE_PSK_WITH_AES_256_CBC_SHA uint16 = 0xC036

var http2cipher_TLS_ECDHE_PSK_WITH_AES_128_CBC_SHA256 uint16 = 0xC037

var http2cipher_TLS_ECDHE_PSK_WITH_AES_256_CBC_SHA384 uint16 = 0xC038

var http2cipher_TLS_ECDHE_PSK_WITH_NULL_SHA uint16 = 0xC039

var http2cipher_TLS_ECDHE_PSK_WITH_NULL_SHA256 uint16 = 0xC03A

var http2cipher_TLS_ECDHE_PSK_WITH_NULL_SHA384 uint16 = 0xC03B

var http2cipher_TLS_RSA_WITH_ARIA_128_CBC_SHA256 uint16 = 0xC03C

var http2cipher_TLS_RSA_WITH_ARIA_256_CBC_SHA384 uint16 = 0xC03D

var http2cipher_TLS_DH_DSS_WITH_ARIA_128_CBC_SHA256 uint16 = 0xC03E

var http2cipher_TLS_DH_DSS_WITH_ARIA_256_CBC_SHA384 uint16 = 0xC03F

var http2cipher_TLS_DH_RSA_WITH_ARIA_128_CBC_SHA256 uint16 = 0xC040

var http2cipher_TLS_DH_RSA_WITH_ARIA_256_CBC_SHA384 uint16 = 0xC041

var http2cipher_TLS_DHE_DSS_WITH_ARIA_128_CBC_SHA256 uint16 = 0xC042

var http2cipher_TLS_DHE_DSS_WITH_ARIA_256_CBC_SHA384 uint16 = 0xC043

var http2cipher_TLS_DHE_RSA_WITH_ARIA_128_CBC_SHA256 uint16 = 0xC044

var http2cipher_TLS_DHE_RSA_WITH_ARIA_256_CBC_SHA384 uint16 = 0xC045

var http2cipher_TLS_DH_anon_WITH_ARIA_128_CBC_SHA256 uint16 = 0xC046

var http2cipher_TLS_DH_anon_WITH_ARIA_256_CBC_SHA384 uint16 = 0xC047

var http2cipher_TLS_ECDHE_ECDSA_WITH_ARIA_128_CBC_SHA256 uint16 = 0xC048

var http2cipher_TLS_ECDHE_ECDSA_WITH_ARIA_256_CBC_SHA384 uint16 = 0xC049

var http2cipher_TLS_ECDH_ECDSA_WITH_ARIA_128_CBC_SHA256 uint16 = 0xC04A

var http2cipher_TLS_ECDH_ECDSA_WITH_ARIA_256_CBC_SHA384 uint16 = 0xC04B

var http2cipher_TLS_ECDHE_RSA_WITH_ARIA_128_CBC_SHA256 uint16 = 0xC04C

var http2cipher_TLS_ECDHE_RSA_WITH_ARIA_256_CBC_SHA384 uint16 = 0xC04D

var http2cipher_TLS_ECDH_RSA_WITH_ARIA_128_CBC_SHA256 uint16 = 0xC04E

var http2cipher_TLS_ECDH_RSA_WITH_ARIA_256_CBC_SHA384 uint16 = 0xC04F

var http2cipher_TLS_RSA_WITH_ARIA_128_GCM_SHA256 uint16 = 0xC050

var http2cipher_TLS_RSA_WITH_ARIA_256_GCM_SHA384 uint16 = 0xC051

var http2cipher_TLS_DHE_RSA_WITH_ARIA_128_GCM_SHA256 uint16 = 0xC052

var http2cipher_TLS_DHE_RSA_WITH_ARIA_256_GCM_SHA384 uint16 = 0xC053

var http2cipher_TLS_DH_RSA_WITH_ARIA_128_GCM_SHA256 uint16 = 0xC054

var http2cipher_TLS_DH_RSA_WITH_ARIA_256_GCM_SHA384 uint16 = 0xC055

var http2cipher_TLS_DHE_DSS_WITH_ARIA_128_GCM_SHA256 uint16 = 0xC056

var http2cipher_TLS_DHE_DSS_WITH_ARIA_256_GCM_SHA384 uint16 = 0xC057

var http2cipher_TLS_DH_DSS_WITH_ARIA_128_GCM_SHA256 uint16 = 0xC058

var http2cipher_TLS_DH_DSS_WITH_ARIA_256_GCM_SHA384 uint16 = 0xC059

var http2cipher_TLS_DH_anon_WITH_ARIA_128_GCM_SHA256 uint16 = 0xC05A

var http2cipher_TLS_DH_anon_WITH_ARIA_256_GCM_SHA384 uint16 = 0xC05B

var http2cipher_TLS_ECDHE_ECDSA_WITH_ARIA_128_GCM_SHA256 uint16 = 0xC05C

var http2cipher_TLS_ECDHE_ECDSA_WITH_ARIA_256_GCM_SHA384 uint16 = 0xC05D

var http2cipher_TLS_ECDH_ECDSA_WITH_ARIA_128_GCM_SHA256 uint16 = 0xC05E

var http2cipher_TLS_ECDH_ECDSA_WITH_ARIA_256_GCM_SHA384 uint16 = 0xC05F

var http2cipher_TLS_ECDHE_RSA_WITH_ARIA_128_GCM_SHA256 uint16 = 0xC060

var http2cipher_TLS_ECDHE_RSA_WITH_ARIA_256_GCM_SHA384 uint16 = 0xC061

var http2cipher_TLS_ECDH_RSA_WITH_ARIA_128_GCM_SHA256 uint16 = 0xC062

var http2cipher_TLS_ECDH_RSA_WITH_ARIA_256_GCM_SHA384 uint16 = 0xC063

var http2cipher_TLS_PSK_WITH_ARIA_128_CBC_SHA256 uint16 = 0xC064

var http2cipher_TLS_PSK_WITH_ARIA_256_CBC_SHA384 uint16 = 0xC065

var http2cipher_TLS_DHE_PSK_WITH_ARIA_128_CBC_SHA256 uint16 = 0xC066

var http2cipher_TLS_DHE_PSK_WITH_ARIA_256_CBC_SHA384 uint16 = 0xC067

var http2cipher_TLS_RSA_PSK_WITH_ARIA_128_CBC_SHA256 uint16 = 0xC068

var http2cipher_TLS_RSA_PSK_WITH_ARIA_256_CBC_SHA384 uint16 = 0xC069

var http2cipher_TLS_PSK_WITH_ARIA_128_GCM_SHA256 uint16 = 0xC06A

var http2cipher_TLS_PSK_WITH_ARIA_256_GCM_SHA384 uint16 = 0xC06B

var http2cipher_TLS_DHE_PSK_WITH_ARIA_128_GCM_SHA256 uint16 = 0xC06C

var http2cipher_TLS_DHE_PSK_WITH_ARIA_256_GCM_SHA384 uint16 = 0xC06D

var http2cipher_TLS_RSA_PSK_WITH_ARIA_128_GCM_SHA256 uint16 = 0xC06E

var http2cipher_TLS_RSA_PSK_WITH_ARIA_256_GCM_SHA384 uint16 = 0xC06F

var http2cipher_TLS_ECDHE_PSK_WITH_ARIA_128_CBC_SHA256 uint16 = 0xC070

var http2cipher_TLS_ECDHE_PSK_WITH_ARIA_256_CBC_SHA384 uint16 = 0xC071

var http2cipher_TLS_ECDHE_ECDSA_WITH_CAMELLIA_128_CBC_SHA256 uint16 = 0xC072

var http2cipher_TLS_ECDHE_ECDSA_WITH_CAMELLIA_256_CBC_SHA384 uint16 = 0xC073

var http2cipher_TLS_ECDH_ECDSA_WITH_CAMELLIA_128_CBC_SHA256 uint16 = 0xC074

var http2cipher_TLS_ECDH_ECDSA_WITH_CAMELLIA_256_CBC_SHA384 uint16 = 0xC075

var http2cipher_TLS_ECDHE_RSA_WITH_CAMELLIA_128_CBC_SHA256 uint16 = 0xC076

var http2cipher_TLS_ECDHE_RSA_WITH_CAMELLIA_256_CBC_SHA384 uint16 = 0xC077

var http2cipher_TLS_ECDH_RSA_WITH_CAMELLIA_128_CBC_SHA256 uint16 = 0xC078

var http2cipher_TLS_ECDH_RSA_WITH_CAMELLIA_256_CBC_SHA384 uint16 = 0xC079

var http2cipher_TLS_RSA_WITH_CAMELLIA_128_GCM_SHA256 uint16 = 0xC07A

var http2cipher_TLS_RSA_WITH_CAMELLIA_256_GCM_SHA384 uint16 = 0xC07B

var http2cipher_TLS_DHE_RSA_WITH_CAMELLIA_128_GCM_SHA256 uint16 = 0xC07C

var http2cipher_TLS_DHE_RSA_WITH_CAMELLIA_256_GCM_SHA384 uint16 = 0xC07D

var http2cipher_TLS_DH_RSA_WITH_CAMELLIA_128_GCM_SHA256 uint16 = 0xC07E

var http2cipher_TLS_DH_RSA_WITH_CAMELLIA_256_GCM_SHA384 uint16 = 0xC07F

var http2cipher_TLS_DHE_DSS_WITH_CAMELLIA_128_GCM_SHA256 uint16 = 0xC080

var http2cipher_TLS_DHE_DSS_WITH_CAMELLIA_256_GCM_SHA384 uint16 = 0xC081

var http2cipher_TLS_DH_DSS_WITH_CAMELLIA_128_GCM_SHA256 uint16 = 0xC082

var http2cipher_TLS_DH_DSS_WITH_CAMELLIA_256_GCM_SHA384 uint16 = 0xC083

var http2cipher_TLS_DH_anon_WITH_CAMELLIA_128_GCM_SHA256 uint16 = 0xC084

var http2cipher_TLS_DH_anon_WITH_CAMELLIA_256_GCM_SHA384 uint16 = 0xC085

var http2cipher_TLS_ECDHE_ECDSA_WITH_CAMELLIA_128_GCM_SHA256 uint16 = 0xC086

var http2cipher_TLS_ECDHE_ECDSA_WITH_CAMELLIA_256_GCM_SHA384 uint16 = 0xC087

var http2cipher_TLS_ECDH_ECDSA_WITH_CAMELLIA_128_GCM_SHA256 uint16 = 0xC088

var http2cipher_TLS_ECDH_ECDSA_WITH_CAMELLIA_256_GCM_SHA384 uint16 = 0xC089

var http2cipher_TLS_ECDHE_RSA_WITH_CAMELLIA_128_GCM_SHA256 uint16 = 0xC08A

var http2cipher_TLS_ECDHE_RSA_WITH_CAMELLIA_256_GCM_SHA384 uint16 = 0xC08B

var http2cipher_TLS_ECDH_RSA_WITH_CAMELLIA_128_GCM_SHA256 uint16 = 0xC08C

var http2cipher_TLS_ECDH_RSA_WITH_CAMELLIA_256_GCM_SHA384 uint16 = 0xC08D

var http2cipher_TLS_PSK_WITH_CAMELLIA_128_GCM_SHA256 uint16 = 0xC08E

var http2cipher_TLS_PSK_WITH_CAMELLIA_256_GCM_SHA384 uint16 = 0xC08F

var http2cipher_TLS_DHE_PSK_WITH_CAMELLIA_128_GCM_SHA256 uint16 = 0xC090

var http2cipher_TLS_DHE_PSK_WITH_CAMELLIA_256_GCM_SHA384 uint16 = 0xC091

var http2cipher_TLS_RSA_PSK_WITH_CAMELLIA_128_GCM_SHA256 uint16 = 0xC092

var http2cipher_TLS_RSA_PSK_WITH_CAMELLIA_256_GCM_SHA384 uint16 = 0xC093

var http2cipher_TLS_PSK_WITH_CAMELLIA_128_CBC_SHA256 uint16 = 0xC094

var http2cipher_TLS_PSK_WITH_CAMELLIA_256_CBC_SHA384 uint16 = 0xC095

var http2cipher_TLS_DHE_PSK_WITH_CAMELLIA_128_CBC_SHA256 uint16 = 0xC096

var http2cipher_TLS_DHE_PSK_WITH_CAMELLIA_256_CBC_SHA384 uint16 = 0xC097

var http2cipher_TLS_RSA_PSK_WITH_CAMELLIA_128_CBC_SHA256 uint16 = 0xC098

var http2cipher_TLS_RSA_PSK_WITH_CAMELLIA_256_CBC_SHA384 uint16 = 0xC099

var http2cipher_TLS_ECDHE_PSK_WITH_CAMELLIA_128_CBC_SHA256 uint16 = 0xC09A

var http2cipher_TLS_ECDHE_PSK_WITH_CAMELLIA_256_CBC_SHA384 uint16 = 0xC09B

var http2cipher_TLS_RSA_WITH_AES_128_CCM uint16 = 0xC09C

var http2cipher_TLS_RSA_WITH_AES_256_CCM uint16 = 0xC09D

var http2cipher_TLS_DHE_RSA_WITH_AES_128_CCM uint16 = 0xC09E

var http2cipher_TLS_DHE_RSA_WITH_AES_256_CCM uint16 = 0xC09F

var http2cipher_TLS_RSA_WITH_AES_128_CCM_8 uint16 = 0xC0A0

var http2cipher_TLS_RSA_WITH_AES_256_CCM_8 uint16 = 0xC0A1

var http2cipher_TLS_DHE_RSA_WITH_AES_128_CCM_8 uint16 = 0xC0A2

var http2cipher_TLS_DHE_RSA_WITH_AES_256_CCM_8 uint16 = 0xC0A3

var http2cipher_TLS_PSK_WITH_AES_128_CCM uint16 = 0xC0A4

var http2cipher_TLS_PSK_WITH_AES_256_CCM uint16 = 0xC0A5

var http2cipher_TLS_DHE_PSK_WITH_AES_128_CCM uint16 = 0xC0A6

var http2cipher_TLS_DHE_PSK_WITH_AES_256_CCM uint16 = 0xC0A7

var http2cipher_TLS_PSK_WITH_AES_128_CCM_8 uint16 = 0xC0A8

var http2cipher_TLS_PSK_WITH_AES_256_CCM_8 uint16 = 0xC0A9

var http2cipher_TLS_PSK_DHE_WITH_AES_128_CCM_8 uint16 = 0xC0AA

var http2cipher_TLS_PSK_DHE_WITH_AES_256_CCM_8 uint16 = 0xC0AB

var http2cipher_TLS_ECDHE_ECDSA_WITH_AES_128_CCM uint16 = 0xC0AC

var http2cipher_TLS_ECDHE_ECDSA_WITH_AES_256_CCM uint16 = 0xC0AD

var http2cipher_TLS_ECDHE_ECDSA_WITH_AES_128_CCM_8 uint16 = 0xC0AE

var http2cipher_TLS_ECDHE_ECDSA_WITH_AES_256_CCM_8 uint16 = 0xC0AF

var http2cipher_TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305_SHA256 uint16 = 0xCCA8

var http2cipher_TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305_SHA256 uint16 = 0xCCA9

var http2cipher_TLS_DHE_RSA_WITH_CHACHA20_POLY1305_SHA256 uint16 = 0xCCAA

var http2cipher_TLS_PSK_WITH_CHACHA20_POLY1305_SHA256 uint16 = 0xCCAB

var http2cipher_TLS_ECDHE_PSK_WITH_CHACHA20_POLY1305_SHA256 uint16 = 0xCCAC

var http2cipher_TLS_DHE_PSK_WITH_CHACHA20_POLY1305_SHA256 uint16 = 0xCCAD

var http2cipher_TLS_RSA_PSK_WITH_CHACHA20_POLY1305_SHA256 uint16 = 0xCCAE

func http2isBadCipher(cipher uint16) (rok bool) {
	switch cipher {
	case http2cipher_TLS_NULL_WITH_NULL_NULL, http2cipher_TLS_RSA_WITH_NULL_MD5, http2cipher_TLS_RSA_WITH_NULL_SHA, http2cipher_TLS_RSA_EXPORT_WITH_RC4_40_MD5, http2cipher_TLS_RSA_WITH_RC4_128_MD5, http2cipher_TLS_RSA_WITH_RC4_128_SHA, http2cipher_TLS_RSA_EXPORT_WITH_RC2_CBC_40_MD5, http2cipher_TLS_RSA_WITH_IDEA_CBC_SHA, http2cipher_TLS_RSA_EXPORT_WITH_DES40_CBC_SHA, http2cipher_TLS_RSA_WITH_DES_CBC_SHA, http2cipher_TLS_RSA_WITH_3DES_EDE_CBC_SHA, http2cipher_TLS_DH_DSS_EXPORT_WITH_DES40_CBC_SHA, http2cipher_TLS_DH_DSS_WITH_DES_CBC_SHA, http2cipher_TLS_DH_DSS_WITH_3DES_EDE_CBC_SHA, http2cipher_TLS_DH_RSA_EXPORT_WITH_DES40_CBC_SHA, http2cipher_TLS_DH_RSA_WITH_DES_CBC_SHA, http2cipher_TLS_DH_RSA_WITH_3DES_EDE_CBC_SHA, http2cipher_TLS_DHE_DSS_EXPORT_WITH_DES40_CBC_SHA, http2cipher_TLS_DHE_DSS_WITH_DES_CBC_SHA, http2cipher_TLS_DHE_DSS_WITH_3DES_EDE_CBC_SHA, http2cipher_TLS_DHE_RSA_EXPORT_WITH_DES40_CBC_SHA, http2cipher_TLS_DHE_RSA_WITH_DES_CBC_SHA, http2cipher_TLS_DHE_RSA_WITH_3DES_EDE_CBC_SHA, http2cipher_TLS_DH_anon_EXPORT_WITH_RC4_40_MD5, http2cipher_TLS_DH_anon_WITH_RC4_128_MD5, http2cipher_TLS_DH_anon_EXPORT_WITH_DES40_CBC_SHA, http2cipher_TLS_DH_anon_WITH_DES_CBC_SHA, http2cipher_TLS_DH_anon_WITH_3DES_EDE_CBC_SHA, http2cipher_TLS_KRB5_WITH_DES_CBC_SHA, http2cipher_TLS_KRB5_WITH_3DES_EDE_CBC_SHA, http2cipher_TLS_KRB5_WITH_RC4_128_SHA, http2cipher_TLS_KRB5_WITH_IDEA_CBC_SHA, http2cipher_TLS_KRB5_WITH_DES_CBC_MD5, http2cipher_TLS_KRB5_WITH_3DES_EDE_CBC_MD5, http2cipher_TLS_KRB5_WITH_RC4_128_MD5, http2cipher_TLS_KRB5_WITH_IDEA_CBC_MD5, http2cipher_TLS_KRB5_EXPORT_WITH_DES_CBC_40_SHA, http2cipher_TLS_KRB5_EXPORT_WITH_RC2_CBC_40_SHA, http2cipher_TLS_KRB5_EXPORT_WITH_RC4_40_SHA, http2cipher_TLS_KRB5_EXPORT_WITH_DES_CBC_40_MD5, http2cipher_TLS_KRB5_EXPORT_WITH_RC2_CBC_40_MD5, http2cipher_TLS_KRB5_EXPORT_WITH_RC4_40_MD5, http2cipher_TLS_PSK_WITH_NULL_SHA, http2cipher_TLS_DHE_PSK_WITH_NULL_SHA, http2cipher_TLS_RSA_PSK_WITH_NULL_SHA, http2cipher_TLS_RSA_WITH_AES_128_CBC_SHA, http2cipher_TLS_DH_DSS_WITH_AES_128_CBC_SHA, http2cipher_TLS_DH_RSA_WITH_AES_128_CBC_SHA, http2cipher_TLS_DHE_DSS_WITH_AES_128_CBC_SHA, http2cipher_TLS_DHE_RSA_WITH_AES_128_CBC_SHA, http2cipher_TLS_DH_anon_WITH_AES_128_CBC_SHA, http2cipher_TLS_RSA_WITH_AES_256_CBC_SHA, http2cipher_TLS_DH_DSS_WITH_AES_256_CBC_SHA, http2cipher_TLS_DH_RSA_WITH_AES_256_CBC_SHA, http2cipher_TLS_DHE_DSS_WITH_AES_256_CBC_SHA, http2cipher_TLS_DHE_RSA_WITH_AES_256_CBC_SHA, http2cipher_TLS_DH_anon_WITH_AES_256_CBC_SHA, http2cipher_TLS_RSA_WITH_NULL_SHA256, http2cipher_TLS_RSA_WITH_AES_128_CBC_SHA256, http2cipher_TLS_RSA_WITH_AES_256_CBC_SHA256, http2cipher_TLS_DH_DSS_WITH_AES_128_CBC_SHA256, http2cipher_TLS_DH_RSA_WITH_AES_128_CBC_SHA256, http2cipher_TLS_DHE_DSS_WITH_AES_128_CBC_SHA256, http2cipher_TLS_RSA_WITH_CAMELLIA_128_CBC_SHA, http2cipher_TLS_DH_DSS_WITH_CAMELLIA_128_CBC_SHA, http2cipher_TLS_DH_RSA_WITH_CAMELLIA_128_CBC_SHA, http2cipher_TLS_DHE_DSS_WITH_CAMELLIA_128_CBC_SHA, http2cipher_TLS_DHE_RSA_WITH_CAMELLIA_128_CBC_SHA, http2cipher_TLS_DH_anon_WITH_CAMELLIA_128_CBC_SHA, http2cipher_TLS_DHE_RSA_WITH_AES_128_CBC_SHA256, http2cipher_TLS_DH_DSS_WITH_AES_256_CBC_SHA256, http2cipher_TLS_DH_RSA_WITH_AES_256_CBC_SHA256, http2cipher_TLS_DHE_DSS_WITH_AES_256_CBC_SHA256, http2cipher_TLS_DHE_RSA_WITH_AES_256_CBC_SHA256, http2cipher_TLS_DH_anon_WITH_AES_128_CBC_SHA256, http2cipher_TLS_DH_anon_WITH_AES_256_CBC_SHA256, http2cipher_TLS_RSA_WITH_CAMELLIA_256_CBC_SHA, http2cipher_TLS_DH_DSS_WITH_CAMELLIA_256_CBC_SHA, http2cipher_TLS_DH_RSA_WITH_CAMELLIA_256_CBC_SHA, http2cipher_TLS_DHE_DSS_WITH_CAMELLIA_256_CBC_SHA, http2cipher_TLS_DHE_RSA_WITH_CAMELLIA_256_CBC_SHA, http2cipher_TLS_DH_anon_WITH_CAMELLIA_256_CBC_SHA, http2cipher_TLS_PSK_WITH_RC4_128_SHA, http2cipher_TLS_PSK_WITH_3DES_EDE_CBC_SHA, http2cipher_TLS_PSK_WITH_AES_128_CBC_SHA, http2cipher_TLS_PSK_WITH_AES_256_CBC_SHA, http2cipher_TLS_DHE_PSK_WITH_RC4_128_SHA, http2cipher_TLS_DHE_PSK_WITH_3DES_EDE_CBC_SHA, http2cipher_TLS_DHE_PSK_WITH_AES_128_CBC_SHA, http2cipher_TLS_DHE_PSK_WITH_AES_256_CBC_SHA, http2cipher_TLS_RSA_PSK_WITH_RC4_128_SHA, http2cipher_TLS_RSA_PSK_WITH_3DES_EDE_CBC_SHA, http2cipher_TLS_RSA_PSK_WITH_AES_128_CBC_SHA, http2cipher_TLS_RSA_PSK_WITH_AES_256_CBC_SHA, http2cipher_TLS_RSA_WITH_SEED_CBC_SHA, http2cipher_TLS_DH_DSS_WITH_SEED_CBC_SHA, http2cipher_TLS_DH_RSA_WITH_SEED_CBC_SHA, http2cipher_TLS_DHE_DSS_WITH_SEED_CBC_SHA, http2cipher_TLS_DHE_RSA_WITH_SEED_CBC_SHA, http2cipher_TLS_DH_anon_WITH_SEED_CBC_SHA, http2cipher_TLS_RSA_WITH_AES_128_GCM_SHA256, http2cipher_TLS_RSA_WITH_AES_256_GCM_SHA384, http2cipher_TLS_DH_RSA_WITH_AES_128_GCM_SHA256, http2cipher_TLS_DH_RSA_WITH_AES_256_GCM_SHA384, http2cipher_TLS_DH_DSS_WITH_AES_128_GCM_SHA256, http2cipher_TLS_DH_DSS_WITH_AES_256_GCM_SHA384, http2cipher_TLS_DH_anon_WITH_AES_128_GCM_SHA256, http2cipher_TLS_DH_anon_WITH_AES_256_GCM_SHA384, http2cipher_TLS_PSK_WITH_AES_128_GCM_SHA256, http2cipher_TLS_PSK_WITH_AES_256_GCM_SHA384, http2cipher_TLS_RSA_PSK_WITH_AES_128_GCM_SHA256, http2cipher_TLS_RSA_PSK_WITH_AES_256_GCM_SHA384, http2cipher_TLS_PSK_WITH_AES_128_CBC_SHA256, http2cipher_TLS_PSK_WITH_AES_256_CBC_SHA384, http2cipher_TLS_PSK_WITH_NULL_SHA256, http2cipher_TLS_PSK_WITH_NULL_SHA384, http2cipher_TLS_DHE_PSK_WITH_AES_128_CBC_SHA256, http2cipher_TLS_DHE_PSK_WITH_AES_256_CBC_SHA384, http2cipher_TLS_DHE_PSK_WITH_NULL_SHA256, http2cipher_TLS_DHE_PSK_WITH_NULL_SHA384, http2cipher_TLS_RSA_PSK_WITH_AES_128_CBC_SHA256, http2cipher_TLS_RSA_PSK_WITH_AES_256_CBC_SHA384, http2cipher_TLS_RSA_PSK_WITH_NULL_SHA256, http2cipher_TLS_RSA_PSK_WITH_NULL_SHA384, http2cipher_TLS_RSA_WITH_CAMELLIA_128_CBC_SHA256, http2cipher_TLS_DH_DSS_WITH_CAMELLIA_128_CBC_SHA256, http2cipher_TLS_DH_RSA_WITH_CAMELLIA_128_CBC_SHA256, http2cipher_TLS_DHE_DSS_WITH_CAMELLIA_128_CBC_SHA256, http2cipher_TLS_DHE_RSA_WITH_CAMELLIA_128_CBC_SHA256, http2cipher_TLS_DH_anon_WITH_CAMELLIA_128_CBC_SHA256, http2cipher_TLS_RSA_WITH_CAMELLIA_256_CBC_SHA256, http2cipher_TLS_DH_DSS_WITH_CAMELLIA_256_CBC_SHA256, http2cipher_TLS_DH_RSA_WITH_CAMELLIA_256_CBC_SHA256, http2cipher_TLS_DHE_DSS_WITH_CAMELLIA_256_CBC_SHA256, http2cipher_TLS_DHE_RSA_WITH_CAMELLIA_256_CBC_SHA256, http2cipher_TLS_DH_anon_WITH_CAMELLIA_256_CBC_SHA256, http2cipher_TLS_EMPTY_RENEGOTIATION_INFO_SCSV, http2cipher_TLS_ECDH_ECDSA_WITH_NULL_SHA, http2cipher_TLS_ECDH_ECDSA_WITH_RC4_128_SHA, http2cipher_TLS_ECDH_ECDSA_WITH_3DES_EDE_CBC_SHA, http2cipher_TLS_ECDH_ECDSA_WITH_AES_128_CBC_SHA, http2cipher_TLS_ECDH_ECDSA_WITH_AES_256_CBC_SHA, http2cipher_TLS_ECDHE_ECDSA_WITH_NULL_SHA, http2cipher_TLS_ECDHE_ECDSA_WITH_RC4_128_SHA, http2cipher_TLS_ECDHE_ECDSA_WITH_3DES_EDE_CBC_SHA, http2cipher_TLS_ECDHE_ECDSA_WITH_AES_128_CBC_SHA, http2cipher_TLS_ECDHE_ECDSA_WITH_AES_256_CBC_SHA, http2cipher_TLS_ECDH_RSA_WITH_NULL_SHA, http2cipher_TLS_ECDH_RSA_WITH_RC4_128_SHA, http2cipher_TLS_ECDH_RSA_WITH_3DES_EDE_CBC_SHA, http2cipher_TLS_ECDH_RSA_WITH_AES_128_CBC_SHA, http2cipher_TLS_ECDH_RSA_WITH_AES_256_CBC_SHA, http2cipher_TLS_ECDHE_RSA_WITH_NULL_SHA, http2cipher_TLS_ECDHE_RSA_WITH_RC4_128_SHA, http2cipher_TLS_ECDHE_RSA_WITH_3DES_EDE_CBC_SHA, http2cipher_TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA, http2cipher_TLS_ECDHE_RSA_WITH_AES_256_CBC_SHA, http2cipher_TLS_ECDH_anon_WITH_NULL_SHA, http2cipher_TLS_ECDH_anon_WITH_RC4_128_SHA, http2cipher_TLS_ECDH_anon_WITH_3DES_EDE_CBC_SHA, http2cipher_TLS_ECDH_anon_WITH_AES_128_CBC_SHA, http2cipher_TLS_ECDH_anon_WITH_AES_256_CBC_SHA, http2cipher_TLS_SRP_SHA_WITH_3DES_EDE_CBC_SHA, http2cipher_TLS_SRP_SHA_RSA_WITH_3DES_EDE_CBC_SHA, http2cipher_TLS_SRP_SHA_DSS_WITH_3DES_EDE_CBC_SHA, http2cipher_TLS_SRP_SHA_WITH_AES_128_CBC_SHA, http2cipher_TLS_SRP_SHA_RSA_WITH_AES_128_CBC_SHA, http2cipher_TLS_SRP_SHA_DSS_WITH_AES_128_CBC_SHA, http2cipher_TLS_SRP_SHA_WITH_AES_256_CBC_SHA, http2cipher_TLS_SRP_SHA_RSA_WITH_AES_256_CBC_SHA, http2cipher_TLS_SRP_SHA_DSS_WITH_AES_256_CBC_SHA, http2cipher_TLS_ECDHE_ECDSA_WITH_AES_128_CBC_SHA256, http2cipher_TLS_ECDHE_ECDSA_WITH_AES_256_CBC_SHA384, http2cipher_TLS_ECDH_ECDSA_WITH_AES_128_CBC_SHA256, http2cipher_TLS_ECDH_ECDSA_WITH_AES_256_CBC_SHA384, http2cipher_TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA256, http2cipher_TLS_ECDHE_RSA_WITH_AES_256_CBC_SHA384, http2cipher_TLS_ECDH_RSA_WITH_AES_128_CBC_SHA256, http2cipher_TLS_ECDH_RSA_WITH_AES_256_CBC_SHA384, http2cipher_TLS_ECDH_ECDSA_WITH_AES_128_GCM_SHA256, http2cipher_TLS_ECDH_ECDSA_WITH_AES_256_GCM_SHA384, http2cipher_TLS_ECDH_RSA_WITH_AES_128_GCM_SHA256, http2cipher_TLS_ECDH_RSA_WITH_AES_256_GCM_SHA384, http2cipher_TLS_ECDHE_PSK_WITH_RC4_128_SHA, http2cipher_TLS_ECDHE_PSK_WITH_3DES_EDE_CBC_SHA, http2cipher_TLS_ECDHE_PSK_WITH_AES_128_CBC_SHA, http2cipher_TLS_ECDHE_PSK_WITH_AES_256_CBC_SHA, http2cipher_TLS_ECDHE_PSK_WITH_AES_128_CBC_SHA256, http2cipher_TLS_ECDHE_PSK_WITH_AES_256_CBC_SHA384, http2cipher_TLS_ECDHE_PSK_WITH_NULL_SHA, http2cipher_TLS_ECDHE_PSK_WITH_NULL_SHA256, http2cipher_TLS_ECDHE_PSK_WITH_NULL_SHA384, http2cipher_TLS_RSA_WITH_ARIA_128_CBC_SHA256, http2cipher_TLS_RSA_WITH_ARIA_256_CBC_SHA384, http2cipher_TLS_DH_DSS_WITH_ARIA_128_CBC_SHA256, http2cipher_TLS_DH_DSS_WITH_ARIA_256_CBC_SHA384, http2cipher_TLS_DH_RSA_WITH_ARIA_128_CBC_SHA256, http2cipher_TLS_DH_RSA_WITH_ARIA_256_CBC_SHA384, http2cipher_TLS_DHE_DSS_WITH_ARIA_128_CBC_SHA256, http2cipher_TLS_DHE_DSS_WITH_ARIA_256_CBC_SHA384, http2cipher_TLS_DHE_RSA_WITH_ARIA_128_CBC_SHA256, http2cipher_TLS_DHE_RSA_WITH_ARIA_256_CBC_SHA384, http2cipher_TLS_DH_anon_WITH_ARIA_128_CBC_SHA256, http2cipher_TLS_DH_anon_WITH_ARIA_256_CBC_SHA384, http2cipher_TLS_ECDHE_ECDSA_WITH_ARIA_128_CBC_SHA256, http2cipher_TLS_ECDHE_ECDSA_WITH_ARIA_256_CBC_SHA384, http2cipher_TLS_ECDH_ECDSA_WITH_ARIA_128_CBC_SHA256, http2cipher_TLS_ECDH_ECDSA_WITH_ARIA_256_CBC_SHA384, http2cipher_TLS_ECDHE_RSA_WITH_ARIA_128_CBC_SHA256, http2cipher_TLS_ECDHE_RSA_WITH_ARIA_256_CBC_SHA384, http2cipher_TLS_ECDH_RSA_WITH_ARIA_128_CBC_SHA256, http2cipher_TLS_ECDH_RSA_WITH_ARIA_256_CBC_SHA384, http2cipher_TLS_RSA_WITH_ARIA_128_GCM_SHA256, http2cipher_TLS_RSA_WITH_ARIA_256_GCM_SHA384, http2cipher_TLS_DH_RSA_WITH_ARIA_128_GCM_SHA256, http2cipher_TLS_DH_RSA_WITH_ARIA_256_GCM_SHA384, http2cipher_TLS_DH_DSS_WITH_ARIA_128_GCM_SHA256, http2cipher_TLS_DH_DSS_WITH_ARIA_256_GCM_SHA384, http2cipher_TLS_DH_anon_WITH_ARIA_128_GCM_SHA256, http2cipher_TLS_DH_anon_WITH_ARIA_256_GCM_SHA384, http2cipher_TLS_ECDH_ECDSA_WITH_ARIA_128_GCM_SHA256, http2cipher_TLS_ECDH_ECDSA_WITH_ARIA_256_GCM_SHA384, http2cipher_TLS_ECDH_RSA_WITH_ARIA_128_GCM_SHA256, http2cipher_TLS_ECDH_RSA_WITH_ARIA_256_GCM_SHA384, http2cipher_TLS_PSK_WITH_ARIA_128_CBC_SHA256, http2cipher_TLS_PSK_WITH_ARIA_256_CBC_SHA384, http2cipher_TLS_DHE_PSK_WITH_ARIA_128_CBC_SHA256, http2cipher_TLS_DHE_PSK_WITH_ARIA_256_CBC_SHA384, http2cipher_TLS_RSA_PSK_WITH_ARIA_128_CBC_SHA256, http2cipher_TLS_RSA_PSK_WITH_ARIA_256_CBC_SHA384, http2cipher_TLS_PSK_WITH_ARIA_128_GCM_SHA256, http2cipher_TLS_PSK_WITH_ARIA_256_GCM_SHA384, http2cipher_TLS_RSA_PSK_WITH_ARIA_128_GCM_SHA256, http2cipher_TLS_RSA_PSK_WITH_ARIA_256_GCM_SHA384, http2cipher_TLS_ECDHE_PSK_WITH_ARIA_128_CBC_SHA256, http2cipher_TLS_ECDHE_PSK_WITH_ARIA_256_CBC_SHA384, http2cipher_TLS_ECDHE_ECDSA_WITH_CAMELLIA_128_CBC_SHA256, http2cipher_TLS_ECDHE_ECDSA_WITH_CAMELLIA_256_CBC_SHA384, http2cipher_TLS_ECDH_ECDSA_WITH_CAMELLIA_128_CBC_SHA256, http2cipher_TLS_ECDH_ECDSA_WITH_CAMELLIA_256_CBC_SHA384, http2cipher_TLS_ECDHE_RSA_WITH_CAMELLIA_128_CBC_SHA256, http2cipher_TLS_ECDHE_RSA_WITH_CAMELLIA_256_CBC_SHA384, http2cipher_TLS_ECDH_RSA_WITH_CAMELLIA_128_CBC_SHA256, http2cipher_TLS_ECDH_RSA_WITH_CAMELLIA_256_CBC_SHA384, http2cipher_TLS_RSA_WITH_CAMELLIA_128_GCM_SHA256, http2cipher_TLS_RSA_WITH_CAMELLIA_256_GCM_SHA384, http2cipher_TLS_DH_RSA_WITH_CAMELLIA_128_GCM_SHA256, http2cipher_TLS_DH_RSA_WITH_CAMELLIA_256_GCM_SHA384, http2cipher_TLS_DH_DSS_WITH_CAMELLIA_128_GCM_SHA256, http2cipher_TLS_DH_DSS_WITH_CAMELLIA_256_GCM_SHA384, http2cipher_TLS_DH_anon_WITH_CAMELLIA_128_GCM_SHA256, http2cipher_TLS_DH_anon_WITH_CAMELLIA_256_GCM_SHA384, http2cipher_TLS_ECDH_ECDSA_WITH_CAMELLIA_128_GCM_SHA256, http2cipher_TLS_ECDH_ECDSA_WITH_CAMELLIA_256_GCM_SHA384, http2cipher_TLS_ECDH_RSA_WITH_CAMELLIA_128_GCM_SHA256, http2cipher_TLS_ECDH_RSA_WITH_CAMELLIA_256_GCM_SHA384, http2cipher_TLS_PSK_WITH_CAMELLIA_128_GCM_SHA256, http2cipher_TLS_PSK_WITH_CAMELLIA_256_GCM_SHA384, http2cipher_TLS_RSA_PSK_WITH_CAMELLIA_128_GCM_SHA256, http2cipher_TLS_RSA_PSK_WITH_CAMELLIA_256_GCM_SHA384, http2cipher_TLS_PSK_WITH_CAMELLIA_128_CBC_SHA256, http2cipher_TLS_PSK_WITH_CAMELLIA_256_CBC_SHA384, http2cipher_TLS_DHE_PSK_WITH_CAMELLIA_128_CBC_SHA256, http2cipher_TLS_DHE_PSK_WITH_CAMELLIA_256_CBC_SHA384, http2cipher_TLS_RSA_PSK_WITH_CAMELLIA_128_CBC_SHA256, http2cipher_TLS_RSA_PSK_WITH_CAMELLIA_256_CBC_SHA384, http2cipher_TLS_ECDHE_PSK_WITH_CAMELLIA_128_CBC_SHA256, http2cipher_TLS_ECDHE_PSK_WITH_CAMELLIA_256_CBC_SHA384, http2cipher_TLS_RSA_WITH_AES_128_CCM, http2cipher_TLS_RSA_WITH_AES_256_CCM, http2cipher_TLS_RSA_WITH_AES_128_CCM_8, http2cipher_TLS_RSA_WITH_AES_256_CCM_8, http2cipher_TLS_PSK_WITH_AES_128_CCM, http2cipher_TLS_PSK_WITH_AES_256_CCM, http2cipher_TLS_PSK_WITH_AES_128_CCM_8, http2cipher_TLS_PSK_WITH_AES_256_CCM_8:
		return true
	default:
		return false
	}
	panic("moxie: unreachable")
}

type http2ClientConnPool interface {
	GetClientConn(req *Request, addr []byte) (*http2ClientConn, error)
	MarkDead(*http2ClientConn)
}

type http2clientConnPoolIdleCloser interface {
	http2ClientConnPool
	closeIdleConnections()
}

type http2clientConnPool struct {
	t            *http2Transport
	conns        map[string][]*http2ClientConn
	dialing      map[string]*http2dialCall
	keys         map[*http2ClientConn][][]byte
	addConnCalls map[string]*http2addConnCall
}

func (p *http2clientConnPool) GetClientConn(req *Request, addr []byte) (rhttp2ClientConn *http2ClientConn, rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2clientConnPool).GetClientConn called on nil"))
	}
	return p.getClientConn(req, addr, http2dialOnMiss)
}

var http2dialOnMiss = true

var http2noDialOnMiss = false

func (p *http2clientConnPool) getClientConn(req *Request, addr []byte, dialOnMiss bool) (rhttp2ClientConn *http2ClientConn, rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2clientConnPool).getClientConn called on nil"))
	}

	if http2isConnectionCloseRequest(req) && dialOnMiss {

		http2traceGetConn(req, addr)
		var singleUse = true
		_ = singleUse
		cc, err := p.t.dialClientConn(req.Context(), addr, singleUse)
		_ = cc
		_ = err
		if err != nil {
			return nil, err
		}
		return cc, nil
	}
	for {
		for _, pcc := range p.conns[string(addr)] {
			_ = pcc
			if pcc.ReserveNewRequest() {

				if !pcc.getConnCalled {
					http2traceGetConn(req, addr)
				}
				pcc.getConnCalled = false
				return pcc, nil
			}
		}
		if !dialOnMiss {
			return nil, http2ErrNoCachedConn()
		}
		http2traceGetConn(req, addr)
		call := p.getStartDialLocked(req.Context(), addr)
		_ = call
		<-call.done
		if http2shouldRetryDial(call, req) {
			continue
		}
		cc, err := call.res, call.err
		_ = cc
		_ = err
		if err != nil {
			return nil, err
		}
		if cc.ReserveNewRequest() {
			return cc, nil
		}
	}
	panic("moxie: unreachable")
}

type http2dialCall struct {
	p    *http2clientConnPool
	ctx  context.Context
	done chan struct {
	}
	res *http2ClientConn
	err error
}

func (p *http2clientConnPool) getStartDialLocked(ctx context.Context, addr []byte) (rhttp2dialCall *http2dialCall) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2clientConnPool).getStartDialLocked called on nil"))
	}
	if inflight, ok := p.dialing[string(addr)]; ok {

		return inflight
	}
	call := &http2dialCall{p: p, done: make(chan struct {
	}, 1), ctx: ctx}
	_ = call
	if p.dialing == nil {
		p.dialing = map[string]*http2dialCall{}
	}
	p.dialing[string(addr)] = call
	call.dial(call.ctx, addr)
	return call
}

func (c *http2dialCall) dial(ctx context.Context, addr []byte) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2dialCall).dial called on nil"))
	}
	var singleUse = false
	_ = singleUse
	c.res, c.err = c.p.t.dialClientConn(ctx, addr, singleUse)
	delete(c.p.dialing, string(addr))
	if c.err == nil {
		c.p.addConnLocked(addr, c.res)
	}
	close(c.done)
}

func (p *http2clientConnPool) addConnIfNeeded(key []byte, t *http2Transport, c net.Conn) (used bool, err error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2clientConnPool).addConnIfNeeded called on nil"))
	}
	for _, cc := range p.conns[string(key)] {
		_ = cc
		if cc.CanTakeNewRequest() {
			return false, nil
		}
	}
	call, dup := p.addConnCalls[string(key)]
	_ = call
	_ = dup
	if !dup {
		if p.addConnCalls == nil {
			p.addConnCalls = map[string]*http2addConnCall{}
		}
		call = &http2addConnCall{p: p, done: make(chan struct {
		}, 1)}
		p.addConnCalls[string(key)] = call
		call.run(t, key, c)
	}
	<-call.done
	if call.err != nil {
		return false, call.err
	}
	return !dup, nil
}

type http2addConnCall struct {
	p    *http2clientConnPool
	done chan struct {
	}
	err error
}

func (c *http2addConnCall) run(t *http2Transport, key []byte, nc net.Conn) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2addConnCall).run called on nil"))
	}
	cc, err := t.NewClientConn(nc)
	_ = cc
	_ = err
	p := c.p
	_ = p
	if err != nil {
		c.err = err
	} else {
		cc.getConnCalled = true
		p.addConnLocked(key, cc)
	}
	delete(p.addConnCalls, string(key))
	close(c.done)
}

func (p *http2clientConnPool) addConnLocked(key []byte, cc *http2ClientConn) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2clientConnPool).addConnLocked called on nil"))
	}
	for _, v := range p.conns[string(key)] {
		_ = v
		if v == cc {
			return
		}
	}
	if p.conns == nil {
		p.conns = map[string][]*http2ClientConn{}
	}
	if p.keys == nil {
		p.keys = map[*http2ClientConn][][]byte{}
	}
	p.conns[string(key)] = moxierun.Push(p.conns[string(key)], cc)
	p.keys[cc] = moxierun.Push(p.keys[cc], []byte(key))
}

func (p *http2clientConnPool) MarkDead(cc *http2ClientConn) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2clientConnPool).MarkDead called on nil"))
	}

	var vv []*http2ClientConn
	_ = vv
	var ok bool
	_ = ok
	var newList []*http2ClientConn
	_ = newList
	for _, key := range p.keys[cc] {
		_ = key
		vv, ok = p.conns[string(key)]
		if !ok {
			continue
		}
		newList = http2filterOutClientConn(vv, cc)
		if int32(len(newList)) > 0 {
			p.conns[string(key)] = newList
		} else {
			delete(p.conns, string(key))
		}
	}
	delete(p.keys, cc)
}

func (p *http2clientConnPool) closeIdleConnections() {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2clientConnPool).closeIdleConnections called on nil"))
	}
	for _, __moxie_key := range moxierun.SortedKeys(p.conns) {
		_ = __moxie_key
		vv := p.conns[__moxie_key]
		_ = vv
		for _, cc := range vv {
			_ = cc
			cc.closeIfIdle()
		}
	}

}

func http2filterOutClientConn(in []*http2ClientConn, exclude *http2ClientConn) (rhttp2ClientConn []*http2ClientConn) {
	out := moxierun.Resize(in, 0)
	_ = out
	for _, v := range in {
		_ = v
		if v != exclude {
			out = moxierun.Push(out, v)
		}
	}

	if int32(len(in)) != int32(len(out)) {
		in[int32(len(in))-1] = nil
	}
	return out
}

type http2noDialClientConnPool struct {
	*http2clientConnPool
}

func (p *http2noDialClientConnPool) GetClientConn(req *Request, addr []byte) (rhttp2ClientConn *http2ClientConn, rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2noDialClientConnPool).GetClientConn called on nil"))
	}
	return p.getClientConn(req, addr, http2noDialOnMiss)
}

func http2shouldRetryDial(call *http2dialCall, req *Request) (rok bool) {
	if call.err == nil {

		return false
	}
	if call.ctx == req.Context() {

		return false
	}
	if !errors.Is(call.err, context.Canceled) && !errors.Is(call.err, context.DeadlineExceeded()) {

		return false
	}

	return call.ctx.Err() != nil
}

type http2http2Config struct {
	MaxConcurrentStreams         uint32
	MaxDecoderHeaderTableSize    uint32
	MaxEncoderHeaderTableSize    uint32
	MaxReadFrameSize             uint32
	MaxUploadBufferPerConnection int32
	MaxUploadBufferPerStream     int32
	SendPingTimeout              time.Duration
	PingTimeout                  time.Duration
	WriteByteTimeout             time.Duration
	PermitProhibitedCipherSuites bool
	CountError                   func(errType []byte)
}

func http2configFromServer(h1 *Server, h2 *http2Server) (rhttp2http2Config http2http2Config) {
	conf := http2http2Config{MaxConcurrentStreams: h2.MaxConcurrentStreams, MaxEncoderHeaderTableSize: h2.MaxEncoderHeaderTableSize, MaxDecoderHeaderTableSize: h2.MaxDecoderHeaderTableSize, MaxReadFrameSize: h2.MaxReadFrameSize, MaxUploadBufferPerConnection: h2.MaxUploadBufferPerConnection, MaxUploadBufferPerStream: h2.MaxUploadBufferPerStream, SendPingTimeout: h2.ReadIdleTimeout, PingTimeout: h2.PingTimeout, WriteByteTimeout: h2.WriteByteTimeout, PermitProhibitedCipherSuites: h2.PermitProhibitedCipherSuites, CountError: h2.CountError}
	_ = conf
	http2fillNetHTTPServerConfig(&conf, h1)
	http2setConfigDefaults(&conf, true)
	return conf
}

func http2configFromTransport(h2 *http2Transport) (rhttp2http2Config http2http2Config) {
	conf := http2http2Config{MaxEncoderHeaderTableSize: h2.MaxEncoderHeaderTableSize, MaxDecoderHeaderTableSize: h2.MaxDecoderHeaderTableSize, MaxReadFrameSize: h2.MaxReadFrameSize, SendPingTimeout: h2.ReadIdleTimeout, PingTimeout: h2.PingTimeout, WriteByteTimeout: h2.WriteByteTimeout}
	_ = conf

	if conf.MaxReadFrameSize < http2minMaxFrameSize {
		conf.MaxReadFrameSize = http2minMaxFrameSize
	} else if conf.MaxReadFrameSize > http2maxFrameSize {
		conf.MaxReadFrameSize = http2maxFrameSize
	}
	if h2.t1 != nil {
		http2fillNetHTTPTransportConfig(&conf, h2.t1)
	}
	http2setConfigDefaults(&conf, false)
	return conf
}

func http2setDefault[T ~int32 | ~uint32 | ~int64](v *T, minval T, maxval T, defval T) {
	if *v < minval || *v > maxval {
		*v = defval
	}
}

func http2setConfigDefaults(conf *http2http2Config, server bool) {
	http2setDefault(&conf.MaxConcurrentStreams, 1, math.MaxUint32, uint32(http2defaultMaxStreams))
	http2setDefault(&conf.MaxEncoderHeaderTableSize, 1, math.MaxUint32, http2initialHeaderTableSize)
	http2setDefault(&conf.MaxDecoderHeaderTableSize, 1, math.MaxUint32, http2initialHeaderTableSize)
	if server {
		http2setDefault(&conf.MaxUploadBufferPerConnection, http2initialWindowSize, math.MaxInt32, 1<<20)
	} else {
		http2setDefault(&conf.MaxUploadBufferPerConnection, http2initialWindowSize, math.MaxInt32, http2transportDefaultConnFlow)
	}
	if server {
		http2setDefault(&conf.MaxUploadBufferPerStream, 1, math.MaxInt32, 1<<20)
	} else {
		http2setDefault(&conf.MaxUploadBufferPerStream, 1, math.MaxInt32, http2transportDefaultStreamFlow)
	}
	http2setDefault(&conf.MaxReadFrameSize, http2minMaxFrameSize, http2maxFrameSize, http2defaultMaxReadFrameSize)
	http2setDefault(&conf.PingTimeout, 1, time.Duration(math.MaxInt64), 15*time.Second)
}

func http2adjustHTTP1MaxHeaderSize(n int64) (rn int64) {

	var perFieldOverhead int64 = 32
	_ = perFieldOverhead
	var typicalHeaders int64 = 10
	_ = typicalHeaders
	return n + typicalHeaders*perFieldOverhead
}

func http2fillNetHTTPServerConfig(conf *http2http2Config, srv *Server) {
	http2fillNetHTTPConfig(conf, srv.HTTP2)
}

func http2fillNetHTTPTransportConfig(conf *http2http2Config, tr *Transport) {
	http2fillNetHTTPConfig(conf, tr.HTTP2)
}

func http2fillNetHTTPConfig(conf *http2http2Config, h2 *HTTP2Config) {
	if h2 == nil {
		return
	}
	if h2.MaxConcurrentStreams != 0 {
		conf.MaxConcurrentStreams = uint32(h2.MaxConcurrentStreams)
	}
	if h2.MaxEncoderHeaderTableSize != 0 {
		conf.MaxEncoderHeaderTableSize = uint32(h2.MaxEncoderHeaderTableSize)
	}
	if h2.MaxDecoderHeaderTableSize != 0 {
		conf.MaxDecoderHeaderTableSize = uint32(h2.MaxDecoderHeaderTableSize)
	}
	if h2.MaxConcurrentStreams != 0 {
		conf.MaxConcurrentStreams = uint32(h2.MaxConcurrentStreams)
	}
	if h2.MaxReadFrameSize != 0 {
		conf.MaxReadFrameSize = uint32(h2.MaxReadFrameSize)
	}
	if h2.MaxReceiveBufferPerConnection != 0 {
		conf.MaxUploadBufferPerConnection = int32(h2.MaxReceiveBufferPerConnection)
	}
	if h2.MaxReceiveBufferPerStream != 0 {
		conf.MaxUploadBufferPerStream = int32(h2.MaxReceiveBufferPerStream)
	}
	if h2.SendPingTimeout != 0 {
		conf.SendPingTimeout = h2.SendPingTimeout
	}
	if h2.PingTimeout != 0 {
		conf.PingTimeout = h2.PingTimeout
	}
	if h2.WriteByteTimeout != 0 {
		conf.WriteByteTimeout = h2.WriteByteTimeout
	}
	if h2.PermitProhibitedCipherSuites {
		conf.PermitProhibitedCipherSuites = true
	}
	if h2.CountError != nil {
		conf.CountError = h2.CountError
	}
}

func http2getDataBufferChunk(size int64) (rb []byte) {
	switch {
	case size <= 1<<10:
		return make([]byte, 1<<10)
	case size <= 2<<10:
		return make([]byte, 2<<10)
	case size <= 4<<10:
		return make([]byte, 4<<10)
	case size <= 8<<10:
		return make([]byte, 8<<10)
	default:
		return make([]byte, 16<<10)
	}
	panic("moxie: unreachable")
}

func http2putDataBufferChunk(p []byte) {
}

type http2dataBuffer struct {
	chunks   [][]byte
	r        int32
	w        int32
	size     int32
	expected int64
}

var http2errReadEmpty error

func (b *http2dataBuffer) Read(p []byte) (rn int32, rerr error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2dataBuffer).Read called on nil"))
	}
	if b.size == 0 {
		return 0, http2errReadEmpty
	}
	var ntotal int32
	_ = ntotal
	var readFrom []byte
	_ = readFrom
	var n int32
	_ = n
	var end int32
	_ = end
	for int32(len(p)) > 0 && b.size > 0 {
		readFrom = b.bytesFromFirstChunk()
		n = int32(copy(p, readFrom))
		p = moxierun.Reslice(p, int32(n), int32(len(p)))
		ntotal += n
		b.r += n
		b.size -= n

		if b.r == int32(len(b.chunks[0])) {
			http2putDataBufferChunk(b.chunks[0])
			end = int32(len(b.chunks)) - 1

			for k := int32(0); k < end; k++ {
				b.chunks[k] = b.chunks[k+1]
			}
			b.chunks[end] = nil
			b.chunks = moxierun.Resize(b.chunks, end)
			b.r = 0
		}
	}
	return ntotal, nil
}

func (b *http2dataBuffer) bytesFromFirstChunk() (rb []byte) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2dataBuffer).bytesFromFirstChunk called on nil"))
	}
	if int32(len(b.chunks)) == 1 {
		return []byte(moxierun.Reslice(b.chunks[0], int32(b.r), int32(b.w)))
	}
	return []byte(moxierun.Reslice(b.chunks[0], int32(b.r), int32(len(b.chunks[0]))))
}

func (b *http2dataBuffer) Len() (rn int32) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2dataBuffer).Len called on nil"))
	}
	return b.size
}

func (b *http2dataBuffer) Write(p []byte) (rn int32, rerr error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2dataBuffer).Write called on nil"))
	}
	var ntotal int32 = int32(len(p))
	_ = ntotal
	var want int64
	_ = want
	var chunk []byte
	_ = chunk
	var n int32
	_ = n
	for int32(len(p)) > 0 {

		want = int64(int32(len(p)))
		if b.expected > want {
			want = b.expected
		}
		chunk = b.lastChunkOrAlloc(want)
		n = mxutil.CopyAt(chunk, b.w, p)
		p = moxierun.Reslice(p, int32(n), int32(len(p)))
		b.w += n
		b.size += n
		b.expected -= int64(n)
	}
	return ntotal, nil
}

func (b *http2dataBuffer) lastChunkOrAlloc(want int64) (rb []byte) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2dataBuffer).lastChunkOrAlloc called on nil"))
	}
	if int32(len(b.chunks)) != 0 {
		last := b.chunks[int32(len(b.chunks))-1]
		_ = last
		if b.w < int32(len(last)) {
			return []byte(last)
		}
	}
	chunk := http2getDataBufferChunk(want)
	_ = chunk
	b.chunks = moxierun.Push(b.chunks, chunk)
	b.w = 0
	return []byte(chunk)
}

type http2ErrCode uint32

var http2ErrCodeNo http2ErrCode = 0x0

var http2ErrCodeProtocol http2ErrCode = 0x1

var http2ErrCodeInternal http2ErrCode = 0x2

var http2ErrCodeFlowControl http2ErrCode = 0x3

var http2ErrCodeSettingsTimeout http2ErrCode = 0x4

var http2ErrCodeStreamClosed http2ErrCode = 0x5

var http2ErrCodeFrameSize http2ErrCode = 0x6

var http2ErrCodeRefusedStream http2ErrCode = 0x7

var http2ErrCodeCancel http2ErrCode = 0x8

var http2ErrCodeCompression http2ErrCode = 0x9

var http2ErrCodeConnect http2ErrCode = 0xa

var http2ErrCodeEnhanceYourCalm http2ErrCode = 0xb

var http2ErrCodeInadequateSecurity http2ErrCode = 0xc

var http2ErrCodeHTTP11Required http2ErrCode = 0xd

func _http2errCodeName() (rm map[http2ErrCode][]byte) {
	return map[http2ErrCode][]byte{0x0: moxierun.Lit("NO_ERROR"), 0x1: moxierun.Lit("PROTOCOL_ERROR"), 0x2: moxierun.Lit("INTERNAL_ERROR"), 0x3: moxierun.Lit("FLOW_CONTROL_ERROR"), 0x4: moxierun.Lit("SETTINGS_TIMEOUT"), 0x5: moxierun.Lit("STREAM_CLOSED"), 0x6: moxierun.Lit("FRAME_SIZE_ERROR"), 0x7: moxierun.Lit("REFUSED_STREAM"), 0x8: moxierun.Lit("CANCEL"), 0x9: moxierun.Lit("COMPRESSION_ERROR"), 0xa: moxierun.Lit("CONNECT_ERROR"), 0xb: moxierun.Lit("ENHANCE_YOUR_CALM"), 0xc: moxierun.Lit("INADEQUATE_SECURITY"), 0xd: moxierun.Lit("HTTP_1_1_REQUIRED")}
}

func (e http2ErrCode) String() (rs string) {
	http2errCodeName := _http2errCodeName()
	_ = http2errCodeName
	if s, ok := http2errCodeName[e]; ok {
		return string(s)
	}
	return string(fmt.Sprintf(moxierun.Lit("unknown error code 0x%x"), uint32(e)))
}

func (e http2ErrCode) stringToken() (rs []byte) {
	http2errCodeName := _http2errCodeName()
	_ = http2errCodeName
	if s, ok := http2errCodeName[e]; ok {
		return []byte(s)
	}
	return []byte(fmt.Sprintf(moxierun.Lit("ERR_UNKNOWN_%d"), uint32(e)))
}

type http2ConnectionError http2ErrCode

func (e http2ConnectionError) Error() (rs string) {
	return string(fmt.Sprintf(moxierun.Lit("connection error: %s"), http2ErrCode(e)))
}

func (e http2ConnectionError) String() (rs string) { return string(e.Error()) }

type http2StreamError struct {
	StreamID uint32
	Code     http2ErrCode
	Cause    error
}

var http2errFromPeer error

func http2streamError(id uint32, code http2ErrCode) (rhttp2StreamError http2StreamError) {
	return http2StreamError{StreamID: id, Code: code}
}

func (e http2StreamError) Error() (rs string) {
	if e.Cause != nil {
		return string(fmt.Sprintf(moxierun.Lit("stream error: stream ID %d; %v; %v"), e.StreamID, e.Code, e.Cause))
	}
	return string(fmt.Sprintf(moxierun.Lit("stream error: stream ID %d; %v"), e.StreamID, e.Code))
}

func (e http2StreamError) String() (rs string) { return string(e.Error()) }

type http2goAwayFlowError struct {
}

func (x http2goAwayFlowError) Error() (rs string) {
	return string(moxierun.Lit("connection exceeded flow control window size"))
}

func (x http2goAwayFlowError) String() (rs string) {
	return string(func() string {
		__moxie_recv := http2goAwayFlowError{}
		_ = __moxie_recv
		return __moxie_recv.Error()
	}())
}

type http2connError struct {
	Code   http2ErrCode
	Reason []byte
}

func (e http2connError) Error() (rs string) {
	return string(fmt.Sprintf(moxierun.Lit("http2: connection error: %v: %v"), e.Code, e.Reason))
}

func (e http2connError) String() (rs string) { return string(e.Error()) }

type http2pseudoHeaderError []byte

func (e http2pseudoHeaderError) Error() (rs string) {
	return string(fmt.Sprintf(moxierun.Lit("invalid pseudo-header %q"), e))
}

func (e http2pseudoHeaderError) String() (rs string) { return string(e.Error()) }

type http2duplicatePseudoHeaderError []byte

func (e http2duplicatePseudoHeaderError) Error() (rs string) {
	return string(fmt.Sprintf(moxierun.Lit("duplicate pseudo-header %q"), e))
}

func (e http2duplicatePseudoHeaderError) String() (rs string) {
	return string(e.Error())
}

type http2headerFieldNameError []byte

func (e http2headerFieldNameError) Error() (rs string) {
	return string(fmt.Sprintf(moxierun.Lit("invalid header field name %q"), e))
}

func (e http2headerFieldNameError) String() (rs string) { return string(e.Error()) }

type http2headerFieldValueError []byte

func (e http2headerFieldValueError) Error() (rs string) {
	return string(fmt.Sprintf(moxierun.Lit("invalid header field value for %q"), e))
}

func (e http2headerFieldValueError) String() (rs string) { return string(e.Error()) }

var http2inflowMinRefresh int32 = 4 << 10

type http2inflow struct {
	avail  int32
	unsent int32
}

func (f *http2inflow) init(n int32) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2inflow).init called on nil"))
	}
	f.avail = n
}

func (f *http2inflow) add(n int32) (connAdd int32) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2inflow).add called on nil"))
	}
	if n < 0 {
		moxierun.Fatal(moxierun.Lit("negative update"))
	}
	unsent := int64(f.unsent) + int64(n)
	_ = unsent

	var maxWindow int64 = 1<<31 - 1
	_ = maxWindow
	if unsent+int64(f.avail) > maxWindow {
		moxierun.Fatal(moxierun.Lit("flow control update exceeds maximum window size"))
	}
	f.unsent = int32(unsent)
	if f.unsent < http2inflowMinRefresh && f.unsent < f.avail {

		return 0
	}
	f.avail += f.unsent
	f.unsent = 0
	return int32(unsent)
}

func (f *http2inflow) take(n uint32) (rok bool) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2inflow).take called on nil"))
	}
	if n > uint32(f.avail) {
		return false
	}
	f.avail -= int32(n)
	return true
}

func http2takeInflows(f1 *http2inflow, f2 *http2inflow, n uint32) (rok bool) {
	if n > uint32(f1.avail) || n > uint32(f2.avail) {
		return false
	}
	f1.avail -= int32(n)
	f2.avail -= int32(n)
	return true
}

type http2outflow struct {
	n    int32
	conn *http2outflow
}

func (f *http2outflow) setConnFlow(cf *http2outflow) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2outflow).setConnFlow called on nil"))
	}
	f.conn = cf
}

func (f *http2outflow) available() (rn int32) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2outflow).available called on nil"))
	}
	n := f.n
	_ = n
	if f.conn != nil && f.conn.n < n {
		n = f.conn.n
	}
	return n
}

func (f *http2outflow) take(n int32) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2outflow).take called on nil"))
	}
	if n > f.available() {
		moxierun.Fatal(moxierun.Lit("internal error: took too much"))
	}
	f.n -= n
	if f.conn != nil {
		f.conn.n -= n
	}
}

func (f *http2outflow) add(n int32) (rok bool) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2outflow).add called on nil"))
	}
	sum := f.n + n
	_ = sum
	if (sum > n) == (f.n > 0) {
		f.n = sum
		return true
	}
	return false
}

var http2frameHeaderLen int32 = 9

type http2FrameType uint8

var http2FrameData http2FrameType = 0x0

var http2FrameHeaders http2FrameType = 0x1

var http2FramePriority http2FrameType = 0x2

var http2FrameRSTStream http2FrameType = 0x3

var http2FrameSettings http2FrameType = 0x4

var http2FramePushPromise http2FrameType = 0x5

var http2FramePing http2FrameType = 0x6

var http2FrameGoAway http2FrameType = 0x7

var http2FrameWindowUpdate http2FrameType = 0x8

var http2FrameContinuation http2FrameType = 0x9

func (t http2FrameType) String() (rs string) {
	http2frameNames := _http2frameNames()
	_ = http2frameNames
	if int32(t) < int32(len(http2frameNames)) {
		return string(http2frameNames[t])
	}
	return string(fmt.Sprintf(moxierun.Lit("UNKNOWN_FRAME_TYPE_%d"), t))
}

type http2Flags uint8

func (f http2Flags) Has(v http2Flags) (rok bool) { return (f & v) == v }

var http2FlagDataEndStream http2Flags = 0x1

var http2FlagDataPadded http2Flags = 0x8

var http2FlagHeadersEndStream http2Flags = 0x1

var http2FlagHeadersEndHeaders http2Flags = 0x4

var http2FlagHeadersPadded http2Flags = 0x8

var http2FlagHeadersPriority http2Flags = 0x20

var http2FlagSettingsAck http2Flags = 0x1

var http2FlagPingAck http2Flags = 0x1

var http2FlagContinuationEndHeaders http2Flags = 0x4

var http2FlagPushPromiseEndHeaders http2Flags = 0x4

var http2FlagPushPromisePadded http2Flags = 0x8

func _http2flagName() (rm map[http2FrameType]map[http2Flags][]byte) {
	return map[http2FrameType]map[http2Flags][]byte{0x0: {0x1: moxierun.Lit("END_STREAM"), 0x8: moxierun.Lit("PADDED")}, 0x1: {0x1: moxierun.Lit("END_STREAM"), 0x4: moxierun.Lit("END_HEADERS"), 0x8: moxierun.Lit("PADDED"), 0x20: moxierun.Lit("PRIORITY")}, 0x4: {0x1: moxierun.Lit("ACK")}, 0x6: {0x1: moxierun.Lit("ACK")}, 0x9: {0x4: moxierun.Lit("END_HEADERS")}, 0x5: {0x4: moxierun.Lit("END_HEADERS"), 0x8: moxierun.Lit("PADDED")}}
}

type http2frameParser func(fc *http2frameCache, fh http2FrameHeader, countError func([]byte), payload []byte) (http2Frame, error)

func http2typeFrameParser(t http2FrameType) (rhttp2frameParser http2frameParser) {
	http2frameParsers := _http2frameParsers()
	_ = http2frameParsers
	if int32(t) < int32(len(http2frameParsers)) {
		return http2frameParsers[t]
	}
	return http2parseUnknownFrame
}

type http2FrameHeader struct {
	valid    bool
	Type     http2FrameType
	Flags    http2Flags
	Length   uint32
	StreamID uint32
}

func (h *http2FrameHeader) Header() (rhttp2FrameHeader http2FrameHeader) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2FrameHeader).Header called on nil"))
	}
	return *h
}

func (h http2FrameHeader) String() (rs string) {
	var buf bytes.Buffer
	_ = buf
	buf.WriteString(moxierun.Lit("[FrameHeader "))
	h.writeDebug(&buf)
	buf.WriteByte(']')
	return string(buf.String())
}

func (h *http2FrameHeader) writeDebug(buf *bytes.Buffer) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2FrameHeader).writeDebug called on nil"))
	}
	buf.WriteString([]byte(h.Type.String()))
	if h.Flags != 0 {
		buf.WriteString(moxierun.Lit(" flags="))
		http2flagName := _http2flagName()
		_ = http2flagName
		var set int32 = 0
		_ = set
		for i := uint8(0); i < 8; i++ {
			if h.Flags&(1<<i) == 0 {
				continue
			}
			set++
			if set > 1 {
				buf.WriteByte('|')
			}
			name := []byte(http2flagName[h.Type][http2Flags(1<<i)])
			_ = name
			if int32(len(name)) != 0 {
				buf.WriteString([]byte(name))
			} else {
				fmt.Fprintf(buf, moxierun.Lit("0x%x"), 1<<i)
			}
		}
	}
	if h.StreamID != 0 {
		fmt.Fprintf(buf, moxierun.Lit(" stream=%d"), h.StreamID)
	}
	fmt.Fprintf(buf, moxierun.Lit(" len=%d"), h.Length)
}

func (h *http2FrameHeader) checkValid() {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2FrameHeader).checkValid called on nil"))
	}
	if !h.valid {
		moxierun.Fatal(moxierun.Lit("Frame accessor called on non-owned Frame"))
	}
}

func (h *http2FrameHeader) invalidate() {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2FrameHeader).invalidate called on nil"))
	}
	h.valid = false
}

func http2invalidHTTP1LookingFrameHeader() (rhttp2FrameHeader http2FrameHeader) {
	fh, _ := http2readFrameHeader(make([]byte, http2frameHeaderLen), bytes.NewReader(moxierun.Lit("HTTP/1.1 ")))
	_ = fh
	return fh
}

func http2ReadFrameHeader(r io.Reader) (rhttp2FrameHeader http2FrameHeader, rerr error) {
	buf := make([]byte, http2frameHeaderLen)
	_ = buf
	return http2readFrameHeader(buf, r)
}

func http2readFrameHeader(buf []byte, r io.Reader) (rhttp2FrameHeader http2FrameHeader, rerr error) {
	_, err := io.ReadFullIntoN(r, buf, 0, http2frameHeaderLen)
	_ = err
	if err != nil {
		return http2FrameHeader{}, err
	}
	return http2FrameHeader{Length: (uint32(buf[0])<<16 | uint32(buf[1])<<8 | uint32(buf[2])), Type: http2FrameType(buf[3]), Flags: http2Flags(buf[4]), StreamID: func() uint32 {
		__moxie_recv := binary.BigEndian()
		_ = __moxie_recv
		return __moxie_recv.Uint32(moxierun.Reslice(buf, int32(5), int32(len(buf))))
	}() & (1<<31 - 1), valid: true}, nil
}

type http2Frame interface {
	Header() http2FrameHeader
	invalidate()
}

type http2Framer struct {
	r                  io.Reader
	lastFrame          http2Frame
	errDetail          error
	countError         func(errToken []byte)
	lastHeaderStream   uint32
	maxReadSize        uint32
	headerBuf          []byte
	readBuf            []byte
	maxWriteSize       uint32
	w                  io.Writer
	wbuf               []byte
	AllowIllegalWrites bool
	AllowIllegalReads  bool
	ReadMetaHeaders    *hpack.Decoder
	MaxHeaderListSize  uint32
	logReads           bool
	logWrites          bool
	debugFramer        *http2Framer
	debugFramerBuf     *bytes.Buffer
	debugReadLoggerf   func([]byte, ...fmt.Stringer)
	debugWriteLoggerf  func([]byte, ...fmt.Stringer)
	frameCache         *http2frameCache
}

func (fr *http2Framer) maxHeaderListSize() (rn uint32) {
	if fr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Framer).maxHeaderListSize called on nil"))
	}
	if fr.MaxHeaderListSize == 0 {
		return 16 << 20
	}
	return fr.MaxHeaderListSize
}

func (f *http2Framer) startWrite(ftype http2FrameType, flags http2Flags, streamID uint32) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Framer).startWrite called on nil"))
	}

	f.wbuf = moxierun.Push(moxierun.Resize(f.wbuf, 0), 0, 0, 0, byte(ftype), byte(flags), byte(streamID>>24), byte(streamID>>16), byte(streamID>>8), byte(streamID))

}

func (f *http2Framer) endWrite() (rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Framer).endWrite called on nil"))
	}
	var length int32 = int32(len(f.wbuf)) - http2frameHeaderLen
	_ = length
	if length >= (1 << 24) {
		return http2ErrFrameTooLarge
	}
	_ = moxierun.Push(moxierun.Resize(f.wbuf, 0), byte(length>>16), byte(length>>8), byte(length))
	if f.logWrites {
		f.logWrite()
	}
	n, err := f.w.Write(f.wbuf)
	_ = n
	_ = err
	if err == nil && n != int32(len(f.wbuf)) {
		err = io.ErrShortWrite
	}
	return err
}

func (f *http2Framer) logWrite() {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Framer).logWrite called on nil"))
	}
	if f.debugFramer == nil {
		f.debugFramerBuf = &bytes.Buffer{}
		f.debugFramer = http2NewFramer(nil, f.debugFramerBuf)
		f.debugFramer.logReads = false

		f.debugFramer.AllowIllegalReads = true
	}
	f.debugFramerBuf.Write(f.wbuf)
	fr, err := f.debugFramer.ReadFrame()
	_ = fr
	_ = err
	if err != nil {
		f.debugWriteLoggerf(moxierun.Lit("http2: Framer: failed to decode just-written frame"))
		return
	}
	f.debugWriteLoggerf(moxierun.Lit("http2: Framer: wrote %s"), moxierun.AsStringer(http2summarizeFrame(fr)))
}

func (f *http2Framer) writeByte(v byte) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Framer).writeByte called on nil"))
	}
	f.wbuf = moxierun.Push(f.wbuf, v)
}

func (f *http2Framer) writeBytes(v []byte) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Framer).writeBytes called on nil"))
	}
	f.wbuf = moxierun.Push(f.wbuf, v...)
}

func (f *http2Framer) writeUint16(v uint16) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Framer).writeUint16 called on nil"))
	}
	f.wbuf = moxierun.Push(f.wbuf, byte(v>>8), byte(v))
}

func (f *http2Framer) writeUint32(v uint32) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Framer).writeUint32 called on nil"))
	}
	f.wbuf = moxierun.Push(f.wbuf, byte(v>>24), byte(v>>16), byte(v>>8), byte(v))
}

var http2minMaxFrameSize uint32 = 1 << 14

var http2maxFrameSize uint32 = 1<<24 - 1

func (fr *http2Framer) SetReuseFrames() {
	if fr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Framer).SetReuseFrames called on nil"))
	}
	if fr.frameCache != nil {
		return
	}
	fr.frameCache = &http2frameCache{}
}

type http2frameCache struct {
	dataFrame http2DataFrame
}

func (fc *http2frameCache) getDataFrame() (rhttp2DataFrame *http2DataFrame) {
	if fc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2frameCache).getDataFrame called on nil"))
	}
	if fc == nil {
		return &http2DataFrame{}
	}
	return &fc.dataFrame
}

func http2NewFramer(w io.Writer, r io.Reader) (rhttp2Framer *http2Framer) {
	fr := &http2Framer{headerBuf: make([]byte, http2frameHeaderLen), w: w, r: r, countError: func([]byte) {
	}, logReads: http2logFrameReads, logWrites: http2logFrameWrites, debugReadLoggerf: log.Printf, debugWriteLoggerf: log.Printf}
	_ = fr
	fr.SetMaxReadFrameSize(http2maxFrameSize)
	return fr
}

func (fr *http2Framer) SetMaxReadFrameSize(v uint32) {
	if fr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Framer).SetMaxReadFrameSize called on nil"))
	}
	if v > http2maxFrameSize {
		v = http2maxFrameSize
	}
	fr.maxReadSize = v
}

func (fr *http2Framer) ErrorDetail() (rerr error) {
	if fr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Framer).ErrorDetail called on nil"))
	}
	return fr.errDetail
}

var http2ErrFrameTooLarge error

func http2terminalReadFrameError(err error) (rok bool) {
	if _, ok := moxierun.AssertOK[http2StreamError](err); ok {
		return false
	}
	return err != nil
}

func (fr *http2Framer) getReadBuf(size uint32) (rbuf []byte) {
	if fr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Framer).getReadBuf called on nil"))
	}
	if int32(cap(fr.readBuf)) >= int32(size) {
		return []byte(moxierun.Reslice(fr.readBuf, int32(0), int32(size)))
	}
	fr.readBuf = make([]byte, size)
	return []byte(fr.readBuf)
}

func (fr *http2Framer) ReadFrame() (rhttp2Frame http2Frame, rerr error) {
	if fr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Framer).ReadFrame called on nil"))
	}
	fr.errDetail = nil
	if fr.lastFrame != nil {
		fr.lastFrame.invalidate()
	}
	fh, err := http2readFrameHeader(fr.headerBuf, fr.r)
	_ = fh
	_ = err
	if err != nil {
		return nil, err
	}
	if fh.Length > fr.maxReadSize {
		if fh == http2invalidHTTP1LookingFrameHeader() {
			return nil, fmt.Errorf(moxierun.Lit("http2: failed reading the frame payload: %w, note that the frame header looked like an HTTP/1.1 header"), http2ErrFrameTooLarge)
		}
		return nil, http2ErrFrameTooLarge
	}
	payload := fr.getReadBuf(fh.Length)
	_ = payload
	if _, readErr := io.ReadFull(fr.r, payload); readErr != nil {
		if fh == http2invalidHTTP1LookingFrameHeader() {
			return nil, fmt.Errorf(moxierun.Lit("http2: failed reading the frame payload: %w, note that the frame header looked like an HTTP/1.1 header"), readErr)
		}
		return nil, readErr
	}
	f, err := http2typeFrameParser(fh.Type)(fr.frameCache, fh, fr.countError, payload)
	_ = f
	_ = err
	if err != nil {
		if ce, ok := moxierun.AssertOK[http2connError](err); ok {
			return nil, fr.connError(ce.Code, ce.Reason)
		}
		return nil, err
	}
	if orderErr := fr.checkFrameOrder(f); orderErr != nil {
		return nil, orderErr
	}
	if fr.logReads {
		fr.debugReadLoggerf(moxierun.Lit("http2: Framer: read %s"), moxierun.AsStringer(http2summarizeFrame(f)))
	}
	if fh.Type == http2FrameHeaders && fr.ReadMetaHeaders != nil {
		return fr.readMetaFrame(f.(*http2HeadersFrame))
	}
	return moxierun.Clone(f), nil
}

func (fr *http2Framer) connError(code http2ErrCode, reason []byte) (rerr error) {
	if fr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Framer).connError called on nil"))
	}
	fr.errDetail = errors.New([]byte(reason))
	return func() error {
		__moxie_iface := http2ConnectionError(code)
		return &__moxie_iface
	}()
}

func (fr *http2Framer) checkFrameOrder(f http2Frame) (rerr error) {
	if fr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Framer).checkFrameOrder called on nil"))
	}
	last := fr.lastFrame
	_ = last
	fr.lastFrame = f
	if fr.AllowIllegalReads {
		return nil
	}
	fh := f.Header()
	_ = fh
	if fr.lastHeaderStream != 0 {
		if fh.Type != http2FrameContinuation {
			return fr.connError(http2ErrCodeProtocol, fmt.Sprintf(moxierun.Lit("got %s for stream %d; expected CONTINUATION following %s for stream %d"), fh.Type, fh.StreamID, last.Header().Type, fr.lastHeaderStream))
		}
		if fh.StreamID != fr.lastHeaderStream {
			return fr.connError(http2ErrCodeProtocol, fmt.Sprintf(moxierun.Lit("got CONTINUATION for stream %d; expected stream %d"), fh.StreamID, fr.lastHeaderStream))
		}
	} else if fh.Type == http2FrameContinuation {
		return fr.connError(http2ErrCodeProtocol, fmt.Sprintf(moxierun.Lit("unexpected CONTINUATION for stream %d"), fh.StreamID))
	}
	switch fh.Type {
	case http2FrameHeaders, http2FrameContinuation:
		if fh.Flags.Has(http2FlagHeadersEndHeaders) {
			fr.lastHeaderStream = 0
		} else {
			fr.lastHeaderStream = fh.StreamID
		}
	}
	return nil
}

type http2DataFrame struct {
	http2FrameHeader
	data []byte
}

func (f *http2DataFrame) StreamEnded() (rok bool) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2DataFrame).StreamEnded called on nil"))
	}
	return f.http2FrameHeader.Flags.Has(http2FlagDataEndStream)
}

func (f *http2DataFrame) Data() (rb []byte) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2DataFrame).Data called on nil"))
	}
	f.checkValid()
	return []byte(f.data)
}

func http2parseDataFrame(fc *http2frameCache, fh http2FrameHeader, countError func([]byte), payload []byte) (rhttp2Frame http2Frame, rerr error) {
	if fh.StreamID == 0 {

		countError(moxierun.Lit("frame_data_stream_0"))
		return nil, func() error {
			__moxie_iface := http2connError{http2ErrCodeProtocol, moxierun.Lit("DATA frame with stream ID 0")}
			return &__moxie_iface
		}()
	}
	f := fc.getDataFrame()
	_ = f
	f.http2FrameHeader = fh
	var padSize byte
	_ = padSize
	if fh.Flags.Has(http2FlagDataPadded) {
		var err error
		_ = err
		payload, padSize, err = http2readByte(payload)
		if err != nil {
			countError(moxierun.Lit("frame_data_pad_byte_short"))
			return nil, err
		}
	}
	if int32(padSize) > int32(len(payload)) {

		countError(moxierun.Lit("frame_data_pad_too_big"))
		return nil, func() error {
			__moxie_iface := http2connError{http2ErrCodeProtocol, moxierun.Lit("pad size larger than data payload")}
			return &__moxie_iface
		}()
	}
	f.data = moxierun.Reslice(payload, int32(0), int32(int32(len(payload))-int32(padSize)))
	return f, nil
}

func http2validStreamIDOrZero(streamID uint32) (rok bool) {
	return streamID&(1<<31) == 0
}

func http2validStreamID(streamID uint32) (rok bool) {
	return streamID != 0 && streamID&(1<<31) == 0
}

func (f *http2Framer) WriteData(streamID uint32, endStream bool, data []byte) (rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Framer).WriteData called on nil"))
	}
	return f.WriteDataPadded(streamID, endStream, data, nil)
}

func (f *http2Framer) WriteDataPadded(streamID uint32, endStream bool, data []byte, pad []byte) (rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Framer).WriteDataPadded called on nil"))
	}
	if err := f.startWriteDataPadded(streamID, endStream, data, pad); err != nil {
		return err
	}
	return f.endWrite()
}

func (f *http2Framer) startWriteDataPadded(streamID uint32, endStream bool, data []byte, pad []byte) (rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Framer).startWriteDataPadded called on nil"))
	}
	if !http2validStreamID(streamID) && !f.AllowIllegalWrites {
		return http2errStreamID
	}
	if int32(len(pad)) > 0 {
		if int32(len(pad)) > 255 {
			return http2errPadLength
		}
		if !f.AllowIllegalWrites {
			for _, b := range pad {
				_ = b
				if b != 0 {

					return http2errPadBytes
				}
			}
		}
	}
	var flags http2Flags
	_ = flags
	if endStream {
		flags |= http2FlagDataEndStream
	}
	if !moxierun.BytesEqual(pad, nil) {
		flags |= http2FlagDataPadded
	}
	f.startWrite(http2FrameData, flags, streamID)
	if !moxierun.BytesEqual(pad, nil) {
		f.wbuf = moxierun.Push(f.wbuf, byte(int32(len(pad))))
	}
	f.wbuf = moxierun.Push(f.wbuf, data...)
	f.wbuf = moxierun.Push(f.wbuf, pad...)
	return nil
}

type http2SettingsFrame struct {
	http2FrameHeader
	p []byte
}

func http2parseSettingsFrame(_ *http2frameCache, fh http2FrameHeader, countError func([]byte), p []byte) (rhttp2Frame http2Frame, rerr error) {
	if fh.Flags.Has(http2FlagSettingsAck) && fh.Length > 0 {

		countError(moxierun.Lit("frame_settings_ack_with_length"))
		return nil, func() error {
			__moxie_iface := http2ConnectionError(http2ErrCodeFrameSize)
			return &__moxie_iface
		}()
	}
	if fh.StreamID != 0 {

		countError(moxierun.Lit("frame_settings_has_stream"))
		return nil, func() error {
			__moxie_iface := http2ConnectionError(http2ErrCodeProtocol)
			return &__moxie_iface
		}()
	}
	if int32(len(p))%6 != 0 {
		countError(moxierun.Lit("frame_settings_mod_6"))

		return nil, func() error {
			__moxie_iface := http2ConnectionError(http2ErrCodeFrameSize)
			return &__moxie_iface
		}()
	}
	f := &http2SettingsFrame{http2FrameHeader: fh, p: p}
	_ = f
	if v, ok := f.Value(http2SettingInitialWindowSize); ok && v > (1<<31)-1 {
		countError(moxierun.Lit("frame_settings_window_size_too_big"))

		return nil, func() error {
			__moxie_iface := http2ConnectionError(http2ErrCodeFlowControl)
			return &__moxie_iface
		}()
	}
	return f, nil
}

func (f *http2SettingsFrame) IsAck() (rok bool) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2SettingsFrame).IsAck called on nil"))
	}
	return f.http2FrameHeader.Flags.Has(http2FlagSettingsAck)
}

func (f *http2SettingsFrame) Value(id http2SettingID) (v uint32, ok bool) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2SettingsFrame).Value called on nil"))
	}
	f.checkValid()
	for i := int32(0); i < f.NumSettings(); i++ {
		if s := f.Setting(i); s.ID == id {
			return s.Val, true
		}
	}
	return 0, false
}

func (f *http2SettingsFrame) Setting(i int32) (rhttp2Setting http2Setting) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2SettingsFrame).Setting called on nil"))
	}
	buf := f.p
	_ = buf
	return http2Setting{ID: http2SettingID(func() uint16 {
		__moxie_recv := binary.BigEndian()
		_ = __moxie_recv
		return __moxie_recv.Uint16(moxierun.Reslice(buf, int32(i*6), int32(i*6+2)))
	}()), Val: func() uint32 {
		__moxie_recv := binary.BigEndian()
		_ = __moxie_recv
		return __moxie_recv.Uint32(moxierun.Reslice(buf, int32(i*6+2), int32(i*6+6)))
	}()}
}

func (f *http2SettingsFrame) NumSettings() (rn int32) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2SettingsFrame).NumSettings called on nil"))
	}
	return int32(len(f.p)) / 6
}

func (f *http2SettingsFrame) HasDuplicates() (rok bool) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2SettingsFrame).HasDuplicates called on nil"))
	}
	num := f.NumSettings()
	_ = num
	if num == 0 {
		return false
	}

	if num < 10 {
		for i := int32(0); i < num; i++ {
			idi := f.Setting(i).ID
			_ = idi
			for j := int32(i + 1); j < num; j++ {
				idj := f.Setting(j).ID
				_ = idj
				if idi == idj {
					return true
				}
			}
		}
		return false
	}
	seen := map[http2SettingID]bool{}
	_ = seen
	for i := int32(0); i < num; i++ {
		id := f.Setting(i).ID
		_ = id
		if seen[id] {
			return true
		}
		seen[id] = true
	}
	return false
}

type settingSink interface {
	processSetting(s http2Setting) (err error)
}

func (f *http2SettingsFrame) ForeachSetting(sink settingSink) (rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2SettingsFrame).ForeachSetting called on nil"))
	}
	f.checkValid()
	for i := int32(0); i < f.NumSettings(); i++ {
		if err := sink.processSetting(f.Setting(i)); err != nil {
			return err
		}
	}
	return nil
}

func (f *http2Framer) WriteSettings(settings ...http2Setting) (rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Framer).WriteSettings called on nil"))
	}
	f.startWrite(http2FrameSettings, 0, 0)
	for _, s := range settings {
		_ = s
		f.writeUint16(uint16(s.ID))
		f.writeUint32(s.Val)
	}
	return f.endWrite()
}

func (f *http2Framer) WriteSettingsAck() (rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Framer).WriteSettingsAck called on nil"))
	}
	f.startWrite(http2FrameSettings, http2FlagSettingsAck, 0)
	return f.endWrite()
}

var pingDataLen int32 = 8

type http2PingFrame struct {
	http2FrameHeader
	Data []byte
}

func newPingFrame(fh http2FrameHeader) (f *http2PingFrame) {
	return &http2PingFrame{http2FrameHeader: fh, Data: make([]byte, pingDataLen)}
}

func (f *http2PingFrame) IsAck() (rok bool) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2PingFrame).IsAck called on nil"))
	}
	return f.Flags.Has(http2FlagPingAck)
}

func http2parsePingFrame(_ *http2frameCache, fh http2FrameHeader, countError func([]byte), payload []byte) (rhttp2Frame http2Frame, rerr error) {
	if int32(len(payload)) != 8 {
		countError(moxierun.Lit("frame_ping_length"))
		return nil, func() error {
			__moxie_iface := http2ConnectionError(http2ErrCodeFrameSize)
			return &__moxie_iface
		}()
	}
	if fh.StreamID != 0 {
		countError(moxierun.Lit("frame_ping_has_stream"))
		return nil, func() error {
			__moxie_iface := http2ConnectionError(http2ErrCodeProtocol)
			return &__moxie_iface
		}()
	}
	f := newPingFrame(fh)
	_ = f
	copy(f.Data, payload)
	return f, nil
}

func (f *http2Framer) WritePing(ack bool, data []byte) (rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Framer).WritePing called on nil"))
	}
	var flags http2Flags
	_ = flags
	if ack {
		flags = http2FlagPingAck
	}
	f.startWrite(http2FramePing, flags, 0)
	f.writeBytes(data)
	return f.endWrite()
}

type http2GoAwayFrame struct {
	http2FrameHeader
	LastStreamID uint32
	ErrCode      http2ErrCode
	debugData    []byte
}

func (f *http2GoAwayFrame) DebugData() (rb []byte) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2GoAwayFrame).DebugData called on nil"))
	}
	f.checkValid()
	return []byte(f.debugData)
}

func http2parseGoAwayFrame(_ *http2frameCache, fh http2FrameHeader, countError func([]byte), p []byte) (rhttp2Frame http2Frame, rerr error) {
	if fh.StreamID != 0 {
		countError(moxierun.Lit("frame_goaway_has_stream"))
		return nil, func() error {
			__moxie_iface := http2ConnectionError(http2ErrCodeProtocol)
			return &__moxie_iface
		}()
	}
	if int32(len(p)) < 8 {
		countError(moxierun.Lit("frame_goaway_short"))
		return nil, func() error {
			__moxie_iface := http2ConnectionError(http2ErrCodeFrameSize)
			return &__moxie_iface
		}()
	}
	return &http2GoAwayFrame{http2FrameHeader: fh, LastStreamID: func() uint32 {
		__moxie_recv := binary.BigEndian()
		_ = __moxie_recv
		return __moxie_recv.Uint32(moxierun.Reslice(p, int32(0), int32(4)))
	}() & (1<<31 - 1), ErrCode: http2ErrCode(func() uint32 {
		__moxie_recv := binary.BigEndian()
		_ = __moxie_recv
		return __moxie_recv.Uint32(moxierun.Reslice(p, int32(4), int32(8)))
	}()), debugData: moxierun.Reslice(p, int32(8), int32(len(p)))}, nil
}

func (f *http2Framer) WriteGoAway(maxStreamID uint32, code http2ErrCode, debugData []byte) (rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Framer).WriteGoAway called on nil"))
	}
	f.startWrite(http2FrameGoAway, 0, 0)
	f.writeUint32(maxStreamID & (1<<31 - 1))
	f.writeUint32(uint32(code))
	f.writeBytes(debugData)
	return f.endWrite()
}

type http2UnknownFrame struct {
	http2FrameHeader
	p []byte
}

func (f *http2UnknownFrame) Payload() (rb []byte) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2UnknownFrame).Payload called on nil"))
	}
	f.checkValid()
	return []byte(f.p)
}

func http2parseUnknownFrame(_ *http2frameCache, fh http2FrameHeader, countError func([]byte), p []byte) (rhttp2Frame http2Frame, rerr error) {
	return &http2UnknownFrame{fh, p}, nil
}

type http2WindowUpdateFrame struct {
	http2FrameHeader
	Increment uint32
}

func http2parseWindowUpdateFrame(_ *http2frameCache, fh http2FrameHeader, countError func([]byte), p []byte) (rhttp2Frame http2Frame, rerr error) {
	if int32(len(p)) != 4 {
		countError(moxierun.Lit("frame_windowupdate_bad_len"))
		return nil, func() error {
			__moxie_iface := http2ConnectionError(http2ErrCodeFrameSize)
			return &__moxie_iface
		}()
	}
	inc := func() uint32 {
		__moxie_recv := binary.BigEndian()
		_ = __moxie_recv
		return __moxie_recv.Uint32(moxierun.Reslice(p, int32(0), int32(4)))
	}() & 0x7fffffff
	_ = inc
	if inc == 0 {

		if fh.StreamID == 0 {
			countError(moxierun.Lit("frame_windowupdate_zero_inc_conn"))
			return nil, func() error {
				__moxie_iface := http2ConnectionError(http2ErrCodeProtocol)
				return &__moxie_iface
			}()
		}
		countError(moxierun.Lit("frame_windowupdate_zero_inc_stream"))
		return nil, func() error {
			__moxie_iface := http2streamError(fh.StreamID, http2ErrCodeProtocol)
			return &__moxie_iface
		}()
	}
	return &http2WindowUpdateFrame{http2FrameHeader: fh, Increment: inc}, nil
}

func (f *http2Framer) WriteWindowUpdate(streamID uint32, incr uint32) (rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Framer).WriteWindowUpdate called on nil"))
	}

	if (incr < 1 || incr > 2147483647) && !f.AllowIllegalWrites {
		return errors.New(moxierun.Lit("illegal window increment value"))
	}
	f.startWrite(http2FrameWindowUpdate, 0, streamID)
	f.writeUint32(incr)
	return f.endWrite()
}

type http2HeadersFrame struct {
	http2FrameHeader
	Priority      http2PriorityParam
	headerFragBuf []byte
}

func (f *http2HeadersFrame) HeaderBlockFragment() (rb []byte) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2HeadersFrame).HeaderBlockFragment called on nil"))
	}
	f.checkValid()
	return []byte(f.headerFragBuf)
}

func (f *http2HeadersFrame) HeadersEnded() (rok bool) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2HeadersFrame).HeadersEnded called on nil"))
	}
	return f.http2FrameHeader.Flags.Has(http2FlagHeadersEndHeaders)
}

func (f *http2HeadersFrame) StreamEnded() (rok bool) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2HeadersFrame).StreamEnded called on nil"))
	}
	return f.http2FrameHeader.Flags.Has(http2FlagHeadersEndStream)
}

func (f *http2HeadersFrame) HasPriority() (rok bool) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2HeadersFrame).HasPriority called on nil"))
	}
	return f.http2FrameHeader.Flags.Has(http2FlagHeadersPriority)
}

func http2parseHeadersFrame(_ *http2frameCache, fh http2FrameHeader, countError func([]byte), p []byte) (_ http2Frame, err error) {
	hf := &http2HeadersFrame{http2FrameHeader: fh}
	_ = hf
	if fh.StreamID == 0 {

		countError(moxierun.Lit("frame_headers_zero_stream"))
		return nil, func() error {
			__moxie_iface := http2connError{http2ErrCodeProtocol, moxierun.Lit("HEADERS frame with stream ID 0")}
			return &__moxie_iface
		}()
	}
	var padLength uint8
	_ = padLength
	if fh.Flags.Has(http2FlagHeadersPadded) {
		if p, padLength, err = http2readByte(p); err != nil {
			countError(moxierun.Lit("frame_headers_pad_short"))
			return
		}
	}
	if fh.Flags.Has(http2FlagHeadersPriority) {
		var v uint32
		_ = v
		p, v, err = http2readUint32(p)
		if err != nil {
			countError(moxierun.Lit("frame_headers_prio_short"))
			return nil, err
		}
		hf.Priority.StreamDep = v & 0x7fffffff
		hf.Priority.Exclusive = (v != hf.Priority.StreamDep)
		p, hf.Priority.Weight, err = http2readByte(p)
		if err != nil {
			countError(moxierun.Lit("frame_headers_prio_weight_short"))
			return nil, err
		}
	}
	if int32(len(p))-int32(padLength) < 0 {
		countError(moxierun.Lit("frame_headers_pad_too_big"))
		return nil, func() error {
			__moxie_iface := http2streamError(fh.StreamID, http2ErrCodeProtocol)
			return &__moxie_iface
		}()
	}
	hf.headerFragBuf = moxierun.Reslice(p, int32(0), int32(int32(len(p))-int32(padLength)))
	return hf, nil
}

type http2HeadersFrameParam struct {
	StreamID      uint32
	BlockFragment []byte
	EndStream     bool
	EndHeaders    bool
	PadLength     uint8
	Priority      http2PriorityParam
}

func (f *http2Framer) WriteHeaders(p http2HeadersFrameParam) (rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Framer).WriteHeaders called on nil"))
	}
	if !http2validStreamID(p.StreamID) && !f.AllowIllegalWrites {
		return http2errStreamID
	}
	var flags http2Flags
	_ = flags
	if p.PadLength != 0 {
		flags |= http2FlagHeadersPadded
	}
	if p.EndStream {
		flags |= http2FlagHeadersEndStream
	}
	if p.EndHeaders {
		flags |= http2FlagHeadersEndHeaders
	}
	if !p.Priority.IsZero() {
		flags |= http2FlagHeadersPriority
	}
	f.startWrite(http2FrameHeaders, flags, p.StreamID)
	if p.PadLength != 0 {
		f.writeByte(p.PadLength)
	}
	if !p.Priority.IsZero() {
		v := p.Priority.StreamDep
		_ = v
		if !http2validStreamIDOrZero(v) && !f.AllowIllegalWrites {
			return http2errDepStreamID
		}
		if p.Priority.Exclusive {
			v |= 1 << 31
		}
		f.writeUint32(v)
		f.writeByte(p.Priority.Weight)
	}
	f.wbuf = moxierun.Push(f.wbuf, p.BlockFragment...)
	http2padZeros := _http2padZeros()
	_ = http2padZeros
	f.wbuf = moxierun.Push(f.wbuf, moxierun.Reslice(http2padZeros, int32(0), int32(p.PadLength))...)
	return f.endWrite()
}

type http2PriorityFrame struct {
	http2FrameHeader
	http2PriorityParam
}

type http2PriorityParam struct {
	StreamDep uint32
	Exclusive bool
	Weight    uint8
}

func (p *http2PriorityParam) IsZero() (rok bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2PriorityParam).IsZero called on nil"))
	}

	return *p == http2PriorityParam{}
}

func http2parsePriorityFrame(_ *http2frameCache, fh http2FrameHeader, countError func([]byte), payload []byte) (rhttp2Frame http2Frame, rerr error) {
	if fh.StreamID == 0 {
		countError(moxierun.Lit("frame_priority_zero_stream"))
		return nil, func() error {
			__moxie_iface := http2connError{http2ErrCodeProtocol, moxierun.Lit("PRIORITY frame with stream ID 0")}
			return &__moxie_iface
		}()
	}
	if int32(len(payload)) != 5 {
		countError(moxierun.Lit("frame_priority_bad_length"))
		return nil, func() error {
			__moxie_iface := http2connError{http2ErrCodeFrameSize, fmt.Sprintf(moxierun.Lit("PRIORITY frame payload size was %d; want 5"), int32(len(payload)))}
			return &__moxie_iface
		}()
	}
	v := func() uint32 {
		__moxie_recv := binary.BigEndian()
		_ = __moxie_recv
		return __moxie_recv.Uint32(moxierun.Reslice(payload, int32(0), int32(4)))
	}()
	_ = v
	streamID := v & 0x7fffffff
	_ = streamID
	return &http2PriorityFrame{http2FrameHeader: fh, http2PriorityParam: http2PriorityParam{Weight: payload[4], StreamDep: streamID, Exclusive: streamID != v}}, nil

}

func (f *http2Framer) WritePriority(streamID uint32, p http2PriorityParam) (rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Framer).WritePriority called on nil"))
	}
	if !http2validStreamID(streamID) && !f.AllowIllegalWrites {
		return http2errStreamID
	}
	if !http2validStreamIDOrZero(p.StreamDep) {
		return http2errDepStreamID
	}
	f.startWrite(http2FramePriority, 0, streamID)
	v := p.StreamDep
	_ = v
	if p.Exclusive {
		v |= 1 << 31
	}
	f.writeUint32(v)
	f.writeByte(p.Weight)
	return f.endWrite()
}

type http2RSTStreamFrame struct {
	http2FrameHeader
	ErrCode http2ErrCode
}

func http2parseRSTStreamFrame(_ *http2frameCache, fh http2FrameHeader, countError func([]byte), p []byte) (rhttp2Frame http2Frame, rerr error) {
	if int32(len(p)) != 4 {
		countError(moxierun.Lit("frame_rststream_bad_len"))
		return nil, func() error {
			__moxie_iface := http2ConnectionError(http2ErrCodeFrameSize)
			return &__moxie_iface
		}()
	}
	if fh.StreamID == 0 {
		countError(moxierun.Lit("frame_rststream_zero_stream"))
		return nil, func() error {
			__moxie_iface := http2ConnectionError(http2ErrCodeProtocol)
			return &__moxie_iface
		}()
	}
	return &http2RSTStreamFrame{fh, http2ErrCode(func() uint32 {
		__moxie_recv := binary.BigEndian()
		_ = __moxie_recv
		return __moxie_recv.Uint32(moxierun.Reslice(p, int32(0), int32(4)))
	}())}, nil
}

func (f *http2Framer) WriteRSTStream(streamID uint32, code http2ErrCode) (rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Framer).WriteRSTStream called on nil"))
	}
	if !http2validStreamID(streamID) && !f.AllowIllegalWrites {
		return http2errStreamID
	}
	f.startWrite(http2FrameRSTStream, 0, streamID)
	f.writeUint32(uint32(code))
	return f.endWrite()
}

type http2ContinuationFrame struct {
	http2FrameHeader
	headerFragBuf []byte
}

func http2parseContinuationFrame(_ *http2frameCache, fh http2FrameHeader, countError func([]byte), p []byte) (rhttp2Frame http2Frame, rerr error) {
	if fh.StreamID == 0 {
		countError(moxierun.Lit("frame_continuation_zero_stream"))
		return nil, func() error {
			__moxie_iface := http2connError{http2ErrCodeProtocol, moxierun.Lit("CONTINUATION frame with stream ID 0")}
			return &__moxie_iface
		}()
	}
	return &http2ContinuationFrame{fh, p}, nil
}

func (f *http2ContinuationFrame) HeaderBlockFragment() (rb []byte) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2ContinuationFrame).HeaderBlockFragment called on nil"))
	}
	f.checkValid()
	return []byte(f.headerFragBuf)
}

func (f *http2ContinuationFrame) HeadersEnded() (rok bool) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2ContinuationFrame).HeadersEnded called on nil"))
	}
	return f.http2FrameHeader.Flags.Has(http2FlagContinuationEndHeaders)
}

func (f *http2Framer) WriteContinuation(streamID uint32, endHeaders bool, headerBlockFragment []byte) (rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Framer).WriteContinuation called on nil"))
	}
	if !http2validStreamID(streamID) && !f.AllowIllegalWrites {
		return http2errStreamID
	}
	var flags http2Flags
	_ = flags
	if endHeaders {
		flags |= http2FlagContinuationEndHeaders
	}
	f.startWrite(http2FrameContinuation, flags, streamID)
	f.wbuf = moxierun.Push(f.wbuf, headerBlockFragment...)
	return f.endWrite()
}

type http2PushPromiseFrame struct {
	http2FrameHeader
	PromiseID     uint32
	headerFragBuf []byte
}

func (f *http2PushPromiseFrame) HeaderBlockFragment() (rb []byte) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2PushPromiseFrame).HeaderBlockFragment called on nil"))
	}
	f.checkValid()
	return []byte(f.headerFragBuf)
}

func (f *http2PushPromiseFrame) HeadersEnded() (rok bool) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2PushPromiseFrame).HeadersEnded called on nil"))
	}
	return f.http2FrameHeader.Flags.Has(http2FlagPushPromiseEndHeaders)
}

func http2parsePushPromise(_ *http2frameCache, fh http2FrameHeader, countError func([]byte), p []byte) (_ http2Frame, err error) {
	pp := &http2PushPromiseFrame{http2FrameHeader: fh}
	_ = pp
	if pp.StreamID == 0 {

		countError(moxierun.Lit("frame_pushpromise_zero_stream"))
		return nil, func() error {
			__moxie_iface := http2ConnectionError(http2ErrCodeProtocol)
			return &__moxie_iface
		}()
	}

	var padLength uint8
	_ = padLength
	if fh.Flags.Has(http2FlagPushPromisePadded) {
		if p, padLength, err = http2readByte(p); err != nil {
			countError(moxierun.Lit("frame_pushpromise_pad_short"))
			return
		}
	}
	p, pp.PromiseID, err = http2readUint32(p)
	if err != nil {
		countError(moxierun.Lit("frame_pushpromise_promiseid_short"))
		return
	}
	pp.PromiseID = pp.PromiseID & (1<<31 - 1)
	if int32(padLength) > int32(len(p)) {

		countError(moxierun.Lit("frame_pushpromise_pad_too_big"))
		return nil, func() error {
			__moxie_iface := http2ConnectionError(http2ErrCodeProtocol)
			return &__moxie_iface
		}()
	}
	pp.headerFragBuf = moxierun.Reslice(p, int32(0), int32(int32(len(p))-int32(padLength)))
	return pp, nil
}

type http2PushPromiseParam struct {
	StreamID      uint32
	PromiseID     uint32
	BlockFragment []byte
	EndHeaders    bool
	PadLength     uint8
}

func (f *http2Framer) WritePushPromise(p http2PushPromiseParam) (rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Framer).WritePushPromise called on nil"))
	}
	if !http2validStreamID(p.StreamID) && !f.AllowIllegalWrites {
		return http2errStreamID
	}
	var flags http2Flags
	_ = flags
	if p.PadLength != 0 {
		flags |= http2FlagPushPromisePadded
	}
	if p.EndHeaders {
		flags |= http2FlagPushPromiseEndHeaders
	}
	f.startWrite(http2FramePushPromise, flags, p.StreamID)
	if p.PadLength != 0 {
		f.writeByte(p.PadLength)
	}
	if !http2validStreamID(p.PromiseID) && !f.AllowIllegalWrites {
		return http2errStreamID
	}
	f.writeUint32(p.PromiseID)
	f.wbuf = moxierun.Push(f.wbuf, p.BlockFragment...)
	http2padZeros := _http2padZeros()
	_ = http2padZeros
	f.wbuf = moxierun.Push(f.wbuf, moxierun.Reslice(http2padZeros, int32(0), int32(p.PadLength))...)
	return f.endWrite()
}

func (f *http2Framer) WriteRawFrame(t http2FrameType, flags http2Flags, streamID uint32, payload []byte) (rerr error) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Framer).WriteRawFrame called on nil"))
	}
	f.startWrite(t, flags, streamID)
	f.writeBytes(payload)
	return f.endWrite()
}

func http2readByte(p []byte) (remain []byte, b byte, err error) {
	if int32(len(p)) == 0 {
		return nil, 0, io.ErrUnexpectedEOF
	}
	return []byte(moxierun.Reslice(p, int32(1), int32(len(p)))), p[0], nil
}

func http2readUint32(p []byte) (remain []byte, v uint32, err error) {
	if int32(len(p)) < 4 {
		return nil, 0, io.ErrUnexpectedEOF
	}
	return []byte(moxierun.Reslice(p, int32(4), int32(len(p)))), func() uint32 {
		__moxie_recv := binary.BigEndian()
		_ = __moxie_recv
		return __moxie_recv.Uint32(moxierun.Reslice(p, int32(0), int32(4)))
	}(), nil
}

type http2streamEnder interface {
	StreamEnded() bool
}

type http2headersEnder interface {
	HeadersEnded() bool
}

type http2headersOrContinuation interface {
	http2headersEnder
	HeaderBlockFragment() []byte
}

type http2MetaHeadersFrame struct {
	*http2HeadersFrame
	Fields    []hpack.HeaderField
	Truncated bool
}

func (mh *http2MetaHeadersFrame) PseudoValue(pseudo []byte) (rs []byte) {
	if mh == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2MetaHeadersFrame).PseudoValue called on nil"))
	}
	for _, hf := range mh.Fields {
		_ = hf
		if !hf.IsPseudo() {
			return moxierun.Lit("")
		}
		if moxierun.BytesEqual(moxierun.Reslice(hf.Name, int32(1), int32(len(hf.Name))), []byte(pseudo)) {
			return []byte(hf.Value)
		}
	}
	return moxierun.Lit("")
}

func (mh *http2MetaHeadersFrame) RegularFields() (rheaderField []hpack.HeaderField) {
	if mh == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2MetaHeadersFrame).RegularFields called on nil"))
	}
	for __moxie_i, hf := range mh.Fields {
		_ = __moxie_i
		_ = hf
		var i int32 = int32(__moxie_i)
		_ = i
		if !hf.IsPseudo() {
			return moxierun.Reslice(mh.Fields, int32(i), int32(len(mh.Fields)))
		}
	}
	return nil
}

func (mh *http2MetaHeadersFrame) PseudoFields() (rheaderField []hpack.HeaderField) {
	if mh == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2MetaHeadersFrame).PseudoFields called on nil"))
	}
	for __moxie_i, hf := range mh.Fields {
		_ = __moxie_i
		_ = hf
		var i int32 = int32(__moxie_i)
		_ = i
		if !hf.IsPseudo() {
			return moxierun.Reslice(mh.Fields, int32(0), int32(i))
		}
	}
	return mh.Fields
}

func (mh *http2MetaHeadersFrame) checkPseudos() (rerr error) {
	if mh == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2MetaHeadersFrame).checkPseudos called on nil"))
	}
	var isRequest, isResponse bool
	_ = isRequest
	_ = isResponse
	pf := mh.PseudoFields()
	_ = pf
	for __moxie_i, hf := range pf {
		_ = __moxie_i
		_ = hf
		var i int32 = int32(__moxie_i)
		_ = i
		switch {
		case moxierun.BytesEqual(hf.Name, moxierun.Lit(":method")), moxierun.BytesEqual(hf.Name, moxierun.Lit(":path")), moxierun.BytesEqual(hf.Name, moxierun.Lit(":scheme")), moxierun.BytesEqual(hf.Name, moxierun.Lit(":authority")), moxierun.BytesEqual(hf.Name, moxierun.Lit(":protocol")):
			isRequest = true
		case moxierun.BytesEqual(hf.Name, moxierun.Lit(":status")):
			isResponse = true
		default:
			return func() error {
				__moxie_iface := http2pseudoHeaderError(hf.Name)
				return &__moxie_iface
			}()
		}

		for _, hf2 := range moxierun.Reslice(pf, int32(0), int32(i)) {
			_ = hf2
			if moxierun.BytesEqual(hf.Name, hf2.Name) {
				return func() error {
					__moxie_iface := http2duplicatePseudoHeaderError(hf.Name)
					return &__moxie_iface
				}()
			}
		}
	}
	if isRequest && isResponse {
		return http2errMixPseudoHeaderTypes
	}
	return nil
}

func (fr *http2Framer) maxHeaderStringLen() (rn int32) {
	if fr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Framer).maxHeaderStringLen called on nil"))
	}
	v := int32(fr.maxHeaderListSize())
	_ = v
	if v < 0 {

		return 0
	}
	return v
}

type http2metaHeaderSink struct {
	fr                 *http2Framer
	hdec               *hpack.Decoder
	mh                 *http2MetaHeadersFrame
	remainSize         uint32
	trailersRemainSize uint32
	sawRegular         bool
	invalid            error
}

func (s *http2metaHeaderSink) EmitField(hf hpack.HeaderField) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2metaHeaderSink).EmitField called on nil"))
	}
	if http2VerboseLogs && s.fr.logReads {
		s.fr.debugReadLoggerf(moxierun.Lit("http2: decoded hpack field %+v"), hf)
	}
	if !httpguts.ValidHeaderFieldValue(hf.Value) {

		s.invalid = http2headerFieldValueError(hf.Name)
	}
	isPseudo := bytes.HasPrefix(hf.Name, moxierun.Lit(":"))
	_ = isPseudo
	if isPseudo {
		if s.sawRegular {
			s.invalid = http2errPseudoAfterRegular
		}
	} else {
		s.sawRegular = true
		if !http2validWireHeaderFieldName(hf.Name) {
			s.invalid = http2headerFieldNameError(hf.Name)
		}
	}
	if s.invalid != nil {
		s.hdec.SetEmitEnabled(false)
		return
	}
	var budget *uint32
	_ = budget
	size := uint32(0)
	_ = size
	if moxierun.BytesEqual(hf.Name, moxierun.Lit("trailer")) {

		fieldCount := bytes.Count(hf.Value, moxierun.Lit(",")) + 1
		_ = fieldCount
		size = uint32(int32(len(hf.Value))-fieldCount+1) + uint32(fieldCount)*32
		budget = &s.trailersRemainSize
	} else {
		size = hf.Size()
		budget = &s.remainSize
	}
	if size > *budget {
		s.hdec.SetEmitEnabled(false)
		s.mh.Truncated = true
		s.remainSize = 0
		s.trailersRemainSize = 0
		return
	}
	*budget -= size
	s.mh.Fields = moxierun.Push(s.mh.Fields, hf)
}

func (fr *http2Framer) readMetaFrame(hf *http2HeadersFrame) (rhttp2Frame http2Frame, rerr error) {
	if fr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Framer).readMetaFrame called on nil"))
	}
	if fr.AllowIllegalReads {
		return nil, errors.New(moxierun.Lit("illegal use of AllowIllegalReads with ReadMetaHeaders"))
	}
	mh := &http2MetaHeadersFrame{http2HeadersFrame: hf}
	_ = mh
	hdec := fr.ReadMetaHeaders
	_ = hdec
	hsink := &http2metaHeaderSink{fr: fr, hdec: hdec, mh: mh, remainSize: fr.maxHeaderListSize(), trailersRemainSize: fr.maxHeaderListSize()}
	_ = hsink
	hdec.SetEmitEnabled(true)
	hdec.SetMaxStringLength(fr.maxHeaderStringLen())
	hdec.SetEmitFunc(hsink)

	defer hdec.SetEmitFunc(func() hpack.FieldSink {
		__moxie_iface_tmp := hpack.DiscardFields{}
		return &__moxie_iface_tmp
	}())
	var hc http2headersOrContinuation = hf
	_ = hc
	var frag []byte
	_ = frag
	for {
		frag = hc.HeaderBlockFragment()

		if int64(int32(len(frag))) > int64(2*(hsink.remainSize+hsink.trailersRemainSize)) {
			if http2VerboseLogs {
				log.Printf(moxierun.Lit("http2: header list too large"))
			}

			return mh, func() error {
				__moxie_iface := http2ConnectionError(http2ErrCodeProtocol)
				return &__moxie_iface
			}()
		}

		if hsink.invalid != nil {
			if http2VerboseLogs {
				log.Printf(moxierun.Lit("http2: invalid header: %v"), moxierun.AsErrorStringer(hsink.invalid))
			}

			return mh, func() error {
				__moxie_iface := http2ConnectionError(http2ErrCodeProtocol)
				return &__moxie_iface
			}()
		}
		if _, err := hdec.Write(frag); err != nil {
			return mh, func() error {
				__moxie_iface := http2ConnectionError(http2ErrCodeCompression)
				return &__moxie_iface
			}()
		}
		if hc.HeadersEnded() {
			break
		}
		if f, err := fr.ReadFrame(); err != nil {
			return nil, err
		} else {
			hc = f.(*http2ContinuationFrame)
		}
	}
	mh.http2HeadersFrame.headerFragBuf = nil
	mh.http2HeadersFrame.invalidate()
	if err := hdec.Close(); err != nil {
		return mh, func() error {
			__moxie_iface := http2ConnectionError(http2ErrCodeCompression)
			return &__moxie_iface
		}()
	}
	if hsink.invalid != nil {
		fr.errDetail = hsink.invalid
		if http2VerboseLogs {
			log.Printf(moxierun.Lit("http2: invalid header: %v"), moxierun.AsErrorStringer(hsink.invalid))
		}
		return nil, func() error {
			__moxie_iface := http2StreamError{mh.StreamID, http2ErrCodeProtocol, hsink.invalid}
			return &__moxie_iface
		}()
	}
	if err := mh.checkPseudos(); err != nil {
		fr.errDetail = err
		if http2VerboseLogs {
			log.Printf(moxierun.Lit("http2: invalid pseudo headers: %v"), moxierun.AsErrorStringer(err))
		}
		return nil, func() error {
			__moxie_iface := http2StreamError{mh.StreamID, http2ErrCodeProtocol, err}
			return &__moxie_iface
		}()
	}
	return mh, nil
}

func http2summarizeFrame(f http2Frame) (rs []byte) {
	var buf bytes.Buffer
	_ = buf
	func() {
		__moxie_recv := f.Header()
		_ = __moxie_recv
		__moxie_recv.writeDebug(&buf)
	}()
	switch fr := f.(type) {
	case *http2SettingsFrame:
		var n int32 = 0
		dbg := &settingsDebugSink{buf: &buf}
		fr.ForeachSetting(dbg)
		n = dbg.n
		if n > 0 {
			buf.Truncate(buf.Len() - 1)
		}
	case *http2DataFrame:
		data := fr.Data()
		var maxLen int32 = 256
		if int32(len(data)) > maxLen {
			data = moxierun.Resize(data, maxLen)
		}
		fmt.Fprintf(&buf, moxierun.Lit(" data=%q"), data)
		if int32(len(fr.Data())) > maxLen {
			fmt.Fprintf(&buf, moxierun.Lit(" (%d bytes omitted)"), int32(len(fr.Data()))-maxLen)
		}
	case *http2WindowUpdateFrame:
		if fr.StreamID == 0 {
			buf.WriteString(moxierun.Lit(" (conn)"))
		}
		fmt.Fprintf(&buf, moxierun.Lit(" incr=%v"), fr.Increment)
	case *http2PingFrame:
		fmt.Fprintf(&buf, moxierun.Lit(" ping=%q"), fr.Data)
	case *http2GoAwayFrame:
		fmt.Fprintf(&buf, moxierun.Lit(" LastStreamID=%v ErrCode=%v Debug=%q"), fr.LastStreamID, fr.ErrCode, fr.debugData)
	case *http2RSTStreamFrame:
		fmt.Fprintf(&buf, moxierun.Lit(" ErrCode=%v"), fr.ErrCode)
	}
	return []byte(buf.String())
}

var http2DebugGoroutines = false

type http2goroutineLock uint64

func http2newGoroutineLock() (rhttp2goroutineLock http2goroutineLock) {
	if !http2DebugGoroutines {
		return 0
	}
	return http2goroutineLock(http2curGoroutineID())
}

func (g http2goroutineLock) check() {
	if !http2DebugGoroutines {
		return
	}
	if http2curGoroutineID() != uint64(g) {
		moxierun.Fatal(moxierun.Lit("running on the wrong goroutine"))
	}
}

func (g http2goroutineLock) checkNotOn() {
	if !http2DebugGoroutines {
		return
	}
	if http2curGoroutineID() == uint64(g) {
		moxierun.Fatal(moxierun.Lit("running on the wrong goroutine"))
	}
}

var http2goroutineSpace = moxierun.Lit("goroutine ")

func http2curGoroutineID() (rn uint64) {
	b := make([]byte, 64)
	_ = b
	b = moxierun.Resize(b, runtime.Stack(b, false))

	b = bytes.TrimPrefix(b, http2goroutineSpace)
	i := bytes.IndexByte(b, ' ')
	_ = i
	if i < 0 {
		moxierun.Fatal(fmt.Sprintf(moxierun.Lit("No space found in %q"), b))
	}
	b = moxierun.Resize(b, i)
	n, err := http2parseUintBytes(b, 10, 64)
	_ = n
	_ = err
	if err != nil {
		moxierun.Fatal(fmt.Sprintf(moxierun.Lit("Failed to parse goroutine ID out of %q: %v"), b, err))
	}
	return n
}

func http2parseUintBytes(s []byte, base int32, bitSize int32) (n uint64, err error) {
	var cutoff, maxVal uint64
	_ = cutoff
	_ = maxVal
	if bitSize == 0 {
		bitSize = int32(strconv.IntSize)
	}
	s0 := s
	_ = s0
	switch {
	case int32(len(s)) < 1:
		err = strconv.ErrSyntax
		goto Error
	case 2 <= base && base <= 36:

	case base == 0:

		switch {
		case s[0] == '0' && int32(len(s)) > 1 && (s[1] == 'x' || s[1] == 'X'):
			base = 16
			s = moxierun.Reslice(s, int32(2), int32(len(s)))
			if int32(len(s)) < 1 {
				err = strconv.ErrSyntax
				goto Error
			}
		case s[0] == '0':
			base = 8
		default:
			base = 10
		}
	default:
		err = errors.New(moxierun.Concat(moxierun.Lit("invalid base "), []byte(strconv.Itoa(base))))
		goto Error
	}
	n = 0
	cutoff = http2cutoff64(base)
	maxVal = 1<<uint32(bitSize) - 1
	for i := int32(0); i < int32(len(s)); i++ {
		var v byte
		_ = v
		d := s[i]
		_ = d
		switch {
		case '0' <= d && d <= '9':
			v = d - '0'
		case 'a' <= d && d <= 'z':
			v = d - 'a' + 10
		case 'A' <= d && d <= 'Z':
			v = d - 'A' + 10
		default:
			n = 0
			err = strconv.ErrSyntax
			goto Error
		}
		if int32(v) >= base {
			n = 0
			err = strconv.ErrSyntax
			goto Error
		}
		if n >= cutoff {

			n = 1<<64 - 1
			err = strconv.ErrRange
			goto Error
		}
		n *= uint64(base)
		n1 := n + uint64(v)
		_ = n1
		if n1 < n || n1 > maxVal {

			n = 1<<64 - 1
			err = strconv.ErrRange
			goto Error
		}
		n = n1
	}
	return n, nil
Error:
	return n, &strconv.NumError{Func: moxierun.Lit("ParseUint"), Num: s0, Err: err}
	panic("moxie: unreachable")
}

func http2cutoff64(base int32) (rn uint64) {
	if base < 2 {
		return 0
	}
	return (1<<64-1)/uint64(base) + 1
}

var http2VerboseLogs = false

var http2logFrameWrites = false

var http2logFrameReads = false

var http2inTests = false

var http2disableExtendedConnectProtocol = true

var http2ClientPreface = moxierun.Lit("PRI * HTTP/2.0\r\n\r\nSM\r\n\r\n")

var http2initialMaxFrameSize int32 = 16384

var http2NextProtoTLS = moxierun.Lit("h2")

var http2initialHeaderTableSize uint32 = 4096

var http2initialWindowSize int32 = 65535

var http2defaultMaxReadFrameSize uint32 = 1 << 20

type http2streamState int32

const (
	http2stateIdle             http2streamState = 0
	http2stateOpen                              = http2streamState(1)
	http2stateHalfClosedLocal                   = http2streamState(2)
	http2stateHalfClosedRemote                  = http2streamState(3)
	http2stateClosed                            = http2streamState(4)
)

func (st http2streamState) String() (rs string) {
	http2stateName := _http2stateName()
	_ = http2stateName
	return string(http2stateName[st])
}

type http2Setting struct {
	ID  http2SettingID
	Val uint32
}

func (s http2Setting) String() (rs string) {
	return string(fmt.Sprintf(moxierun.Lit("[%v = %d]"), s.ID, s.Val))
}

func (s *http2Setting) Valid() (rerr error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Setting).Valid called on nil"))
	}

	switch s.ID {
	case http2SettingEnablePush:
		if s.Val != 1 && s.Val != 0 {
			return func() error {
				__moxie_iface := http2ConnectionError(http2ErrCodeProtocol)
				return &__moxie_iface
			}()
		}
	case http2SettingInitialWindowSize:
		if s.Val > 1<<31-1 {
			return func() error {
				__moxie_iface := http2ConnectionError(http2ErrCodeFlowControl)
				return &__moxie_iface
			}()
		}
	case http2SettingMaxFrameSize:
		if s.Val < 16384 || s.Val > 1<<24-1 {
			return func() error {
				__moxie_iface := http2ConnectionError(http2ErrCodeProtocol)
				return &__moxie_iface
			}()
		}
	case http2SettingEnableConnectProtocol:
		if s.Val != 1 && s.Val != 0 {
			return func() error {
				__moxie_iface := http2ConnectionError(http2ErrCodeProtocol)
				return &__moxie_iface
			}()
		}
	}
	return nil
}

type http2SettingID uint16

var http2SettingHeaderTableSize http2SettingID = 0x1

var http2SettingEnablePush http2SettingID = 0x2

var http2SettingMaxConcurrentStreams http2SettingID = 0x3

var http2SettingInitialWindowSize http2SettingID = 0x4

var http2SettingMaxFrameSize http2SettingID = 0x5

var http2SettingMaxHeaderListSize http2SettingID = 0x6

var http2SettingEnableConnectProtocol http2SettingID = 0x8

func _http2settingName() (rm map[http2SettingID][]byte) {
	return map[http2SettingID][]byte{0x1: moxierun.Lit("HEADER_TABLE_SIZE"), 0x2: moxierun.Lit("ENABLE_PUSH"), 0x3: moxierun.Lit("MAX_CONCURRENT_STREAMS"), 0x4: moxierun.Lit("INITIAL_WINDOW_SIZE"), 0x5: moxierun.Lit("MAX_FRAME_SIZE"), 0x6: moxierun.Lit("MAX_HEADER_LIST_SIZE"), 0x8: moxierun.Lit("ENABLE_CONNECT_PROTOCOL")}
}

func (s http2SettingID) String() (rs string) {
	http2settingName := _http2settingName()
	_ = http2settingName
	if v, ok := http2settingName[s]; ok {
		return string(v)
	}
	return string(fmt.Sprintf(moxierun.Lit("UNKNOWN_SETTING_%d"), uint16(s)))
}

func http2validWireHeaderFieldName(v []byte) (rok bool) {
	if int32(len(v)) == 0 {
		return false
	}
	for _, r := range v {
		_ = r

		if !httpguts.IsTokenRune(rune(r)) {
			return false
		}
		if 'A' <= r && r <= 'Z' {
			return false
		}
	}
	return true
}

func http2httpCodeString(code int32) (rs []byte) {
	switch code {
	case 200:
		return moxierun.Lit("200")
	case 404:
		return moxierun.Lit("404")
	}
	return []byte(strconv.Itoa(code))
}

type http2stringWriter interface {
	WriteString(s []byte) (n int32, err error)
}

type http2closeWaiter chan struct {
}

func (cw *http2closeWaiter) Init() {
	if cw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2closeWaiter).Init called on nil"))
	}
	*cw = make(chan struct {
	}, 1)
}

func (cw *http2closeWaiter) Close() {
	if cw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2closeWaiter).Close called on nil"))
	}
	close(*cw)
}

func (cw *http2closeWaiter) Wait() {
	if cw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2closeWaiter).Wait called on nil"))
	}
	<-*cw
}

type http2bufferedWriter struct {
	group       http2synctestGroupInterface
	conn        net.Conn
	bw          *bufio.Writer
	byteTimeout time.Duration
}

func http2newBufferedWriter(group http2synctestGroupInterface, con2 net.Conn, timeout time.Duration) (rhttp2bufferedWriter *http2bufferedWriter) {
	return &http2bufferedWriter{group: group, conn: con2, byteTimeout: timeout}
}

var http2bufWriterPoolBufferSize int32 = 4 << 10

func (w *http2bufferedWriter) Available() (rn int32) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2bufferedWriter).Available called on nil"))
	}
	if w.bw == nil {
		return http2bufWriterPoolBufferSize
	}
	return w.bw.Available()
}

func (w *http2bufferedWriter) Write(p []byte) (n int32, err error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2bufferedWriter).Write called on nil"))
	}
	if w.bw == nil {
		bw := bufio.NewWriterSize((*http2bufferedWriterTimeoutWriter)(w), http2bufWriterPoolBufferSize)
		_ = bw
		w.bw = bw
	}
	return w.bw.Write(p)
}

func (w *http2bufferedWriter) Flush() (rerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2bufferedWriter).Flush called on nil"))
	}
	bw := w.bw
	_ = bw
	if bw == nil {
		return nil
	}
	err := bw.Flush()
	_ = err
	w.bw = nil
	return err
}

type http2bufferedWriterTimeoutWriter http2bufferedWriter

func (w *http2bufferedWriterTimeoutWriter) Write(p []byte) (n int32, err error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2bufferedWriterTimeoutWriter).Write called on nil"))
	}
	return http2writeWithByteTimeout(w.group, w.conn, w.byteTimeout, p)
}

func http2writeWithByteTimeout(group http2synctestGroupInterface, con3 net.Conn, timeout time.Duration, p []byte) (n int32, err error) {
	if timeout <= 0 {
		return con3.Write(p)
	}
	for {
		var now time.Time
		_ = now
		if group == nil {
			now = time.Now()
		} else {
			now = group.Now()
		}
		con3.SetWriteDeadline(now.Add(timeout))
		nn, er2 := con3.Write(moxierun.Reslice(p, int32(n), int32(len(p))))
		_ = nn
		_ = er2
		n += nn
		if n == int32(len(p)) || nn == 0 || !errors.Is(er2, os.ErrDeadlineExceeded()) {

			con3.SetWriteDeadline(time.Time{})
			return n, er2
		}
	}
	panic("moxie: unreachable")
}

func http2mustUint31(v int32) (rn uint32) {
	if v < 0 || v > 2147483647 {
		moxierun.Fatal(moxierun.Lit("out of range"))
	}
	return uint32(v)
}

func http2bodyAllowedForStatus(status int32) (rok bool) {
	switch {
	case status >= 100 && status <= 199:
		return false
	case status == 204:
		return false
	case status == 304:
		return false
	}
	return true
}

type http2httpError struct {
	msg     []byte
	timeout bool
}

func (e http2httpError) Error() (rs string) { return string(e.msg) }

func (e http2httpError) String() (rs string) { return string(e.Error()) }

func (e *http2httpError) Timeout() (rok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2httpError).Timeout called on nil"))
	}
	return e.timeout
}

func (e *http2httpError) Temporary() (rok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2httpError).Temporary called on nil"))
	}
	return true
}

func http2errTimeout() (rerr error) {
	return &http2httpError{msg: moxierun.Lit("http2: timeout awaiting response headers"), timeout: true}
}

type http2connectionStater interface {
	ConnectionState() tls.ConnectionState
}

type http2sorter struct {
	v [][]byte
}

func (s *http2sorter) Len() (rn int32) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2sorter).Len called on nil"))
	}
	return int32(len(s.v))
}

func (s *http2sorter) Swap(i int32, j int32) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2sorter).Swap called on nil"))
	}
	s.v[i], s.v[j] = s.v[j], s.v[i]
}

func (s *http2sorter) Less(i int32, j int32) (rok bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2sorter).Less called on nil"))
	}
	return moxierun.BytesLess(s.v[i], s.v[j])
}

func (s *http2sorter) Keys(h Header) (rbyte [][]byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2sorter).Keys called on nil"))
	}
	keys := moxierun.Resize(s.v, 0)
	_ = keys
	for _, k := range moxierun.SortedKeys(h) {
		_ = k
		keys = moxierun.Push(keys, []byte(k))
	}
	s.v = keys
	sort.Sort(s)
	return keys
}

func (s *http2sorter) SortStrings(ss [][]byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2sorter).SortStrings called on nil"))
	}

	save := s.v
	_ = save
	s.v = ss
	sort.Sort(s)
	s.v = save
}

type http2synctestGroupInterface interface {
	Join()
	Now() time.Time
	NewTimer(d time.Duration) http2timer
	AfterFuncOwner(d time.Duration, owner time.TimerSink, kind int32) http2timer
	ContextWithTimeout(ctx context.Context, d time.Duration) (context.Context, context.CancelFunc)
}

type http2pipe struct {
	b        http2pipeBuffer
	unread   int32
	err      error
	breakErr error
	donec    chan struct {
	}
	readFn http2pipeEOF
}

type http2pipeEOF interface {
	onPipeEOF()
}

type http2pipeBuffer interface {
	Len() int32
	io.Writer
	io.Reader
}

func (p *http2pipe) setBuffer(b http2pipeBuffer) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2pipe).setBuffer called on nil"))
	}
	if p.err != nil || p.breakErr != nil {
		return
	}
	p.b = b
}

func (p *http2pipe) Len() (rn int32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2pipe).Len called on nil"))
	}
	if p.b == nil {
		return p.unread
	}
	return p.b.Len()
}

func (p *http2pipe) Read(d []byte) (n int32, err error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2pipe).Read called on nil"))
	}
	if p.breakErr != nil {
		return 0, p.breakErr
	}
	if p.b != nil && p.b.Len() > 0 {
		return p.b.Read(d)
	}
	if p.err != nil {
		if p.readFn != nil {
			p.readFn.onPipeEOF()
			p.readFn = nil
		}
		p.b = nil
		return 0, p.err
	}
	return 0, nil
}

func (p *http2pipe) Write(d []byte) (n int32, err error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2pipe).Write called on nil"))
	}
	if p.err != nil || p.breakErr != nil {
		return 0, http2errClosedPipeWrite
	}

	if p.b == nil {
		return 0, http2errUninitializedPipeWrite
	}
	return p.b.Write(d)
}

func (p *http2pipe) CloseWithError(err error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2pipe).CloseWithError called on nil"))
	}
	p.closeWithError(&p.err, err, nil)
}

func (p *http2pipe) BreakWithError(err error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2pipe).BreakWithError called on nil"))
	}
	p.closeWithError(&p.breakErr, err, nil)
}

func (p *http2pipe) closeWithErrorAndCode(err error, fn http2pipeEOF) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2pipe).closeWithErrorAndCode called on nil"))
	}
	p.closeWithError(&p.err, err, fn)
}

func (p *http2pipe) closeWithError(dst *error, err error, fn http2pipeEOF) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2pipe).closeWithError called on nil"))
	}
	if err == nil {
		moxierun.Fatal(moxierun.Lit("err must be non-nil"))
	}
	if *dst != nil {

		return
	}
	p.readFn = fn
	if dst == &p.breakErr {
		if p.b != nil {
			p.unread += p.b.Len()
		}
		p.b = nil
	}
	*dst = err
	p.closeDoneLocked()
}

func (p *http2pipe) closeDoneLocked() {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2pipe).closeDoneLocked called on nil"))
	}
	if p.donec == nil {
		return
	}
	{
		__moxie_fired := false
		_ = __moxie_fired
		{
			select {
			case <-p.donec:
				__moxie_fired = true
			default:
			}
			if !__moxie_fired {
				{

					close(p.donec)
				}
			}
		}
	}

}

func (p *http2pipe) Err() (rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2pipe).Err called on nil"))
	}
	if p.breakErr != nil {
		return p.breakErr
	}
	return p.err
}

func (p *http2pipe) Done() (rstruct <-chan struct {
}) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2pipe).Done called on nil"))
	}
	if p.donec == nil {
		p.donec = make(chan struct {
		}, 1)
		if p.err != nil || p.breakErr != nil {

			p.closeDoneLocked()
		}
	}
	return p.donec
}

var http2prefaceTimeout = 10 * time.Second

var http2firstSettingsTimeout = 2 * time.Second

var http2handlerChunkWriteSize int32 = 4 << 10

var http2defaultMaxStreams int32 = 250

var http2maxQueuedControlFrames int32 = 10000

type http2Server struct {
	MaxHandlers                  int32
	MaxConcurrentStreams         uint32
	MaxDecoderHeaderTableSize    uint32
	MaxEncoderHeaderTableSize    uint32
	MaxReadFrameSize             uint32
	PermitProhibitedCipherSuites bool
	IdleTimeout                  time.Duration
	ReadIdleTimeout              time.Duration
	PingTimeout                  time.Duration
	WriteByteTimeout             time.Duration
	MaxUploadBufferPerConnection int32
	MaxUploadBufferPerStream     int32
	NewWriteScheduler            func() http2WriteScheduler
	CountError                   func(errType []byte)
	state                        *http2serverInternalState
	group                        http2synctestGroupInterface
}

func (s *http2Server) markNewGoroutine() {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Server).markNewGoroutine called on nil"))
	}
	if s.group != nil {
		s.group.Join()
	}
}

func (s *http2Server) now() (rtime time.Time) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Server).now called on nil"))
	}
	if s.group != nil {
		return s.group.Now()
	}
	return time.Now()
}

func (s *http2Server) newTimer(d time.Duration) (rhttp2timer http2timer) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Server).newTimer called on nil"))
	}
	if s.group != nil {
		return s.group.NewTimer(d)
	}
	return func() http2timer {
		__moxie_iface_tmp := http2timeTimer{time.NewTimer(d)}
		return &__moxie_iface_tmp
	}()
}

type settingsDebugSink struct {
	buf *bytes.Buffer
	n   int32
}

func (s *settingsDebugSink) processSetting(setting http2Setting) (err error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*settingsDebugSink).processSetting called on nil"))
	}
	s.n++
	if s.n == 1 {
		s.buf.WriteString(moxierun.Lit(", settings:"))
	}
	fmt.Fprintf(s.buf, moxierun.Lit(" %v=%v,"), setting.ID, setting.Val)
	return nil
}

type clientSettingsSink struct {
	cc                       *http2ClientConn
	seenMaxConcurrentStreams bool
}

func (s *clientSettingsSink) processSetting(setting http2Setting) (out error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*clientSettingsSink).processSetting called on nil"))
	}
	switch setting.ID {
	case http2SettingMaxFrameSize:
		s.cc.maxFrameSize = setting.Val
	case http2SettingMaxConcurrentStreams:
		s.cc.maxConcurrentStreams = setting.Val
		s.seenMaxConcurrentStreams = true
	case http2SettingMaxHeaderListSize:
		s.cc.peerMaxHeaderListSize = uint64(setting.Val)
	case http2SettingInitialWindowSize:

		if setting.Val > uint32(math.MaxInt32) {
			return func() error {
				__moxie_iface := http2ConnectionError(http2ErrCodeFlowControl)
				return &__moxie_iface
			}()
		}

		delta := int32(setting.Val) - int32(s.cc.initialWindowSize)
		for _, __moxie_key := range moxierun.SortedKeys(s.cc.streams) {
			_ = __moxie_key
			cs := s.cc.streams[__moxie_key]
			_ = cs
			cs.flow.add(delta)
		}
		s.cc.initialWindowSize = setting.Val
	case http2SettingHeaderTableSize:
		s.cc.henc.SetMaxDynamicTableSize(setting.Val)
		s.cc.peerMaxHeaderTableSize = setting.Val
	case http2SettingEnableConnectProtocol:
		if err := setting.Valid(); err != nil {
			return err
		}

		if !s.cc.seenSettings {
			s.cc.extendedConnectAllowed = setting.Val == 1
		}
	default:
		s.cc.vlogf(moxierun.Lit("Unhandled Setting: %s"), setting)
	}
	return nil
}

const (
	http2timerIdle             int32 = 0
	http2timerReadIdle               = int32(1)
	http2timerSettings               = int32(2)
	http2timerShutdown               = int32(3)
	http2timerStreamRead             = int32(4)
	http2timerStreamWrite            = int32(5)
	http2timerClientIdle             = int32(6)
	http2timerClientHealth           = int32(7)
	http2timerClientForceClose       = int32(8)
	http2timerClientMarkDead         = int32(9)
)

func (sc *http2serverConn) OnTimer(kind int32) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).OnTimer called on nil"))
	}
	switch kind {
	case http2timerIdle:
		sc.onIdleTimer()
	case http2timerReadIdle:
		sc.onReadIdleTimer()
	case http2timerSettings:
		sc.onSettingsTimer()
	case http2timerShutdown:
		sc.onShutdownTimer()
	}
}

func (st *http2stream) OnTimer(kind int32) {
	if st == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2stream).OnTimer called on nil"))
	}
	switch kind {
	case http2timerStreamRead:
		st.onReadTimeout()
	case http2timerStreamWrite:
		st.onWriteTimeout()
	}
}

func (cc *http2ClientConn) OnTimer(kind int32) {
	if cc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2ClientConn).OnTimer called on nil"))
	}
	switch kind {
	case http2timerClientIdle:
		cc.onIdleTimeout()
	case http2timerClientHealth:
		cc.healthCheck()
	case http2timerClientForceClose:
		cc.forceCloseConn()
	case http2timerClientMarkDead:
		cc.t.connPool().MarkDead(cc)
	}
}

func (s *http2Server) afterFunc(d time.Duration, owner time.TimerSink, kind int32) (rhttp2timer http2timer) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Server).afterFunc called on nil"))
	}
	if s.group != nil {
		return s.group.AfterFuncOwner(d, owner, kind)
	}
	return func() http2timer {
		__moxie_iface_tmp := http2timeTimer{time.AfterFuncOwner(d, owner, kind)}
		return &__moxie_iface_tmp
	}()
}

type http2serverInternalState struct {
	activeConns map[*http2serverConn]struct {
	}
}

func (s *http2serverInternalState) registerConn(sc *http2serverConn) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverInternalState).registerConn called on nil"))
	}
	if s == nil {
		return
	}
	s.activeConns[sc] = struct {
	}{}
}

func (s *http2serverInternalState) unregisterConn(sc *http2serverConn) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverInternalState).unregisterConn called on nil"))
	}
	if s == nil {
		return
	}
	delete(s.activeConns, sc)
}

func (s *http2serverInternalState) startShutdown() {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverInternalState).startShutdown called on nil"))
	}
	if s == nil {
		return
	}
	for _, sc := range moxierun.SortedKeys(s.activeConns) {
		_ = sc
		sc.startGracefulShutdown()
	}
}

func http2ConfigureServer(s *Server, conf *http2Server) (rerr error) {

	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil *http.Server"))
	}
	if conf == nil {
		conf = &http2Server{}
	}
	conf.state = &http2serverInternalState{activeConns: map[*http2serverConn]struct {
	}{}}
	if h1, h2 := s, conf; h2.IdleTimeout == 0 {
		if h1.IdleTimeout != 0 {
			h2.IdleTimeout = h1.IdleTimeout
		} else {
			h2.IdleTimeout = h1.ReadTimeout
		}
	}
	s.RegisterOnShutdown(conf.state)
	if s.TLSConfig == nil {
		s.TLSConfig = &tls.Config{}
	} else if s.TLSConfig.CipherSuites != nil && s.TLSConfig.MinVersion < tls.VersionTLS13 {

		haveRequired := false
		_ = haveRequired
		for _, cs := range s.TLSConfig.CipherSuites {
			_ = cs
			switch cs {
			case tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256, tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256:

				haveRequired = true
			}
		}
		if !haveRequired {
			return fmt.Errorf(moxierun.Lit("http2: TLSConfig.CipherSuites is missing an HTTP/2-required AES_128_GCM_SHA256 cipher (need at least one of TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256 or TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256)"))
		}
	}

	s.TLSConfig.PreferServerCipherSuites = true
	if !http2strSliceContains(s.TLSConfig.NextProtos, http2NextProtoTLS) {
		s.TLSConfig.NextProtos = moxierun.Push(s.TLSConfig.NextProtos, http2NextProtoTLS)
	}
	if !http2strSliceContains(s.TLSConfig.NextProtos, moxierun.Lit("http/1.1")) {
		s.TLSConfig.NextProtos = moxierun.Push(s.TLSConfig.NextProtos, moxierun.Lit("http/1.1"))
	}
	if s.TLSNextProto == nil {
		s.TLSNextProto = map[string]TLSNextProtoHandler{}
	}
	s.TLSNextProto[string(http2NextProtoTLS)] = &h2TLSNextProto{conf: conf}

	s.TLSNextProto[string(http2nextProtoUnencryptedHTTP2)] = &h2UnencryptedTLSNextProto{conf: conf}
	return nil
}

func h2serveConnNextProto(conf *http2Server, hs *Server, c net.Conn, h Handler, sawClientPreface bool) {
	var ctx context.Context
	_ = ctx
	type baseContexter interface {
		BaseContext() context.Context
	}

	if bc, ok := h.(baseContexter); ok {
		ctx = bc.BaseContext()
	}
	conf.ServeConn(c, &http2ServeConnOpts{Context: ctx, Handler: h, BaseConfig: hs, SawClientPreface: sawClientPreface})
}

type h2TLSNextProto struct {
	conf *http2Server
}

func (p *h2TLSNextProto) serveTLSNextProto(hs *Server, c *tls.Conn, h Handler) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*h2TLSNextProto).serveTLSNextProto called on nil"))
	}
	h2serveConnNextProto(p.conf, hs, c, h, false)
}

type h2UnencryptedTLSNextProto struct {
	conf *http2Server
}

func (p *h2UnencryptedTLSNextProto) serveTLSNextProto(hs *Server, c *tls.Conn, h Handler) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*h2UnencryptedTLSNextProto).serveTLSNextProto called on nil"))
	}
	nc, err := http2unencryptedNetConnFromTLSConn(c)
	_ = nc
	_ = err
	if err != nil {
		if lg := hs.ErrorLog; lg != nil {
			lg.Print(moxierun.AsErrorStringer(err))
		} else {
			log.Print(moxierun.AsErrorStringer(err))
		}
		c.Close()
		return
	}
	h2serveConnNextProto(p.conf, hs, nc, h, true)
}

type http2ServeConnOpts struct {
	Context          context.Context
	BaseConfig       *Server
	Handler          Handler
	UpgradeRequest   *Request
	Settings         []byte
	SawClientPreface bool
}

func (o *http2ServeConnOpts) context() (rcontext context.Context) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2ServeConnOpts).context called on nil"))
	}
	if o != nil && o.Context != nil {
		return o.Context
	}
	return context.Background()
}

func (o *http2ServeConnOpts) baseConfig() (rserver *Server) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2ServeConnOpts).baseConfig called on nil"))
	}
	if o != nil && o.BaseConfig != nil {
		return o.BaseConfig
	}
	return &Server{}
}

func (o *http2ServeConnOpts) handler() (rhandler Handler) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2ServeConnOpts).handler called on nil"))
	}
	initServerOnce()
	if o != nil {
		if o.Handler != nil {
			return o.Handler
		}
		if o.BaseConfig != nil && o.BaseConfig.Handler != nil {
			return o.BaseConfig.Handler
		}
	}
	return DefaultServeMux
}

func (s *http2Server) ServeConn(c net.Conn, opts *http2ServeConnOpts) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Server).ServeConn called on nil"))
	}
	s.serveConn(c, opts, nil)
}

func (s *http2Server) serveConn(c net.Conn, opts *http2ServeConnOpts, newf func(*http2serverConn)) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Server).serveConn called on nil"))
	}
	baseCtx, cancel := http2serverConnBaseContext(c, opts)
	_ = baseCtx
	_ = cancel
	defer cancel.Cancel()
	http1srv := opts.baseConfig()
	_ = http1srv
	conf := http2configFromServer(http1srv, s)
	_ = conf
	sc := &http2serverConn{srv: s, hs: http1srv, conn: c, baseCtx: baseCtx, remoteAddrStr: []byte(c.RemoteAddr().String()), bw: http2newBufferedWriter(s.group, c, conf.WriteByteTimeout), handler: opts.handler(), streams: map[uint32]*http2stream{}, readFrameCh: make(chan http2readFrameResult, 1), wantWriteFrameCh: make(chan http2FrameWriteRequest, 8), serveMsgCh: make(chan http2serveMsg, 8), wroteFrameCh: make(chan http2frameWriteResult, 1), bodyReadCh: make(chan http2bodyReadMsg, 1), doneServing: make(chan struct {
	}, 1), clientMaxStreams: math.MaxUint32, advMaxStreams: conf.MaxConcurrentStreams, initialStreamSendWindowSize: http2initialWindowSize, initialStreamRecvWindowSize: conf.MaxUploadBufferPerStream, maxFrameSize: http2initialMaxFrameSize, pingTimeout: conf.PingTimeout, countErrorFunc: conf.CountError, serveG: http2newGoroutineLock(), pushEnabled: true, sawClientPreface: opts.SawClientPreface}
	_ = sc

	if newf != nil {
		newf(sc)
	}
	s.state.registerConn(sc)
	defer s.state.unregisterConn(sc)

	if sc.hs.WriteTimeout > 0 {
		sc.conn.SetWriteDeadline(time.Time{})
	}
	if s.NewWriteScheduler != nil {
		sc.writeSched = s.NewWriteScheduler()
	} else {
		sc.writeSched = http2newRoundRobinWriteScheduler()
	}

	sc.flow.add(http2initialWindowSize)
	sc.inflow.init(http2initialWindowSize)
	sc.hpackEncoder = hpack.NewEncoder(&sc.headerWriteBuf)
	sc.hpackEncoder.SetMaxDynamicTableSizeLimit(conf.MaxEncoderHeaderTableSize)
	fr := http2NewFramer(sc.bw, c)
	_ = fr
	if conf.CountError != nil {
		fr.countError = conf.CountError
	}
	fr.ReadMetaHeaders = hpack.NewDecoder(conf.MaxDecoderHeaderTableSize, func() hpack.FieldSink {
		__moxie_iface_tmp := hpack.DiscardFields{}
		return &__moxie_iface_tmp
	}())
	fr.MaxHeaderListSize = sc.maxHeaderListSize()
	fr.SetMaxReadFrameSize(conf.MaxReadFrameSize)
	sc.framer = fr
	if tc, ok := c.(http2connectionStater); ok {
		sc.tlsState = &tls.ConnectionState{}
		*sc.tlsState = tc.ConnectionState()

		if sc.tlsState.Version < tls.VersionTLS12 {
			sc.rejectConn(http2ErrCodeInadequateSecurity, moxierun.Lit("TLS version too low"))
			return
		}
		if int32(len(sc.tlsState.ServerName)) == 0 {

		}
		if !conf.PermitProhibitedCipherSuites && http2isBadCipher(sc.tlsState.CipherSuite) {

			sc.rejectConn(http2ErrCodeInadequateSecurity, fmt.Sprintf(moxierun.Lit("Prohibited TLS 1.2 Cipher Suite: %x"), sc.tlsState.CipherSuite))
			return
		}
	}
	if !moxierun.BytesEqual(opts.Settings, nil) {
		f3 := &http2SettingsFrame{http2FrameHeader: http2FrameHeader{valid: true}, p: opts.Settings}
		_ = f3
		if err := f3.ForeachSetting(sc); err != nil {
			sc.rejectConn(http2ErrCodeProtocol, moxierun.Lit("invalid settings"))
			return
		}
		opts.Settings = nil
	}
	if opts.UpgradeRequest != nil {
		sc.upgradeRequest(opts.UpgradeRequest)
		opts.UpgradeRequest = nil
	}
	sc.serve(conf)
}

func http2serverConnBaseContext(c net.Conn, opts *http2ServeConnOpts) (ctx context.Context, cancel context.CancelFunc) {
	initServerOnce()
	ctx, cancel = context.WithCancel(opts.context())
	return ctx, cancel
}

func (sc *http2serverConn) rejectConn(err http2ErrCode, debug []byte) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).rejectConn called on nil"))
	}
	sc.vlogf(moxierun.Lit("http2: server rejecting conn: %v, %s"), moxierun.AsStringerUint32(err), moxierun.AsStringer(debug))

	sc.framer.WriteGoAway(0, err, []byte(debug))
	sc.bw.Flush()
	sc.conn.Close()
}

type http2serverConn struct {
	srv         *http2Server
	hs          *Server
	conn        net.Conn
	bw          *http2bufferedWriter
	handler     Handler
	baseCtx     context.Context
	framer      *http2Framer
	doneServing chan struct {
	}
	readFrameCh                 chan http2readFrameResult
	wantWriteFrameCh            chan http2FrameWriteRequest
	wroteFrameCh                chan http2frameWriteResult
	bodyReadCh                  chan http2bodyReadMsg
	serveMsgCh                  chan http2serveMsg
	flow                        http2outflow
	inflow                      http2inflow
	tlsState                    *tls.ConnectionState
	remoteAddrStr               []byte
	writeSched                  http2WriteScheduler
	countErrorFunc              func(errType []byte)
	serveG                      http2goroutineLock
	pushEnabled                 bool
	sawClientPreface            bool
	sawFirstSettings            bool
	needToSendSettingsAck       bool
	unackedSettings             int32
	queuedControlFrames         int32
	clientMaxStreams            uint32
	advMaxStreams               uint32
	curClientStreams            uint32
	curPushedStreams            uint32
	curHandlers                 uint32
	maxClientStreamID           uint32
	maxPushPromiseID            uint32
	streams                     map[uint32]*http2stream
	unstartedHandlers           []http2unstartedHandler
	initialStreamSendWindowSize int32
	initialStreamRecvWindowSize int32
	maxFrameSize                int32
	peerMaxHeaderListSize       uint32
	canonHeader                 map[string][]byte
	canonHeaderKeysSize         int32
	writingFrame                bool
	writingFrameAsync           bool
	needsFrameFlush             bool
	inGoAway                    bool
	inFrameScheduleLoop         bool
	needToSendGoAway            bool
	pingSent                    bool
	sentPingData                []byte
	goAwayCode                  http2ErrCode
	shutdownTimer               http2timer
	idleTimer                   http2timer
	readIdleTimeout             time.Duration
	pingTimeout                 time.Duration
	readIdleTimer               http2timer
	headerWriteBuf              bytes.Buffer
	hpackEncoder                *hpack.Encoder
	shutdownDone                bool
}

func (sc *http2serverConn) maxHeaderListSize() (rn uint32) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).maxHeaderListSize called on nil"))
	}
	n := sc.hs.MaxHeaderBytes
	_ = n
	if n <= 0 {
		n = DefaultMaxHeaderBytes
	}
	return uint32(http2adjustHTTP1MaxHeaderSize(int64(n)))
}

func (sc *http2serverConn) curOpenStreams() (rn uint32) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).curOpenStreams called on nil"))
	}
	sc.serveG.check()
	return sc.curClientStreams + sc.curPushedStreams
}

type http2stream struct {
	sc               *http2serverConn
	id               uint32
	body             *http2pipe
	cw               http2closeWaiter
	ctx              context.Context
	cancelCtx        context.CancelFunc
	bodyBytes        int64
	declBodyBytes    int64
	flow             http2outflow
	inflow           http2inflow
	state            http2streamState
	resetQueued      bool
	gotTrailerHeader bool
	wroteHeaders     bool
	readDeadline     http2timer
	writeDeadline    http2timer
	closeErr         error
	trailer          Header
	reqTrailer       Header
}

func (sc *http2serverConn) Framer() (rhttp2Framer *http2Framer) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).Framer called on nil"))
	}
	return sc.framer
}

func (sc *http2serverConn) CloseConn() (rerr error) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).CloseConn called on nil"))
	}
	return sc.conn.Close()
}

func (sc *http2serverConn) Flush() (rerr error) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).Flush called on nil"))
	}
	return sc.bw.Flush()
}

func (sc *http2serverConn) HeaderEncoder() (rencoder *hpack.Encoder, rbuffer *bytes.Buffer) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).HeaderEncoder called on nil"))
	}
	return sc.hpackEncoder, &sc.headerWriteBuf
}

func (sc *http2serverConn) state(streamID uint32) (rhttp2streamState http2streamState, rhttp2stream *http2stream) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).state called on nil"))
	}
	sc.serveG.check()

	if st, ok := sc.streams[streamID]; ok {
		return st.state, st
	}

	if streamID%2 == 1 {
		if streamID <= sc.maxClientStreamID {
			return http2stateClosed, nil
		}
	} else {
		if streamID <= sc.maxPushPromiseID {
			return http2stateClosed, nil
		}
	}
	return http2stateIdle, nil
}

func (sc *http2serverConn) setConnState(state ConnState) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).setConnState called on nil"))
	}
	if sc.hs.ConnState != nil {
		sc.hs.ConnState(sc.conn, state)
	}
}

func (sc *http2serverConn) vlogf(format []byte, args ...fmt.Stringer) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).vlogf called on nil"))
	}
	if http2VerboseLogs {
		sc.logf(format, args...)
	}
}

func (sc *http2serverConn) logf(format []byte, args ...fmt.Stringer) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).logf called on nil"))
	}
	if lg := sc.hs.ErrorLog; lg != nil {
		lg.Printf([]byte(format), args...)
	} else {
		log.Printf([]byte(format), args...)
	}
}

func http2errno(v error) (rn uintptr) {
	if se, ok := moxierun.AssertOK[syscall.Errno](v); ok {
		return uintptr(se)
	}
	return 0
}

func http2isClosedConnError(err error) (rok bool) {
	if err == nil {
		return false
	}
	if errors.Is(err, net.ErrClosed()) {
		return true
	}
	return false
}

func (sc *http2serverConn) condlogf(err error, format []byte, args ...fmt.Stringer) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).condlogf called on nil"))
	}
	if err == nil {
		return
	}
	if err == io.EOF || err == io.ErrUnexpectedEOF || http2isClosedConnError(err) || err == http2errPrefaceTimeout {

		sc.vlogf(format, args...)
	} else {
		sc.logf(format, args...)
	}
}

var http2maxCachedCanonicalHeadersKeysSize int32 = 2048

func (sc *http2serverConn) canonicalHeader(v []byte) (rs []byte) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).canonicalHeader called on nil"))
	}
	sc.serveG.check()
	cv, ok := httpcommon.CachedCanonicalHeader([]byte(v))
	_ = cv
	_ = ok
	if ok {
		return []byte(cv)
	}
	cv, ok = sc.canonHeader[string(v)]
	if ok {
		return []byte(cv)
	}
	if sc.canonHeader == nil {
		sc.canonHeader = map[string][]byte{}
	}
	cv = []byte(CanonicalHeaderKey(v))
	var size int32 = 100 + int32(len(v))*2
	_ = size
	if sc.canonHeaderKeysSize+size <= http2maxCachedCanonicalHeadersKeysSize {
		sc.canonHeader[string(v)] = cv
		sc.canonHeaderKeysSize += size
	}
	return []byte(cv)
}

type http2readFrameResult struct {
	f        http2Frame
	err      error
	readMore http2readMore
}

type http2readMore interface {
	readMore()
}

type http2frameGateDone struct {
	gate chan struct {
	}
}

func (g *http2frameGateDone) readMore() {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2frameGateDone).readMore called on nil"))
	}
	g.gate <- struct {
	}{}
}

func (sc *http2serverConn) readFrames() {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).readFrames called on nil"))
	}
	sc.srv.markNewGoroutine()
	gate := make(chan struct {
	}, 1)
	_ = gate
	gateDone := &http2frameGateDone{gate: gate}
	_ = gateDone
	for {
		f, err := sc.framer.ReadFrame()
		_ = f
		_ = err
		{
			__moxie_fired := false
			_ = __moxie_fired
			{
				select {
				case sc.readFrameCh <- moxierun.Clone(http2readFrameResult{f, err, gateDone}):
					__moxie_fired = true
				default:
				}
				if !__moxie_fired {
					{
						select {
						case <-sc.doneServing:
							return
							__moxie_fired = true
						default:
						}
						if !__moxie_fired {
							select {
							case sc.readFrameCh <- moxierun.Clone(http2readFrameResult{f, err, gateDone}):
							case <-sc.doneServing:
								return
							}
						}
					}
				}
			}
		}
		{
			__moxie_fired := false
			_ = __moxie_fired
			{
				select {
				case <-gate:
					__moxie_fired = true
				default:
				}
				if !__moxie_fired {
					{
						select {
						case <-sc.doneServing:
							return
							__moxie_fired = true
						default:
						}
						if !__moxie_fired {
							select {
							case <-gate:
							case <-sc.doneServing:
								return
							}
						}
					}
				}
			}
		}

		if http2terminalReadFrameError(err) {
			return
		}
	}
}

type http2frameWriteResult struct {
	wr  http2FrameWriteRequest
	err error
}

func (sc *http2serverConn) writeFrameAsync(wr http2FrameWriteRequest, wd *http2writeData) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).writeFrameAsync called on nil"))
	}
	sc.srv.markNewGoroutine()
	var err error
	_ = err
	if wd == nil {
		err = wr.write.writeFrame(sc)
	} else {
		err = sc.framer.endWrite()
	}
	sc.wroteFrameCh <- moxierun.Clone(http2frameWriteResult{wr: wr, err: err})
}

func (sc *http2serverConn) closeAllStreamsOnConnClose() {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).closeAllStreamsOnConnClose called on nil"))
	}
	sc.serveG.check()
	for _, __moxie_key := range moxierun.SortedKeys(sc.streams) {
		_ = __moxie_key
		st := sc.streams[__moxie_key]
		_ = st
		sc.closeStream(st, http2errClientDisconnected)
	}

}

func (sc *http2serverConn) stopShutdownTimer() {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).stopShutdownTimer called on nil"))
	}
	sc.serveG.check()
	if t := sc.shutdownTimer; t != nil {
		t.Stop()
	}
}

func (sc *http2serverConn) notePanic() {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).notePanic called on nil"))
	}

}

func (sc *http2serverConn) serve(conf http2http2Config) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).serve called on nil"))
	}
	initH2MsgOnce()
	sc.serveG.check()
	defer sc.notePanic()
	defer sc.conn.Close()
	defer sc.closeAllStreamsOnConnClose()
	defer sc.stopShutdownTimer()
	defer close(sc.doneServing)
	if http2VerboseLogs {
		sc.vlogf(moxierun.Lit("http2: server connection from %v"), sc.conn.RemoteAddr())
	}
	settings := http2writeSettings{settings: []http2Setting{{http2SettingMaxFrameSize, conf.MaxReadFrameSize}, {http2SettingMaxConcurrentStreams, sc.advMaxStreams}, {http2SettingMaxHeaderListSize, sc.maxHeaderListSize()}, {http2SettingHeaderTableSize, conf.MaxDecoderHeaderTableSize}, {http2SettingInitialWindowSize, uint32(sc.initialStreamRecvWindowSize)}}}
	_ = settings
	if !http2disableExtendedConnectProtocol {
		settings.settings = moxierun.Push(settings.settings, http2Setting{http2SettingEnableConnectProtocol, 1})
	}
	sc.writeFrame(http2FrameWriteRequest{write: &settings})
	sc.unackedSettings++

	if diff := conf.MaxUploadBufferPerConnection - http2initialWindowSize; diff > 0 {
		sc.sendWindowUpdate(nil, int32(diff))
	}
	if err := sc.readPreface(); err != nil {
		sc.condlogf(err, moxierun.Lit("http2: server: error reading preface from client %v: %v"), sc.conn.RemoteAddr(), moxierun.AsErrorStringer(err))
		return
	}

	sc.setConnState(StateActive)
	sc.setConnState(StateIdle)
	if sc.srv.IdleTimeout > 0 {
		sc.idleTimer = sc.srv.afterFunc(sc.srv.IdleTimeout, sc, http2timerIdle)
		defer sc.idleTimer.Stop()
	}
	if conf.SendPingTimeout > 0 {
		sc.readIdleTimeout = conf.SendPingTimeout
		sc.readIdleTimer = sc.srv.afterFunc(conf.SendPingTimeout, sc, http2timerReadIdle)
		defer sc.readIdleTimer.Stop()
	}
	sc.readFrames()
	settingsTimer := sc.srv.afterFunc(http2firstSettingsTimeout, sc, http2timerSettings)
	_ = settingsTimer
	defer settingsTimer.Stop()
	lastFrameTime := sc.srv.now()
	_ = lastFrameTime
	var loopNum int32 = 0
	_ = loopNum
	var sentGoAway bool
	_ = sentGoAway
	var gracefulShutdownComplete bool
	_ = gracefulShutdownComplete
__moxie_for_37:
	for {
		loopNum++
		{
			__moxie_fired := false
			_ = __moxie_fired
			{
				select {
				case wr := <-sc.wantWriteFrameCh:
					if se, ok := moxierun.AssertOK[http2StreamError](wr.write); ok {
						sc.resetStream(se)
						break __moxie_for_37
					}
					sc.writeFrame(wr)
					__moxie_fired = true
				default:
				}
				if !__moxie_fired {
					{
						select {
						case res := <-sc.wroteFrameCh:
							sc.wroteFrame(res)
							__moxie_fired = true
						default:
						}
						if !__moxie_fired {
							{
								select {
								case res := <-sc.readFrameCh:
									lastFrameTime = sc.srv.now()

									if sc.writingFrameAsync {
										{
											__moxie_fired := false
											_ = __moxie_fired
											_ = __moxie_fired
											{
												select {
												case wroteRes := <-sc.wroteFrameCh:
													sc.wroteFrame(wroteRes)
													__moxie_fired = true
												default:
												}
												if !__moxie_fired {
													{
													}
												}
											}
										}

									}
									if !sc.processFrameFromReader(res) {
										return
									}
									res.readMore.readMore()
									if settingsTimer != nil {
										settingsTimer.Stop()
										settingsTimer = nil
									}
									__moxie_fired = true
								default:
								}
								if !__moxie_fired {
									{
										select {
										case m := <-sc.bodyReadCh:
											sc.noteBodyRead(m.st, m.n)
											__moxie_fired = true
										default:
										}
										if !__moxie_fired {
											{
												select {
												case msg := <-sc.serveMsgCh:
													switch v := msg.(type) {
													case *http2serverMessage:
														switch v {
														case http2settingsTimerMsg:
															sc.logf(moxierun.Lit("timeout waiting for SETTINGS frames from %v"), sc.conn.RemoteAddr())
															return
														case http2idleTimerMsg:
															sc.vlogf(moxierun.Lit("connection is idle"))
															sc.goAway(http2ErrCodeNo)
														case http2readIdleTimerMsg:
															sc.handlePingTimer(lastFrameTime)
														case http2shutdownTimerMsg:
															sc.vlogf(moxierun.Lit("GOAWAY close timer fired; closing conn from %v"), sc.conn.RemoteAddr())
															return
														case http2gracefulShutdownMsg:
															sc.startGracefulShutdownInternal()
														case http2handlerDoneMsg:
															sc.handlerDone()
														default:
															moxierun.Fatal(moxierun.Lit("unknown timer"))
														}
													case *http2startPushRequest:
														sc.startPush(v)
													case http2serveConnMsg:
														v.runOnServeConn(sc)
													default:
														moxierun.Fatal(moxierun.Lit("unexpected serve msg"))
													}
													__moxie_fired = true
												default:
												}
												if !__moxie_fired {
													select {
													case wr := <-sc.wantWriteFrameCh:
														if se, ok := moxierun.AssertOK[http2StreamError](wr.write); ok {
															sc.resetStream(se)
															break __moxie_for_37
														}
														sc.writeFrame(wr)
													case res := <-sc.wroteFrameCh:
														sc.wroteFrame(res)
													case res := <-sc.readFrameCh:
														lastFrameTime = sc.srv.now()

														if sc.writingFrameAsync {
															{
																__moxie_fired := false
																_ = __moxie_fired
																_ = __moxie_fired
																{
																	select {
																	case wroteRes := <-sc.wroteFrameCh:
																		sc.wroteFrame(wroteRes)
																		__moxie_fired = true
																	default:
																	}
																	if !__moxie_fired {
																		{
																		}
																	}
																}
															}

														}
														if !sc.processFrameFromReader(res) {
															return
														}
														res.readMore.readMore()
														if settingsTimer != nil {
															settingsTimer.Stop()
															settingsTimer = nil
														}
													case m := <-sc.bodyReadCh:
														sc.noteBodyRead(m.st, m.n)
													case msg := <-sc.serveMsgCh:
														switch v := msg.(type) {
														case *http2serverMessage:
															switch v {
															case http2settingsTimerMsg:
																sc.logf(moxierun.Lit("timeout waiting for SETTINGS frames from %v"), sc.conn.RemoteAddr())
																return
															case http2idleTimerMsg:
																sc.vlogf(moxierun.Lit("connection is idle"))
																sc.goAway(http2ErrCodeNo)
															case http2readIdleTimerMsg:
																sc.handlePingTimer(lastFrameTime)
															case http2shutdownTimerMsg:
																sc.vlogf(moxierun.Lit("GOAWAY close timer fired; closing conn from %v"), sc.conn.RemoteAddr())
																return
															case http2gracefulShutdownMsg:
																sc.startGracefulShutdownInternal()
															case http2handlerDoneMsg:
																sc.handlerDone()
															default:
																moxierun.Fatal(moxierun.Lit("unknown timer"))
															}
														case *http2startPushRequest:
															sc.startPush(v)
														case http2serveConnMsg:
															v.runOnServeConn(sc)
														default:
															moxierun.Fatal(moxierun.Lit("unexpected serve msg"))
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}

		if sc.queuedControlFrames > http2maxQueuedControlFrames {
			sc.vlogf(moxierun.Lit("http2: too many control frames in send queue, closing connection"))
			return
		}

		sentGoAway = sc.inGoAway && !sc.needToSendGoAway && !sc.writingFrame
		gracefulShutdownComplete = sc.goAwayCode == http2ErrCodeNo && sc.curOpenStreams() == 0
		if sentGoAway && sc.shutdownTimer == nil && (sc.goAwayCode != http2ErrCodeNo || gracefulShutdownComplete) {
			sc.shutDownIn(_http2goAwayTimeout())
		}
	}
}

func (sc *http2serverConn) handlePingTimer(lastFrameReadTime time.Time) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).handlePingTimer called on nil"))
	}
	if sc.pingSent {
		sc.logf(moxierun.Lit("timeout waiting for PING response"))
		if f := sc.countErrorFunc; f != nil {
			f(moxierun.Lit("conn_close_lost_ping"))
		}
		sc.conn.Close()
		return
	}
	pingAt := lastFrameReadTime.Add(sc.readIdleTimeout)
	_ = pingAt
	now := sc.srv.now()
	_ = now
	if pingAt.After(now) {

		sc.readIdleTimer.Reset(pingAt.Sub(now))
		return
	}
	sc.pingSent = true

	_, _ = rand.Read(moxierun.Reslice(sc.sentPingData, int32(0), int32(len(sc.sentPingData))))
	sc.writeFrame(http2FrameWriteRequest{write: &http2writePing{data: sc.sentPingData}})
	sc.readIdleTimer.Reset(sc.pingTimeout)
}

type http2serverMessage int32

func newHttp2ServerMessage() (m *http2serverMessage) {
	v := http2serverMessage(0)
	_ = v
	return &v
}

var http2settingsTimerMsg *http2serverMessage

var http2idleTimerMsg *http2serverMessage

var http2readIdleTimerMsg *http2serverMessage

var http2shutdownTimerMsg *http2serverMessage

var http2gracefulShutdownMsg *http2serverMessage

var http2handlerDoneMsg *http2serverMessage

var _h2MsgInitDone bool

func initH2MsgOnce() {
	if _h2MsgInitDone {
		return
	}
	_h2MsgInitDone = true
	http2settingsTimerMsg = newHttp2ServerMessage()
	http2idleTimerMsg = newHttp2ServerMessage()
	http2readIdleTimerMsg = newHttp2ServerMessage()
	http2shutdownTimerMsg = newHttp2ServerMessage()
	http2gracefulShutdownMsg = newHttp2ServerMessage()
	http2handlerDoneMsg = newHttp2ServerMessage()
}

func (sc *http2serverConn) onSettingsTimer() {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).onSettingsTimer called on nil"))
	}
	sc.sendServeMsg(http2settingsTimerMsg)
}

func (sc *http2serverConn) onIdleTimer() {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).onIdleTimer called on nil"))
	}
	sc.sendServeMsg(http2idleTimerMsg)
}

func (sc *http2serverConn) onReadIdleTimer() {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).onReadIdleTimer called on nil"))
	}
	sc.sendServeMsg(http2readIdleTimerMsg)
}

func (sc *http2serverConn) onShutdownTimer() {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).onShutdownTimer called on nil"))
	}
	sc.sendServeMsg(http2shutdownTimerMsg)
}

type http2serveMsg interface {
	isServeMsg()
}

type http2serveConnMsg interface {
	http2serveMsg
	runOnServeConn(sc *http2serverConn)
}

func (*http2serverMessage) isServeMsg() {
}

type http2setDeadlineMsg struct {
	st       *http2stream
	deadline time.Time
	write    bool
}

func (m *http2setDeadlineMsg) isServeMsg() {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2setDeadlineMsg).isServeMsg called on nil"))
	}
}

func (m *http2setDeadlineMsg) runOnServeConn(sc *http2serverConn) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2setDeadlineMsg).runOnServeConn called on nil"))
	}
	var tm http2timer
	_ = tm
	kind := int32(0)
	_ = kind
	if m.write {
		tm = m.st.writeDeadline
		kind = http2timerStreamWrite
	} else {
		tm = m.st.readDeadline
		kind = http2timerStreamRead
	}
	if tm != nil {
		if !tm.Stop() {

			return
		}
	}
	if m.deadline.IsZero() {
		tm = nil
	} else if tm == nil {
		tm = sc.srv.afterFunc(m.deadline.Sub(sc.srv.now()), m.st, kind)
	} else {
		tm.Reset(m.deadline.Sub(sc.srv.now()))
	}
	if m.write {
		m.st.writeDeadline = tm
	} else {
		m.st.readDeadline = tm
	}
}

func (*http2startPushRequest) isServeMsg() {
}

func (sc *http2serverConn) sendServeMsg(msg http2serveMsg) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).sendServeMsg called on nil"))
	}
	sc.serveG.checkNotOn()
	{
		__moxie_fired := false
		_ = __moxie_fired
		{
			select {
			case sc.serveMsgCh <- moxierun.Clone(msg):
				__moxie_fired = true
			default:
			}
			if !__moxie_fired {
				{
					select {
					case <-sc.doneServing:
						__moxie_fired = true
					default:
					}
					if !__moxie_fired {
						select {
						case sc.serveMsgCh <- moxierun.Clone(msg):
						case <-sc.doneServing:
						}
					}
				}
			}
		}
	}

}

var http2errPrefaceTimeout error

func (sc *http2serverConn) readPreface() (rerr error) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).readPreface called on nil"))
	}
	if sc.sawClientPreface {
		return nil
	}
	errc := make(chan error, 1)
	_ = errc

	prefaceBuf := make([]byte, int32(len(http2ClientPreface)))
	_ = prefaceBuf
	if _, prefaceErr := io.ReadFull(sc.conn, prefaceBuf); prefaceErr != nil {
		errc <- prefaceErr
	} else if !bytes.Equal(prefaceBuf, http2ClientPreface) {
		errc <- fmt.Errorf(moxierun.Lit("bogus greeting %q"), prefaceBuf)
	} else {
		errc <- nil
	}
	timer := sc.srv.newTimer(http2prefaceTimeout)
	_ = timer
	defer timer.Stop()
	{
		__moxie_fired := false
		_ = __moxie_fired
		{
			select {
			case <-timer.C():
				return http2errPrefaceTimeout
				__moxie_fired = true
			default:
			}
			if !__moxie_fired {
				{
					select {
					case err := <-errc:
						if err == nil {
							if http2VerboseLogs {
								sc.vlogf(moxierun.Lit("http2: server: client %v said hello"), sc.conn.RemoteAddr())
							}
						}
						return err
						__moxie_fired = true
					default:
					}
					if !__moxie_fired {
						select {
						case <-timer.C():
							return http2errPrefaceTimeout
						case err := <-errc:
							if err == nil {
								if http2VerboseLogs {
									sc.vlogf(moxierun.Lit("http2: server: client %v said hello"), sc.conn.RemoteAddr())
								}
							}
							return err
						}
					}
				}
			}
		}
		panic("unreachable")
	}
	panic("moxie: unreachable")

}

func (sc *http2serverConn) writeDataFromHandler(stream *http2stream, data []byte, endStream bool) (rerr error) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).writeDataFromHandler called on nil"))
	}
	ch := make(chan error, 1)
	_ = ch
	writeArg := &http2writeData{}
	_ = writeArg
	*writeArg = http2writeData{stream.id, data, endStream}
	err := sc.writeFrameFromHandler(http2FrameWriteRequest{write: writeArg, stream: stream, done: ch})
	_ = err
	if err != nil {
		return err
	}
	{
		__moxie_fired := false
		_ = __moxie_fired
		{
			select {
			case err = <-ch:
				__moxie_fired = true
			default:
			}
			if !__moxie_fired {
				{
					select {
					case <-sc.doneServing:
						return http2errClientDisconnected
						__moxie_fired = true
					default:
					}
					if !__moxie_fired {
						{
							select {
							case <-stream.cw:
								{
									__moxie_fired := false
									_ = __moxie_fired
									_ = __moxie_fired
									{
										select {
										case err = <-ch:
											__moxie_fired = true
										default:
										}
										if !__moxie_fired {
											{

												return http2errStreamClosed
											}
										}
									}
								}
								__moxie_fired = true
							default:
							}
							if !__moxie_fired {
								select {
								case err = <-ch:
								case <-sc.doneServing:
									return http2errClientDisconnected
								case <-stream.cw:
									{
										__moxie_fired := false
										_ = __moxie_fired
										_ = __moxie_fired
										{
											select {
											case err = <-ch:
												__moxie_fired = true
											default:
											}
											if !__moxie_fired {
												{

													return http2errStreamClosed
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}

	return err
}

func (sc *http2serverConn) writeFrameFromHandler(wr http2FrameWriteRequest) (rerr error) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).writeFrameFromHandler called on nil"))
	}
	sc.serveG.checkNotOn()
	{
		__moxie_fired := false
		_ = __moxie_fired
		{
			select {
			case sc.wantWriteFrameCh <- moxierun.Clone(wr):
				return nil
				__moxie_fired = true
			default:
			}
			if !__moxie_fired {
				{
					select {
					case <-sc.doneServing:

						return http2errClientDisconnected
						__moxie_fired = true
					default:
					}
					if !__moxie_fired {
						select {
						case sc.wantWriteFrameCh <- moxierun.Clone(wr):
							return nil
						case <-sc.doneServing:

							return http2errClientDisconnected
						}
					}
				}
			}
		}
		panic("unreachable")
	}
	panic("moxie: unreachable")

}

func (sc *http2serverConn) writeFrame(wr http2FrameWriteRequest) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).writeFrame called on nil"))
	}
	sc.serveG.check()

	var ignoreWrite bool
	_ = ignoreWrite

	if wr.StreamID() != 0 {
		_, isReset := moxierun.AssertOK[http2StreamError](wr.write)
		_ = isReset
		if state, _ := sc.state(wr.StreamID()); state == http2stateClosed && !isReset {
			ignoreWrite = true
		}
	}

	switch wr.write.(type) {
	case *http2writeResHeaders:
		wr.stream.wroteHeaders = true
	case *http2write100ContinueHeadersFrame:
		if wr.stream.wroteHeaders {

			if wr.done != nil {
				moxierun.Fatal(moxierun.Lit("wr.done != nil for write100ContinueHeadersFrame"))
			}
			ignoreWrite = true
		}
	}
	if !ignoreWrite {
		if wr.isControl() {
			sc.queuedControlFrames++

			if sc.queuedControlFrames < 0 {
				sc.conn.Close()
			}
		}
		sc.writeSched.Push(wr)
	}
	sc.scheduleFrameWrite()
}

func (sc *http2serverConn) startFrameWrite(wr http2FrameWriteRequest) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).startFrameWrite called on nil"))
	}
	sc.serveG.check()
	if sc.writingFrame {
		moxierun.Fatal(moxierun.Lit("internal error: can only be writing one frame at a time"))
	}
	st := wr.stream
	_ = st
	if st != nil {
		switch st.state {
		case http2stateHalfClosedLocal:
			switch wr.write.(type) {
			case *http2StreamError, *http2writeWindowUpdate:

			default:
				moxierun.Fatal(fmt.Sprintf(moxierun.Lit("internal error: attempt to send frame on a half-closed-local stream: %v"), wr))
			}
		case http2stateClosed:
			moxierun.Fatal(fmt.Sprintf(moxierun.Lit("internal error: attempt to send frame on a closed stream: %v"), wr))
		}
	}
	if wpp, ok := wr.write.(*http2writePushPromise); ok {
		var err error
		_ = err
		wpp.promisedID, err = wpp.allocatePromisedID.allocatePromisedID()
		if err != nil {
			sc.writingFrameAsync = false
			wr.replyToWriter(err)
			return
		}
	}
	sc.writingFrame = true
	sc.needsFrameFlush = true
	if wr.write.staysWithinBuffer(sc.bw.Available()) {
		sc.writingFrameAsync = false
		err := wr.write.writeFrame(sc)
		_ = err
		sc.wroteFrame(http2frameWriteResult{wr: wr, err: err})
	} else if wd, ok := wr.write.(*http2writeData); ok {

		sc.framer.startWriteDataPadded(wd.streamID, wd.endStream, wd.p, nil)
		sc.writingFrameAsync = true
		sc.writeFrameAsync(wr, wd)
	} else {
		sc.writingFrameAsync = true
		sc.writeFrameAsync(wr, nil)
	}
}

func (sc *http2serverConn) wroteFrame(res http2frameWriteResult) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).wroteFrame called on nil"))
	}
	sc.serveG.check()
	if !sc.writingFrame {
		moxierun.Fatal(moxierun.Lit("internal error: expected to be already writing a frame"))
	}
	sc.writingFrame = false
	sc.writingFrameAsync = false
	if res.err != nil {
		sc.conn.Close()
	}
	wr := res.wr
	_ = wr
	if http2writeEndsStream(wr.write) {
		st := wr.stream
		_ = st
		if st == nil {
			moxierun.Fatal(moxierun.Lit("internal error: expecting non-nil stream"))
		}
		switch st.state {
		case http2stateOpen:

			st.state = http2stateHalfClosedLocal

			sc.resetStream(http2streamError(st.id, http2ErrCodeNo))
		case http2stateHalfClosedRemote:
			sc.closeStream(st, http2errHandlerComplete)
		}
	} else {
		switch v := wr.write.(type) {
		case *http2StreamError:

			if st, ok := sc.streams[(*v).StreamID]; ok {
				sc.closeStream(st, (*v))
			}
		}
	}

	wr.replyToWriter(res.err)
	sc.scheduleFrameWrite()
}

func (sc *http2serverConn) scheduleFrameWrite() {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).scheduleFrameWrite called on nil"))
	}
	sc.serveG.check()
	if sc.writingFrame || sc.inFrameScheduleLoop {
		return
	}
	sc.inFrameScheduleLoop = true
	for !sc.writingFrameAsync {
		if sc.needToSendGoAway {
			sc.needToSendGoAway = false
			sc.startFrameWrite(http2FrameWriteRequest{write: &http2writeGoAway{maxStreamID: sc.maxClientStreamID, code: sc.goAwayCode}})
			continue
		}
		if sc.needToSendSettingsAck {
			sc.needToSendSettingsAck = false
			sc.startFrameWrite(http2FrameWriteRequest{write: func() http2writeFramer {
				__moxie_iface_tmp := http2writeSettingsAck{}
				return &__moxie_iface_tmp
			}()})
			continue
		}
		if !sc.inGoAway || sc.goAwayCode == http2ErrCodeNo {
			if wr, ok := sc.writeSched.Pop(); ok {
				if wr.isControl() {
					sc.queuedControlFrames--
				}
				sc.startFrameWrite(wr)
				continue
			}
		}
		if sc.needsFrameFlush {
			sc.startFrameWrite(http2FrameWriteRequest{write: func() http2writeFramer {
				__moxie_iface_tmp := http2flushFrameWriter{}
				return &__moxie_iface_tmp
			}()})
			sc.needsFrameFlush = false
			continue
		}
		break
	}
	sc.inFrameScheduleLoop = false
}

func (sc *http2serverConn) startGracefulShutdown() {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).startGracefulShutdown called on nil"))
	}
	sc.serveG.checkNotOn()
	if !sc.shutdownDone {
		sc.shutdownDone = true
		sc.sendServeMsg(http2gracefulShutdownMsg)
	}
}

func _http2goAwayTimeout() (rduration time.Duration) { return 1 * time.Second }

func (sc *http2serverConn) startGracefulShutdownInternal() {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).startGracefulShutdownInternal called on nil"))
	}
	sc.goAway(http2ErrCodeNo)
}

func (sc *http2serverConn) goAway(code http2ErrCode) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).goAway called on nil"))
	}
	sc.serveG.check()
	if sc.inGoAway {
		if sc.goAwayCode == http2ErrCodeNo {
			sc.goAwayCode = code
		}
		return
	}
	sc.inGoAway = true
	sc.needToSendGoAway = true
	sc.goAwayCode = code
	sc.scheduleFrameWrite()
}

func (sc *http2serverConn) shutDownIn(d time.Duration) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).shutDownIn called on nil"))
	}
	sc.serveG.check()
	sc.shutdownTimer = sc.srv.afterFunc(d, sc, http2timerShutdown)
}

func (sc *http2serverConn) resetStream(se http2StreamError) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).resetStream called on nil"))
	}
	sc.serveG.check()
	sc.writeFrame(http2FrameWriteRequest{write: &se})
	if st, ok := sc.streams[se.StreamID]; ok {
		st.resetQueued = true
	}
}

func (sc *http2serverConn) processFrameFromReader(res http2readFrameResult) (rok bool) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).processFrameFromReader called on nil"))
	}
	sc.serveG.check()
	err := res.err
	_ = err
	if err != nil {
		if err == http2ErrFrameTooLarge {
			sc.goAway(http2ErrCodeFrameSize)
			return true
		}
		clientGone := err == io.EOF || err == io.ErrUnexpectedEOF || http2isClosedConnError(err)
		_ = clientGone
		if clientGone {

			return false
		}
	} else {
		f := res.f
		_ = f
		if http2VerboseLogs {
			sc.vlogf(moxierun.Lit("http2: server read frame %v"), moxierun.AsStringer(http2summarizeFrame(f)))
		}
		err = sc.processFrame(f)
		if err == nil {
			return true
		}
	}
	switch ev := err.(type) {
	case *http2StreamError:
		sc.resetStream((*ev))
		return true
	case *http2goAwayFlowError:
		sc.goAway(http2ErrCodeFlowControl)
		return true
	case *http2ConnectionError:
		if res.f != nil {
			if id := res.f.Header().StreamID; id > sc.maxClientStreamID {
				sc.maxClientStreamID = id
			}
		}
		sc.logf(moxierun.Lit("http2: server connection error from %v: %v"), sc.conn.RemoteAddr(), (*ev))
		sc.goAway(http2ErrCode((*ev)))
		return true
	default:
		if res.err != nil {
			sc.vlogf(moxierun.Lit("http2: server closing client connection; error reading frame from client %s: %v"), sc.conn.RemoteAddr(), moxierun.AsErrorStringer(err))
		} else {
			sc.logf(moxierun.Lit("http2: server closing client connection: %v"), moxierun.AsErrorStringer(err))
		}
		return false
	}
	panic("moxie: unreachable")
}

func (sc *http2serverConn) processFrame(f http2Frame) (rerr error) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).processFrame called on nil"))
	}
	sc.serveG.check()

	if !sc.sawFirstSettings {
		if _, ok := f.(*http2SettingsFrame); !ok {
			return sc.countError(moxierun.Lit("first_settings"), http2ConnectionError(http2ErrCodeProtocol))
		}
		sc.sawFirstSettings = true
	}

	if sc.inGoAway && (sc.goAwayCode != http2ErrCodeNo || f.Header().StreamID > sc.maxClientStreamID) {
		if l, ok := f.(*http2DataFrame); ok {
			if !sc.inflow.take(l.Length) {
				return sc.countError(moxierun.Lit("data_flow"), http2streamError(l.Header().StreamID, http2ErrCodeFlowControl))
			}
			sc.sendWindowUpdate(nil, int32(l.Length))
		}
		return nil
	}
	switch fr := f.(type) {
	case *http2SettingsFrame:
		return sc.processSettings(fr)
	case *http2MetaHeadersFrame:
		return sc.processHeaders(fr)
	case *http2WindowUpdateFrame:
		return sc.processWindowUpdate(fr)
	case *http2PingFrame:
		return sc.processPing(fr)
	case *http2DataFrame:
		return sc.processData(fr)
	case *http2RSTStreamFrame:
		return sc.processResetStream(fr)
	case *http2PriorityFrame:
		return sc.processPriority(fr)
	case *http2GoAwayFrame:
		return sc.processGoAway(fr)
	case *http2PushPromiseFrame:

		return sc.countError(moxierun.Lit("push_promise"), http2ConnectionError(http2ErrCodeProtocol))
	default:
		sc.vlogf(moxierun.Lit("http2: server ignoring frame: %v"), fr.Header())
		return nil
	}
	panic("moxie: unreachable")
}

func (sc *http2serverConn) processPing(f *http2PingFrame) (rerr error) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).processPing called on nil"))
	}
	sc.serveG.check()
	if f.IsAck() {
		if sc.pingSent && moxierun.BytesEqual(sc.sentPingData, f.Data) {

			sc.pingSent = false
			sc.readIdleTimer.Reset(sc.readIdleTimeout)
		}

		return nil
	}
	if f.StreamID != 0 {

		return sc.countError(moxierun.Lit("ping_on_stream"), http2ConnectionError(http2ErrCodeProtocol))
	}
	sc.writeFrame(http2FrameWriteRequest{write: func() http2writeFramer {
		__moxie_iface_tmp := http2writePingAck{f}
		return &__moxie_iface_tmp
	}()})
	return nil
}

func (sc *http2serverConn) processWindowUpdate(f *http2WindowUpdateFrame) (rerr error) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).processWindowUpdate called on nil"))
	}
	sc.serveG.check()
	switch {
	case f.StreamID != 0:
		state, st := sc.state(f.StreamID)
		if state == http2stateIdle {

			return sc.countError(moxierun.Lit("stream_idle"), http2ConnectionError(http2ErrCodeProtocol))
		}
		if st == nil {

			return nil
		}
		if !st.flow.add(int32(f.Increment)) {
			return sc.countError(moxierun.Lit("bad_flow"), http2streamError(f.StreamID, http2ErrCodeFlowControl))
		}
	default:
		if !sc.flow.add(int32(f.Increment)) {
			return func() error {
				__moxie_iface := http2goAwayFlowError{}
				return &__moxie_iface
			}()
		}
	}
	sc.scheduleFrameWrite()
	return nil
}

func (sc *http2serverConn) processResetStream(f *http2RSTStreamFrame) (rerr error) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).processResetStream called on nil"))
	}
	sc.serveG.check()
	state, st := sc.state(f.StreamID)
	_ = state
	_ = st
	if state == http2stateIdle {

		return sc.countError(moxierun.Lit("reset_idle_stream"), http2ConnectionError(http2ErrCodeProtocol))
	}
	if st != nil {
		st.cancelCtx.Cancel()
		sc.closeStream(st, http2streamError(f.StreamID, f.ErrCode))
	}
	return nil
}

func (sc *http2serverConn) closeStream(st *http2stream, err error) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).closeStream called on nil"))
	}
	sc.serveG.check()
	if st.state == http2stateIdle || st.state == http2stateClosed {
		moxierun.Fatal(fmt.Sprintf(moxierun.Lit("invariant; can't close stream in state %v"), st.state))
	}
	st.state = http2stateClosed
	if st.readDeadline != nil {
		st.readDeadline.Stop()
	}
	if st.writeDeadline != nil {
		st.writeDeadline.Stop()
	}
	if st.isPushed() {
		sc.curPushedStreams--
	} else {
		sc.curClientStreams--
	}
	delete(sc.streams, st.id)
	if int32(len(sc.streams)) == 0 {
		sc.setConnState(StateIdle)
		if sc.srv.IdleTimeout > 0 && sc.idleTimer != nil {
			sc.idleTimer.Reset(sc.srv.IdleTimeout)
		}
		if http2h1ServerKeepAlivesDisabled(sc.hs) {
			sc.startGracefulShutdownInternal()
		}
	}
	if p := st.body; p != nil {

		sc.sendWindowUpdate(nil, p.Len())
		p.CloseWithError(err)
	}
	if e, ok := moxierun.AssertOK[http2StreamError](err); ok {
		if e.Cause != nil {
			err = e.Cause
		} else {
			err = http2errStreamClosed
		}
	}
	st.closeErr = err
	st.cancelCtx.Cancel()
	st.cw.Close()
	sc.writeSched.CloseStream(st.id)
}

func (sc *http2serverConn) processSettings(f *http2SettingsFrame) (rerr error) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).processSettings called on nil"))
	}
	sc.serveG.check()
	if f.IsAck() {
		sc.unackedSettings--
		if sc.unackedSettings < 0 {

			return sc.countError(moxierun.Lit("ack_mystery"), http2ConnectionError(http2ErrCodeProtocol))
		}
		return nil
	}
	if f.NumSettings() > 100 || f.HasDuplicates() {

		return sc.countError(moxierun.Lit("settings_big_or_dups"), http2ConnectionError(http2ErrCodeProtocol))
	}
	if err := f.ForeachSetting(sc); err != nil {
		return err
	}

	sc.needToSendSettingsAck = true
	sc.scheduleFrameWrite()
	return nil
}

func (sc *http2serverConn) processSetting(s http2Setting) (rerr error) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).processSetting called on nil"))
	}
	sc.serveG.check()
	if err := s.Valid(); err != nil {
		return err
	}
	if http2VerboseLogs {
		sc.vlogf(moxierun.Lit("http2: server processing setting %v"), s)
	}
	switch s.ID {
	case http2SettingHeaderTableSize:
		sc.hpackEncoder.SetMaxDynamicTableSize(s.Val)
	case http2SettingEnablePush:
		sc.pushEnabled = s.Val != 0
	case http2SettingMaxConcurrentStreams:
		sc.clientMaxStreams = s.Val
	case http2SettingInitialWindowSize:
		return sc.processSettingInitialWindowSize(s.Val)
	case http2SettingMaxFrameSize:
		sc.maxFrameSize = int32(s.Val)
	case http2SettingMaxHeaderListSize:
		sc.peerMaxHeaderListSize = s.Val
	case http2SettingEnableConnectProtocol:

	default:

		if http2VerboseLogs {
			sc.vlogf(moxierun.Lit("http2: server ignoring unknown setting %v"), s)
		}
	}
	return nil
}

func (sc *http2serverConn) processSettingInitialWindowSize(val uint32) (rerr error) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).processSettingInitialWindowSize called on nil"))
	}
	sc.serveG.check()

	old := sc.initialStreamSendWindowSize
	_ = old
	sc.initialStreamSendWindowSize = int32(val)
	growth := int32(val) - old
	_ = growth
	for _, __moxie_key := range moxierun.SortedKeys(sc.streams) {
		_ = __moxie_key
		st := sc.streams[__moxie_key]
		_ = st
		if !st.flow.add(growth) {

			return sc.countError(moxierun.Lit("setting_win_size"), http2ConnectionError(http2ErrCodeFlowControl))
		}
	}

	return nil
}

func (sc *http2serverConn) processData(f *http2DataFrame) (rerr error) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).processData called on nil"))
	}
	sc.serveG.check()
	id := f.Header().StreamID
	_ = id
	data := f.Data()
	_ = data
	state, st := sc.state(id)
	_ = state
	_ = st
	if id == 0 || state == http2stateIdle {

		return sc.countError(moxierun.Lit("data_on_idle"), http2ConnectionError(http2ErrCodeProtocol))
	}

	if st == nil || state != http2stateOpen || st.gotTrailerHeader || st.resetQueued {

		if !sc.inflow.take(f.Length) {
			return sc.countError(moxierun.Lit("data_flow"), http2streamError(id, http2ErrCodeFlowControl))
		}
		sc.sendWindowUpdate(nil, int32(f.Length))
		if st != nil && st.resetQueued {

			return nil
		}
		return sc.countError(moxierun.Lit("closed"), http2streamError(id, http2ErrCodeStreamClosed))
	}
	if st.body == nil {
		moxierun.Fatal(moxierun.Lit("internal error: should have a body in this state"))
	}

	if st.declBodyBytes != -1 && st.bodyBytes+int64(int32(len(data))) > st.declBodyBytes {
		if !sc.inflow.take(f.Length) {
			return sc.countError(moxierun.Lit("data_flow"), http2streamError(id, http2ErrCodeFlowControl))
		}
		sc.sendWindowUpdate(nil, int32(f.Length))
		st.body.CloseWithError(fmt.Errorf(moxierun.Lit("sender tried to send more than declared Content-Length of %d bytes"), st.declBodyBytes))

		return sc.countError(moxierun.Lit("send_too_much"), http2streamError(id, http2ErrCodeProtocol))
	}
	if f.Length > 0 {

		if !http2takeInflows(&sc.inflow, &st.inflow, f.Length) {
			return sc.countError(moxierun.Lit("flow_on_data_length"), http2streamError(id, http2ErrCodeFlowControl))
		}
		if int32(len(data)) > 0 {
			st.bodyBytes += int64(int32(len(data)))
			wrote, err := st.body.Write(data)
			_ = wrote
			_ = err
			if err != nil {

				sc.sendWindowUpdate(nil, int32(f.Length)-wrote)
				return nil
			}
			if wrote != int32(len(data)) {
				moxierun.Fatal(moxierun.Lit("internal error: bad Writer"))
			}
		}

		pad := int32(f.Length) - int32(int32(len(data)))
		_ = pad
		sc.sendWindowUpdate32(nil, pad)
		sc.sendWindowUpdate32(st, pad)
	}
	if f.StreamEnded() {
		st.endStream()
	}
	return nil
}

func (sc *http2serverConn) processGoAway(f *http2GoAwayFrame) (rerr error) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).processGoAway called on nil"))
	}
	sc.serveG.check()
	if f.ErrCode != http2ErrCodeNo {
		sc.logf(moxierun.Lit("http2: received GOAWAY %+v, starting graceful shutdown"), moxierun.AsStringer(http2summarizeFrame(f)))
	} else {
		sc.vlogf(moxierun.Lit("http2: received GOAWAY %+v, starting graceful shutdown"), moxierun.AsStringer(http2summarizeFrame(f)))
	}
	sc.startGracefulShutdownInternal()

	sc.pushEnabled = false
	return nil
}

func (st *http2stream) isPushed() (rok bool) {
	if st == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2stream).isPushed called on nil"))
	}
	return st.id%2 == 0
}

func (st *http2stream) endStream() {
	if st == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2stream).endStream called on nil"))
	}
	sc := st.sc
	_ = sc
	sc.serveG.check()
	if st.declBodyBytes != -1 && st.declBodyBytes != st.bodyBytes {
		st.body.CloseWithError(fmt.Errorf(moxierun.Lit("request declared a Content-Length of %d but only wrote %d bytes"), st.declBodyBytes, st.bodyBytes))
	} else {
		st.body.closeWithErrorAndCode(io.EOF, st)
		st.body.CloseWithError(io.EOF)
	}
	st.state = http2stateHalfClosedRemote
}

func (st *http2stream) onPipeEOF() {
	if st == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2stream).onPipeEOF called on nil"))
	}
	for _, k := range moxierun.SortedKeys(st.trailer) {
		_ = k
		vv := st.trailer[k]
		_ = vv
		if _, ok := st.reqTrailer[string(k)]; ok {

			st.reqTrailer[string(k)] = vv
		}
	}

}

func (st *http2stream) onReadTimeout() {
	if st == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2stream).onReadTimeout called on nil"))
	}
	if st.body != nil {

		st.body.CloseWithError(fmt.Errorf(moxierun.Lit("%w"), os.ErrDeadlineExceeded()))
	}
}

func (st *http2stream) onWriteTimeout() {
	if st == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2stream).onWriteTimeout called on nil"))
	}
	st.sc.writeFrameFromHandler(http2FrameWriteRequest{write: func() http2writeFramer {
		__moxie_iface_tmp := http2StreamError{StreamID: st.id, Code: http2ErrCodeInternal, Cause: os.ErrDeadlineExceeded()}
		return &__moxie_iface_tmp
	}()})
}

func (sc *http2serverConn) processHeaders(f *http2MetaHeadersFrame) (rerr error) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).processHeaders called on nil"))
	}
	sc.serveG.check()
	id := f.StreamID
	_ = id

	if id%2 != 1 {
		return sc.countError(moxierun.Lit("headers_even"), http2ConnectionError(http2ErrCodeProtocol))
	}

	if s2 := sc.streams[f.StreamID]; s2 != nil {
		if s2.resetQueued {

			return nil
		}

		if s2.state == http2stateHalfClosedRemote {
			return sc.countError(moxierun.Lit("headers_half_closed"), http2streamError(id, http2ErrCodeStreamClosed))
		}
		return s2.processTrailerHeaders(f)
	}

	if id <= sc.maxClientStreamID {
		return sc.countError(moxierun.Lit("stream_went_down"), http2ConnectionError(http2ErrCodeProtocol))
	}
	sc.maxClientStreamID = id
	if sc.idleTimer != nil {
		sc.idleTimer.Stop()
	}

	if sc.curClientStreams+1 > sc.advMaxStreams {
		if sc.unackedSettings == 0 {

			return sc.countError(moxierun.Lit("over_max_streams"), http2streamError(id, http2ErrCodeProtocol))
		}

		return sc.countError(moxierun.Lit("over_max_streams_race"), http2streamError(id, http2ErrCodeRefusedStream))
	}
	initialState := http2stateOpen
	_ = initialState
	if f.StreamEnded() {
		initialState = http2stateHalfClosedRemote
	}
	st := sc.newStream(id, 0, initialState)
	_ = st
	if f.HasPriority() {
		if er3 := sc.checkPriority(f.StreamID, f.Priority); er3 != nil {
			return er3
		}
		sc.writeSched.AdjustStream(st.id, f.Priority)
	}
	rw, req, err := sc.newWriterAndRequest(st, f)
	_ = rw
	_ = req
	_ = err
	if err != nil {
		return err
	}
	st.reqTrailer = req.Trailer
	if st.reqTrailer != nil {
		st.trailer = Header{}
	}
	st.body = req.Body.(*http2requestBody).pipe
	st.declBodyBytes = req.ContentLength

	handler := sc.handler
	_ = handler
	if f.Truncated {

		handler = func() Handler {
			__moxie_iface_tmp := HandlerFunc(http2handleHeaderListTooLong)
			return &__moxie_iface_tmp
		}()
	} else if er4 := http2checkValidHTTP2RequestHeaders(req.Header); er4 != nil {
		handler = http2new400Handler(er4)
	}

	if sc.hs.ReadTimeout > 0 {
		sc.conn.SetReadDeadline(time.Time{})
		st.readDeadline = sc.srv.afterFunc(sc.hs.ReadTimeout, st, http2timerStreamRead)
	}
	return sc.scheduleHandler(id, rw, req, handler)
}

func (sc *http2serverConn) upgradeRequest(req *Request) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).upgradeRequest called on nil"))
	}
	sc.serveG.check()
	id := uint32(1)
	_ = id
	sc.maxClientStreamID = id
	st := sc.newStream(id, 0, http2stateHalfClosedRemote)
	_ = st
	st.reqTrailer = req.Trailer
	if st.reqTrailer != nil {
		st.trailer = Header{}
	}
	rw := sc.newResponseWriter(st, req)
	_ = rw

	if sc.hs.ReadTimeout > 0 {
		sc.conn.SetReadDeadline(time.Time{})
	}

	sc.curHandlers++
	sc.runHandler(rw, req, sc.handler)
}

func (st *http2stream) processTrailerHeaders(f *http2MetaHeadersFrame) (rerr error) {
	if st == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2stream).processTrailerHeaders called on nil"))
	}
	sc := st.sc
	_ = sc
	sc.serveG.check()
	if st.gotTrailerHeader {
		return sc.countError(moxierun.Lit("dup_trailers"), http2ConnectionError(http2ErrCodeProtocol))
	}
	st.gotTrailerHeader = true
	if !f.StreamEnded() {
		return sc.countError(moxierun.Lit("trailers_not_ended"), http2streamError(st.id, http2ErrCodeProtocol))
	}
	if int32(len(f.PseudoFields())) > 0 {
		return sc.countError(moxierun.Lit("trailers_pseudo"), http2streamError(st.id, http2ErrCodeProtocol))
	}
	if st.trailer != nil {
		var key []byte
		_ = key
		for _, hf := range f.RegularFields() {
			_ = hf
			key = []byte(sc.canonicalHeader(hf.Name))
			if !httpguts.ValidTrailerHeader([]byte(key)) {

				return sc.countError(moxierun.Lit("trailers_bogus"), http2streamError(st.id, http2ErrCodeProtocol))
			}
			st.trailer[string(key)] = moxierun.Push(st.trailer[string(key)], hf.Value)
		}
	}
	st.endStream()
	return nil
}

func (sc *http2serverConn) checkPriority(streamID uint32, p http2PriorityParam) (rerr error) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).checkPriority called on nil"))
	}
	if streamID == p.StreamDep {

		return sc.countError(moxierun.Lit("priority"), http2streamError(streamID, http2ErrCodeProtocol))
	}
	return nil
}

func (sc *http2serverConn) processPriority(f *http2PriorityFrame) (rerr error) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).processPriority called on nil"))
	}
	if err := sc.checkPriority(f.StreamID, f.http2PriorityParam); err != nil {
		return err
	}
	sc.writeSched.AdjustStream(f.StreamID, f.http2PriorityParam)
	return nil
}

func (sc *http2serverConn) newStream(id uint32, pusherID uint32, state http2streamState) (rhttp2stream *http2stream) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).newStream called on nil"))
	}
	sc.serveG.check()
	if id == 0 {
		moxierun.Fatal(moxierun.Lit("internal error: cannot create stream with id 0"))
	}
	ctx, cancelCtx := context.WithCancel(sc.baseCtx)
	_ = ctx
	_ = cancelCtx
	st := &http2stream{sc: sc, id: id, state: state, ctx: ctx, cancelCtx: cancelCtx}
	_ = st
	st.cw.Init()
	st.flow.conn = &sc.flow
	st.flow.add(sc.initialStreamSendWindowSize)
	st.inflow.init(sc.initialStreamRecvWindowSize)
	if sc.hs.WriteTimeout > 0 {
		st.writeDeadline = sc.srv.afterFunc(sc.hs.WriteTimeout, st, http2timerStreamWrite)
	}
	sc.streams[id] = st
	sc.writeSched.OpenStream(st.id, http2OpenStreamOptions{PusherID: pusherID})
	if st.isPushed() {
		sc.curPushedStreams++
	} else {
		sc.curClientStreams++
	}
	if sc.curOpenStreams() == 1 {
		sc.setConnState(StateActive)
	}
	return st
}

func (sc *http2serverConn) newWriterAndRequest(st *http2stream, f *http2MetaHeadersFrame) (rhttp2responseWriter *http2responseWriter, rrequest *Request, rerr error) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).newWriterAndRequest called on nil"))
	}
	sc.serveG.check()
	rp := httpcommon.ServerRequestParam{Method: []byte(f.PseudoValue(moxierun.Lit("method"))), Scheme: []byte(f.PseudoValue(moxierun.Lit("scheme"))), Authority: []byte(f.PseudoValue(moxierun.Lit("authority"))), Path: []byte(f.PseudoValue(moxierun.Lit("path"))), Protocol: []byte(f.PseudoValue(moxierun.Lit("protocol")))}
	_ = rp

	if http2disableExtendedConnectProtocol && int32(len(rp.Protocol)) != 0 {
		return nil, nil, sc.countError(moxierun.Lit("bad_connect"), http2streamError(f.StreamID, http2ErrCodeProtocol))
	}
	isConnect := moxierun.BytesEqual([]byte(rp.Method), moxierun.Lit("CONNECT"))
	_ = isConnect
	if isConnect {
		if int32(len(rp.Protocol)) == 0 && (int32(len(rp.Path)) != 0 || int32(len(rp.Scheme)) != 0 || int32(len(rp.Authority)) == 0) {
			return nil, nil, sc.countError(moxierun.Lit("bad_connect"), http2streamError(f.StreamID, http2ErrCodeProtocol))
		}
	} else if int32(len(rp.Method)) == 0 || int32(len(rp.Path)) == 0 || (!moxierun.BytesEqual([]byte(rp.Scheme), moxierun.Lit("https")) && !moxierun.BytesEqual([]byte(rp.Scheme), moxierun.Lit("http"))) {

		return nil, nil, sc.countError(moxierun.Lit("bad_path_method"), http2streamError(f.StreamID, http2ErrCodeProtocol))
	}
	header := Header{}
	_ = header
	rp.Header = header
	for _, hf := range f.RegularFields() {
		_ = hf
		header.Add(sc.canonicalHeader(hf.Name), hf.Value)
	}
	if int32(len(rp.Authority)) == 0 {
		rp.Authority = []byte(header.Get(moxierun.Lit("Host")))
	}
	if int32(len(rp.Protocol)) != 0 {
		header.Set(moxierun.Lit(":protocol"), rp.Protocol)
	}
	rw, req, err := sc.newWriterAndRequestNoBody(st, rp)
	_ = rw
	_ = req
	_ = err
	if err != nil {
		return nil, nil, err
	}
	bodyOpen := !f.StreamEnded()
	_ = bodyOpen
	if bodyOpen {
		if vv, ok := rp.Header[string("Content-Length")]; ok {
			if cl, er5 := strconv.ParseUint(vv[0], 10, 63); er5 == nil {
				req.ContentLength = int64(cl)
			} else {
				req.ContentLength = 0
			}
		} else {
			req.ContentLength = -1
		}
		req.Body.(*http2requestBody).pipe = &http2pipe{b: &http2dataBuffer{expected: req.ContentLength}}
	}
	return rw, req, nil
}

func (sc *http2serverConn) newWriterAndRequestNoBody(st *http2stream, rp httpcommon.ServerRequestParam) (rhttp2responseWriter *http2responseWriter, rrequest *Request, rerr error) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).newWriterAndRequestNoBody called on nil"))
	}
	sc.serveG.check()
	var tlsState *tls.ConnectionState
	_ = tlsState
	if moxierun.BytesEqual([]byte(rp.Scheme), moxierun.Lit("https")) {
		tlsState = sc.tlsState
	}
	res := httpcommon.NewServerRequest(rp)
	_ = res
	if int32(len(res.InvalidReason)) != 0 {
		return nil, nil, sc.countError(res.InvalidReason, http2streamError(st.id, http2ErrCodeProtocol))
	}
	bod2 := &http2requestBody{conn: sc, stream: st, needsContinue: res.NeedsContinue}
	_ = bod2
	req := func() *Request {
		__moxie_recv := (&Request{Method: []byte(rp.Method), URL: res.URL, RemoteAddr: []byte(sc.remoteAddrStr), Header: rp.Header, RequestURI: []byte(res.RequestURI), Proto: moxierun.Lit("HTTP/2.0"), ProtoMajor: 2, ProtoMinor: 0, TLS: tlsState, Host: []byte(rp.Authority), Body: bod2, Trailer: res.Trailer})
		_ = __moxie_recv
		return __moxie_recv.WithContext(st.ctx)
	}()
	_ = req
	req.server = sc.hs
	req.localAddr = sc.conn.LocalAddr()
	rw := sc.newResponseWriter(st, req)
	_ = rw
	return rw, req, nil
}

func (sc *http2serverConn) newResponseWriter(st *http2stream, req *Request) (rhttp2responseWriter *http2responseWriter) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).newResponseWriter called on nil"))
	}
	rws := &http2responseWriterState{}
	_ = rws
	rws.conn = sc
	rws.bw = bufio.NewWriterSize(func() io.Writer {
		__moxie_iface_tmp := http2chunkWriter{rws}
		return &__moxie_iface_tmp
	}(), http2handlerChunkWriteSize)
	rws.stream = st
	rws.req = req
	return &http2responseWriter{rws: rws}
}

type http2unstartedHandler struct {
	streamID uint32
	rw       *http2responseWriter
	req      *Request
	handler  Handler
}

func (sc *http2serverConn) scheduleHandler(streamID uint32, rw *http2responseWriter, req *Request, handler Handler) (rerr error) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).scheduleHandler called on nil"))
	}
	sc.serveG.check()
	maxHandlers := sc.advMaxStreams
	_ = maxHandlers
	if sc.curHandlers < maxHandlers {
		sc.curHandlers++
		sc.runHandler(rw, req, handler)
		return nil
	}
	if int32(len(sc.unstartedHandlers)) > int32(4*sc.advMaxStreams) {
		return sc.countError(moxierun.Lit("too_many_early_resets"), http2ConnectionError(http2ErrCodeEnhanceYourCalm))
	}
	sc.unstartedHandlers = moxierun.Push(sc.unstartedHandlers, http2unstartedHandler{streamID: streamID, rw: rw, req: req, handler: handler})
	return nil
}

func (sc *http2serverConn) handlerDone() {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).handlerDone called on nil"))
	}
	sc.serveG.check()
	sc.curHandlers--
	var i int32 = 0
	_ = i
	maxHandlers := sc.advMaxStreams
	_ = maxHandlers
	var u http2unstartedHandler
	_ = u
	for ; i < int32(len(sc.unstartedHandlers)); i++ {
		u = sc.unstartedHandlers[i]
		if sc.streams[u.streamID] == nil {

			continue
		}
		if sc.curHandlers >= maxHandlers {
			break
		}
		sc.curHandlers++
		sc.runHandler(u.rw, u.req, u.handler)
		sc.unstartedHandlers[i] = http2unstartedHandler{}
	}
	sc.unstartedHandlers = moxierun.Reslice(sc.unstartedHandlers, int32(i), int32(len(sc.unstartedHandlers)))
	if int32(len(sc.unstartedHandlers)) == 0 {
		sc.unstartedHandlers = nil
	}
}

func (sc *http2serverConn) finishHandler(rw **http2responseWriter, req *Request) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).finishHandler called on nil"))
	}
	(*rw).rws.stream.cancelCtx.Cancel()
	if req.MultipartForm != nil {
		req.MultipartForm.RemoveAll()
	}
	(*rw).handlerDone()
}

func (sc *http2serverConn) runHandler(rw *http2responseWriter, req *Request, handler Handler) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).runHandler called on nil"))
	}
	sc.srv.markNewGoroutine()
	defer sc.sendServeMsg(http2handlerDoneMsg)
	defer sc.finishHandler(&rw, req)
	handler.ServeHTTP(rw, req)
}

func http2handleHeaderListTooLong(w ResponseWriter, r *Request) {

	var statusRequestHeaderFieldsTooLarge int32 = 431
	_ = statusRequestHeaderFieldsTooLarge
	w.WriteHeader(statusRequestHeaderFieldsTooLarge)
	io.WriteString(w, moxierun.Lit("<h1>HTTP Error 431</h1><p>Request Header Field(s) Too Large</p>"))
}

func (sc *http2serverConn) writeHeaders(st *http2stream, headerData *http2writeResHeaders) (rerr error) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).writeHeaders called on nil"))
	}
	sc.serveG.checkNotOn()
	var errc chan error
	_ = errc
	if headerData.h != nil {

		errc = make(chan error, 1)
	}
	if err := sc.writeFrameFromHandler(http2FrameWriteRequest{write: headerData, stream: st, done: errc}); err != nil {
		return err
	}
	if errc != nil {
		{
			__moxie_fired := false
			_ = __moxie_fired
			{
				select {
				case err := <-errc:
					return err
					__moxie_fired = true
				default:
				}
				if !__moxie_fired {
					{
						select {
						case <-sc.doneServing:
							return http2errClientDisconnected
							__moxie_fired = true
						default:
						}
						if !__moxie_fired {
							{
								select {
								case <-st.cw:
									return http2errStreamClosed
									__moxie_fired = true
								default:
								}
								if !__moxie_fired {
									select {
									case err := <-errc:
										return err
									case <-sc.doneServing:
										return http2errClientDisconnected
									case <-st.cw:
										return http2errStreamClosed
									}
								}
							}
						}
					}
				}
			}
			panic("unreachable")
		}

	}
	return nil
}

func (sc *http2serverConn) write100ContinueHeaders(st *http2stream) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).write100ContinueHeaders called on nil"))
	}
	sc.writeFrameFromHandler(http2FrameWriteRequest{write: func() http2writeFramer {
		__moxie_iface_tmp := http2write100ContinueHeadersFrame{st.id}
		return &__moxie_iface_tmp
	}(), stream: st})
}

type http2bodyReadMsg struct {
	st *http2stream
	n  int32
}

func (sc *http2serverConn) noteBodyReadFromHandler(st *http2stream, n int32, err error) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).noteBodyReadFromHandler called on nil"))
	}
	sc.serveG.checkNotOn()
	if n > 0 {
		{
			__moxie_fired := false
			_ = __moxie_fired
			{
				select {
				case sc.bodyReadCh <- http2bodyReadMsg{st, n}:
					__moxie_fired = true
				default:
				}
				if !__moxie_fired {
					{
						select {
						case <-sc.doneServing:
							__moxie_fired = true
						default:
						}
						if !__moxie_fired {
							select {
							case sc.bodyReadCh <- http2bodyReadMsg{st, n}:
							case <-sc.doneServing:
							}
						}
					}
				}
			}
		}

	}
}

func (sc *http2serverConn) noteBodyRead(st *http2stream, n int32) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).noteBodyRead called on nil"))
	}
	sc.serveG.check()
	sc.sendWindowUpdate(nil, n)
	if st.state != http2stateHalfClosedRemote && st.state != http2stateClosed {

		sc.sendWindowUpdate(st, n)
	}
}

func (sc *http2serverConn) sendWindowUpdate32(st *http2stream, n int32) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).sendWindowUpdate32 called on nil"))
	}
	sc.sendWindowUpdate(st, int32(n))
}

func (sc *http2serverConn) sendWindowUpdate(st *http2stream, n int32) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).sendWindowUpdate called on nil"))
	}
	sc.serveG.check()
	var streamID uint32
	_ = streamID
	var sen2 int32
	_ = sen2
	if st == nil {
		sen2 = sc.inflow.add(n)
	} else {
		streamID = st.id
		sen2 = st.inflow.add(n)
	}
	if sen2 == 0 {
		return
	}
	sc.writeFrame(http2FrameWriteRequest{write: func() http2writeFramer {
		__moxie_iface_tmp := http2writeWindowUpdate{streamID: streamID, n: uint32(sen2)}
		return &__moxie_iface_tmp
	}(), stream: st})
}

type http2requestBody struct {
	stream        *http2stream
	conn          *http2serverConn
	closeDone     bool
	sawEOF        bool
	pipe          *http2pipe
	needsContinue bool
}

func (b *http2requestBody) Close() (rerr error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2requestBody).Close called on nil"))
	}
	if !b.closeDone {
		b.closeDone = true
		if b.pipe != nil {
			b.pipe.BreakWithError(http2errClosedBody)
		}
	}
	return nil
}

func (b *http2requestBody) Read(p []byte) (n int32, err error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2requestBody).Read called on nil"))
	}
	if b.needsContinue {
		b.needsContinue = false
		b.conn.write100ContinueHeaders(b.stream)
	}
	if b.pipe == nil || b.sawEOF {
		return 0, io.EOF
	}
	n, err = b.pipe.Read(p)
	if err == io.EOF {
		b.sawEOF = true
	}
	if b.conn == nil && http2inTests {
		return n, err
	}
	b.conn.noteBodyReadFromHandler(b.stream, n, err)
	return n, err
}

type http2responseWriter struct {
	rws *http2responseWriterState
}

type http2responseWriterState struct {
	stream          *http2stream
	req             *Request
	conn            *http2serverConn
	bw              *bufio.Writer
	handlerHeader   Header
	snapHeader      Header
	trailers        [][]byte
	status          int32
	wroteHeader     bool
	sentHeader      bool
	handlerDone     bool
	sentContentLen  int64
	wroteBytes      int64
	closeNotifierCh chan bool
}

type http2chunkWriter struct {
	rws *http2responseWriterState
}

func (cw *http2chunkWriter) Write(p []byte) (n int32, err error) {
	if cw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2chunkWriter).Write called on nil"))
	}
	n, err = cw.rws.writeChunk(p)
	if err == http2errStreamClosed {

		err = cw.rws.stream.closeErr
	}
	return n, err
}

func (rws *http2responseWriterState) hasTrailers() (rok bool) {
	if rws == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2responseWriterState).hasTrailers called on nil"))
	}
	return int32(len(rws.trailers)) > 0
}

func (rws *http2responseWriterState) hasNonemptyTrailers() (rok bool) {
	if rws == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2responseWriterState).hasNonemptyTrailers called on nil"))
	}
	for _, trailer := range rws.trailers {
		_ = trailer
		if _, ok := rws.handlerHeader[string(trailer)]; ok {
			return true
		}
	}
	return false
}

func (rws *http2responseWriterState) declareTrailer(k []byte) {
	if rws == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2responseWriterState).declareTrailer called on nil"))
	}
	k = []byte(CanonicalHeaderKey(k))
	if !httpguts.ValidTrailerHeader([]byte(k)) {

		rws.conn.logf(moxierun.Lit("ignoring invalid trailer %q"), moxierun.AsStringer(k))
		return
	}

	rws.trailers = moxierun.Push(rws.trailers, []byte(k))
}

func (rws *http2responseWriterState) writeChunk(p []byte) (n int32, err error) {
	if rws == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2responseWriterState).writeChunk called on nil"))
	}
	if !rws.wroteHeader {
		rws.writeHeader(200)
	}
	if rws.handlerDone {
		rws.promoteUndeclaredTrailers()
	}
	isHeadResp := moxierun.BytesEqual([]byte(rws.req.Method), moxierun.Lit("HEAD"))
	_ = isHeadResp
	if !rws.sentHeader {
		rws.sentHeader = true
		var ctype, clen []byte
		_ = ctype
		_ = clen
		if clen = []byte(rws.snapHeader.Get(moxierun.Lit("Content-Length"))); int32(len(clen)) != 0 {
			rws.snapHeader.Del(moxierun.Lit("Content-Length"))
			if cl, er6 := strconv.ParseUint([]byte(clen), 10, 63); er6 == nil {
				rws.sentContentLen = int64(cl)
			} else {
				clen = moxierun.Lit("")
			}
		}
		_, hasContentLength := rws.snapHeader[string("Content-Length")]
		_ = hasContentLength
		if !hasContentLength && int32(len(clen)) == 0 && rws.handlerDone && http2bodyAllowedForStatus(rws.status) && (int32(len(p)) > 0 || !isHeadResp) {
			clen = strconv.Itoa(int32(len(p)))
		}
		_, hasContentType := rws.snapHeader[string("Content-Type")]
		_ = hasContentType

		ce := []byte(rws.snapHeader.Get(moxierun.Lit("Content-Encoding")))
		_ = ce
		hasCE := int32(len(ce)) > 0
		_ = hasCE
		if !hasCE && !hasContentType && http2bodyAllowedForStatus(rws.status) && int32(len(p)) > 0 {
			ctype = DetectContentType(p)
		}
		var date []byte
		_ = date
		if _, ok := rws.snapHeader[string("Date")]; !ok {

			date = func() []byte {
				__moxie_recv := func() time.Time {
					__moxie_recv := rws.conn.srv.now()
					return __moxie_recv.UTC()
				}()
				_ = __moxie_recv
				return __moxie_recv.Format(TimeFormat)
			}()
		}
		for _, v := range rws.snapHeader[string("Trailer")] {
			_ = v
			http2foreachHeaderElement(v, rws)
		}

		if _, ok := rws.snapHeader[string("Connection")]; ok {
			v := []byte(rws.snapHeader.Get(moxierun.Lit("Connection")))
			_ = v
			delete(rws.snapHeader, string(moxierun.Lit("Connection")))
			if moxierun.BytesEqual([]byte(v), moxierun.Lit("close")) {
				rws.conn.startGracefulShutdown()
			}
		}
		endStrea2 := (rws.handlerDone && !rws.hasTrailers() && int32(len(p)) == 0) || isHeadResp
		_ = endStrea2
		err = rws.conn.writeHeaders(rws.stream, &http2writeResHeaders{streamID: rws.stream.id, httpResCode: rws.status, h: rws.snapHeader, endStream: endStrea2, contentType: []byte(ctype), contentLength: []byte(clen), date: []byte(date)})
		if err != nil {
			return 0, err
		}
		if endStrea2 {
			return 0, nil
		}
	}
	if isHeadResp {
		return int32(len(p)), nil
	}
	if int32(len(p)) == 0 && !rws.handlerDone {
		return 0, nil
	}

	hasNonemptyTrailers := rws.handlerDone && rws.hasNonemptyTrailers()
	_ = hasNonemptyTrailers
	endStream := rws.handlerDone && !hasNonemptyTrailers
	_ = endStream
	if int32(len(p)) > 0 || endStream {

		if er7 := rws.conn.writeDataFromHandler(rws.stream, p, endStream); er7 != nil {
			return 0, er7
		}
	}
	if hasNonemptyTrailers {

		if int32(len(rws.trailers)) > 1 {
			sorter := &http2sorter{}
			_ = sorter
			sorter.SortStrings(rws.trailers)
			rws.trailers = slices.Compact(rws.trailers)
		}
		err = rws.conn.writeHeaders(rws.stream, &http2writeResHeaders{streamID: rws.stream.id, h: rws.handlerHeader, trailers: rws.trailers, endStream: true})
		return int32(len(p)), err
	}
	return int32(len(p)), nil
}

var http2TrailerPrefix = moxierun.Lit("Trailer:")

func (rws *http2responseWriterState) promoteUndeclaredTrailers() {
	if rws == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2responseWriterState).promoteUndeclaredTrailers called on nil"))
	}

	var trailerKey []byte
	_ = trailerKey
	for _, k := range moxierun.SortedKeys(rws.handlerHeader) {
		_ = k
		vv := rws.handlerHeader[k]
		_ = vv
		if !bytes.HasPrefix([]byte(k), http2TrailerPrefix) {
			continue
		}
		trailerKey = bytes.TrimPrefix([]byte(k), http2TrailerPrefix)
		rws.declareTrailer(trailerKey)
		rws.handlerHeader[string(CanonicalHeaderKey(trailerKey))] = vv
	}

}

func (w *http2responseWriter) SetReadDeadline(deadline time.Time) (rerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2responseWriter).SetReadDeadline called on nil"))
	}
	st := w.rws.stream
	_ = st
	if !deadline.IsZero() && deadline.Before(w.rws.conn.srv.now()) {

		st.onReadTimeout()
		return nil
	}
	w.rws.conn.sendServeMsg(&http2setDeadlineMsg{st: st, deadline: deadline, write: false})
	return nil
}

func (w *http2responseWriter) SetWriteDeadline(deadline time.Time) (rerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2responseWriter).SetWriteDeadline called on nil"))
	}
	st := w.rws.stream
	_ = st
	if !deadline.IsZero() && deadline.Before(w.rws.conn.srv.now()) {

		st.onWriteTimeout()
		return nil
	}
	w.rws.conn.sendServeMsg(&http2setDeadlineMsg{st: st, deadline: deadline, write: true})
	return nil
}

func (w *http2responseWriter) EnableFullDuplex() (rerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2responseWriter).EnableFullDuplex called on nil"))
	}

	return nil
}

func (w *http2responseWriter) Flush() {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2responseWriter).Flush called on nil"))
	}
	w.FlushError()
}

func (w *http2responseWriter) FlushError() (rerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2responseWriter).FlushError called on nil"))
	}
	rws := w.rws
	_ = rws
	if rws == nil {
		moxierun.Fatal(moxierun.Lit("Header called after Handler finished"))
	}
	var err error
	_ = err
	if rws.bw.Buffered() > 0 {
		err = rws.bw.Flush()
	} else {

		_, err = func() (int32, error) {
			__moxie_recv := http2chunkWriter{rws}
			_ = __moxie_recv
			return __moxie_recv.Write(nil)
		}()
		if err == nil {
			{
				__moxie_fired := false
				_ = __moxie_fired
				{
					select {
					case <-rws.stream.cw:
						err = rws.stream.closeErr
						__moxie_fired = true
					default:
					}
					if !__moxie_fired {
						{
						}
					}
				}
			}

		}
	}
	return err
}

func (w *http2responseWriter) CloseNotify() (rbool <-chan bool) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2responseWriter).CloseNotify called on nil"))
	}
	rws := w.rws
	_ = rws
	if rws == nil {
		moxierun.Fatal(moxierun.Lit("CloseNotify called after Handler finished"))
	}
	ch := rws.closeNotifierCh
	_ = ch
	if ch == nil {
		ch = make(chan bool, 1)
		rws.closeNotifierCh = ch
		cw := rws.stream.cw
		_ = cw
		cw.Wait()
		ch <- true
	}
	return ch
}

func (w *http2responseWriter) Header() (rheader Header) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2responseWriter).Header called on nil"))
	}
	rws := w.rws
	_ = rws
	if rws == nil {
		moxierun.Fatal(moxierun.Lit("Header called after Handler finished"))
	}
	if rws.handlerHeader == nil {
		rws.handlerHeader = Header{}
	}
	return rws.handlerHeader
}

func http2checkWriteHeaderCode(code int32) {

	if code < 100 || code > 999 {
		moxierun.Fatal(fmt.Sprintf(moxierun.Lit("invalid WriteHeader code %v"), code))
	}
}

func (w *http2responseWriter) WriteHeader(code int32) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2responseWriter).WriteHeader called on nil"))
	}
	rws := w.rws
	_ = rws
	if rws == nil {
		moxierun.Fatal(moxierun.Lit("WriteHeader called after Handler finished"))
	}
	rws.writeHeader(code)
}

func (rws *http2responseWriterState) writeHeader(code int32) {
	if rws == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2responseWriterState).writeHeader called on nil"))
	}
	if rws.wroteHeader {
		return
	}
	http2checkWriteHeaderCode(code)

	if code >= 100 && code <= 199 {

		h := rws.handlerHeader
		_ = h
		_, cl := h[string("Content-Length")]
		_ = cl
		_, te := h[string("Transfer-Encoding")]
		_ = te
		if cl || te {
			h = h.Clone()
			h.Del(moxierun.Lit("Content-Length"))
			h.Del(moxierun.Lit("Transfer-Encoding"))
		}
		rws.conn.writeHeaders(rws.stream, &http2writeResHeaders{streamID: rws.stream.id, httpResCode: code, h: h, endStream: rws.handlerDone && !rws.hasTrailers()})
		return
	}
	rws.wroteHeader = true
	rws.status = code
	if int32(len(rws.handlerHeader)) > 0 {
		rws.snapHeader = http2cloneHeader(rws.handlerHeader)
	}
}

func http2cloneHeader(h Header) (rheader Header) {
	h2 := Header{}
	_ = h2
	for _, k := range moxierun.SortedKeys(h) {
		_ = k
		vv := h[k]
		_ = vv
		vv2 := make([][]byte, int32(len(vv)))
		_ = vv2
		copy(vv2, vv)
		h2[string(k)] = vv2
	}

	return h2
}

func (w *http2responseWriter) Write(p []byte) (n int32, err error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2responseWriter).Write called on nil"))
	}
	return w.write(int32(len(p)), p, moxierun.Lit(""))
}

func (w *http2responseWriter) WriteString(s []byte) (n int32, err error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2responseWriter).WriteString called on nil"))
	}
	return w.write(int32(len(s)), nil, s)
}

func (w *http2responseWriter) write(lenData int32, dataB []byte, dataS []byte) (n int32, err error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2responseWriter).write called on nil"))
	}
	rws := w.rws
	_ = rws
	if rws == nil {
		moxierun.Fatal(moxierun.Lit("Write called after Handler finished"))
	}
	if !rws.wroteHeader {
		w.WriteHeader(200)
	}
	if !http2bodyAllowedForStatus(rws.status) {
		return 0, ErrBodyNotAllowed
	}
	rws.wroteBytes += int64(int32(len(dataB))) + int64(int32(len(dataS)))
	if rws.sentContentLen != 0 && rws.wroteBytes > rws.sentContentLen {

		return 0, errors.New(moxierun.Lit("http2: handler wrote more than declared Content-Length"))
	}
	if !moxierun.BytesEqual(dataB, nil) {
		return rws.bw.Write(dataB)
	} else {
		return rws.bw.WriteString([]byte(dataS))
	}
	panic("moxie: unreachable")
}

func (w *http2responseWriter) handlerDone() {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2responseWriter).handlerDone called on nil"))
	}
	rws := w.rws
	_ = rws
	rws.handlerDone = true
	w.Flush()
	w.rws = nil
}

func (w *http2responseWriter) Push(target []byte, opts *PushOptions) (rerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2responseWriter).Push called on nil"))
	}
	st := w.rws.stream
	_ = st
	sc := st.sc
	_ = sc
	sc.serveG.checkNotOn()

	if st.isPushed() {
		return http2ErrRecursivePush
	}
	if opts == nil {
		opts = &PushOptions{}
	}

	if int32(len(opts.Method)) == 0 {
		opts.Method = moxierun.Lit("GET")
	}
	if opts.Header == nil {
		opts.Header = Header{}
	}
	wantScheme := moxierun.Lit("http")
	_ = wantScheme
	if w.rws.req.TLS != nil {
		wantScheme = moxierun.Lit("https")
	}

	u, err := url.Parse([]byte(target))
	_ = u
	_ = err
	if err != nil {
		return err
	}
	if int32(len(u.Scheme)) == 0 {
		if !bytes.HasPrefix([]byte(target), moxierun.Lit("/")) {
			return fmt.Errorf(moxierun.Lit("target must be an absolute URL or an absolute path: %q"), target)
		}
		u.Scheme = wantScheme
		u.Host = []byte(w.rws.req.Host)
	} else {
		if !moxierun.BytesEqual([]byte(u.Scheme), wantScheme) {
			return fmt.Errorf(moxierun.Lit("cannot push URL with scheme %q from request with scheme %q"), u.Scheme, wantScheme)
		}
		if int32(len(u.Host)) == 0 {
			return errors.New(moxierun.Lit("URL must have a host"))
		}
	}
	for _, k := range moxierun.SortedKeys(opts.Header) {
		_ = k
		if bytes.HasPrefix([]byte(k), moxierun.Lit(":")) {
			return fmt.Errorf(moxierun.Lit("promised request headers cannot include pseudo header %q"), k)
		}

		if http2asciiEqualFold(k, moxierun.Lit("content-length")) || http2asciiEqualFold(k, moxierun.Lit("content-encoding")) || http2asciiEqualFold(k, moxierun.Lit("trailer")) || http2asciiEqualFold(k, moxierun.Lit("te")) || http2asciiEqualFold(k, moxierun.Lit("expect")) || http2asciiEqualFold(k, moxierun.Lit("host")) {
			return fmt.Errorf(moxierun.Lit("promised request headers cannot include %q"), k)
		}
	}

	if er8 := http2checkValidHTTP2RequestHeaders(opts.Header); er8 != nil {
		return er8
	}

	if !moxierun.BytesEqual([]byte(opts.Method), moxierun.Lit("GET")) && !moxierun.BytesEqual([]byte(opts.Method), moxierun.Lit("HEAD")) {
		return fmt.Errorf(moxierun.Lit("method %q must be GET or HEAD"), opts.Method)
	}
	msg := &http2startPushRequest{parent: st, method: []byte(opts.Method), url: u, header: http2cloneHeader(opts.Header), done: make(chan error, 1)}
	_ = msg
	{
		__moxie_fired := false
		_ = __moxie_fired
		{
			select {
			case <-sc.doneServing:
				return http2errClientDisconnected
				__moxie_fired = true
			default:
			}
			if !__moxie_fired {
				{
					select {
					case <-st.cw:
						return http2errStreamClosed
						__moxie_fired = true
					default:
					}
					if !__moxie_fired {
						{
							select {
							case sc.serveMsgCh <- msg:
								__moxie_fired = true
							default:
							}
							if !__moxie_fired {
								select {
								case <-sc.doneServing:
									return http2errClientDisconnected
								case <-st.cw:
									return http2errStreamClosed
								case sc.serveMsgCh <- msg:
								}
							}
						}
					}
				}
			}
		}
	}
	{
		__moxie_fired := false
		_ = __moxie_fired
		{
			select {
			case <-sc.doneServing:
				return http2errClientDisconnected
				__moxie_fired = true
			default:
			}
			if !__moxie_fired {
				{
					select {
					case <-st.cw:
						return http2errStreamClosed
						__moxie_fired = true
					default:
					}
					if !__moxie_fired {
						{
							select {
							case er9 := <-msg.done:
								return er9
								__moxie_fired = true
							default:
							}
							if !__moxie_fired {
								select {
								case <-sc.doneServing:
									return http2errClientDisconnected
								case <-st.cw:
									return http2errStreamClosed
								case er9 := <-msg.done:
									return er9
								}
							}
						}
					}
				}
			}
		}
		panic("unreachable")
	}
	panic("moxie: unreachable")

}

type http2startPushRequest struct {
	parent *http2stream
	method []byte
	url    *url.URL
	header Header
	done   chan error
}

func (sc *http2serverConn) startPush(msg *http2startPushRequest) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).startPush called on nil"))
	}
	initRequestOnce()
	sc.serveG.check()

	if msg.parent.state != http2stateOpen && msg.parent.state != http2stateHalfClosedRemote {

		msg.done <- http2errStreamClosed
		return
	}

	if !sc.pushEnabled {
		msg.done <- ErrNotSupported
		return
	}

	sc.writeFrame(http2FrameWriteRequest{write: &http2writePushPromise{streamID: msg.parent.id, method: []byte(msg.method), url: msg.url, h: msg.header, allocatePromisedID: &http2pushPromiseAllocator{sc: sc, msg: msg}}, stream: msg.parent, done: msg.done})
}

type http2pushPromiseAllocator struct {
	sc  *http2serverConn
	msg *http2startPushRequest
}

func (a *http2pushPromiseAllocator) allocatePromisedID() (rpromisedID uint32, rerr error) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2pushPromiseAllocator).allocatePromisedID called on nil"))
	}
	sc := a.sc
	_ = sc
	msg := a.msg
	_ = msg
	sc.serveG.check()

	if !sc.pushEnabled {
		return 0, ErrNotSupported
	}

	if sc.curPushedStreams+1 > sc.clientMaxStreams {
		return 0, http2ErrPushLimitReached
	}

	if sc.maxPushPromiseID+2 >= 1<<31 {
		sc.startGracefulShutdownInternal()
		return 0, http2ErrPushLimitReached
	}
	sc.maxPushPromiseID += 2
	promisedID := sc.maxPushPromiseID
	_ = promisedID

	promised := sc.newStream(promisedID, msg.parent.id, http2stateHalfClosedRemote)
	_ = promised
	rw, req, err := sc.newWriterAndRequestNoBody(promised, httpcommon.ServerRequestParam{Method: []byte(msg.method), Scheme: []byte(msg.url.Scheme), Authority: []byte(msg.url.Host), Path: []byte(msg.url.RequestURI()), Header: http2cloneHeader(msg.header)})
	_ = rw
	_ = req
	_ = err

	if err != nil {
		moxierun.Fatal(fmt.Sprintf(moxierun.Lit("newWriterAndRequestNoBody(%+v): %v"), msg.url, err))
	}
	sc.curHandlers++
	sc.runHandler(rw, req, sc.handler)
	return promisedID, nil
}

func http2foreachHeaderElement(v []byte, sink headerSink) {
	v = textproto.TrimString([]byte(v))
	if int32(len(v)) == 0 {
		return
	}
	if !bytes.Contains([]byte(v), moxierun.Lit(",")) {
		sink.declareTrailer(v)
		return
	}
	for _, f := range bytes.Split([]byte(v), moxierun.Lit(",")) {
		_ = f
		if f = textproto.TrimString(f); int32(len(f)) != 0 {
			sink.declareTrailer(f)
		}
	}
}

type headerKeySink struct {
	t Header
}

func (s *headerKeySink) declareTrailer(key []byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*headerKeySink).declareTrailer called on nil"))
	}
	s.t[string(httpcommon.CanonicalHeader([]byte(key)))] = nil
}

func _http2connHeaders() (rbyte [][]byte) {
	return [][]byte{moxierun.Lit("Connection"), moxierun.Lit("Keep-Alive"), moxierun.Lit("Proxy-Connection"), moxierun.Lit("Transfer-Encoding"), moxierun.Lit("Upgrade")}
}

func http2checkValidHTTP2ResponseHeaders(fields []hpack.HeaderField) (rerr error) {
	for _, hf := range fields {
		_ = hf
		for _, k := range _http2connHeaders() {
			_ = k
			if bytes.EqualFold([]byte(hf.Name), []byte(k)) {
				return fmt.Errorf(moxierun.Lit("response header %q is not valid in HTTP/2"), hf.Name)
			}
		}
	}
	return nil
}

func http2checkValidHTTP2RequestHeaders(h Header) (rerr error) {
	http2connHeaders := _http2connHeaders()
	_ = http2connHeaders
	for _, k := range http2connHeaders {
		_ = k
		if _, ok := h[string(k)]; ok {
			return fmt.Errorf(moxierun.Lit("request header %q is not valid in HTTP/2"), k)
		}
	}
	te := h[string("Te")]
	_ = te
	if int32(len(te)) > 0 && (int32(len(te)) > 1 || (!moxierun.BytesEqual(te[0], moxierun.Lit("trailers")) && int32(len(te[0])) != 0)) {
		return errors.New(moxierun.Lit(`request header "TE" may only be "trailers" in HTTP/2`))
	}
	return nil
}

func http2new400Handler(err error) (rh Handler) {
	return func() Handler {
		__moxie_iface_tmp := http2badRequestHandler{err: err}
		return &__moxie_iface_tmp
	}()
}

type http2badRequestHandler struct {
	err error
}

func (h *http2badRequestHandler) ServeHTTP(w ResponseWriter, r *Request) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2badRequestHandler).ServeHTTP called on nil"))
	}
	Error(w, h.err.Error(), StatusBadRequest)
}

func http2h1ServerKeepAlivesDisabled(hs *Server) (rok bool) {
	return !hs.doKeepAlives()
}

func (sc *http2serverConn) countError(name []byte, err error) (rerr error) {
	if sc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2serverConn).countError called on nil"))
	}
	if sc == nil || sc.srv == nil {
		return err
	}
	f := sc.countErrorFunc
	_ = f
	if f == nil {
		return err
	}
	var typ []byte
	_ = typ
	var code http2ErrCode
	_ = code
	switch e := err.(type) {
	case *http2ConnectionError:
		typ = moxierun.Lit("conn")
		code = http2ErrCode((*e))
	case *http2StreamError:
		typ = moxierun.Lit("stream")
		code = http2ErrCode((*e).Code)
	default:
		return err
	}
	http2errCodeName := _http2errCodeName()
	_ = http2errCodeName
	codeStr := []byte(http2errCodeName[code])
	_ = codeStr
	if int32(len(codeStr)) == 0 {
		codeStr = strconv.Itoa(int32(code))
	}
	f(fmt.Sprintf(moxierun.Lit("%s_%s_%s"), typ, codeStr, name))
	return err
}

type http2timer = interface {
	C() <-chan time.Time
	Reset(d time.Duration) bool
	Stop() bool
}

type http2timeTimer struct {
	*time.Timer
}

func (t *http2timeTimer) C() (rtime <-chan time.Time) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2timeTimer).C called on nil"))
	}
	return t.Timer.C
}

var http2transportDefaultConnFlow int32 = 1 << 30

var http2transportDefaultStreamFlow int32 = 4 << 20

var http2defaultUserAgent = moxierun.Lit("Go-http-client/2.0")

var http2initialMaxConcurrentStreams uint32 = 100

var http2defaultMaxConcurrentStreams uint32 = 1000

type http2Transport struct {
	DialTLSContext             func(ctx context.Context, network []byte, addr []byte, cfg *tls.Config) (net.Conn, error)
	DialTLS                    func(network []byte, addr []byte, cfg *tls.Config) (net.Conn, error)
	TLSClientConfig            *tls.Config
	ConnPool                   http2ClientConnPool
	DisableCompression         bool
	AllowHTTP                  bool
	MaxHeaderListSize          uint32
	MaxReadFrameSize           uint32
	MaxDecoderHeaderTableSize  uint32
	MaxEncoderHeaderTableSize  uint32
	StrictMaxConcurrentStreams bool
	IdleConnTimeout            time.Duration
	ReadIdleTimeout            time.Duration
	PingTimeout                time.Duration
	WriteByteTimeout           time.Duration
	CountError                 func(errType []byte)
	t1                         *Transport
	connPoolDone               bool
	connPoolOrDef              http2ClientConnPool
	*http2transportTestHooks
}

type http2transportTestHooks struct {
	newclientconn func(*http2ClientConn)
	group         http2synctestGroupInterface
}

func (t *http2Transport) markNewGoroutine() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Transport).markNewGoroutine called on nil"))
	}
	if t != nil && t.http2transportTestHooks != nil {
		t.http2transportTestHooks.group.Join()
	}
}

func (t *http2Transport) now() (rtime time.Time) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Transport).now called on nil"))
	}
	if t != nil && t.http2transportTestHooks != nil {
		return t.http2transportTestHooks.group.Now()
	}
	return time.Now()
}

func (t *http2Transport) timeSince(when time.Time) (rduration time.Duration) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Transport).timeSince called on nil"))
	}
	if t != nil && t.http2transportTestHooks != nil {
		return func() time.Duration {
			__moxie_recv := t.now()
			_ = __moxie_recv
			return __moxie_recv.Sub(when)
		}()
	}
	return time.Since(when)
}

func (t *http2Transport) newTimer(d time.Duration) (rhttp2timer http2timer) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Transport).newTimer called on nil"))
	}
	if t.http2transportTestHooks != nil {
		return t.http2transportTestHooks.group.NewTimer(d)
	}
	return func() http2timer {
		__moxie_iface_tmp := http2timeTimer{time.NewTimer(d)}
		return &__moxie_iface_tmp
	}()
}

func (t *http2Transport) afterFunc(d time.Duration, owner time.TimerSink, kind int32) (rhttp2timer http2timer) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Transport).afterFunc called on nil"))
	}
	if t.http2transportTestHooks != nil {
		return t.http2transportTestHooks.group.AfterFuncOwner(d, owner, kind)
	}
	return func() http2timer {
		__moxie_iface_tmp := http2timeTimer{time.AfterFuncOwner(d, owner, kind)}
		return &__moxie_iface_tmp
	}()
}

func (t *http2Transport) contextWithTimeout(ctx context.Context, d time.Duration) (rcontext context.Context, rcancelFunc context.CancelFunc) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Transport).contextWithTimeout called on nil"))
	}
	if t.http2transportTestHooks != nil {
		return t.http2transportTestHooks.group.ContextWithTimeout(ctx, d)
	}
	return context.WithTimeout(ctx, d)
}

func (t *http2Transport) maxHeaderListSize() (rn uint32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Transport).maxHeaderListSize called on nil"))
	}
	n := int64(t.MaxHeaderListSize)
	_ = n
	if t.t1 != nil && t.t1.MaxResponseHeaderBytes != 0 {
		n = t.t1.MaxResponseHeaderBytes
		if n > 0 {
			n = http2adjustHTTP1MaxHeaderSize(n)
		}
	}
	if n <= 0 {
		return 10 << 20
	}
	if n >= 0xffffffff {
		return 0
	}
	return uint32(n)
}

func (t *http2Transport) disableCompression() (rok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Transport).disableCompression called on nil"))
	}
	return t.DisableCompression || (t.t1 != nil && t.t1.DisableCompression)
}

func http2ConfigureTransport(t1 *Transport) (rerr error) {
	_, err := http2ConfigureTransports(t1)
	_ = err
	return err
}

func http2ConfigureTransports(t1 *Transport) (rhttp2Transport *http2Transport, rerr error) {
	return http2configureTransports(t1)
}

func http2configureTransports(t1 *Transport) (rhttp2Transport *http2Transport, rerr error) {
	connPool := &http2clientConnPool{}
	_ = connPool
	t2 := &http2Transport{ConnPool: func() http2ClientConnPool {
		__moxie_iface_tmp := http2noDialClientConnPool{connPool}
		return &__moxie_iface_tmp
	}(), t1: t1}
	_ = t2
	connPool.t = t2
	if err := http2registerHTTPSProtocol(t1, http2noDialH2RoundTripper{t2}); err != nil {
		return nil, err
	}
	if t1.TLSClientConfig == nil {
		t1.TLSClientConfig = &tls.Config{}
	}
	if !http2strSliceContains(t1.TLSClientConfig.NextProtos, moxierun.Lit("h2")) {
		t1.TLSClientConfig.NextProtos = moxierun.Push([][]byte{moxierun.Lit("h2")}, t1.TLSClientConfig.NextProtos...)
	}
	if !http2strSliceContains(t1.TLSClientConfig.NextProtos, moxierun.Lit("http/1.1")) {
		t1.TLSClientConfig.NextProtos = moxierun.Push(t1.TLSClientConfig.NextProtos, moxierun.Lit("http/1.1"))
	}
	if t1.TLSNextProto == nil {
		t1.TLSNextProto = map[string]TransportNextProtoHandler{}
	}
	t1.TLSNextProto[string(http2NextProtoTLS)] = &h2TLSUpgrade{connPool: connPool, t2: t2}

	t1.TLSNextProto[string(http2nextProtoUnencryptedHTTP2)] = &h2UnencryptedUpgrade{connPool: connPool, t2: t2}
	return t2, nil
}

func h2upgradeConn(connPool *http2clientConnPool, t2 *http2Transport, scheme []byte, authority []byte, c net.Conn) (ralt RoundTripper) {
	addr := []byte(http2authorityAddr(scheme, authority))
	_ = addr
	if used, err := connPool.addConnIfNeeded(addr, t2, c); err != nil {
		c.Close()
		return func() RoundTripper {
			__moxie_iface_tmp := http2erringRoundTripper{err}
			return &__moxie_iface_tmp
		}()
	} else if !used {

		c.Close()
	}
	if moxierun.BytesEqual([]byte(scheme), moxierun.Lit("http")) {
		return (*http2unencryptedTransport)(t2)
	}
	return t2
}

type h2TLSUpgrade struct {
	connPool *http2clientConnPool
	t2       *http2Transport
}

func (u *h2TLSUpgrade) upgradeNextProto(authority []byte, c *tls.Conn) (ralt RoundTripper) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*h2TLSUpgrade).upgradeNextProto called on nil"))
	}
	return h2upgradeConn(u.connPool, u.t2, moxierun.Lit("https"), authority, c)
}

type h2UnencryptedUpgrade struct {
	connPool *http2clientConnPool
	t2       *http2Transport
}

func (u *h2UnencryptedUpgrade) upgradeNextProto(authority []byte, c *tls.Conn) (ralt RoundTripper) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*h2UnencryptedUpgrade).upgradeNextProto called on nil"))
	}
	nc, err := http2unencryptedNetConnFromTLSConn(c)
	_ = nc
	_ = err
	if err != nil {
		c.Close()
		return func() RoundTripper {
			__moxie_iface_tmp := http2erringRoundTripper{err}
			return &__moxie_iface_tmp
		}()
	}
	return h2upgradeConn(u.connPool, u.t2, moxierun.Lit("http"), authority, nc)
}

type http2unencryptedTransport http2Transport

func (t *http2unencryptedTransport) RoundTrip(req *Request) (rresponse *Response, rerr error) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2unencryptedTransport).RoundTrip called on nil"))
	}
	return func() (*Response, error) {
		__moxie_recv := (*http2Transport)(t)
		_ = __moxie_recv
		return __moxie_recv.RoundTripOpt(req, http2RoundTripOpt{allowHTTP: true})
	}()
}

func (t *http2Transport) connPool() (rhttp2ClientConnPool http2ClientConnPool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Transport).connPool called on nil"))
	}
	if !t.connPoolDone {
		t.connPoolDone = true
		t.initConnPool()
	}
	return t.connPoolOrDef
}

func (t *http2Transport) initConnPool() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Transport).initConnPool called on nil"))
	}
	if t.ConnPool != nil {
		t.connPoolOrDef = t.ConnPool
	} else {
		t.connPoolOrDef = &http2clientConnPool{t: t}
	}
}

type http2ClientConn struct {
	t             *http2Transport
	tconn         net.Conn
	tlsState      *tls.ConnectionState
	atomicReused  uint32
	singleUse     bool
	getConnCalled bool
	readerDone    chan struct {
	}
	readerErr        error
	idleTimeout      time.Duration
	idleTimer        http2timer
	flow             http2outflow
	inflow           http2inflow
	doNotReuse       bool
	closing          bool
	closed           bool
	closedOnIdle     bool
	seenSettings     bool
	seenSettingsChan chan struct {
	}
	wantSettingsAck bool
	goAway          *http2GoAwayFrame
	goAwayDebug     []byte
	streams         map[uint32]*http2clientStream
	streamsReserved int32
	nextStreamID    uint32
	pendingRequests int32
	pings           map[string]chan struct {
	}
	br                          *bufio.Reader
	lastActive                  time.Time
	lastIdle                    time.Time
	maxFrameSize                uint32
	maxConcurrentStreams        uint32
	peerMaxHeaderListSize       uint64
	peerMaxHeaderTableSize      uint32
	initialWindowSize           uint32
	initialStreamRecvWindowSize int32
	readIdleTimeout             time.Duration
	pingTimeout                 time.Duration
	extendedConnectAllowed      bool
	rstStreamPingsBlocked       bool
	pendingResets               int32
	reqHeaderMu                 chan struct {
	}
	bw   *bufio.Writer
	fr   *http2Framer
	werr error
	hbuf bytes.Buffer
	henc *hpack.Encoder
}

type http2clientStream struct {
	cc        *http2ClientConn
	ctx       context.Context
	reqCancel <-chan struct {
	}
	trace         *httptrace.ClientTrace
	ID            uint32
	bufPipe       http2pipe
	requestedGzip bool
	isHead        bool
	abortDone     bool
	abort         chan struct {
	}
	abortErr   error
	peerClosed chan struct {
	}
	donec chan struct {
	}
	on100 chan struct {
	}
	respHeaderRecv chan struct {
	}
	res                  *Response
	flow                 http2outflow
	inflow               http2inflow
	bytesRemain          int64
	readErr              error
	reqBody              io.ReadCloser
	reqBodyContentLength int64
	reqBodyClosed        chan struct {
	}
	sentEndStream   bool
	sentHeaders     bool
	firstByte       bool
	pastHeaders     bool
	pastTrailers    bool
	readClosed      bool
	readAborted     bool
	totalHeaderSize int64
	trailer         Header
	resTrailer      *Header
}

func (cs *http2clientStream) abortStream(err error) {
	if cs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2clientStream).abortStream called on nil"))
	}
	cs.abortStreamLocked(err)
}

func (cs *http2clientStream) abortStreamLocked(err error) {
	if cs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2clientStream).abortStreamLocked called on nil"))
	}
	if !cs.abortDone {
		cs.abortDone = true
		cs.abortErr = err
		close(cs.abort)
	}
	if cs.reqBody != nil {
		cs.closeReqBodyLocked()
	}

}

func (cs *http2clientStream) abortRequestBodyWrite() {
	if cs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2clientStream).abortRequestBodyWrite called on nil"))
	}
	cc := cs.cc
	_ = cc
	_ = cc
	if cs.reqBody != nil && cs.reqBodyClosed == nil {
		cs.closeReqBodyLocked()
	}
}

func (cs *http2clientStream) closeReqBodyLocked() {
	if cs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2clientStream).closeReqBodyLocked called on nil"))
	}
	if cs.reqBodyClosed != nil {
		return
	}
	cs.reqBodyClosed = make(chan struct {
	}, 1)
	reqBodyClosed := cs.reqBodyClosed
	_ = reqBodyClosed
	cs.cc.t.markNewGoroutine()
	cs.reqBody.Close()
	close(reqBodyClosed)
}

type http2stickyErrWriter struct {
	group   http2synctestGroupInterface
	conn    net.Conn
	timeout time.Duration
	err     *error
}

func (sew *http2stickyErrWriter) Write(p []byte) (n int32, err error) {
	if sew == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2stickyErrWriter).Write called on nil"))
	}
	if *sew.err != nil {
		return 0, *sew.err
	}
	n, err = http2writeWithByteTimeout(sew.group, sew.conn, sew.timeout, p)
	*sew.err = err
	return n, err
}

type http2noCachedConnError struct {
}

func (x http2noCachedConnError) IsHTTP2NoCachedConnError() {
}

func (x http2noCachedConnError) Error() (rs string) {
	return string(moxierun.Lit("http2: no cached connection was available"))
}

func (x http2noCachedConnError) String() (rs string) {
	return string(func() string {
		__moxie_recv := http2noCachedConnError{}
		_ = __moxie_recv
		return __moxie_recv.Error()
	}())
}

func http2isNoCachedConnError(err error) (rok bool) {
	_, ok := err.(interface {
		IsHTTP2NoCachedConnError()
	})
	_ = ok

	return ok
}

func http2ErrNoCachedConn() (rerr error) {
	return func() error {
		__moxie_iface := http2noCachedConnError{}
		return &__moxie_iface
	}()
}

type http2RoundTripOpt struct {
	OnlyCachedConn bool
	allowHTTP      bool
}

func (t *http2Transport) RoundTrip(req *Request) (rresponse *Response, rerr error) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Transport).RoundTrip called on nil"))
	}
	return t.RoundTripOpt(req, http2RoundTripOpt{})
}

func http2authorityAddr(scheme []byte, authority []byte) (addr []byte) {
	host, port, err := net.SplitHostPort([]byte(authority))
	_ = host
	_ = port
	_ = err
	if err != nil {

		host = []byte(authority)
		port = moxierun.Lit("")
	}
	if int32(len(port)) == 0 {

		port = moxierun.Lit("443")
		if moxierun.BytesEqual([]byte(scheme), moxierun.Lit("http")) {
			port = moxierun.Lit("80")
		}
	}
	if a, erA := idna.ToASCII(host); erA == nil {
		host = a
	}

	if bytes.HasPrefix(host, moxierun.Lit("[")) && bytes.HasSuffix(host, moxierun.Lit("]")) {
		return []byte(moxierun.ConcatN([][]byte{[]byte(host), moxierun.Lit(":"), []byte(port)}))
	}
	return []byte(net.JoinHostPort(host, port))
}

func (t *http2Transport) RoundTripOpt(req *Request, opt http2RoundTripOpt) (rresponse *Response, rerr error) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Transport).RoundTripOpt called on nil"))
	}
	switch {
	case moxierun.BytesEqual([]byte(req.URL.Scheme), moxierun.Lit("https")):

	case moxierun.BytesEqual([]byte(req.URL.Scheme), moxierun.Lit("http")):
		if !t.AllowHTTP && !opt.allowHTTP {
			return nil, errors.New(moxierun.Lit("http2: unencrypted HTTP/2 not enabled"))
		}
	default:
		return nil, errors.New(moxierun.Lit("http2: unsupported scheme"))
	}
	addr := []byte(http2authorityAddr(req.URL.Scheme, req.URL.Host))
	_ = addr
	for retry := int32(0); ; retry++ {
		cc, err := t.connPool().GetClientConn(req, addr)
		_ = cc
		_ = err
		if err != nil {
			t.vlogf(moxierun.Lit("http2: Transport failed to get client conn for %s: %v"), moxierun.AsStringer(addr), moxierun.AsErrorStringer(err))
			return nil, err
		}
		reused := cc.atomicReused != 0
		_ = reused
		if !reused {
			cc.atomicReused = 1
		}
		http2traceGotConn(req, cc, reused)
		res, err := cc.RoundTrip(req)
		_ = res
		_ = err
		if err != nil && retry <= 6 {
			roundTripErr := err
			_ = roundTripErr
			if req, err = http2shouldRetryRequest(req, err); err == nil {

				if retry == 0 {
					t.vlogf(moxierun.Lit("RoundTrip retrying after failure: %v"), moxierun.AsErrorStringer(roundTripErr))
					continue
				}
				backoff := float64(uint32(1) << (uint32(retry) - 1))
				_ = backoff
				backoff += backoff * (0.1 * mathrand.Float64())
				d := time.Second * time.Duration(backoff)
				_ = d
				tm := t.newTimer(d)
				_ = tm
				{
					__moxie_fired := false
					_ = __moxie_fired
					{
						select {
						case <-tm.C():
							t.vlogf(moxierun.Lit("RoundTrip retrying after failure: %v"), moxierun.AsErrorStringer(roundTripErr))
							continue
							__moxie_fired = true
						default:
						}
						if !__moxie_fired {
							{
								select {
								case <-req.Context().Done():
									tm.Stop()
									err = req.Context().Err()
									__moxie_fired = true
								default:
								}
								if !__moxie_fired {
									select {
									case <-tm.C():
										t.vlogf(moxierun.Lit("RoundTrip retrying after failure: %v"), moxierun.AsErrorStringer(roundTripErr))
										continue
									case <-req.Context().Done():
										tm.Stop()
										err = req.Context().Err()
									}
								}
							}
						}
					}
				}

			}
		}
		if err == http2errClientConnNotEstablished {

			if cc.idleTimer != nil {
				cc.idleTimer.Stop()
			}
			t.connPool().MarkDead(cc)
		}
		if err != nil {
			t.vlogf(moxierun.Lit("RoundTrip failure: %v"), moxierun.AsErrorStringer(err))
			return nil, err
		}
		return res, nil
	}
	panic("moxie: unreachable")
}

func (t *http2Transport) CloseIdleConnections() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Transport).CloseIdleConnections called on nil"))
	}
	if cp, ok := t.connPool().(http2clientConnPoolIdleCloser); ok {
		cp.closeIdleConnections()
	}
}

func http2shouldRetryRequest(req *Request, err error) (rrequest *Request, rerr error) {
	if !http2canRetryError(err) {
		return nil, err
	}

	if req.Body == nil || req.Body == NoBody {
		return req, nil
	}

	if req.GetBody != nil {
		bod3, erB := req.GetBody.getBody()
		_ = bod3
		_ = erB
		if erB != nil {
			return nil, erB
		}
		newReq := *req
		_ = newReq
		newReq.Body = bod3
		return &newReq, nil
	}

	if err == http2errClientConnUnusable {
		return req, nil
	}
	return nil, fmt.Errorf(moxierun.Lit("http2: Transport: cannot retry err [%v] after Request.Body was written; define Request.GetBody to avoid this error"), err)
}

func http2canRetryError(err error) (rok bool) {
	if err == http2errClientConnUnusable || err == http2errClientConnGotGoAway {
		return true
	}
	if se, ok := moxierun.AssertOK[http2StreamError](err); ok {
		if se.Code == http2ErrCodeProtocol && se.Cause == http2errFromPeer {

			return true
		}
		return se.Code == http2ErrCodeRefusedStream
	}
	return false
}

func (t *http2Transport) dialClientConn(ctx context.Context, addr []byte, singleUse bool) (rhttp2ClientConn *http2ClientConn, rerr error) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Transport).dialClientConn called on nil"))
	}
	if t.http2transportTestHooks != nil {
		return t.newClientConn(nil, singleUse)
	}
	host, _, err := net.SplitHostPort([]byte(addr))
	_ = host
	_ = err
	if err != nil {
		return nil, err
	}
	tconn, err := t.dialTLS(ctx, moxierun.Lit("tcp"), addr, t.newTLSConfig(host))
	_ = tconn
	_ = err
	if err != nil {
		return nil, err
	}
	return t.newClientConn(tconn, singleUse)
}

func (t *http2Transport) newTLSConfig(host []byte) (rconfig *tls.Config) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Transport).newTLSConfig called on nil"))
	}
	cfg := &tls.Config{}
	_ = cfg
	if t.TLSClientConfig != nil {
		*cfg = *t.TLSClientConfig.Clone()
	}
	if !http2strSliceContains(cfg.NextProtos, http2NextProtoTLS) {
		cfg.NextProtos = moxierun.Push([][]byte{http2NextProtoTLS}, cfg.NextProtos...)
	}
	if int32(len(cfg.ServerName)) == 0 {
		cfg.ServerName = []byte(host)
	}
	return cfg
}

func (t *http2Transport) dialTLS(ctx context.Context, network []byte, addr []byte, tlsCfg *tls.Config) (rconn net.Conn, rerr error) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Transport).dialTLS called on nil"))
	}
	if t.DialTLSContext != nil {
		return t.DialTLSContext(ctx, []byte(network), []byte(addr), tlsCfg)
	} else if t.DialTLS != nil {
		return t.DialTLS([]byte(network), []byte(addr), tlsCfg)
	}
	tlsCn, err := t.dialTLSWithContext(ctx, network, addr, tlsCfg)
	_ = tlsCn
	_ = err
	if err != nil {
		return nil, err
	}
	state := tlsCn.ConnectionState()
	_ = state
	if p := state.NegotiatedProtocol; !moxierun.BytesEqual(p, http2NextProtoTLS) {
		return nil, fmt.Errorf(moxierun.Lit("http2: unexpected ALPN protocol %q; want %q"), p, http2NextProtoTLS)
	}
	if !state.NegotiatedProtocolIsMutual {
		return nil, errors.New(moxierun.Lit("http2: could not negotiate protocol mutually"))
	}
	return tlsCn, nil
}

func (t *http2Transport) disableKeepAlives() (rok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Transport).disableKeepAlives called on nil"))
	}
	return t.t1 != nil && t.t1.DisableKeepAlives
}

func (t *http2Transport) expectContinueTimeout() (rduration time.Duration) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Transport).expectContinueTimeout called on nil"))
	}
	if t.t1 == nil {
		return 0
	}
	return t.t1.ExpectContinueTimeout
}

func (t *http2Transport) NewClientConn(c net.Conn) (rhttp2ClientConn *http2ClientConn, rerr error) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Transport).NewClientConn called on nil"))
	}
	return t.newClientConn(c, t.disableKeepAlives())
}

func (t *http2Transport) newClientConn(c net.Conn, singleUse bool) (rhttp2ClientConn *http2ClientConn, rerr error) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Transport).newClientConn called on nil"))
	}
	conf := http2configFromTransport(t)
	_ = conf
	cc := &http2ClientConn{t: t, tconn: c, readerDone: make(chan struct {
	}, 1), nextStreamID: 1, maxFrameSize: 16 << 10, initialWindowSize: 65535, initialStreamRecvWindowSize: conf.MaxUploadBufferPerStream, maxConcurrentStreams: http2initialMaxConcurrentStreams, peerMaxHeaderListSize: 0xffffffffffffffff, streams: map[uint32]*http2clientStream{}, singleUse: singleUse, seenSettingsChan: make(chan struct {
	}, 1), wantSettingsAck: true, readIdleTimeout: conf.SendPingTimeout, pingTimeout: conf.PingTimeout, pings: map[string]chan struct {
	}{}, reqHeaderMu: make(chan struct {
	}, 1), lastActive: t.now()}
	_ = cc

	var group http2synctestGroupInterface
	_ = group
	if t.http2transportTestHooks != nil {
		t.markNewGoroutine()
		t.http2transportTestHooks.newclientconn(cc)
		c = cc.tconn
		group = t.group
	}
	if http2VerboseLogs {
		t.vlogf(moxierun.Lit("http2: Transport creating client conn to %v"), c.RemoteAddr())
	}
	cc.flow.add(int32(http2initialWindowSize))

	cc.bw = bufio.NewWriter(func() io.Writer {
		__moxie_iface_tmp := http2stickyErrWriter{group: group, conn: c, timeout: conf.WriteByteTimeout, err: &cc.werr}
		return &__moxie_iface_tmp
	}())
	cc.br = bufio.NewReader(c)
	cc.fr = http2NewFramer(cc.bw, cc.br)
	cc.fr.SetMaxReadFrameSize(conf.MaxReadFrameSize)
	if t.CountError != nil {
		cc.fr.countError = t.CountError
	}
	maxHeaderTableSize := conf.MaxDecoderHeaderTableSize
	_ = maxHeaderTableSize
	cc.fr.ReadMetaHeaders = hpack.NewDecoder(maxHeaderTableSize, func() hpack.FieldSink {
		__moxie_iface_tmp := hpack.DiscardFields{}
		return &__moxie_iface_tmp
	}())
	cc.fr.MaxHeaderListSize = t.maxHeaderListSize()
	cc.henc = hpack.NewEncoder(&cc.hbuf)
	cc.henc.SetMaxDynamicTableSizeLimit(conf.MaxEncoderHeaderTableSize)
	cc.peerMaxHeaderTableSize = http2initialHeaderTableSize
	if cs, ok := c.(http2connectionStater); ok {
		state := cs.ConnectionState()
		_ = state
		cc.tlsState = &state
	}
	initialSettings := []http2Setting{{ID: http2SettingEnablePush, Val: 0}, {ID: http2SettingInitialWindowSize, Val: uint32(cc.initialStreamRecvWindowSize)}}
	_ = initialSettings
	initialSettings = moxierun.Push(initialSettings, http2Setting{ID: http2SettingMaxFrameSize, Val: conf.MaxReadFrameSize})
	if maxHdr := t.maxHeaderListSize(); maxHdr != 0 {
		initialSettings = moxierun.Push(initialSettings, http2Setting{ID: http2SettingMaxHeaderListSize, Val: maxHdr})
	}
	if maxHeaderTableSize != http2initialHeaderTableSize {
		initialSettings = moxierun.Push(initialSettings, http2Setting{ID: http2SettingHeaderTableSize, Val: maxHeaderTableSize})
	}
	cc.bw.Write(http2ClientPreface)
	cc.fr.WriteSettings(initialSettings...)
	cc.fr.WriteWindowUpdate(0, uint32(conf.MaxUploadBufferPerConnection))
	cc.inflow.init(conf.MaxUploadBufferPerConnection + http2initialWindowSize)
	cc.bw.Flush()
	if cc.werr != nil {
		cc.Close()
		return nil, cc.werr
	}

	if d := t.idleConnTimeout(); d != 0 {
		cc.idleTimeout = d
		cc.idleTimer = t.afterFunc(d, cc, http2timerClientIdle)
	}
	cc.readLoop()
	return cc, nil
}

func (cc *http2ClientConn) healthCheck() {
	if cc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2ClientConn).healthCheck called on nil"))
	}
	pingTimeout := cc.pingTimeout
	_ = pingTimeout

	ctx, cancel := cc.t.contextWithTimeout(context.Background(), pingTimeout)
	_ = ctx
	_ = cancel
	defer cancel.Cancel()
	cc.vlogf(moxierun.Lit("http2: Transport sending health check"))
	err := cc.Ping(ctx)
	_ = err
	if err != nil {
		cc.vlogf(moxierun.Lit("http2: Transport health check failure: %v"), moxierun.AsErrorStringer(err))
		cc.closeForLostPing()
	} else {
		cc.vlogf(moxierun.Lit("http2: Transport health check success"))
	}
}

func (cc *http2ClientConn) SetDoNotReuse() {
	if cc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2ClientConn).SetDoNotReuse called on nil"))
	}
	cc.doNotReuse = true
}

func (cc *http2ClientConn) setGoAway(f *http2GoAwayFrame) {
	if cc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2ClientConn).setGoAway called on nil"))
	}
	old := cc.goAway
	_ = old
	cc.goAway = f

	if int32(len(cc.goAwayDebug)) == 0 {
		cc.goAwayDebug = f.DebugData()
	}
	if old != nil && old.ErrCode != http2ErrCodeNo {
		cc.goAway.ErrCode = old.ErrCode
	}
	last := f.LastStreamID
	_ = last
	for _, streamID := range moxierun.SortedKeys(cc.streams) {
		_ = streamID
		cs := cc.streams[streamID]
		_ = cs
		if streamID <= last {

			continue
		}
		if streamID == 1 && cc.goAway.ErrCode != http2ErrCodeNo {

			cs.abortStreamLocked(fmt.Errorf(moxierun.Lit("http2: Transport received GOAWAY from server ErrCode:%v"), cc.goAway.ErrCode))
		} else {

			cs.abortStreamLocked(http2errClientConnGotGoAway)
		}
	}

}

func (cc *http2ClientConn) CanTakeNewRequest() (rok bool) {
	if cc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2ClientConn).CanTakeNewRequest called on nil"))
	}
	return cc.canTakeNewRequestLocked()
}

func (cc *http2ClientConn) ReserveNewRequest() (rok bool) {
	if cc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2ClientConn).ReserveNewRequest called on nil"))
	}
	if st := cc.idleStateLocked(); !st.canTakeNewRequest {
		return false
	}
	cc.streamsReserved++
	return true
}

type http2ClientConnState struct {
	Closed               bool
	Closing              bool
	StreamsActive        int32
	StreamsReserved      int32
	StreamsPending       int32
	MaxConcurrentStreams uint32
	LastIdle             time.Time
}

func (cc *http2ClientConn) State() (rhttp2ClientConnState http2ClientConnState) {
	if cc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2ClientConn).State called on nil"))
	}
	maxConcurrent := cc.maxConcurrentStreams
	_ = maxConcurrent
	if !cc.seenSettings {
		maxConcurrent = 0
	}
	return http2ClientConnState{Closed: cc.closed, Closing: cc.closing || cc.singleUse || cc.doNotReuse || cc.goAway != nil, StreamsActive: int32(len(cc.streams)) + cc.pendingResets, StreamsReserved: cc.streamsReserved, StreamsPending: cc.pendingRequests, LastIdle: cc.lastIdle, MaxConcurrentStreams: maxConcurrent}
}

type http2clientConnIdleState struct {
	canTakeNewRequest bool
}

func (cc *http2ClientConn) idleState() (rhttp2clientConnIdleState http2clientConnIdleState) {
	if cc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2ClientConn).idleState called on nil"))
	}
	return cc.idleStateLocked()
}

func (cc *http2ClientConn) idleStateLocked() (st http2clientConnIdleState) {
	if cc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2ClientConn).idleStateLocked called on nil"))
	}
	if cc.singleUse && cc.nextStreamID > 1 {
		return
	}
	var maxConcurrentOkay bool
	_ = maxConcurrentOkay
	if cc.t.StrictMaxConcurrentStreams {

		maxConcurrentOkay = true
	} else {

		maxConcurrentOkay = cc.currentRequestCountLocked() < int32(cc.maxConcurrentStreams)
	}
	st.canTakeNewRequest = cc.goAway == nil && !cc.closed && !cc.closing && maxConcurrentOkay && !cc.doNotReuse && int64(cc.nextStreamID)+2*int64(cc.pendingRequests) < int64(math.MaxInt32) && !cc.tooIdleLocked()

	if cc.nextStreamID == 1 && cc.streamsReserved == 0 && cc.closed && !cc.closedOnIdle {
		st.canTakeNewRequest = true
	}
	return
}

func (cc *http2ClientConn) currentRequestCountLocked() (rn int32) {
	if cc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2ClientConn).currentRequestCountLocked called on nil"))
	}
	return int32(len(cc.streams)) + cc.streamsReserved + cc.pendingResets
}

func (cc *http2ClientConn) canTakeNewRequestLocked() (rok bool) {
	if cc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2ClientConn).canTakeNewRequestLocked called on nil"))
	}
	st := cc.idleStateLocked()
	_ = st
	return st.canTakeNewRequest
}

func (cc *http2ClientConn) tooIdleLocked() (rok bool) {
	if cc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2ClientConn).tooIdleLocked called on nil"))
	}

	return cc.idleTimeout != 0 && !cc.lastIdle.IsZero() && cc.t.timeSince(cc.lastIdle.Round(0)) > cc.idleTimeout
}

func (cc *http2ClientConn) onIdleTimeout() {
	if cc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2ClientConn).onIdleTimeout called on nil"))
	}
	cc.closeIfIdle()
}

func (cc *http2ClientConn) closeConn() {
	if cc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2ClientConn).closeConn called on nil"))
	}
	t := time.AfterFuncOwner(250*time.Millisecond, cc, http2timerClientForceClose)
	_ = t
	defer t.Stop()
	cc.tconn.Close()
}

func (cc *http2ClientConn) forceCloseConn() {
	if cc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2ClientConn).forceCloseConn called on nil"))
	}
	tc, ok := cc.tconn.(*tls.Conn)
	_ = tc
	_ = ok
	if !ok {
		return
	}
	if nc := tc.NetConn(); nc != nil {
		nc.Close()
	}
}

func (cc *http2ClientConn) closeIfIdle() {
	if cc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2ClientConn).closeIfIdle called on nil"))
	}
	if int32(len(cc.streams)) > 0 || cc.streamsReserved > 0 {
		return
	}
	cc.closed = true
	cc.closedOnIdle = true
	nextID := cc.nextStreamID
	_ = nextID

	if http2VerboseLogs {
		cc.vlogf(moxierun.Lit("http2: Transport closing idle conn (forSingleUse=%v, maxStream=%v)"), moxierun.AsStringerBool(cc.singleUse), moxierun.AsStringerUint32(nextID-2))
	}
	cc.closeConn()
}

func (cc *http2ClientConn) isDoNotReuseAndIdle() (rok bool) {
	if cc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2ClientConn).isDoNotReuseAndIdle called on nil"))
	}
	return cc.doNotReuse && int32(len(cc.streams)) == 0
}

func (cc *http2ClientConn) Shutdown(ctx context.Context) (rerr error) {
	if cc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2ClientConn).Shutdown called on nil"))
	}
	if err := cc.sendGoAway(); err != nil {
		return err
	}

	if int32(len(cc.streams)) == 0 || cc.closed {
		cc.closed = true
		cc.closeConn()
		return nil
	}
	{
		__moxie_fired := false
		_ = __moxie_fired
		{
			select {
			case <-ctx.Done():
				return ctx.Err()
				__moxie_fired = true
			default:
			}
			if !__moxie_fired {
				{

					cc.closed = true
					cc.closeConn()
					return nil
				}
			}
		}
	}
	panic("moxie: unreachable")

}

func (cc *http2ClientConn) sendGoAway() (rerr error) {
	if cc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2ClientConn).sendGoAway called on nil"))
	}
	closing := cc.closing
	_ = closing
	cc.closing = true
	maxStreamID := cc.nextStreamID
	_ = maxStreamID
	if closing {

		return nil
	}

	if err := cc.fr.WriteGoAway(maxStreamID, http2ErrCodeNo, nil); err != nil {
		return err
	}
	if err := cc.bw.Flush(); err != nil {
		return err
	}

	return nil
}

func (cc *http2ClientConn) closeForError(err error) {
	if cc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2ClientConn).closeForError called on nil"))
	}
	cc.closed = true
	for _, __moxie_key := range moxierun.SortedKeys(cc.streams) {
		_ = __moxie_key
		cs := cc.streams[__moxie_key]
		_ = cs
		cs.abortStreamLocked(err)
	}
	cc.closeConn()
}

func (cc *http2ClientConn) Close() (rerr error) {
	if cc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2ClientConn).Close called on nil"))
	}
	err := errors.New(moxierun.Lit("http2: client connection force closed via ClientConn.Close"))
	_ = err
	cc.closeForError(err)
	return nil
}

func (cc *http2ClientConn) closeForLostPing() {
	if cc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2ClientConn).closeForLostPing called on nil"))
	}
	err := errors.New(moxierun.Lit("http2: client connection lost"))
	_ = err
	if f := cc.t.CountError; f != nil {
		f(moxierun.Lit("conn_close_lost_ping"))
	}
	cc.closeForError(err)
}

var http2errRequestCanceled error

var errRequestCanceled error

func (cc *http2ClientConn) responseHeaderTimeout() (rduration time.Duration) {
	if cc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2ClientConn).responseHeaderTimeout called on nil"))
	}
	if cc.t.t1 != nil {
		return cc.t.t1.ResponseHeaderTimeout
	}

	return 0
}

func http2actualContentLength(req *Request) (rn int64) {
	if req.Body == nil || req.Body == NoBody {
		return 0
	}
	if req.ContentLength != 0 {
		return req.ContentLength
	}
	return -1
}

func (cc *http2ClientConn) decrStreamReservations() {
	if cc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2ClientConn).decrStreamReservations called on nil"))
	}
	cc.decrStreamReservationsLocked()
}

func (cc *http2ClientConn) decrStreamReservationsLocked() {
	if cc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2ClientConn).decrStreamReservationsLocked called on nil"))
	}
	if cc.streamsReserved > 0 {
		cc.streamsReserved--
	}
}

func (cc *http2ClientConn) RoundTrip(req *Request) (rresponse *Response, rerr error) {
	if cc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2ClientConn).RoundTrip called on nil"))
	}
	return cc.roundTrip(req, nil)
}

func (cc *http2ClientConn) roundTrip(req *Request, streamf func(*http2clientStream)) (rresponse *Response, rerr error) {
	if cc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2ClientConn).roundTrip called on nil"))
	}
	ctx := req.Context()
	_ = ctx
	cs := &http2clientStream{cc: cc, ctx: ctx, reqCancel: req.Cancel, isHead: moxierun.BytesEqual([]byte(req.Method), moxierun.Lit("HEAD")), reqBody: req.Body, reqBodyContentLength: http2actualContentLength(req), trace: req.ClientTrace(), peerClosed: make(chan struct {
	}, 1), abort: make(chan struct {
	}, 1), respHeaderRecv: make(chan struct {
	}, 1), donec: make(chan struct {
	}, 1)}
	_ = cs
	cs.requestedGzip = httpcommon.IsRequestGzip([]byte(req.Method), req.Header, cc.t.disableCompression())
	cs.doRequest(req, streamf)
	cancelRequest := func(cs *http2clientStream, err error) error {
		bodyClosed := cs.reqBodyClosed
		_ = bodyClosed

		if bodyClosed != nil {
			<-bodyClosed
		}
		return err
	}
	_ = cancelRequest
	for {
		{
			__moxie_fired := false
			_ = __moxie_fired
			{
				select {
				case <-cs.respHeaderRecv:
					return cs.handleResponseHeaders(req)
					__moxie_fired = true
				default:
				}
				if !__moxie_fired {
					{
						select {
						case <-cs.abort:
							{
								__moxie_fired := false
								_ = __moxie_fired
								_ = __moxie_fired
								{
									select {
									case <-cs.respHeaderRecv:

										return cs.handleResponseHeaders(req)
										__moxie_fired = true
									default:
									}
									if !__moxie_fired {
										{

											cs.waitDone()
											return nil, cs.abortErr
										}
									}
								}
							}
							__moxie_fired = true
						default:
						}
						if !__moxie_fired {
							{
								select {
								case <-ctx.Done():
									err := ctx.Err()
									cs.abortStream(err)
									return nil, cancelRequest(cs, err)
									__moxie_fired = true
								default:
								}
								if !__moxie_fired {
									{
										select {
										case <-cs.reqCancel:
											cs.abortStream(http2errRequestCanceled)
											return nil, cancelRequest(cs, http2errRequestCanceled)
											__moxie_fired = true
										default:
										}
										if !__moxie_fired {
											select {
											case <-cs.respHeaderRecv:
												return cs.handleResponseHeaders(req)
											case <-cs.abort:
												{
													__moxie_fired := false
													_ = __moxie_fired
													_ = __moxie_fired
													{
														select {
														case <-cs.respHeaderRecv:

															return cs.handleResponseHeaders(req)
															__moxie_fired = true
														default:
														}
														if !__moxie_fired {
															{

																cs.waitDone()
																return nil, cs.abortErr
															}
														}
													}
												}
											case <-ctx.Done():
												err := ctx.Err()
												cs.abortStream(err)
												return nil, cancelRequest(cs, err)
											case <-cs.reqCancel:
												cs.abortStream(http2errRequestCanceled)
												return nil, cancelRequest(cs, http2errRequestCanceled)
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}

	}
	panic("moxie: unreachable")
}

func (cs *http2clientStream) waitDone() (rerr error) {
	if cs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2clientStream).waitDone called on nil"))
	}
	{
		__moxie_fired := false
		_ = __moxie_fired
		{
			select {
			case <-cs.donec:
				return nil
				__moxie_fired = true
			default:
			}
			if !__moxie_fired {
				{
					select {
					case <-cs.ctx.Done():
						return cs.ctx.Err()
						__moxie_fired = true
					default:
					}
					if !__moxie_fired {
						{
							select {
							case <-cs.reqCancel:
								return http2errRequestCanceled
								__moxie_fired = true
							default:
							}
							if !__moxie_fired {
								select {
								case <-cs.donec:
									return nil
								case <-cs.ctx.Done():
									return cs.ctx.Err()
								case <-cs.reqCancel:
									return http2errRequestCanceled
								}
							}
						}
					}
				}
			}
		}
		panic("unreachable")
	}
	panic("moxie: unreachable")

}

func (cs *http2clientStream) handleResponseHeaders(req *Request) (rres *Response, rerr error) {
	if cs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2clientStream).handleResponseHeaders called on nil"))
	}
	res := cs.res
	_ = res
	if res.StatusCode > 299 {

		cs.abortRequestBodyWrite()
	}
	res.Request = req
	res.TLS = cs.cc.tlsState
	if res.Body == _http2noBody() && http2actualContentLength(req) == 0 {

		if err := cs.waitDone(); err != nil {
			return nil, err
		}
	}
	return res, nil
}

func (cs *http2clientStream) doRequest(req *Request, streamf func(*http2clientStream)) {
	if cs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2clientStream).doRequest called on nil"))
	}
	cs.cc.t.markNewGoroutine()
	err := cs.writeRequest(req, streamf)
	_ = err
	cs.cleanupWriteRequest(err)
}

var http2errExtendedConnectNotSupported error

func (cs *http2clientStream) writeRequest(req *Request, streamf func(*http2clientStream)) (err error) {
	if cs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2clientStream).writeRequest called on nil"))
	}
	cc := cs.cc
	_ = cc
	ctx := cs.ctx
	_ = ctx

	var isExtendedConnect bool
	_ = isExtendedConnect
	if moxierun.BytesEqual([]byte(req.Method), moxierun.Lit("CONNECT")) && int32(len(req.Header.Get(moxierun.Lit(":protocol")))) != 0 {
		isExtendedConnect = true
	}

	if cc.reqHeaderMu == nil {
		moxierun.Fatal(moxierun.Lit("RoundTrip on uninitialized ClientConn"))
	}
	if isExtendedConnect {
		{
			__moxie_fired := false
			_ = __moxie_fired
			{
				select {
				case <-cs.reqCancel:
					return http2errRequestCanceled
					__moxie_fired = true
				default:
				}
				if !__moxie_fired {
					{
						select {
						case <-ctx.Done():
							return ctx.Err()
							__moxie_fired = true
						default:
						}
						if !__moxie_fired {
							{
								select {
								case <-cc.seenSettingsChan:
									if !cc.extendedConnectAllowed {
										return http2errExtendedConnectNotSupported
									}
									__moxie_fired = true
								default:
								}
								if !__moxie_fired {
									select {
									case <-cs.reqCancel:
										return http2errRequestCanceled
									case <-ctx.Done():
										return ctx.Err()
									case <-cc.seenSettingsChan:
										if !cc.extendedConnectAllowed {
											return http2errExtendedConnectNotSupported
										}
									}
								}
							}
						}
					}
				}
			}
		}

	}
	{
		__moxie_fired := false
		_ = __moxie_fired
		{
			select {
			case cc.reqHeaderMu <- struct {
			}{}:
				__moxie_fired = true
			default:
			}
			if !__moxie_fired {
				{
					select {
					case <-cs.reqCancel:
						return http2errRequestCanceled
						__moxie_fired = true
					default:
					}
					if !__moxie_fired {
						{
							select {
							case <-ctx.Done():
								return ctx.Err()
								__moxie_fired = true
							default:
							}
							if !__moxie_fired {
								select {
								case cc.reqHeaderMu <- struct {
								}{}:
								case <-cs.reqCancel:
									return http2errRequestCanceled
								case <-ctx.Done():
									return ctx.Err()
								}
							}
						}
					}
				}
			}
		}
	}

	if cc.idleTimer != nil {
		cc.idleTimer.Stop()
	}
	cc.decrStreamReservationsLocked()
	if erC := cc.awaitOpenSlotForStreamLocked(cs); erC != nil {
		<-cc.reqHeaderMu
		return erC
	}
	cc.addStreamLocked(cs)
	if http2isConnectionCloseRequest(req) {
		cc.doNotReuse = true
	}
	if streamf != nil {
		streamf(cs)
	}
	continueTimeout := cc.t.expectContinueTimeout()
	_ = continueTimeout
	if continueTimeout != 0 {
		if !httpguts.HeaderValuesContainsToken(req.Header[string("Expect")], moxierun.Lit("100-continue")) {
			continueTimeout = 0
		} else {
			cs.on100 = make(chan struct {
			}, 1)
		}
	}

	err = cs.encodeAndWriteHeaders(req)
	<-cc.reqHeaderMu
	if err != nil {
		return err
	}
	hasBody := cs.reqBodyContentLength != 0
	_ = hasBody
	if !hasBody {
		cs.sentEndStream = true
	} else {
		if continueTimeout != 0 {
			http2traceWait100Continue(cs.trace)
			timer := time.NewTimer(continueTimeout)
			_ = timer
			{
				__moxie_fired := false
				_ = __moxie_fired
				{
					select {
					case <-timer.C:
						err = nil
						__moxie_fired = true
					default:
					}
					if !__moxie_fired {
						{
							select {
							case <-cs.on100:
								err = nil
								__moxie_fired = true
							default:
							}
							if !__moxie_fired {
								{
									select {
									case <-cs.abort:
										err = cs.abortErr
										__moxie_fired = true
									default:
									}
									if !__moxie_fired {
										{
											select {
											case <-ctx.Done():
												err = ctx.Err()
												__moxie_fired = true
											default:
											}
											if !__moxie_fired {
												{
													select {
													case <-cs.reqCancel:
														err = http2errRequestCanceled
														__moxie_fired = true
													default:
													}
													if !__moxie_fired {
														select {
														case <-timer.C:
															err = nil
														case <-cs.on100:
															err = nil
														case <-cs.abort:
															err = cs.abortErr
														case <-ctx.Done():
															err = ctx.Err()
														case <-cs.reqCancel:
															err = http2errRequestCanceled
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}

			timer.Stop()
			if err != nil {
				http2traceWroteRequest(cs.trace, err)
				return err
			}
		}
		if err = cs.writeRequestBody(req); err != nil {
			if err != http2errStopReqBodyWrite {
				http2traceWroteRequest(cs.trace, err)
				return err
			}
		} else {
			cs.sentEndStream = true
		}
	}
	http2traceWroteRequest(cs.trace, err)
	var respHeaderTimer <-chan time.Time
	_ = respHeaderTimer
	var respHeaderRecv chan struct {
	}
	_ = respHeaderRecv
	if d := cc.responseHeaderTimeout(); d != 0 {
		timer := cc.t.newTimer(d)
		_ = timer
		defer timer.Stop()
		respHeaderTimer = timer.C()
		respHeaderRecv = cs.respHeaderRecv
	}

	for {
		{
			__moxie_fired := false
			_ = __moxie_fired
			{
				select {
				case <-cs.peerClosed:
					return nil
					__moxie_fired = true
				default:
				}
				if !__moxie_fired {
					{
						select {
						case <-respHeaderTimer:
							return http2errTimeout()
							__moxie_fired = true
						default:
						}
						if !__moxie_fired {
							{
								select {
								case <-respHeaderRecv:
									respHeaderRecv = nil
									respHeaderTimer = nil
									__moxie_fired = true
								default:
								}
								if !__moxie_fired {
									{
										select {
										case <-cs.abort:
											return cs.abortErr
											__moxie_fired = true
										default:
										}
										if !__moxie_fired {
											{
												select {
												case <-ctx.Done():
													return ctx.Err()
													__moxie_fired = true
												default:
												}
												if !__moxie_fired {
													{
														select {
														case <-cs.reqCancel:
															return http2errRequestCanceled
															__moxie_fired = true
														default:
														}
														if !__moxie_fired {
															select {
															case <-cs.peerClosed:
																return nil
															case <-respHeaderTimer:
																return http2errTimeout()
															case <-respHeaderRecv:
																respHeaderRecv = nil
																respHeaderTimer = nil
															case <-cs.abort:
																return cs.abortErr
															case <-ctx.Done():
																return ctx.Err()
															case <-cs.reqCancel:
																return http2errRequestCanceled
															}
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}

	}
	panic("moxie: unreachable")
}

func (cs *http2clientStream) encodeAndWriteHeaders(req *Request) (rerr error) {
	if cs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2clientStream).encodeAndWriteHeaders called on nil"))
	}
	cc := cs.cc
	_ = cc
	ctx := cs.ctx
	_ = ctx
	{
		__moxie_fired := false
		_ = __moxie_fired
		{
			select {
			case <-cs.abort:
				return cs.abortErr
				__moxie_fired = true
			default:
			}
			if !__moxie_fired {
				{
					select {
					case <-ctx.Done():
						return ctx.Err()
						__moxie_fired = true
					default:
					}
					if !__moxie_fired {
						{
							select {
							case <-cs.reqCancel:
								return http2errRequestCanceled
								__moxie_fired = true
							default:
							}
							if !__moxie_fired {
								{
								}
							}
						}
					}
				}
			}
		}
	}

	cc.hbuf.Reset()
	res, err := http2encodeRequestHeaders(req, cs.requestedGzip, cc.peerMaxHeaderListSize, cc)
	_ = res
	_ = err
	if err != nil {
		return fmt.Errorf(moxierun.Lit("http2: %w"), err)
	}
	hdrs := cc.hbuf.Bytes()
	_ = hdrs

	endStream := !res.HasBody && !res.HasTrailers
	_ = endStream
	cs.sentHeaders = true
	err = cc.writeHeaders(cs.ID, endStream, int32(cc.maxFrameSize), hdrs)
	http2traceWroteHeaders(cs.trace)
	return err
}

func http2encodeRequestHeaders(req *Request, addGzipHeader bool, peerMaxHeaderListSize uint64, sink httpcommon.HeaderSink) (rencodeHeadersResult httpcommon.EncodeHeadersResult, rerr error) {
	return httpcommon.EncodeHeaders(req.ClientTrace(), httpcommon.EncodeHeadersParam{Request: httpcommon.Request{Header: req.Header, Trailer: req.Trailer, URL: req.URL, Host: []byte(req.Host), Method: []byte(req.Method), ActualContentLength: http2actualContentLength(req)}, AddGzipHeader: addGzipHeader, PeerMaxHeaderListSize: peerMaxHeaderListSize, DefaultUserAgent: http2defaultUserAgent}, sink)
}

func (cs *http2clientStream) cleanupWriteRequest(err error) {
	if cs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2clientStream).cleanupWriteRequest called on nil"))
	}
	cc := cs.cc
	_ = cc
	if cs.ID == 0 {

		cc.decrStreamReservations()
	}

	mustCloseBody := false
	_ = mustCloseBody
	if cs.reqBody != nil && cs.reqBodyClosed == nil {
		mustCloseBody = true
		cs.reqBodyClosed = make(chan struct {
		}, 1)
	}
	bodyClosed := cs.reqBodyClosed
	_ = bodyClosed
	closeOnIdle := cc.singleUse || cc.doNotReuse || cc.t.disableKeepAlives() || cc.goAway != nil
	_ = closeOnIdle
	if mustCloseBody {
		cs.reqBody.Close()
		close(bodyClosed)
	}
	if bodyClosed != nil {
		<-bodyClosed
	}
	if err != nil && cs.sentEndStream {
		{
			__moxie_fired := false
			_ = __moxie_fired
			{
				select {
				case <-cs.peerClosed:
					err = nil
					__moxie_fired = true
				default:
				}
				if !__moxie_fired {
					{
					}
				}
			}
		}

	}
	if err != nil {
		cs.abortStream(err)
		if cs.sentHeaders {
			if se, ok := moxierun.AssertOK[http2StreamError](err); ok {
				if se.Cause != http2errFromPeer {
					cc.writeStreamReset(cs.ID, se.Code, false, err)
				}
			} else {

				ping := false
				_ = ping
				if !closeOnIdle {

					if !cc.rstStreamPingsBlocked {
						if cc.pendingResets == 0 {
							ping = true
						}
						cc.pendingResets++
					}
				}
				cc.writeStreamReset(cs.ID, http2ErrCodeCancel, ping, err)
			}
		}
		cs.bufPipe.CloseWithError(err)
	} else {
		if cs.sentHeaders && !cs.sentEndStream {
			cc.writeStreamReset(cs.ID, http2ErrCodeNo, false, nil)
		}
		cs.bufPipe.CloseWithError(http2errRequestCanceled)
	}
	if cs.ID != 0 {
		cc.forgetStreamID(cs.ID)
	}
	werr := cc.werr
	_ = werr
	if werr != nil {
		cc.Close()
	}
	close(cs.donec)
}

func (cc *http2ClientConn) awaitOpenSlotForStreamLocked(cs *http2clientStream) (rerr error) {
	if cc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2ClientConn).awaitOpenSlotForStreamLocked called on nil"))
	}
	for {
		if cc.closed && cc.nextStreamID == 1 && cc.streamsReserved == 0 {

			return http2errClientConnNotEstablished
		}
		cc.lastActive = cc.t.now()
		if cc.closed || !cc.canTakeNewRequestLocked() {
			return http2errClientConnUnusable
		}
		cc.lastIdle = time.Time{}
		if cc.currentRequestCountLocked() < int32(cc.maxConcurrentStreams) {
			return nil
		}

		return http2errClientConnUnusable
	}
	panic("moxie: unreachable")
}

func (cc *http2ClientConn) writeHeaders(streamID uint32, endStream bool, maxFrameSize int32, hdrs []byte) (rerr error) {
	if cc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2ClientConn).writeHeaders called on nil"))
	}
	first := true
	_ = first
	for int32(len(hdrs)) > 0 && cc.werr == nil {
		chunk := hdrs
		_ = chunk
		if int32(len(chunk)) > maxFrameSize {
			chunk = moxierun.Resize(chunk, maxFrameSize)
		}
		hdrs = moxierun.Reslice(hdrs, int32(int32(len(chunk))), int32(len(hdrs)))
		endHeaders := int32(len(hdrs)) == 0
		_ = endHeaders
		if first {
			cc.fr.WriteHeaders(http2HeadersFrameParam{StreamID: streamID, BlockFragment: chunk, EndStream: endStream, EndHeaders: endHeaders})
			first = false
		} else {
			cc.fr.WriteContinuation(streamID, endHeaders, chunk)
		}
	}
	cc.bw.Flush()
	return cc.werr
}

func (cs *http2clientStream) frameScratchBufferLen(maxFrameSize int32) (rn int32) {
	if cs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2clientStream).frameScratchBufferLen called on nil"))
	}
	var maxLen int64 = 512 << 10
	_ = maxLen
	n := int64(maxFrameSize)
	_ = n
	if n > maxLen {
		n = maxLen
	}
	if cl := cs.reqBodyContentLength; cl != -1 && cl+1 < n {

		n = cl + 1
	}
	if n < 1 {
		return 1
	}
	return int32(n)
}

func (cs *http2clientStream) writeRequestBody(req *Request) (err error) {
	if cs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2clientStream).writeRequestBody called on nil"))
	}
	cc := cs.cc
	_ = cc
	bod4 := cs.reqBody
	_ = bod4
	sentEnd := false
	_ = sentEnd
	hasTrailers := req.Trailer != nil
	_ = hasTrailers
	remainLen := cs.reqBodyContentLength
	_ = remainLen
	hasContentLen := remainLen != -1
	_ = hasContentLen
	maxFrameSize := int32(cc.maxFrameSize)
	_ = maxFrameSize

	scratchLen := cs.frameScratchBufferLen(maxFrameSize)
	_ = scratchLen
	buf := make([]byte, scratchLen)
	_ = buf
	var sawEOF bool
	_ = sawEOF
	for !sawEOF {
		n, erD := bod4.Read(buf)
		_ = n
		_ = erD
		if hasContentLen {
			remainLen -= int64(n)
			if remainLen == 0 && erD == nil {

				scratch := make([]byte, 1)
				_ = scratch
				var n1 int32
				_ = n1
				n1, erD = bod4.Read(scratch)
				remainLen -= int64(n1)
			}
			if remainLen < 0 {
				erD = http2errReqBodyTooLong
				return erD
			}
		}
		if erD != nil {
			bodyClosed := cs.reqBodyClosed != nil
			_ = bodyClosed
			switch {
			case bodyClosed:
				return http2errStopReqBodyWrite
			case erD == io.EOF:
				sawEOF = true
				erD = nil
			default:
				return erD
			}
		}
		remain := moxierun.Reslice(buf, int32(0), int32(n))
		_ = remain
		for int32(len(remain)) > 0 && erD == nil {
			var allowed int32
			_ = allowed
			allowed, erD = cs.awaitFlowControl(int32(len(remain)))
			if erD != nil {
				return erD
			}
			data := moxierun.Reslice(remain, int32(0), int32(allowed))
			_ = data
			remain = moxierun.Reslice(remain, int32(allowed), int32(len(remain)))
			sentEnd = sawEOF && int32(len(remain)) == 0 && !hasTrailers
			erD = cc.fr.WriteData(cs.ID, sentEnd, data)
			if erD == nil {

				erD = cc.bw.Flush()
			}
		}
		if erD != nil {
			return erD
		}
	}
	if sentEnd {

		return nil
	}

	trailer := req.Trailer
	_ = trailer
	err = cs.abortErr
	if err != nil {
		return err
	}
	var trls []byte
	_ = trls
	if int32(len(trailer)) > 0 {
		trls, err = cc.encodeTrailers(trailer)
		if err != nil {
			return err
		}
	}

	if int32(len(trls)) > 0 {
		err = cc.writeHeaders(cs.ID, true, maxFrameSize, trls)
	} else {
		err = cc.fr.WriteData(cs.ID, true, nil)
	}
	if ferr := cc.bw.Flush(); ferr != nil && err == nil {
		err = ferr
	}
	return err
}

func (cs *http2clientStream) awaitFlowControl(maxBytes int32) (taken int32, err error) {
	if cs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2clientStream).awaitFlowControl called on nil"))
	}
	cc := cs.cc
	_ = cc
	ctx := cs.ctx
	_ = ctx
	for {
		if cc.closed {
			return 0, http2errClientConnClosed
		}
		if cs.reqBodyClosed != nil {
			return 0, http2errStopReqBodyWrite
		}
		{
			__moxie_fired := false
			_ = __moxie_fired
			{
				select {
				case <-cs.abort:
					return 0, cs.abortErr
					__moxie_fired = true
				default:
				}
				if !__moxie_fired {
					{
						select {
						case <-ctx.Done():
							return 0, ctx.Err()
							__moxie_fired = true
						default:
						}
						if !__moxie_fired {
							{
								select {
								case <-cs.reqCancel:
									return 0, http2errRequestCanceled
									__moxie_fired = true
								default:
								}
								if !__moxie_fired {
									{
									}
								}
							}
						}
					}
				}
			}
		}

		if a := cs.flow.available(); a > 0 {
			take := a
			_ = take
			if int32(take) > maxBytes {
				take = int32(maxBytes)
			}
			if take > int32(cc.maxFrameSize) {
				take = int32(cc.maxFrameSize)
			}
			cs.flow.take(take)
			return take, nil
		}

		return 0, http2errClientConnUnusable
	}
	panic("moxie: unreachable")
}

func (cc *http2ClientConn) encodeTrailers(trailer Header) (rb []byte, rerr error) {
	if cc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2ClientConn).encodeTrailers called on nil"))
	}
	cc.hbuf.Reset()
	hlSize := uint64(0)
	_ = hlSize
	for _, k := range moxierun.SortedKeys(trailer) {
		_ = k
		vv := trailer[k]
		_ = vv
		for _, v := range vv {
			_ = v
			hf := hpack.HeaderField{Name: []byte(k), Value: v}
			_ = hf
			hlSize += uint64(hf.Size())
		}
	}

	if hlSize > cc.peerMaxHeaderListSize {
		return nil, http2errRequestHeaderListSize
	}
	for _, k := range moxierun.SortedKeys(trailer) {
		_ = k
		vv := trailer[k]
		_ = vv
		lowKey, asci2 := httpcommon.LowerHeader([]byte(k))
		_ = lowKey
		_ = asci2
		if !asci2 {

			continue
		}

		for _, v := range vv {
			_ = v
			cc.WriteHeader(lowKey, v)
		}
	}

	return []byte(cc.hbuf.Bytes()), nil
}

func (cc *http2ClientConn) WriteHeader(name []byte, value []byte) {
	if cc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2ClientConn).WriteHeader called on nil"))
	}
	if http2VerboseLogs {
		log.Printf(moxierun.Lit("http2: Transport encoding header %q = %q"), moxierun.AsStringer(name), moxierun.AsStringer(value))
	}
	cc.henc.WriteField(hpack.HeaderField{Name: []byte(name), Value: []byte(value)})
}

type http2resAndError struct {
	res *Response
	err error
}

func (cc *http2ClientConn) addStreamLocked(cs *http2clientStream) {
	if cc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2ClientConn).addStreamLocked called on nil"))
	}
	cs.flow.add(int32(cc.initialWindowSize))
	cs.flow.setConnFlow(&cc.flow)
	cs.inflow.init(cc.initialStreamRecvWindowSize)
	cs.ID = cc.nextStreamID
	cc.nextStreamID += 2
	cc.streams[cs.ID] = cs
	if cs.ID == 0 {
		moxierun.Fatal(moxierun.Lit("assigned stream ID 0"))
	}
}

func (cc *http2ClientConn) forgetStreamID(id uint32) {
	if cc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2ClientConn).forgetStreamID called on nil"))
	}
	var slen int32 = int32(len(cc.streams))
	_ = slen
	delete(cc.streams, id)
	if int32(len(cc.streams)) != slen-1 {
		moxierun.Fatal(moxierun.Lit("forgetting unknown stream id"))
	}
	cc.lastActive = cc.t.now()
	if int32(len(cc.streams)) == 0 && cc.idleTimer != nil {
		cc.idleTimer.Reset(cc.idleTimeout)
		cc.lastIdle = cc.t.now()
	}
	closeOnIdle := cc.singleUse || cc.doNotReuse || cc.t.disableKeepAlives() || cc.goAway != nil
	_ = closeOnIdle
	if closeOnIdle && cc.streamsReserved == 0 && int32(len(cc.streams)) == 0 {
		if http2VerboseLogs {
			cc.vlogf(moxierun.Lit("http2: Transport closing idle conn (forSingleUse=%v, maxStream=%v)"), moxierun.AsStringerBool(cc.singleUse), moxierun.AsStringerUint32(cc.nextStreamID-2))
		}
		cc.closed = true
		defer cc.closeConn()
	}
}

type http2clientConnReadLoop struct {
	cc *http2ClientConn
}

func (cc *http2ClientConn) readLoop() {
	if cc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2ClientConn).readLoop called on nil"))
	}
	cc.t.markNewGoroutine()
	rl := &http2clientConnReadLoop{cc: cc}
	_ = rl
	defer rl.cleanup()
	cc.readerErr = rl.run()
	if ce, ok := moxierun.AssertOK[http2ConnectionError](cc.readerErr); ok {
		cc.fr.WriteGoAway(0, http2ErrCode(ce), nil)
	}
}

type http2GoAwayError struct {
	LastStreamID uint32
	ErrCode      http2ErrCode
	DebugData    []byte
}

func (e http2GoAwayError) Error() (rs string) {
	return string(fmt.Sprintf(moxierun.Lit("http2: server sent GOAWAY and closed the connection; LastStreamID=%v, ErrCode=%v, debug=%q"), e.LastStreamID, e.ErrCode, e.DebugData))
}

func (e http2GoAwayError) String() (rs string) { return string(e.Error()) }

func http2isEOFOrNetReadError(err error) (rok bool) {
	if err == io.EOF {
		return true
	}
	ne, ok := err.(*net.OpError)
	_ = ne
	_ = ok
	return ok && moxierun.BytesEqual([]byte(ne.Op), moxierun.Lit("read"))
}

func (rl *http2clientConnReadLoop) cleanup() {
	if rl == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2clientConnReadLoop).cleanup called on nil"))
	}
	cc := rl.cc
	_ = cc
	defer cc.closeConn()
	defer close(cc.readerDone)
	if cc.idleTimer != nil {
		cc.idleTimer.Stop()
	}

	err := cc.readerErr
	_ = err
	if cc.goAway != nil && http2isEOFOrNetReadError(err) {
		err = http2GoAwayError{LastStreamID: cc.goAway.LastStreamID, ErrCode: cc.goAway.ErrCode, DebugData: []byte(cc.goAwayDebug)}
	} else if err == io.EOF {
		err = io.ErrUnexpectedEOF
	}
	cc.closed = true

	unusedWaitTime := 5 * time.Second
	_ = unusedWaitTime
	if cc.idleTimeout > 0 && unusedWaitTime > cc.idleTimeout {
		unusedWaitTime = cc.idleTimeout
	}
	idleTime := func() time.Duration {
		__moxie_recv := cc.t.now()
		_ = __moxie_recv
		return __moxie_recv.Sub(cc.lastActive)
	}()
	_ = idleTime
	if cc.atomicReused == 0 && idleTime < unusedWaitTime && !cc.closedOnIdle {
		cc.idleTimer = cc.t.afterFunc(unusedWaitTime-idleTime, cc, http2timerClientMarkDead)
	} else {
		cc.t.connPool().MarkDead(cc)
	}
	for _, __moxie_key := range moxierun.SortedKeys(cc.streams) {
		_ = __moxie_key
		cs := cc.streams[__moxie_key]
		_ = cs
		{
			__moxie_fired := false
			_ = __moxie_fired
			{
				select {
				case <-cs.peerClosed:
					__moxie_fired = true
				default:
				}
				if !__moxie_fired {
					{

						cs.abortStreamLocked(err)
					}
				}
			}
		}
	}

	if !cc.seenSettings {

		cc.extendedConnectAllowed = true
		close(cc.seenSettingsChan)
	}
}

func (cc *http2ClientConn) countReadFrameError(err error) {
	if cc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2ClientConn).countReadFrameError called on nil"))
	}
	f := cc.t.CountError
	_ = f
	if f == nil || err == nil {
		return
	}
	if ce, ok := moxierun.AssertOK[http2ConnectionError](err); ok {
		errCode := http2ErrCode(ce)
		_ = errCode
		f(fmt.Sprintf(moxierun.Lit("read_frame_conn_error_%s"), errCode.stringToken()))
		return
	}
	if errors.Is(err, io.EOF) {
		f(moxierun.Lit("read_frame_eof"))
		return
	}
	if errors.Is(err, io.ErrUnexpectedEOF) {
		f(moxierun.Lit("read_frame_unexpected_eof"))
		return
	}
	if errors.Is(err, http2ErrFrameTooLarge) {
		f(moxierun.Lit("read_frame_too_large"))
		return
	}
	f(moxierun.Lit("read_frame_other"))
}

func (rl *http2clientConnReadLoop) run() (rerr error) {
	if rl == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2clientConnReadLoop).run called on nil"))
	}
	cc := rl.cc
	_ = cc
	gotSettings := false
	_ = gotSettings
	readIdleTimeout := cc.readIdleTimeout
	_ = readIdleTimeout
	var t http2timer
	_ = t
	if readIdleTimeout != 0 {
		t = cc.t.afterFunc(readIdleTimeout, cc, http2timerClientHealth)
	}
	for {
		f, err := cc.fr.ReadFrame()
		_ = f
		_ = err
		if t != nil {
			t.Reset(readIdleTimeout)
		}
		if err != nil {
			cc.vlogf(moxierun.Lit("http2: Transport readFrame error on conn: %s"), moxierun.AsStringer(err.Error()))
		}
		if se, ok := moxierun.AssertOK[http2StreamError](err); ok {
			if cs := rl.streamByID(se.StreamID, http2notHeaderOrDataFrame); cs != nil {
				if se.Cause == nil {
					se.Cause = cc.fr.errDetail
				}
				rl.endStreamError(cs, se)
			}
			continue
		} else if err != nil {
			cc.countReadFrameError(err)
			return err
		}
		if http2VerboseLogs {
			cc.vlogf(moxierun.Lit("http2: Transport received %s"), moxierun.AsStringer(http2summarizeFrame(f)))
		}
		if !gotSettings {
			if _, ok := f.(*http2SettingsFrame); !ok {
				cc.logf(moxierun.Lit("protocol error: received %s before a SETTINGS frame"), moxierun.AsStringer(http2summarizeFrame(f)))
				return func() error {
					__moxie_iface := http2ConnectionError(http2ErrCodeProtocol)
					return &__moxie_iface
				}()
			}
			gotSettings = true
		}
		switch fr := f.(type) {
		case *http2MetaHeadersFrame:
			err = rl.processHeaders(fr)
		case *http2DataFrame:
			err = rl.processData(fr)
		case *http2GoAwayFrame:
			err = rl.processGoAway(fr)
		case *http2RSTStreamFrame:
			err = rl.processResetStream(fr)
		case *http2SettingsFrame:
			err = rl.processSettings(fr)
		case *http2PushPromiseFrame:
			err = rl.processPushPromise(fr)
		case *http2WindowUpdateFrame:
			err = rl.processWindowUpdate(fr)
		case *http2PingFrame:
			err = rl.processPing(fr)
		default:
			cc.logf(moxierun.Lit("Transport: unhandled response frame type %s"), moxierun.AsStringer(http2summarizeFrame(fr)))
		}
		if err != nil {
			if http2VerboseLogs {
				cc.vlogf(moxierun.Lit("http2: Transport conn received error from processing frame %s: %s"), moxierun.AsStringer(http2summarizeFrame(f)), moxierun.AsStringer(err.Error()))
			}
			return err
		}
	}
	panic("moxie: unreachable")
}

func (rl *http2clientConnReadLoop) processHeaders(f *http2MetaHeadersFrame) (rerr error) {
	if rl == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2clientConnReadLoop).processHeaders called on nil"))
	}
	cs := rl.streamByID(f.StreamID, http2headerOrDataFrame)
	_ = cs
	if cs == nil {

		return nil
	}
	if cs.readClosed {
		rl.endStreamError(cs, http2StreamError{StreamID: f.StreamID, Code: http2ErrCodeProtocol, Cause: errors.New(moxierun.Lit("protocol error: headers after END_STREAM"))})
		return nil
	}
	if !cs.firstByte {
		if cs.trace != nil {

			http2traceFirstResponseByte(cs.trace)
		}
		cs.firstByte = true
	}
	if !cs.pastHeaders {
		cs.pastHeaders = true
	} else {
		return rl.processTrailers(cs, f)
	}
	res, err := rl.handleResponse(cs, f)
	_ = res
	_ = err
	if err != nil {
		if _, ok := moxierun.AssertOK[http2ConnectionError](err); ok {
			return err
		}

		rl.endStreamError(cs, http2StreamError{StreamID: f.StreamID, Code: http2ErrCodeProtocol, Cause: err})
		return nil
	}
	if res == nil {

		return nil
	}
	cs.resTrailer = &res.Trailer
	cs.res = res
	close(cs.respHeaderRecv)
	if f.StreamEnded() {
		rl.endStream(cs)
	}
	return nil
}

func (rl *http2clientConnReadLoop) handleResponse(cs *http2clientStream, f *http2MetaHeadersFrame) (rresponse *Response, rerr error) {
	if rl == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2clientConnReadLoop).handleResponse called on nil"))
	}
	if f.Truncated {
		return nil, http2errResponseHeaderListSize
	}

	if verr := http2checkValidHTTP2ResponseHeaders(f.RegularFields()); verr != nil {
		return nil, verr
	}
	status := []byte(f.PseudoValue(moxierun.Lit("status")))
	_ = status
	if int32(len(status)) == 0 {
		return nil, errors.New(moxierun.Lit("malformed response from server: missing status pseudo header"))
	}
	statusCode, err := strconv.Atoi([]byte(status))
	_ = statusCode
	_ = err
	if err != nil {
		return nil, errors.New(moxierun.Lit("malformed response from server: malformed non-numeric status pseudo header"))
	}
	regularFields := f.RegularFields()
	_ = regularFields
	strs := make([][]byte, int32(len(regularFields)))
	_ = strs
	header := Header{}
	_ = header
	res := &Response{Proto: moxierun.Lit("HTTP/2.0"), ProtoMajor: 2, Header: header, StatusCode: statusCode, Status: moxierun.ConcatN([][]byte{[]byte(status), moxierun.Lit(" "), []byte(StatusText(statusCode))})}
	_ = res
	for _, hf := range regularFields {
		_ = hf
		key := []byte(httpcommon.CanonicalHeader(hf.Name))
		_ = key
		if moxierun.BytesEqual([]byte(key), moxierun.Lit("Trailer")) {
			t := res.Trailer
			_ = t
			if t == nil {
				t = Header{}
				res.Trailer = t
			}
			http2foreachHeaderElement(hf.Value, &headerKeySink{t: t})
		} else {
			vv := header[string(key)]
			_ = vv
			if vv == nil && int32(len(strs)) > 0 {

				vv, strs = moxierun.Reslice3(strs, int32(0), int32(1), int32(1)), moxierun.Reslice(strs, int32(1), int32(len(strs)))
				vv[0] = hf.Value
				header[string(key)] = vv
			} else {
				header[string(key)] = moxierun.Push(vv, hf.Value)
			}
		}
	}
	if statusCode >= 100 && statusCode <= 199 {
		if f.StreamEnded() {
			return nil, errors.New(moxierun.Lit("1xx informational response with END_STREAM flag"))
		}
		if httptrace.HasGot1xxResponse(cs.trace) {

			if erE := httptrace.Got1xxResponse(cs.trace, statusCode, textproto.MIMEHeader(header)); erE != nil {
				return nil, erE
			}
		} else {

			limit := int64(cs.cc.t.maxHeaderListSize())
			_ = limit
			if t1 := cs.cc.t.t1; t1 != nil && t1.MaxResponseHeaderBytes > limit {
				limit = t1.MaxResponseHeaderBytes
			}
			for _, h := range f.Fields {
				_ = h
				cs.totalHeaderSize += int64(h.Size())
			}
			if cs.totalHeaderSize > limit {
				if http2VerboseLogs {
					log.Printf(moxierun.Lit("http2: 1xx informational responses too large"))
				}
				return nil, errors.New(moxierun.Lit("header list too large"))
			}
		}
		if statusCode == 100 {
			http2traceGot100Continue(cs.trace)
			{
				__moxie_fired := false
				_ = __moxie_fired
				{
					select {
					case cs.on100 <- struct {
					}{}:
						__moxie_fired = true
					default:
					}
					if !__moxie_fired {
						{
						}
					}
				}
			}

		}
		cs.pastHeaders = false
		return nil, nil
	}
	res.ContentLength = -1
	if clens := res.Header[string("Content-Length")]; int32(len(clens)) == 1 {
		if cl, erF := strconv.ParseUint(clens[0], 10, 63); erF == nil {
			res.ContentLength = int64(cl)
		} else {

		}
	} else if int32(len(clens)) > 1 {

	} else if f.StreamEnded() && !cs.isHead {
		res.ContentLength = 0
	}
	if cs.isHead {
		res.Body = _http2noBody()
		return res, nil
	}
	if f.StreamEnded() {
		if res.ContentLength > 0 {
			res.Body = func() io.ReadCloser {
				__moxie_iface_tmp := http2missingBody{}
				return &__moxie_iface_tmp
			}()
		} else {
			res.Body = _http2noBody()
		}
		return res, nil
	}
	cs.bufPipe.setBuffer(&http2dataBuffer{expected: res.ContentLength})
	cs.bytesRemain = res.ContentLength
	res.Body = func() io.ReadCloser {
		__moxie_iface_tmp := http2transportResponseBody{cs}
		return &__moxie_iface_tmp
	}()
	if cs.requestedGzip && http2asciiEqualFold(res.Header.Get(moxierun.Lit("Content-Encoding")), moxierun.Lit("gzip")) {
		res.Header.Del(moxierun.Lit("Content-Encoding"))
		res.Header.Del(moxierun.Lit("Content-Length"))
		res.ContentLength = -1
		res.Body = &http2gzipReader{body: res.Body}
		res.Uncompressed = true
	}
	return res, nil
}

func (rl *http2clientConnReadLoop) processTrailers(cs *http2clientStream, f *http2MetaHeadersFrame) (rerr error) {
	if rl == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2clientConnReadLoop).processTrailers called on nil"))
	}
	if cs.pastTrailers {

		return func() error {
			__moxie_iface := http2ConnectionError(http2ErrCodeProtocol)
			return &__moxie_iface
		}()
	}
	cs.pastTrailers = true
	if !f.StreamEnded() {

		return func() error {
			__moxie_iface := http2ConnectionError(http2ErrCodeProtocol)
			return &__moxie_iface
		}()
	}
	if int32(len(f.PseudoFields())) > 0 {

		return func() error {
			__moxie_iface := http2ConnectionError(http2ErrCodeProtocol)
			return &__moxie_iface
		}()
	}
	trailer := Header{}
	_ = trailer
	for _, hf := range f.RegularFields() {
		_ = hf
		key := []byte(httpcommon.CanonicalHeader(hf.Name))
		_ = key
		trailer[string(key)] = moxierun.Push(trailer[string(key)], hf.Value)
	}
	cs.trailer = trailer
	rl.endStream(cs)
	return nil
}

type http2transportResponseBody struct {
	cs *http2clientStream
}

func (b *http2transportResponseBody) Read(p []byte) (n int32, err error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2transportResponseBody).Read called on nil"))
	}
	cs := b.cs
	_ = cs
	cc := cs.cc
	_ = cc
	if cs.readErr != nil {
		return 0, cs.readErr
	}
	n, err = b.cs.bufPipe.Read(p)
	if cs.bytesRemain != -1 {
		if int64(n) > cs.bytesRemain {
			n = int32(cs.bytesRemain)
			if err == nil {
				err = errors.New(moxierun.Lit("net/http: server replied with more than declared Content-Length; truncated"))
				cs.abortStream(err)
			}
			cs.readErr = err
			return int32(cs.bytesRemain), err
		}
		cs.bytesRemain -= int64(n)
		if err == io.EOF && cs.bytesRemain > 0 {
			err = io.ErrUnexpectedEOF
			cs.readErr = err
			return n, err
		}
	}
	if n == 0 {

		return n, err
	}
	connAdd := cc.inflow.add(n)
	_ = connAdd
	var streamAdd int32
	_ = streamAdd
	if err == nil {

		streamAdd = cs.inflow.add(n)
	}
	if connAdd != 0 || streamAdd != 0 {
		if connAdd != 0 {
			cc.fr.WriteWindowUpdate(0, http2mustUint31(connAdd))
		}
		if streamAdd != 0 {
			cc.fr.WriteWindowUpdate(cs.ID, http2mustUint31(streamAdd))
		}
		cc.bw.Flush()
	}
	return n, err
}

var http2errClosedResponseBody error

func (b *http2transportResponseBody) Close() (rerr error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2transportResponseBody).Close called on nil"))
	}
	cs := b.cs
	_ = cs
	cc := cs.cc
	_ = cc
	cs.bufPipe.BreakWithError(http2errClosedResponseBody)
	cs.abortStream(http2errClosedResponseBody)
	unread := cs.bufPipe.Len()
	_ = unread
	if unread > 0 {

		connAdd := cc.inflow.add(unread)
		_ = connAdd

		if connAdd > 0 {
			cc.fr.WriteWindowUpdate(0, uint32(connAdd))
		}
		cc.bw.Flush()
	}
	{
		__moxie_fired := false
		_ = __moxie_fired
		{
			select {
			case <-cs.donec:
				__moxie_fired = true
			default:
			}
			if !__moxie_fired {
				{
					select {
					case <-cs.ctx.Done():

						return nil
						__moxie_fired = true
					default:
					}
					if !__moxie_fired {
						{
							select {
							case <-cs.reqCancel:
								return http2errRequestCanceled
								__moxie_fired = true
							default:
							}
							if !__moxie_fired {
								select {
								case <-cs.donec:
								case <-cs.ctx.Done():

									return nil
								case <-cs.reqCancel:
									return http2errRequestCanceled
								}
							}
						}
					}
				}
			}
		}
	}

	return nil
}

func (rl *http2clientConnReadLoop) processData(f *http2DataFrame) (rerr error) {
	if rl == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2clientConnReadLoop).processData called on nil"))
	}
	cc := rl.cc
	_ = cc
	cs := rl.streamByID(f.StreamID, http2headerOrDataFrame)
	_ = cs
	data := f.Data()
	_ = data
	if cs == nil {
		neverSent := cc.nextStreamID
		_ = neverSent
		if f.StreamID >= neverSent {

			cc.logf(moxierun.Lit("http2: Transport received unsolicited DATA frame; closing connection"))
			return func() error {
				__moxie_iface := http2ConnectionError(http2ErrCodeProtocol)
				return &__moxie_iface
			}()
		}

		if f.Length > 0 {
			ok := cc.inflow.take(f.Length)
			_ = ok
			connAdd := cc.inflow.add(int32(f.Length))
			_ = connAdd
			if !ok {
				return func() error {
					__moxie_iface := http2ConnectionError(http2ErrCodeFlowControl)
					return &__moxie_iface
				}()
			}
			if connAdd > 0 {
				cc.fr.WriteWindowUpdate(0, uint32(connAdd))
				cc.bw.Flush()
			}
		}
		return nil
	}
	if cs.readClosed {
		cc.logf(moxierun.Lit("protocol error: received DATA after END_STREAM"))
		rl.endStreamError(cs, http2StreamError{StreamID: f.StreamID, Code: http2ErrCodeProtocol})
		return nil
	}
	if !cs.pastHeaders {
		cc.logf(moxierun.Lit("protocol error: received DATA before a HEADERS frame"))
		rl.endStreamError(cs, http2StreamError{StreamID: f.StreamID, Code: http2ErrCodeProtocol})
		return nil
	}
	if f.Length > 0 {
		if cs.isHead && int32(len(data)) > 0 {
			cc.logf(moxierun.Lit("protocol error: received DATA on a HEAD request"))
			rl.endStreamError(cs, http2StreamError{StreamID: f.StreamID, Code: http2ErrCodeProtocol})
			return nil
		}

		if !http2takeInflows(&cc.inflow, &cs.inflow, f.Length) {
			return func() error {
				__moxie_iface := http2ConnectionError(http2ErrCodeFlowControl)
				return &__moxie_iface
			}()
		}

		var refund int32
		_ = refund
		if pad := int32(f.Length) - int32(len(data)); pad > 0 {
			refund += pad
		}
		didReset := false
		_ = didReset
		var err error
		_ = err
		if int32(len(data)) > 0 {
			if _, err = cs.bufPipe.Write(data); err != nil {

				didReset = true
				refund += int32(len(data))
			}
		}
		sendConn := cc.inflow.add(refund)
		_ = sendConn
		var sendStream int32
		_ = sendStream
		if !didReset {
			sendStream = cs.inflow.add(refund)
		}
		if sendConn > 0 || sendStream > 0 {
			if sendConn > 0 {
				cc.fr.WriteWindowUpdate(0, uint32(sendConn))
			}
			if sendStream > 0 {
				cc.fr.WriteWindowUpdate(cs.ID, uint32(sendStream))
			}
			cc.bw.Flush()
		}
		if err != nil {
			rl.endStreamError(cs, err)
			return nil
		}
	}
	if f.StreamEnded() {
		rl.endStream(cs)
	}
	return nil
}

func (rl *http2clientConnReadLoop) endStream(cs *http2clientStream) {
	if rl == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2clientConnReadLoop).endStream called on nil"))
	}

	if !cs.readClosed {
		cs.readClosed = true

		cs.bufPipe.closeWithErrorAndCode(io.EOF, cs)
		close(cs.peerClosed)
	}
}

func (rl *http2clientConnReadLoop) endStreamError(cs *http2clientStream, err error) {
	if rl == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2clientConnReadLoop).endStreamError called on nil"))
	}
	cs.readAborted = true
	cs.abortStream(err)
}

var http2headerOrDataFrame = true

var http2notHeaderOrDataFrame = false

func (rl *http2clientConnReadLoop) streamByID(id uint32, headerOrData bool) (rhttp2clientStream *http2clientStream) {
	if rl == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2clientConnReadLoop).streamByID called on nil"))
	}
	if headerOrData {

		rl.cc.rstStreamPingsBlocked = false
	}
	cs := rl.cc.streams[id]
	_ = cs
	if cs != nil && !cs.readAborted {
		return cs
	}
	return nil
}

func (cs *http2clientStream) onPipeEOF() {
	if cs == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2clientStream).onPipeEOF called on nil"))
	}
	var t *Header
	_ = t
	for _, k := range moxierun.SortedKeys(cs.trailer) {
		_ = k
		vv := cs.trailer[k]
		_ = vv
		t = cs.resTrailer
		if *t == nil {
			*t = Header{}
		}
		(*t)[string(k)] = vv
	}

}

func (rl *http2clientConnReadLoop) processGoAway(f *http2GoAwayFrame) (rerr error) {
	if rl == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2clientConnReadLoop).processGoAway called on nil"))
	}
	cc := rl.cc
	_ = cc
	cc.t.connPool().MarkDead(cc)
	if f.ErrCode != 0 {

		cc.vlogf(moxierun.Lit("transport got GOAWAY with error code = %v"), moxierun.AsStringerUint32(f.ErrCode))
		if fn := cc.t.CountError; fn != nil {
			fn(moxierun.Concat(moxierun.Lit("recv_goaway_"), []byte(f.ErrCode.stringToken())))
		}
	}
	cc.setGoAway(f)
	return nil
}

func (rl *http2clientConnReadLoop) processSettings(f *http2SettingsFrame) (rerr error) {
	if rl == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2clientConnReadLoop).processSettings called on nil"))
	}
	cc := rl.cc
	_ = cc

	if err := rl.processSettingsNoWrite(f); err != nil {
		return err
	}
	if !f.IsAck() {
		cc.fr.WriteSettingsAck()
		cc.bw.Flush()
	}
	return nil
}

func (rl *http2clientConnReadLoop) processSettingsNoWrite(f *http2SettingsFrame) (rerr error) {
	if rl == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2clientConnReadLoop).processSettingsNoWrite called on nil"))
	}
	cc := rl.cc
	_ = cc
	if f.IsAck() {
		if cc.wantSettingsAck {
			cc.wantSettingsAck = false
			return nil
		}
		return func() error {
			__moxie_iface := http2ConnectionError(http2ErrCodeProtocol)
			return &__moxie_iface
		}()
	}
	sink := &clientSettingsSink{cc: cc}
	_ = sink
	err := f.ForeachSetting(sink)
	_ = err
	seenMaxConcurrentStreams := sink.seenMaxConcurrentStreams
	_ = seenMaxConcurrentStreams
	if err != nil {
		return err
	}
	if !cc.seenSettings {
		if !seenMaxConcurrentStreams {

			cc.maxConcurrentStreams = http2defaultMaxConcurrentStreams
		}
		close(cc.seenSettingsChan)
		cc.seenSettings = true
	}
	return nil
}

func (rl *http2clientConnReadLoop) processWindowUpdate(f *http2WindowUpdateFrame) (rerr error) {
	if rl == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2clientConnReadLoop).processWindowUpdate called on nil"))
	}
	cc := rl.cc
	_ = cc
	cs := rl.streamByID(f.StreamID, http2notHeaderOrDataFrame)
	_ = cs
	if f.StreamID != 0 && cs == nil {
		return nil
	}
	fl := &cc.flow
	_ = fl
	if cs != nil {
		fl = &cs.flow
	}
	if !fl.add(int32(f.Increment)) {

		if cs != nil {
			rl.endStreamError(cs, http2StreamError{StreamID: f.StreamID, Code: http2ErrCodeFlowControl})
			return nil
		}
		return func() error {
			__moxie_iface := http2ConnectionError(http2ErrCodeFlowControl)
			return &__moxie_iface
		}()
	}
	return nil
}

func (rl *http2clientConnReadLoop) processResetStream(f *http2RSTStreamFrame) (rerr error) {
	if rl == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2clientConnReadLoop).processResetStream called on nil"))
	}
	cs := rl.streamByID(f.StreamID, http2notHeaderOrDataFrame)
	_ = cs
	if cs == nil {

		return nil
	}
	serr := http2streamError(cs.ID, f.ErrCode)
	_ = serr
	serr.Cause = http2errFromPeer
	if f.ErrCode == http2ErrCodeProtocol {
		rl.cc.SetDoNotReuse()
	}
	if fn := cs.cc.t.CountError; fn != nil {
		fn(moxierun.Concat(moxierun.Lit("recv_rststream_"), []byte(f.ErrCode.stringToken())))
	}
	cs.abortStream(serr)
	cs.bufPipe.CloseWithError(serr)
	return nil
}

func (cc *http2ClientConn) Ping(ctx context.Context) (rerr error) {
	if cc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2ClientConn).Ping called on nil"))
	}
	c := make(chan struct {
	}, 1)
	_ = c

	p := make([]byte, 8)
	_ = p

	var key []byte
	_ = key
	for {
		if _, err := rand.Read(p); err != nil {
			return err
		}

		key = p

		if _, found := cc.pings[string(key)]; !found {
			cc.pings[string(key)] = c
			break
		}
	}
	var pingError error
	_ = pingError
	errc := make(chan struct {
	}, 1)
	_ = errc
	cc.t.markNewGoroutine()
	pingError = cc.fr.WritePing(false, p)
	if pingError == nil {
		pingError = cc.bw.Flush()
	}
	if pingError != nil {
		close(errc)
	}
	{
		__moxie_fired := false
		_ = __moxie_fired
		{
			select {
			case <-c:
				return nil
				__moxie_fired = true
			default:
			}
			if !__moxie_fired {
				{
					select {
					case <-errc:
						return pingError
						__moxie_fired = true
					default:
					}
					if !__moxie_fired {
						{
							select {
							case <-ctx.Done():
								return ctx.Err()
								__moxie_fired = true
							default:
							}
							if !__moxie_fired {
								{
									select {
									case <-cc.readerDone:

										return cc.readerErr
										__moxie_fired = true
									default:
									}
									if !__moxie_fired {
										select {
										case <-c:
											return nil
										case <-errc:
											return pingError
										case <-ctx.Done():
											return ctx.Err()
										case <-cc.readerDone:

											return cc.readerErr
										}
									}
								}
							}
						}
					}
				}
			}
		}
		panic("unreachable")
	}
	panic("moxie: unreachable")

}

func (rl *http2clientConnReadLoop) processPing(f *http2PingFrame) (rerr error) {
	if rl == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2clientConnReadLoop).processPing called on nil"))
	}
	if f.IsAck() {
		c2 := rl.cc
		_ = c2

		if c, ok := c2.pings[string(f.Data)]; ok {
			close(c)
			delete(c2.pings, string(f.Data))
		}
		if c2.pendingResets > 0 {

			c2.pendingResets = 0
			c2.rstStreamPingsBlocked = true
		}
		return nil
	}
	cc := rl.cc
	_ = cc
	if err := cc.fr.WritePing(true, f.Data); err != nil {
		return err
	}
	return cc.bw.Flush()
}

func (rl *http2clientConnReadLoop) processPushPromise(f *http2PushPromiseFrame) (rerr error) {
	if rl == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2clientConnReadLoop).processPushPromise called on nil"))
	}

	return func() error {
		__moxie_iface := http2ConnectionError(http2ErrCodeProtocol)
		return &__moxie_iface
	}()
}

func (cc *http2ClientConn) writeStreamReset(streamID uint32, code http2ErrCode, ping bool, err error) {
	if cc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2ClientConn).writeStreamReset called on nil"))
	}

	cc.fr.WriteRSTStream(streamID, code)
	if ping {
		payload := make([]byte, 8)
		_ = payload
		rand.Read(payload)
		cc.fr.WritePing(false, payload)
	}
	cc.bw.Flush()
}

var http2errRequestHeaderListSize error

func (cc *http2ClientConn) logf(format []byte, args ...fmt.Stringer) {
	if cc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2ClientConn).logf called on nil"))
	}
	cc.t.logf(format, args...)
}

func (cc *http2ClientConn) vlogf(format []byte, args ...fmt.Stringer) {
	if cc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2ClientConn).vlogf called on nil"))
	}
	cc.t.vlogf(format, args...)
}

func (t *http2Transport) vlogf(format []byte, args ...fmt.Stringer) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Transport).vlogf called on nil"))
	}
	if http2VerboseLogs {
		t.logf(format, args...)
	}
}

func (t *http2Transport) logf(format []byte, args ...fmt.Stringer) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Transport).logf called on nil"))
	}
	log.Printf([]byte(format), args...)
}

func _http2noBody() (rreadCloser io.ReadCloser) {
	return func() io.ReadCloser {
		__moxie_iface_tmp := http2noBodyReader{}
		return &__moxie_iface_tmp
	}()
}

type http2noBodyReader struct {
}

func (x http2noBodyReader) Close() (rerr error) { return nil }

func (x http2noBodyReader) Read([]byte) (rn int32, rerr error) {
	return 0, io.EOF
}

type http2missingBody struct {
}

func (x http2missingBody) Close() (rerr error) { return nil }

func (x http2missingBody) Read([]byte) (rn int32, rerr error) {
	return 0, io.ErrUnexpectedEOF
}

func http2strSliceContains(ss [][]byte, s []byte) (rok bool) {
	for _, v := range ss {
		_ = v
		if moxierun.BytesEqual(v, s) {
			return true
		}
	}
	return false
}

type http2erringRoundTripper struct {
	err error
}

func (rt *http2erringRoundTripper) RoundTripErr() (rerr error) {
	if rt == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2erringRoundTripper).RoundTripErr called on nil"))
	}
	return rt.err
}

func (rt *http2erringRoundTripper) RoundTrip(*Request) (rresponse *Response, rerr error) {
	if rt == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2erringRoundTripper).RoundTrip called on nil"))
	}
	return nil, rt.err
}

type http2gzipReader struct {
	body io.ReadCloser
	zr   *gzip.Reader
	zerr error
}

func (gz *http2gzipReader) Read(p []byte) (n int32, err error) {
	if gz == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2gzipReader).Read called on nil"))
	}
	if gz.zerr != nil {
		return 0, gz.zerr
	}
	if gz.zr == nil {
		gz.zr, err = gzip.NewReader(gz.body)
		if err != nil {
			gz.zerr = err
			return 0, err
		}
	}
	return gz.zr.Read(p)
}

func (gz *http2gzipReader) Close() (rerr error) {
	if gz == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2gzipReader).Close called on nil"))
	}
	if err := gz.body.Close(); err != nil {
		return err
	}
	gz.zerr = fs.ErrClosed
	return nil
}

type http2errorReader struct {
	err error
}

func (r *http2errorReader) Read(p []byte) (rn int32, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2errorReader).Read called on nil"))
	}
	return 0, r.err
}

func http2isConnectionCloseRequest(req *Request) (rok bool) {
	return req.Close || httpguts.HeaderValuesContainsToken(req.Header[string("Connection")], moxierun.Lit("close"))
}

func http2registerHTTPSProtocol(t *Transport, rt http2noDialH2RoundTripper) (err error) {
	t.RegisterProtocol(moxierun.Lit("https"), &rt)
	return nil
}

type http2noDialH2RoundTripper struct {
	*http2Transport
}

func (rt *http2noDialH2RoundTripper) RoundTrip(req *Request) (rresponse *Response, rerr error) {
	if rt == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2noDialH2RoundTripper).RoundTrip called on nil"))
	}
	res, err := rt.http2Transport.RoundTrip(req)
	_ = res
	_ = err
	if http2isNoCachedConnError(err) {
		return nil, ErrSkipAltProtocol
	}
	return res, err
}

func (t *http2Transport) idleConnTimeout() (rduration time.Duration) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Transport).idleConnTimeout called on nil"))
	}

	if t.IdleConnTimeout != 0 {
		return t.IdleConnTimeout
	}
	if t.t1 != nil {
		return t.t1.IdleConnTimeout
	}
	return 0
}

func http2traceGetConn(req *Request, hostPort []byte) {
	trace := req.ClientTrace()
	_ = trace
	if trace == nil {
		return
	}
	httptrace.GetConn(trace, []byte(hostPort))
}

func http2traceGotConn(req *Request, cc *http2ClientConn, reused bool) {
	trace := req.ClientTrace()
	_ = trace
	if trace == nil {
		return
	}
	ci := httptrace.GotConnInfo{Conn: cc.tconn}
	_ = ci
	ci.Reused = reused
	ci.WasIdle = int32(len(cc.streams)) == 0 && reused
	if ci.WasIdle && !cc.lastActive.IsZero() {
		ci.IdleTime = cc.t.timeSince(cc.lastActive)
	}
	httptrace.GotConn(trace, ci)
}

func http2traceWroteHeaders(trace *httptrace.ClientTrace) {
	if trace != nil {
		httptrace.WroteHeaders(trace)
	}
}

func http2traceGot100Continue(trace *httptrace.ClientTrace) {
	if trace != nil && trace.Got100Continue != nil {
		httptrace.Got100Continue(trace)
	}
}

func http2traceWait100Continue(trace *httptrace.ClientTrace) {
	if trace != nil && trace.Wait100Continue != nil {
		httptrace.Wait100Continue(trace)
	}
}

func http2traceWroteRequest(trace *httptrace.ClientTrace, err error) {
	if trace != nil {
		httptrace.WroteRequest(trace, httptrace.WroteRequestInfo{Err: err})
	}
}

func http2traceFirstResponseByte(trace *httptrace.ClientTrace) {
	if trace != nil {
		httptrace.GotFirstResponseByte(trace)
	}
}

func (t *http2Transport) dialTLSWithContext(ctx context.Context, network []byte, addr []byte, cfg *tls.Config) (rconn *tls.Conn, rerr error) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2Transport).dialTLSWithContext called on nil"))
	}
	dialer := &tls.Dialer{Config: cfg}
	_ = dialer
	cn, err := dialer.DialContext(ctx, []byte(network), []byte(addr))
	_ = cn
	_ = err
	if err != nil {
		return nil, err
	}
	tlsCn := cn.(*tls.Conn)
	_ = tlsCn
	return tlsCn, nil
}

var http2nextProtoUnencryptedHTTP2 = moxierun.Lit("unencrypted_http2")

func http2unencryptedNetConnFromTLSConn(tc *tls.Conn) (rconn net.Conn, rerr error) {
	conner, ok := tc.NetConn().(interface {
		UnencryptedNetConn() net.Conn
	})
	_ = conner
	_ = ok

	if !ok {
		return nil, errors.New(moxierun.Lit("http2: TLS conn unexpectedly found in unencrypted handoff"))
	}
	return moxierun.Clone(conner.UnencryptedNetConn()), nil
}

type http2writeFramer interface {
	writeFrame(http2writeContext) error
	staysWithinBuffer(size int32) bool
}

type http2writeContext interface {
	Framer() *http2Framer
	Flush() error
	CloseConn() error
	HeaderEncoder() (*hpack.Encoder, *bytes.Buffer)
}

func http2writeEndsStream(w http2writeFramer) (rok bool) {
	switch v := w.(type) {
	case *http2writeData:
		return v.endStream
	case *http2writeResHeaders:
		return v.endStream

	}
	return false
}

type http2flushFrameWriter struct {
}

func (x http2flushFrameWriter) writeFrame(ctx http2writeContext) (rerr error) {
	return ctx.Flush()
}

func (x http2flushFrameWriter) staysWithinBuffer(limit int32) (rok bool) {
	return false
}

type http2writeSettings struct {
	settings []http2Setting
}

func (s *http2writeSettings) staysWithinBuffer(limit int32) (rok bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2writeSettings).staysWithinBuffer called on nil"))
	}
	var settingSize int32 = 6
	_ = settingSize
	return http2frameHeaderLen+settingSize*int32(len(s.settings)) <= limit
}

func (s *http2writeSettings) writeFrame(ctx http2writeContext) (rerr error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2writeSettings).writeFrame called on nil"))
	}
	return func() error {
		__moxie_recv := ctx.Framer()
		_ = __moxie_recv
		return __moxie_recv.WriteSettings(s.settings...)
	}()
}

type http2writeGoAway struct {
	maxStreamID uint32
	code        http2ErrCode
}

func (p *http2writeGoAway) writeFrame(ctx http2writeContext) (rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2writeGoAway).writeFrame called on nil"))
	}
	err := func() error {
		__moxie_recv := ctx.Framer()
		_ = __moxie_recv
		return __moxie_recv.WriteGoAway(p.maxStreamID, p.code, nil)
	}()
	_ = err
	ctx.Flush()
	return err
}

func (*http2writeGoAway) staysWithinBuffer(limit int32) (rok bool) {
	return false
}

type http2writeData struct {
	streamID  uint32
	p         []byte
	endStream bool
}

func (w http2writeData) String() (rs string) {
	return string(fmt.Sprintf(moxierun.Lit("writeData(stream=%d, p=%d, endStream=%v)"), w.streamID, int32(len(w.p)), w.endStream))
}

func (w *http2writeData) writeFrame(ctx http2writeContext) (rerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2writeData).writeFrame called on nil"))
	}
	return func() error {
		__moxie_recv := ctx.Framer()
		_ = __moxie_recv
		return __moxie_recv.WriteData(w.streamID, w.endStream, w.p)
	}()
}

func (w *http2writeData) staysWithinBuffer(limit int32) (rok bool) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2writeData).staysWithinBuffer called on nil"))
	}
	return http2frameHeaderLen+int32(len(w.p)) <= limit
}

func (se *http2StreamError) writeFrame(ctx http2writeContext) (rerr error) {
	if se == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2StreamError).writeFrame called on nil"))
	}
	return func() error {
		__moxie_recv := ctx.Framer()
		_ = __moxie_recv
		return __moxie_recv.WriteRSTStream(se.StreamID, se.Code)
	}()
}

func (se *http2StreamError) staysWithinBuffer(limit int32) (rok bool) {
	if se == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2StreamError).staysWithinBuffer called on nil"))
	}
	return http2frameHeaderLen+4 <= limit
}

type http2writePing struct {
	data []byte
}

func (w *http2writePing) writeFrame(ctx http2writeContext) (rerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2writePing).writeFrame called on nil"))
	}
	return func() error {
		__moxie_recv := ctx.Framer()
		_ = __moxie_recv
		return __moxie_recv.WritePing(false, w.data)
	}()
}

func (w *http2writePing) staysWithinBuffer(limit int32) (rok bool) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2writePing).staysWithinBuffer called on nil"))
	}
	return http2frameHeaderLen+int32(len(w.data)) <= limit
}

type http2writePingAck struct {
	pf *http2PingFrame
}

func (w *http2writePingAck) writeFrame(ctx http2writeContext) (rerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2writePingAck).writeFrame called on nil"))
	}
	return func() error {
		__moxie_recv := ctx.Framer()
		_ = __moxie_recv
		return __moxie_recv.WritePing(true, w.pf.Data)
	}()
}

func (w *http2writePingAck) staysWithinBuffer(limit int32) (rok bool) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2writePingAck).staysWithinBuffer called on nil"))
	}
	return http2frameHeaderLen+int32(len(w.pf.Data)) <= limit
}

type http2writeSettingsAck struct {
}

func (x http2writeSettingsAck) writeFrame(ctx http2writeContext) (rerr error) {
	return func() error {
		__moxie_recv := ctx.Framer()
		_ = __moxie_recv
		return __moxie_recv.WriteSettingsAck()
	}()
}

func (x http2writeSettingsAck) staysWithinBuffer(limit int32) (rok bool) {
	return http2frameHeaderLen <= limit
}

type headerBlockSink interface {
	writeHeaderBlock(ctx http2writeContext, frag []byte, firstFrag bool, lastFrag bool) (err error)
}

func http2splitHeaderBlock(ctx http2writeContext, headerBlock []byte, sink headerBlockSink) (rerr error) {

	var maxFrameSize int32 = 16384
	_ = maxFrameSize
	first := true
	_ = first
	for int32(len(headerBlock)) > 0 {
		frag := headerBlock
		_ = frag
		if int32(len(frag)) > maxFrameSize {
			frag = moxierun.Resize(frag, maxFrameSize)
		}
		headerBlock = moxierun.Reslice(headerBlock, int32(int32(len(frag))), int32(len(headerBlock)))
		if err := sink.writeHeaderBlock(ctx, frag, first, int32(len(headerBlock)) == 0); err != nil {
			return err
		}
		first = false
	}
	return nil
}

type http2writeResHeaders struct {
	streamID      uint32
	httpResCode   int32
	h             Header
	trailers      [][]byte
	endStream     bool
	date          []byte
	contentType   []byte
	contentLength []byte
}

func http2encKV(enc *hpack.Encoder, k []byte, v []byte) {
	if http2VerboseLogs {
		log.Printf(moxierun.Lit("http2: server encoding header %q = %q"), moxierun.AsStringer(k), moxierun.AsStringer(v))
	}
	enc.WriteField(hpack.HeaderField{Name: []byte(k), Value: []byte(v)})
}

func (w *http2writeResHeaders) staysWithinBuffer(limit int32) (rok bool) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2writeResHeaders).staysWithinBuffer called on nil"))
	}

	return false
}

func (w *http2writeResHeaders) writeFrame(ctx http2writeContext) (rerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2writeResHeaders).writeFrame called on nil"))
	}
	enc, buf := ctx.HeaderEncoder()
	_ = enc
	_ = buf
	buf.Reset()
	if w.httpResCode != 0 {
		http2encKV(enc, moxierun.Lit(":status"), http2httpCodeString(w.httpResCode))
	}
	http2encodeHeaders(enc, w.h, w.trailers)
	if int32(len(w.contentType)) != 0 {
		http2encKV(enc, moxierun.Lit("content-type"), w.contentType)
	}
	if int32(len(w.contentLength)) != 0 {
		http2encKV(enc, moxierun.Lit("content-length"), w.contentLength)
	}
	if int32(len(w.date)) != 0 {
		http2encKV(enc, moxierun.Lit("date"), w.date)
	}
	headerBlock := buf.Bytes()
	_ = headerBlock
	if int32(len(headerBlock)) == 0 && w.trailers == nil {
		moxierun.Fatal(moxierun.Lit("unexpected empty hpack"))
	}
	return http2splitHeaderBlock(ctx, headerBlock, w)
}

func (w *http2writeResHeaders) writeHeaderBlock(ctx http2writeContext, frag []byte, firstFrag bool, lastFrag bool) (rerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2writeResHeaders).writeHeaderBlock called on nil"))
	}
	if firstFrag {
		return func() error {
			__moxie_recv := ctx.Framer()
			_ = __moxie_recv
			return __moxie_recv.WriteHeaders(http2HeadersFrameParam{StreamID: w.streamID, BlockFragment: frag, EndStream: w.endStream, EndHeaders: lastFrag})
		}()
	} else {
		return func() error {
			__moxie_recv := ctx.Framer()
			_ = __moxie_recv
			return __moxie_recv.WriteContinuation(w.streamID, lastFrag, frag)
		}()
	}
	panic("moxie: unreachable")
}

type http2writePushPromise struct {
	streamID           uint32
	method             []byte
	url                *url.URL
	h                  Header
	allocatePromisedID http2promisedIDAllocator
	promisedID         uint32
}

type http2promisedIDAllocator interface {
	allocatePromisedID() (uint32, error)
}

func (w *http2writePushPromise) staysWithinBuffer(limit int32) (rok bool) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2writePushPromise).staysWithinBuffer called on nil"))
	}

	return false
}

func (w *http2writePushPromise) writeFrame(ctx http2writeContext) (rerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2writePushPromise).writeFrame called on nil"))
	}
	enc, buf := ctx.HeaderEncoder()
	_ = enc
	_ = buf
	buf.Reset()
	http2encKV(enc, moxierun.Lit(":method"), w.method)
	http2encKV(enc, moxierun.Lit(":scheme"), w.url.Scheme)
	http2encKV(enc, moxierun.Lit(":authority"), w.url.Host)
	http2encKV(enc, moxierun.Lit(":path"), w.url.RequestURI())
	http2encodeHeaders(enc, w.h, nil)
	headerBlock := buf.Bytes()
	_ = headerBlock
	if int32(len(headerBlock)) == 0 {
		moxierun.Fatal(moxierun.Lit("unexpected empty hpack"))
	}
	return http2splitHeaderBlock(ctx, headerBlock, w)
}

func (w *http2writePushPromise) writeHeaderBlock(ctx http2writeContext, frag []byte, firstFrag bool, lastFrag bool) (rerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2writePushPromise).writeHeaderBlock called on nil"))
	}
	if firstFrag {
		return func() error {
			__moxie_recv := ctx.Framer()
			_ = __moxie_recv
			return __moxie_recv.WritePushPromise(http2PushPromiseParam{StreamID: w.streamID, PromiseID: w.promisedID, BlockFragment: frag, EndHeaders: lastFrag})
		}()
	} else {
		return func() error {
			__moxie_recv := ctx.Framer()
			_ = __moxie_recv
			return __moxie_recv.WriteContinuation(w.streamID, lastFrag, frag)
		}()
	}
	panic("moxie: unreachable")
}

type http2write100ContinueHeadersFrame struct {
	streamID uint32
}

func (w *http2write100ContinueHeadersFrame) writeFrame(ctx http2writeContext) (rerr error) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2write100ContinueHeadersFrame).writeFrame called on nil"))
	}
	enc, buf := ctx.HeaderEncoder()
	_ = enc
	_ = buf
	buf.Reset()
	http2encKV(enc, moxierun.Lit(":status"), moxierun.Lit("100"))
	return func() error {
		__moxie_recv := ctx.Framer()
		_ = __moxie_recv
		return __moxie_recv.WriteHeaders(http2HeadersFrameParam{StreamID: w.streamID, BlockFragment: buf.Bytes(), EndStream: false, EndHeaders: true})
	}()
}

func (w *http2write100ContinueHeadersFrame) staysWithinBuffer(limit int32) (rok bool) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2write100ContinueHeadersFrame).staysWithinBuffer called on nil"))
	}

	return 9+2*(int32(len(moxierun.Lit(":status")))+int32(len(moxierun.Lit("100")))) <= limit
}

type http2writeWindowUpdate struct {
	streamID uint32
	n        uint32
}

func (wu *http2writeWindowUpdate) staysWithinBuffer(limit int32) (rok bool) {
	if wu == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2writeWindowUpdate).staysWithinBuffer called on nil"))
	}
	return http2frameHeaderLen+4 <= limit
}

func (wu *http2writeWindowUpdate) writeFrame(ctx http2writeContext) (rerr error) {
	if wu == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2writeWindowUpdate).writeFrame called on nil"))
	}
	return func() error {
		__moxie_recv := ctx.Framer()
		_ = __moxie_recv
		return __moxie_recv.WriteWindowUpdate(wu.streamID, wu.n)
	}()
}

func http2encodeHeaders(enc *hpack.Encoder, h Header, keys [][]byte) {
	if keys == nil {
		sorter := &http2sorter{}
		_ = sorter
		keys = sorter.Keys(h)
	}
	for _, k := range keys {
		_ = k
		vv := h[string(k)]
		_ = vv
		y, asci3 := httpcommon.LowerHeader(k)
		_ = y
		_ = asci3
		if !asci3 {

			continue
		}
		if !http2validWireHeaderFieldName(y) {

			continue
		}
		isTE := moxierun.BytesEqual([]byte(y), moxierun.Lit("transfer-encoding"))
		_ = isTE
		for _, v := range vv {
			_ = v
			if !httpguts.ValidHeaderFieldValue(v) {

				continue
			}

			if isTE && !moxierun.BytesEqual(v, moxierun.Lit("trailers")) {
				continue
			}
			http2encKV(enc, y, v)
		}
	}
}

type http2WriteScheduler interface {
	OpenStream(streamID uint32, options http2OpenStreamOptions)
	CloseStream(streamID uint32)
	AdjustStream(streamID uint32, priority http2PriorityParam)
	Push(wr http2FrameWriteRequest)
	Pop() (wr http2FrameWriteRequest, ok bool)
}

type http2OpenStreamOptions struct {
	PusherID uint32
}

type http2FrameWriteRequest struct {
	write  http2writeFramer
	stream *http2stream
	done   chan error
}

func (wr *http2FrameWriteRequest) StreamID() (rn uint32) {
	if wr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2FrameWriteRequest).StreamID called on nil"))
	}
	if wr.stream == nil {
		if se, ok := moxierun.AssertOK[http2StreamError](wr.write); ok {

			return se.StreamID
		}
		return 0
	}
	return wr.stream.id
}

func (wr *http2FrameWriteRequest) isControl() (rok bool) {
	if wr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2FrameWriteRequest).isControl called on nil"))
	}
	return wr.stream == nil
}

func (wr *http2FrameWriteRequest) DataSize() (rn int32) {
	if wr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2FrameWriteRequest).DataSize called on nil"))
	}
	if wd, ok := wr.write.(*http2writeData); ok {
		return int32(len(wd.p))
	}
	return 0
}

func (wr *http2FrameWriteRequest) Consume(n int32) (rhttp2FrameWriteRequest http2FrameWriteRequest, rhttp2FrameWriteRequest2 http2FrameWriteRequest, rn int32) {
	if wr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2FrameWriteRequest).Consume called on nil"))
	}
	var empty http2FrameWriteRequest
	_ = empty

	wd, ok := wr.write.(*http2writeData)
	_ = wd
	_ = ok
	if !ok || int32(len(wd.p)) == 0 {
		return moxierun.Clone(*wr), moxierun.Clone(empty), 1
	}

	allowed := wr.stream.flow.available()
	_ = allowed
	if n < allowed {
		allowed = n
	}
	if wr.stream.sc.maxFrameSize < allowed {
		allowed = wr.stream.sc.maxFrameSize
	}
	if allowed <= 0 {
		return moxierun.Clone(empty), moxierun.Clone(empty), 0
	}
	if int32(len(wd.p)) > int32(allowed) {
		wr.stream.flow.take(allowed)
		consumed := http2FrameWriteRequest{stream: wr.stream, write: &http2writeData{streamID: wd.streamID, p: moxierun.Reslice(wd.p, int32(0), int32(allowed)), endStream: false}, done: nil}
		_ = consumed

		rest := http2FrameWriteRequest{stream: wr.stream, write: &http2writeData{streamID: wd.streamID, p: moxierun.Reslice(wd.p, int32(allowed), int32(len(wd.p))), endStream: wd.endStream}, done: wr.done}
		_ = rest
		return moxierun.Clone(consumed), moxierun.Clone(rest), 2
	}

	wr.stream.flow.take(int32(int32(len(wd.p))))
	return moxierun.Clone(*wr), moxierun.Clone(empty), 1
}

func (wr http2FrameWriteRequest) String() (rs string) {
	var des []byte
	_ = des
	if s, ok := wr.write.(fmt.Stringer); ok {
		des = []byte(s.String())
	} else {
		des = moxierun.Lit("write framer")
	}
	return string(fmt.Sprintf(moxierun.Lit("[FrameWriteRequest stream=%d, ch=%v, writer=%v]"), wr.StreamID(), wr.done != nil, des))
}

func (wr *http2FrameWriteRequest) replyToWriter(err error) {
	if wr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2FrameWriteRequest).replyToWriter called on nil"))
	}
	if wr.done == nil {
		return
	}
	{
		__moxie_fired := false
		_ = __moxie_fired
		{
			select {
			case wr.done <- err:
				__moxie_fired = true
			default:
			}
			if !__moxie_fired {
				{
					moxierun.Fatal(moxierun.Lit("unbuffered done channel passed in"))
				}
			}
		}
	}

	wr.write = nil
}

type http2writeQueue struct {
	s    []http2FrameWriteRequest
	prev *http2writeQueue
	next *http2writeQueue
}

func (q *http2writeQueue) empty() (rok bool) {
	if q == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2writeQueue).empty called on nil"))
	}
	return int32(len(q.s)) == 0
}

func (q *http2writeQueue) push(wr http2FrameWriteRequest) {
	if q == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2writeQueue).push called on nil"))
	}
	q.s = moxierun.Push(q.s, wr)
}

func (q *http2writeQueue) shift() (rhttp2FrameWriteRequest http2FrameWriteRequest) {
	if q == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2writeQueue).shift called on nil"))
	}
	if int32(len(q.s)) == 0 {
		moxierun.Fatal(moxierun.Lit("invalid use of queue"))
	}
	wr := q.s[0]
	_ = wr

	for k := int32(0); k+1 < int32(len(q.s)); k++ {
		q.s[k] = q.s[k+1]
	}
	q.s[int32(len(q.s))-1] = http2FrameWriteRequest{}
	q.s = moxierun.Resize(q.s, int32(len(q.s))-1)
	return wr
}

func (q *http2writeQueue) consume(n int32) (rhttp2FrameWriteRequest http2FrameWriteRequest, rok bool) {
	if q == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2writeQueue).consume called on nil"))
	}
	if int32(len(q.s)) == 0 {
		return moxierun.Clone(http2FrameWriteRequest{}), false
	}
	consumed, rest, numresult := q.s[0].Consume(n)
	_ = consumed
	_ = rest
	_ = numresult
	switch numresult {
	case 0:
		return moxierun.Clone(http2FrameWriteRequest{}), false
	case 1:
		q.shift()
	case 2:
		q.s[0] = rest
	}
	return moxierun.Clone(consumed), true
}

type http2writeQueuePool struct {
	q []*http2writeQueue
}

func (p *http2writeQueuePool) put(q *http2writeQueue) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2writeQueuePool).put called on nil"))
	}
	for __moxie_i := range q.s {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		q.s[i] = http2FrameWriteRequest{}
	}
	q.s = moxierun.Resize(q.s, 0)
	p.q = moxierun.Push(p.q, q)
}

func (p *http2writeQueuePool) get() (rhttp2writeQueue *http2writeQueue) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2writeQueuePool).get called on nil"))
	}
	var ln int32 = int32(len(p.q))
	_ = ln
	if ln == 0 {
		return &http2writeQueue{}
	}
	var x int32 = ln - 1
	_ = x
	q := p.q[x]
	_ = q
	p.q[x] = nil
	p.q = moxierun.Resize(p.q, x)
	return q
}

var http2priorityDefaultWeight uint8 = 15

type http2PriorityWriteSchedulerConfig struct {
	MaxClosedNodesInTree     int32
	MaxIdleNodesInTree       int32
	ThrottleOutOfOrderWrites bool
}

func http2NewPriorityWriteScheduler(cfg *http2PriorityWriteSchedulerConfig) (rhttp2WriteScheduler http2WriteScheduler) {
	if cfg == nil {

		cfg = &http2PriorityWriteSchedulerConfig{MaxClosedNodesInTree: 10, MaxIdleNodesInTree: 10, ThrottleOutOfOrderWrites: false}
	}
	ws := &http2priorityWriteScheduler{nodes: map[uint32]*http2priorityNode{}, maxClosedNodesInTree: cfg.MaxClosedNodesInTree, maxIdleNodesInTree: cfg.MaxIdleNodesInTree, enableWriteThrottle: cfg.ThrottleOutOfOrderWrites}
	_ = ws
	ws.nodes[0] = &ws.root
	if cfg.ThrottleOutOfOrderWrites {
		ws.writeThrottleLimit = 1024
	} else {
		ws.writeThrottleLimit = math.MaxInt32
	}
	return ws
}

type http2priorityNodeState int32

const (
	http2priorityNodeOpen   http2priorityNodeState = 0
	http2priorityNodeClosed                        = http2priorityNodeState(1)
	http2priorityNodeIdle                          = http2priorityNodeState(2)
)

type http2priorityNode struct {
	q            http2writeQueue
	id           uint32
	weight       uint8
	state        http2priorityNodeState
	bytes        int64
	subtreeBytes int64
	parent       *http2priorityNode
	kids         *http2priorityNode
	prev         *http2priorityNode
	next         *http2priorityNode
}

func (n *http2priorityNode) setParent(parent *http2priorityNode) {
	if n == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2priorityNode).setParent called on nil"))
	}
	if n == parent {
		moxierun.Fatal(moxierun.Lit("setParent to self"))
	}
	if n.parent == parent {
		return
	}

	if paren2 := n.parent; paren2 != nil {
		if n.prev == nil {
			paren2.kids = n.next
		} else {
			n.prev.next = n.next
		}
		if n.next != nil {
			n.next.prev = n.prev
		}
	}

	n.parent = parent
	if parent == nil {
		n.next = nil
		n.prev = nil
	} else {
		n.next = parent.kids
		n.prev = nil
		if n.next != nil {
			n.next.prev = n
		}
		parent.kids = n
	}
}

func (n *http2priorityNode) addBytes(b int64) {
	if n == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2priorityNode).addBytes called on nil"))
	}
	n.bytes += b
	for ; n != nil; n = n.parent {
		n.subtreeBytes += b
	}
}

type http2priorityVisitor interface {
	visitNode(n *http2priorityNode, openParent bool) bool
}

func (n *http2priorityNode) walkReadyInOrder(openParent bool, tmp *[]*http2priorityNode, f http2priorityVisitor) (rok bool) {
	if n == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2priorityNode).walkReadyInOrder called on nil"))
	}
	if !n.q.empty() && f.visitNode(n, openParent) {
		return true
	}
	if n.kids == nil {
		return false
	}

	if n.id != 0 {
		openParent = openParent || (n.state == http2priorityNodeOpen)
	}

	w := n.kids.weight
	_ = w
	needSort := false
	_ = needSort
	for k := n.kids.next; k != nil; k = k.next {
		if k.weight != w {
			needSort = true
			break
		}
	}
	if !needSort {
		for k := n.kids; k != nil; k = k.next {
			if k.walkReadyInOrder(openParent, tmp, f) {
				return true
			}
		}
		return false
	}

	*tmp = moxierun.Resize(*tmp, 0)
	for n.kids != nil {
		*tmp = moxierun.Push(*tmp, n.kids)
		n.kids.setParent(nil)
	}
	z := http2sortPriorityNodeSiblings{z: *tmp}
	_ = z
	sort.Sort(&z)
	for i := int32(int32(len(*tmp)) - 1); i >= 0; i-- {
		(*tmp)[i].setParent(n)
	}
	for k := n.kids; k != nil; k = k.next {
		if k.walkReadyInOrder(openParent, tmp, f) {
			return true
		}
	}
	return false
}

type http2sortPriorityNodeSiblings struct {
	z []*http2priorityNode
}

func (s *http2sortPriorityNodeSiblings) Len() (rn int32) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2sortPriorityNodeSiblings).Len called on nil"))
	}
	return int32(len(s.z))
}

func (s *http2sortPriorityNodeSiblings) Swap(i int32, k int32) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2sortPriorityNodeSiblings).Swap called on nil"))
	}
	s.z[i], s.z[k] = s.z[k], s.z[i]
}

func (s *http2sortPriorityNodeSiblings) Less(i int32, k int32) (rok bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2sortPriorityNodeSiblings).Less called on nil"))
	}

	wi, bi := float64(s.z[i].weight+1), float64(s.z[i].subtreeBytes)
	_ = wi
	_ = bi
	wk, bk := float64(s.z[k].weight+1), float64(s.z[k].subtreeBytes)
	_ = wk
	_ = bk
	if bi == 0 && bk == 0 {
		return wi >= wk
	}
	if bk == 0 {
		return false
	}
	return bi/bk <= wi/wk
}

type http2priorityWriteScheduler struct {
	root                 http2priorityNode
	nodes                map[uint32]*http2priorityNode
	maxID                uint32
	closedNodes          []*http2priorityNode
	idleNodes            []*http2priorityNode
	maxClosedNodesInTree int32
	maxIdleNodesInTree   int32
	writeThrottleLimit   int32
	enableWriteThrottle  bool
	tmp                  []*http2priorityNode
	queuePool            http2writeQueuePool
}

func (ws *http2priorityWriteScheduler) OpenStream(streamID uint32, options http2OpenStreamOptions) {
	if ws == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2priorityWriteScheduler).OpenStream called on nil"))
	}

	if curr := ws.nodes[streamID]; curr != nil {
		if curr.state != http2priorityNodeIdle {
			moxierun.Fatal(fmt.Sprintf(moxierun.Lit("stream %d already opened"), streamID))
		}
		curr.state = http2priorityNodeOpen
		return
	}

	parent := ws.nodes[options.PusherID]
	_ = parent
	if parent == nil {
		parent = &ws.root
	}
	n := &http2priorityNode{q: *ws.queuePool.get(), id: streamID, weight: http2priorityDefaultWeight, state: http2priorityNodeOpen}
	_ = n
	n.setParent(parent)
	ws.nodes[streamID] = n
	if streamID > ws.maxID {
		ws.maxID = streamID
	}
}

func (ws *http2priorityWriteScheduler) CloseStream(streamID uint32) {
	if ws == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2priorityWriteScheduler).CloseStream called on nil"))
	}
	if streamID == 0 {
		moxierun.Fatal(moxierun.Lit("violation of WriteScheduler interface: cannot close stream 0"))
	}
	if ws.nodes[streamID] == nil {
		moxierun.Fatal(fmt.Sprintf(moxierun.Lit("violation of WriteScheduler interface: unknown stream %d"), streamID))
	}
	if ws.nodes[streamID].state != http2priorityNodeOpen {
		moxierun.Fatal(fmt.Sprintf(moxierun.Lit("violation of WriteScheduler interface: stream %d already closed"), streamID))
	}
	n := ws.nodes[streamID]
	_ = n
	n.state = http2priorityNodeClosed
	n.addBytes(-n.bytes)
	q := n.q
	_ = q
	ws.queuePool.put(&q)
	n.q.s = nil
	if ws.maxClosedNodesInTree > 0 {
		ws.addClosedOrIdleNode(&ws.closedNodes, ws.maxClosedNodesInTree, n)
	} else {
		ws.removeNode(n)
	}
}

func (ws *http2priorityWriteScheduler) AdjustStream(streamID uint32, priority http2PriorityParam) {
	if ws == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2priorityWriteScheduler).AdjustStream called on nil"))
	}
	if streamID == 0 {
		moxierun.Fatal(moxierun.Lit("adjustPriority on root"))
	}

	n := ws.nodes[streamID]
	_ = n
	if n == nil {
		if streamID <= ws.maxID || ws.maxIdleNodesInTree == 0 {
			return
		}
		ws.maxID = streamID
		n = &http2priorityNode{q: *ws.queuePool.get(), id: streamID, weight: http2priorityDefaultWeight, state: http2priorityNodeIdle}
		n.setParent(&ws.root)
		ws.nodes[streamID] = n
		ws.addClosedOrIdleNode(&ws.idleNodes, ws.maxIdleNodesInTree, n)
	}

	parent := ws.nodes[priority.StreamDep]
	_ = parent
	if parent == nil {
		n.setParent(&ws.root)
		n.weight = http2priorityDefaultWeight
		return
	}

	if n == parent {
		return
	}

	for x := parent.parent; x != nil; x = x.parent {
		if x == n {
			parent.setParent(n.parent)
			break
		}
	}

	if priority.Exclusive {
		k := parent.kids
		_ = k
		var next *http2priorityNode
		_ = next
		for k != nil {
			next = k.next
			if k != n {
				k.setParent(n)
			}
			k = next
		}
	}
	n.setParent(parent)
	n.weight = priority.Weight
}

func (ws *http2priorityWriteScheduler) Push(wr http2FrameWriteRequest) {
	if ws == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2priorityWriteScheduler).Push called on nil"))
	}
	var n *http2priorityNode
	_ = n
	if wr.isControl() {
		n = &ws.root
	} else {
		id := wr.StreamID()
		_ = id
		n = ws.nodes[id]
		if n == nil {

			if wr.DataSize() > 0 {
				moxierun.Fatal(moxierun.Lit("add DATA on non-open stream"))
			}
			n = &ws.root
		}
	}
	n.q.push(wr)
}

func (ws *http2priorityWriteScheduler) Pop() (wr http2FrameWriteRequest, ok bool) {
	if ws == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2priorityWriteScheduler).Pop called on nil"))
	}
	v := &http2popVisitor{ws: ws}
	_ = v
	ws.root.walkReadyInOrder(false, &ws.tmp, v)
	return moxierun.Clone(v.wr), v.ok
}

type http2popVisitor struct {
	ws *http2priorityWriteScheduler
	wr http2FrameWriteRequest
	ok bool
}

func (v *http2popVisitor) visitNode(n *http2priorityNode, openParent bool) (rok bool) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2popVisitor).visitNode called on nil"))
	}
	limit := int32(math.MaxInt32)
	_ = limit
	if openParent {
		limit = v.ws.writeThrottleLimit
	}
	v.wr, v.ok = n.q.consume(limit)
	if !v.ok {
		return false
	}
	n.addBytes(int64(v.wr.DataSize()))

	if openParent {
		v.ws.writeThrottleLimit += 1024
		if v.ws.writeThrottleLimit < 0 {
			v.ws.writeThrottleLimit = math.MaxInt32
		}
	} else if v.ws.enableWriteThrottle {
		v.ws.writeThrottleLimit = 1024
	}
	return true
}

func (ws *http2priorityWriteScheduler) addClosedOrIdleNode(list *[]*http2priorityNode, maxSize int32, n *http2priorityNode) {
	if ws == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2priorityWriteScheduler).addClosedOrIdleNode called on nil"))
	}
	if maxSize == 0 {
		return
	}
	if int32(len(*list)) == maxSize {

		ws.removeNode((*list)[0])
		x := moxierun.Reslice((*list), int32(1), int32(len((*list))))
		_ = x
		copy(*list, x)
		*list = moxierun.Reslice((*list), int32(0), int32(int32(len(x))))
	}
	*list = moxierun.Push(*list, n)
}

func (ws *http2priorityWriteScheduler) removeNode(n *http2priorityNode) {
	if ws == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2priorityWriteScheduler).removeNode called on nil"))
	}
	for n.kids != nil {
		n.kids.setParent(n.parent)
	}
	n.setParent(nil)
	delete(ws.nodes, n.id)
}

func http2NewRandomWriteScheduler() (rhttp2WriteScheduler http2WriteScheduler) {
	return &http2randomWriteScheduler{sq: map[uint32]*http2writeQueue{}}
}

type http2randomWriteScheduler struct {
	zero      http2writeQueue
	sq        map[uint32]*http2writeQueue
	queuePool http2writeQueuePool
}

func (ws *http2randomWriteScheduler) OpenStream(streamID uint32, options http2OpenStreamOptions) {
	if ws == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2randomWriteScheduler).OpenStream called on nil"))
	}

}

func (ws *http2randomWriteScheduler) CloseStream(streamID uint32) {
	if ws == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2randomWriteScheduler).CloseStream called on nil"))
	}
	q, ok := ws.sq[streamID]
	_ = q
	_ = ok
	if !ok {
		return
	}
	delete(ws.sq, streamID)
	ws.queuePool.put(q)
}

func (ws *http2randomWriteScheduler) AdjustStream(streamID uint32, priority http2PriorityParam) {
	if ws == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2randomWriteScheduler).AdjustStream called on nil"))
	}

}

func (ws *http2randomWriteScheduler) Push(wr http2FrameWriteRequest) {
	if ws == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2randomWriteScheduler).Push called on nil"))
	}
	if wr.isControl() {
		ws.zero.push(wr)
		return
	}
	id := wr.StreamID()
	_ = id
	q, ok := ws.sq[id]
	_ = q
	_ = ok
	if !ok {
		q = ws.queuePool.get()
		ws.sq[id] = q
	}
	q.push(wr)
}

func (ws *http2randomWriteScheduler) Pop() (rhttp2FrameWriteRequest http2FrameWriteRequest, rok bool) {
	if ws == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2randomWriteScheduler).Pop called on nil"))
	}

	if !ws.zero.empty() {
		return moxierun.Clone(ws.zero.shift()), true
	}
	for _, streamID := range moxierun.SortedKeys(ws.sq) {
		_ = streamID
		q := ws.sq[streamID]
		_ = q
		if wr, ok := q.consume(math.MaxInt32); ok {
			if q.empty() {
				delete(ws.sq, streamID)
				ws.queuePool.put(q)
			}
			return moxierun.Clone(wr), true
		}
	}

	return moxierun.Clone(http2FrameWriteRequest{}), false
}

type http2roundRobinWriteScheduler struct {
	control   http2writeQueue
	streams   map[uint32]*http2writeQueue
	head      *http2writeQueue
	queuePool http2writeQueuePool
}

func http2newRoundRobinWriteScheduler() (rhttp2WriteScheduler http2WriteScheduler) {
	ws := &http2roundRobinWriteScheduler{streams: map[uint32]*http2writeQueue{}}
	_ = ws
	return ws
}

func (ws *http2roundRobinWriteScheduler) OpenStream(streamID uint32, options http2OpenStreamOptions) {
	if ws == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2roundRobinWriteScheduler).OpenStream called on nil"))
	}
	if ws.streams[streamID] != nil {
		moxierun.Fatal(fmt.Sprintf(moxierun.Lit("stream %d already opened"), streamID))
	}
	q := ws.queuePool.get()
	_ = q
	ws.streams[streamID] = q
	if ws.head == nil {
		ws.head = q
		q.next = q
		q.prev = q
	} else {

		q.prev = ws.head.prev
		q.next = ws.head
		q.prev.next = q
		q.next.prev = q
	}
}

func (ws *http2roundRobinWriteScheduler) CloseStream(streamID uint32) {
	if ws == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2roundRobinWriteScheduler).CloseStream called on nil"))
	}
	q := ws.streams[streamID]
	_ = q
	if q == nil {
		return
	}
	if q.next == q {

		ws.head = nil
	} else {
		q.prev.next = q.next
		q.next.prev = q.prev
		if ws.head == q {
			ws.head = q.next
		}
	}
	delete(ws.streams, streamID)
	ws.queuePool.put(q)
}

func (ws *http2roundRobinWriteScheduler) AdjustStream(streamID uint32, priority http2PriorityParam) {
	if ws == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2roundRobinWriteScheduler).AdjustStream called on nil"))
	}
}

func (ws *http2roundRobinWriteScheduler) Push(wr http2FrameWriteRequest) {
	if ws == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2roundRobinWriteScheduler).Push called on nil"))
	}
	if wr.isControl() {
		ws.control.push(wr)
		return
	}
	q := ws.streams[wr.StreamID()]
	_ = q
	if q == nil {

		if wr.DataSize() > 0 {
			moxierun.Fatal(moxierun.Lit("add DATA on non-open stream"))
		}
		ws.control.push(wr)
		return
	}
	q.push(wr)
}

func (ws *http2roundRobinWriteScheduler) Pop() (rhttp2FrameWriteRequest http2FrameWriteRequest, rok bool) {
	if ws == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: http.(*http2roundRobinWriteScheduler).Pop called on nil"))
	}

	if !ws.control.empty() {
		return moxierun.Clone(ws.control.shift()), true
	}
	if ws.head == nil {
		return moxierun.Clone(http2FrameWriteRequest{}), false
	}
	q := ws.head
	_ = q
	for {
		if wr, ok := q.consume(math.MaxInt32); ok {
			ws.head = q.next
			return moxierun.Clone(wr), true
		}
		q = q.next
		if q == ws.head {
			break
		}
	}
	return moxierun.Clone(http2FrameWriteRequest{}), false
}

var ErrBodyNotAllowed error

var ErrContentLength error

var ErrHijacked error

var ErrWriteAfterFlush error

var errBlankCookie error

var errCloseIdle error

var errCloseIdleConns error

var errConnBroken error

var errCookieNumLimitExceeded error

var errCrossOriginRequest error

var errCrossOriginRequestFromOldBrowser error

var errEqualNotFoundInCookie error

var errIdleConnTimeout error

var errInvalidCookieName error

var errInvalidCookieValue error

var errKeepAlivesDisabled error

var errReadLoopExiting error

var errServerClosedIdle error

var errTooManyIdle error

var errTooManyIdleHost error

var http2ErrPushLimitReached error

var http2ErrRecursivePush error

var http2errClientConnClosed error

var http2errClientConnGotGoAway error

var http2errClientConnNotEstablished error

var http2errClientConnUnusable error

var http2errClientDisconnected error

var http2errClosedBody error

var http2errClosedPipeWrite error

var http2errDepStreamID error

var http2errHandlerComplete error

var http2errMixPseudoHeaderTypes error

var http2errPadBytes error

var http2errPadLength error

var http2errPseudoAfterRegular error

var http2errReqBodyTooLong error

var http2errResponseHeaderListSize error

var http2errStopReqBodyWrite error

var http2errStopReqBodyWriteAndCancel error

var http2errStreamClosed error

var http2errStreamID error

var http2errUninitializedPipeWrite error

func init() {
	http2padZerosTbl = []byte{}
	http2frameNamesTbl = [][]byte{0x0: moxierun.Lit("DATA"), 0x1: moxierun.Lit("HEADERS"), 0x2: moxierun.Lit("PRIORITY"), 0x3: moxierun.Lit("RST_STREAM"), 0x4: moxierun.Lit("SETTINGS"), 0x5: moxierun.Lit("PUSH_PROMISE"), 0x6: moxierun.Lit("PING"), 0x7: moxierun.Lit("GOAWAY"), 0x8: moxierun.Lit("WINDOW_UPDATE"), 0x9: moxierun.Lit("CONTINUATION")}
	http2frameParsersTbl = []http2frameParser{0x0: http2parseDataFrame, 0x1: http2parseHeadersFrame, 0x2: http2parsePriorityFrame, 0x3: http2parseRSTStreamFrame, 0x4: http2parseSettingsFrame, 0x5: http2parsePushPromise, 0x6: http2parsePingFrame, 0x7: http2parseGoAwayFrame, 0x8: http2parseWindowUpdateFrame, 0x9: http2parseContinuationFrame}
	http2stateNameTbl = [][]byte{0: moxierun.Lit("Idle"), http2streamState(1): moxierun.Lit("Open"), http2streamState(2): moxierun.Lit("HalfClosedLocal"), http2streamState(3): moxierun.Lit("HalfClosedRemote"), http2streamState(4): moxierun.Lit("Closed")}
	errCrossOriginRequest = errors.New(moxierun.Lit("cross-origin request detected from Sec-Fetch-Site header"))
	errCrossOriginRequestFromOldBrowser = errors.New(moxierun.Concat(moxierun.Lit("cross-origin request detected, and/or browser is out of date: "), moxierun.Lit("Sec-Fetch-Site is missing, and Origin does not match Host")))
	http2errRequestCanceled = errors.New(moxierun.Lit("net/http: request canceled"))
	errRequestCanceled = http2errRequestCanceled
	errClosed = errors.New(moxierun.Lit("net/http: reader is closed"))
	errChanNoRoute = errors.New(moxierun.Lit("http: channel handler: no route"))
	ErrLineTooLong = internal.ErrLineTooLong
	http2errRequestHeaderListSize = httpcommon.ErrRequestHeaderListSize
	ProxyFromEnvironment = func() ProxyFunc {
		__moxie_iface_tmp := envProxy{}
		return &__moxie_iface_tmp
	}()
	ErrNoLocation = errors.New(moxierun.Lit("http: no Location header in response"))
	ErrBodyReadAfterClose = errors.New(moxierun.Lit("http: invalid Read on closed Body"))
	errTrailerEOF = errors.New(moxierun.Lit("http: unexpected EOF reading trailer"))
	ErrSchemeMismatch = errors.New(moxierun.Lit("http: server gave HTTP response to HTTPS client"))
	ErrUseLastResponse = errors.New(moxierun.Lit("net/http: use last response"))
	errBlankCookie = errors.New(moxierun.Lit("http: blank cookie"))
	errEqualNotFoundInCookie = errors.New(moxierun.Lit("http: '=' not found in cookie"))
	errInvalidCookieName = errors.New(moxierun.Lit("http: invalid cookie name"))
	errInvalidCookieValue = errors.New(moxierun.Lit("http: invalid cookie value"))
	errCookieNumLimitExceeded = errors.New(moxierun.Lit("http: number of cookies exceeded limit"))
	errInvalidUnsafePath = errors.New(moxierun.Lit("http: invalid or unsafe file path"))
	errSeeker = errors.New(moxierun.Lit("seeker can't seek"))
	errNoOverlap = errors.New(moxierun.Lit("invalid range: failed to overlap"))
	errMissingSeek = errors.New(moxierun.Lit("io.File missing Seek method"))
	errMissingReadDir = errors.New(moxierun.Lit("io.File directory missing ReadDir method"))
	http2errReadEmpty = errors.New(moxierun.Lit("read from empty dataBuffer"))
	http2errFromPeer = errors.New(moxierun.Lit("received from peer"))
	http2errMixPseudoHeaderTypes = errors.New(moxierun.Lit("mix of request and response pseudo headers"))
	http2errPseudoAfterRegular = errors.New(moxierun.Lit("pseudo header field after regular"))
	http2ErrFrameTooLarge = errors.New(moxierun.Lit("http2: frame too large"))
	http2errStreamID = errors.New(moxierun.Lit("invalid stream ID"))
	http2errDepStreamID = errors.New(moxierun.Lit("invalid dependent stream ID"))
	http2errPadLength = errors.New(moxierun.Lit("pad length too large"))
	http2errPadBytes = errors.New(moxierun.Lit("padding bytes must all be zeros unless AllowIllegalWrites is enabled"))
	http2errClosedPipeWrite = errors.New(moxierun.Lit("write on closed buffer"))
	http2errUninitializedPipeWrite = errors.New(moxierun.Lit("write on uninitialized buffer"))
	http2errClientDisconnected = errors.New(moxierun.Lit("client disconnected"))
	http2errClosedBody = errors.New(moxierun.Lit("body closed by handler"))
	http2errHandlerComplete = errors.New(moxierun.Lit("http2: request body closed due to handler exiting"))
	http2errStreamClosed = errors.New(moxierun.Lit("http2: stream closed"))
	http2errPrefaceTimeout = errors.New(moxierun.Lit("timeout waiting for client preface"))
	http2ErrRecursivePush = errors.New(moxierun.Lit("http2: recursive push not allowed"))
	http2ErrPushLimitReached = errors.New(moxierun.Lit("http2: push would exceed peer's SETTINGS_MAX_CONCURRENT_STREAMS"))
	http2errClientConnClosed = errors.New(moxierun.Lit("http2: client conn is closed"))
	http2errClientConnUnusable = errors.New(moxierun.Lit("http2: client conn not usable"))
	http2errClientConnNotEstablished = errors.New(moxierun.Lit("http2: client conn could not be established"))
	http2errClientConnGotGoAway = errors.New(moxierun.Lit("http2: Transport received Server's graceful shutdown GOAWAY"))
	http2errRequestCanceled = errors.New(moxierun.Lit("net/http: request canceled"))
	errRequestCanceled = http2errRequestCanceled
	http2errExtendedConnectNotSupported = errors.New(moxierun.Lit("net/http: extended connect not supported by peer"))
	http2errStopReqBodyWrite = errors.New(moxierun.Lit("http2: aborting request body write"))
	http2errStopReqBodyWriteAndCancel = errors.New(moxierun.Lit("http2: canceling request"))
	http2errReqBodyTooLong = errors.New(moxierun.Lit("http2: request body larger than specified content length"))
	http2errClosedResponseBody = errors.New(moxierun.Lit("http2: response body closed"))
	http2errResponseHeaderListSize = errors.New(moxierun.Lit("http2: response header list larger than advertised limit"))
	ErrMissingFile = errors.New(moxierun.Lit("http: no such file"))
	ErrNoCookie = errors.New(moxierun.Lit("http: named cookie not present"))
	errMissingHost = errors.New(moxierun.Lit("http: Request.Write on Request with no Host or URL set"))
	ErrBodyNotAllowed = errors.New(moxierun.Lit("http: request method or response status code does not allow body"))
	ErrHijacked = errors.New(moxierun.Lit("http: connection has been hijacked"))
	ErrContentLength = errors.New(moxierun.Lit("http: wrote more than the declared Content-Length"))
	ErrWriteAfterFlush = errors.New(moxierun.Lit("unused"))
	errTooLarge = errors.New(moxierun.Lit("http: request too large"))
	ErrAbortHandler = errors.New(moxierun.Lit("net/http: abort Handler"))
	ErrServerClosed = errors.New(moxierun.Lit("http: Server closed"))
	ErrHandlerTimeout = errors.New(moxierun.Lit("http: Handler timeout"))
	errCannotRewind = errors.New(moxierun.Lit("net/http: cannot rewind body after connection loss"))
	ErrSkipAltProtocol = errors.New(moxierun.Lit("net/http: skip alternate protocol"))
	errKeepAlivesDisabled = errors.New(moxierun.Lit("http: putIdleConn: keep alives disabled"))
	errConnBroken = errors.New(moxierun.Lit("http: putIdleConn: connection is in bad state"))
	errCloseIdle = errors.New(moxierun.Lit("http: putIdleConn: CloseIdleConnections was called"))
	errTooManyIdle = errors.New(moxierun.Lit("http: putIdleConn: too many idle connections"))
	errTooManyIdleHost = errors.New(moxierun.Lit("http: putIdleConn: too many idle connections for host"))
	errCloseIdleConns = errors.New(moxierun.Lit("http: CloseIdleConnections called"))
	errReadLoopExiting = errors.New(moxierun.Lit("http: persistConn.readLoop exiting"))
	errIdleConnTimeout = errors.New(moxierun.Lit("http: idle connection timeout"))
	errServerClosedIdle = errors.New(moxierun.Lit("http: server closed idle connection"))
	errCallerOwnsConn = errors.New(moxierun.Lit("read loop ending; caller owns writable underlying conn"))
	errRequestCanceledConn = errors.New(moxierun.Lit("net/http: request canceled while waiting for connection"))
	errRequestDone = errors.New(moxierun.Lit("net/http: request completed"))
	errReadOnClosedResBody = errors.New(moxierun.Lit("http: read on closed response body"))
}

var http2padZerosTbl []byte

var http2frameNamesTbl [][]byte

var http2frameParsersTbl []http2frameParser

var http2stateNameTbl [][]byte

func _http2padZeros() (r []byte) { return []byte(http2padZerosTbl) }

func _http2frameNames() (r [][]byte) { return http2frameNamesTbl }

func _http2frameParsers() (r []http2frameParser) { return http2frameParsersTbl }

func _http2stateName() (r [][]byte) { return http2stateNameTbl }

//mxtogo:generated stringer
func (v http2clientConnPool) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2dialCall) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2addConnCall) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2noDialClientConnPool) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2http2Config) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2dataBuffer) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2inflow) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2outflow) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2frameParser) String() string {
	return string("func(fc *http2frameCache, fh http2FrameHeader, countError func(string), payload string) (http2Frame, error)")
}

//mxtogo:generated stringer
func (v http2Framer) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2frameCache) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2DataFrame) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2SettingsFrame) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2PingFrame) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2GoAwayFrame) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2UnknownFrame) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2WindowUpdateFrame) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2HeadersFrame) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2HeadersFrameParam) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2PriorityFrame) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2PriorityParam) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2RSTStreamFrame) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2ContinuationFrame) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2PushPromiseFrame) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2PushPromiseParam) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2MetaHeadersFrame) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2metaHeaderSink) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2bufferedWriter) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2sorter) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2pipe) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2Server) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v settingsDebugSink) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v clientSettingsSink) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2serverInternalState) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v h2TLSNextProto) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v h2UnencryptedTLSNextProto) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2ServeConnOpts) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2serverConn) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2stream) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2readFrameResult) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2frameGateDone) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2frameWriteResult) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2setDeadlineMsg) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2unstartedHandler) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2bodyReadMsg) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2requestBody) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2responseWriter) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2responseWriterState) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2chunkWriter) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2startPushRequest) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2pushPromiseAllocator) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v headerKeySink) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2badRequestHandler) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2timeTimer) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2Transport) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2transportTestHooks) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v h2TLSUpgrade) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v h2UnencryptedUpgrade) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2ClientConn) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2clientStream) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2stickyErrWriter) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2RoundTripOpt) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2ClientConnState) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2clientConnIdleState) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2resAndError) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2clientConnReadLoop) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2transportResponseBody) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2noBodyReader) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2missingBody) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2erringRoundTripper) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2gzipReader) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2errorReader) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2noDialH2RoundTripper) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2flushFrameWriter) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2writeSettings) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2writeGoAway) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2writePing) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2writePingAck) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2writeSettingsAck) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2writeResHeaders) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2writePushPromise) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2write100ContinueHeadersFrame) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2writeWindowUpdate) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2OpenStreamOptions) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2writeQueue) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2writeQueuePool) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2PriorityWriteSchedulerConfig) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2priorityNode) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2sortPriorityNodeSiblings) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2priorityWriteScheduler) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2popVisitor) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2randomWriteScheduler) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v http2roundRobinWriteScheduler) String() string {
	return string(moxierun.Render(v))
}
