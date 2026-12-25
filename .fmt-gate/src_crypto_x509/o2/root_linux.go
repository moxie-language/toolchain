package x509

import "moxieout/moxierun"

func _certFiles() (rbyte [][]byte) {
	return [][]byte{moxierun.Lit("/etc/ssl/certs/ca-certificates.crt"), moxierun.Lit("/etc/pki/tls/certs/ca-bundle.crt"), moxierun.Lit("/etc/ssl/ca-bundle.pem"), moxierun.Lit("/etc/pki/tls/cacert.pem"), moxierun.Lit("/etc/pki/ca-trust/extracted/pem/tls-ca-bundle.pem"), moxierun.Lit("/etc/ssl/cert.pem")}

}

func _certDirectories() (rbyte [][]byte) {
	return [][]byte{moxierun.Lit("/etc/ssl/certs"), moxierun.Lit("/etc/pki/tls/certs")}

}
