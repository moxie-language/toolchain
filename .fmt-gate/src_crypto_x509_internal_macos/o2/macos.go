package macos

import (
	"moxieout/errors"
	"moxieout/moxierun"
	"moxieout/time"
)

var ErrSecCertificateExpired int32 = -67818

var ErrSecHostNameMismatch int32 = -67602

var ErrSecNotTrusted int32 = -67843

var ErrNoTrustSettings error

func SecPolicyAppleSSL() (rcFRef CFRef) {
	return CFRef(StringToCFString(moxierun.Lit("1.2.840.113635.100.1.3")))
}

func SecPolicyOid() (rcFRef CFRef) {
	return CFRef(StringToCFString(moxierun.Lit("SecPolicyOid")))
}

func SecTrustSettingsPolicy() (rcFRef CFRef) {
	return CFRef(StringToCFString(moxierun.Lit("kSecTrustSettingsPolicy")))
}

func SecTrustSettingsPolicyString() (rcFRef CFRef) {
	return CFRef(StringToCFString(moxierun.Lit("kSecTrustSettingsPolicyString")))
}

func SecTrustSettingsResultKey() (rcFRef CFRef) {
	return CFRef(StringToCFString(moxierun.Lit("kSecTrustSettingsResult")))
}

func CFArrayAppendValue(array CFRef, val CFRef) {
}

func CFArrayGetCount(array CFRef) (rn int32) { return 0 }

func CFDataGetBytePtr(data CFRef) (rn uintptr) { return 0 }

func CFDataGetLength(data CFRef) (rn int32) { return 0 }

func CFDataToSlice(data CFRef) (rb []byte) { return nil }

func CFEqual(a CFRef, b CFRef) (rok bool) { return false }

func CFErrorGetCode(errRef CFRef) (rn int32) { return 0 }

func CFNumberGetValue(num CFRef) (rn int32, rerr error) {
	return 0, errors.New(moxierun.Lit("not implemented"))
}

func CFRelease(ref CFRef) {
}

func CFStringToString(ref CFRef) (rb []byte) { return moxierun.Lit("") }

func ReleaseCFArray(array CFRef) {
}

func SecCertificateCopyData(cert CFRef) (rb []byte, rerr error) {
	return nil, errors.New(moxierun.Lit("not implemented"))
}

func SecTrustCopyCertificateChain(trustObj CFRef) (rcFRef CFRef, rerr error) {
	return 0, errors.New(moxierun.Lit("not implemented"))
}

func SecTrustEvaluateWithError(trustObj CFRef) (rn int32, rerr error) {
	return 0, errors.New(moxierun.Lit("not implemented"))
}

func SecTrustGetCertificateCount(trustObj CFRef) (rn int32) { return 0 }

func SecTrustGetResult(trustObj CFRef, result CFRef) (rcFRef CFRef, rcFRef2 CFRef, rerr error) {
	return 0, 0, errors.New(moxierun.Lit("not implemented"))
}

func SecTrustSetVerifyDate(trustObj CFRef, dateRef CFRef) (rerr error) {
	return errors.New(moxierun.Lit("not implemented"))
}

type CFRef uintptr

func BytesToCFData(b []byte) (rcFRef CFRef) { return 0 }

func CFArrayCreateMutable() (rcFRef CFRef) { return 0 }

func CFArrayGetValueAtIndex(array CFRef, index int32) (rcFRef CFRef) {
	return 0
}

func CFDateCreate(seconds float64) (rcFRef CFRef) { return 0 }

func CFDictionaryGetValueIfPresent(dict CFRef, key CFString) (value CFRef, ok bool) {
	return 0, false
}

func CFErrorCopyDescription(errRef CFRef) (rcFRef CFRef) { return 0 }

func CFStringCreateExternalRepresentation(strRef CFRef) (rcFRef CFRef, rerr error) {
	return 0, errors.New(moxierun.Lit("not implemented"))
}

func SecCertificateCreateWithData(b []byte) (rcFRef CFRef, rerr error) {
	return 0, errors.New(moxierun.Lit("not implemented"))
}

func SecPolicyCreateSSL(name []byte) (rcFRef CFRef, rerr error) {
	return 0, errors.New(moxierun.Lit("not implemented"))
}

func SecTrustCreateWithCertificates(certs CFRef, policies CFRef) (rcFRef CFRef, rerr error) {
	return 0, errors.New(moxierun.Lit("not implemented"))
}

func SecTrustEvaluate(trustObj CFRef) (rcFRef CFRef, rerr error) {
	return 0, errors.New(moxierun.Lit("not implemented"))
}

func SecTrustGetCertificateAtIndex(trustObj CFRef, i int32) (rcFRef CFRef, rerr error) {
	return 0, errors.New(moxierun.Lit("not implemented"))
}

func SecTrustSettingsCopyCertificates(domain SecTrustSettingsDomain) (certArray CFRef, err error) {
	return 0, errors.New(moxierun.Lit("not implemented"))
}

func SecTrustSettingsCopyTrustSettings(cert CFRef, domain SecTrustSettingsDomain) (trustSettings CFRef, err error) {
	return 0, errors.New(moxierun.Lit("not implemented"))
}

func TimeToCFDateRef(t time.Time) (rcFRef CFRef) { return 0 }

type CFString CFRef

func StringToCFString(s []byte) (rcFString CFString) { return 0 }

type OSStatus struct {
}

func (s OSStatus) Error() (rs string) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname Error is not implemented"))
	panic("moxie: unreachable")
}

func (s OSStatus) String() (rs string) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname String is not implemented"))
	panic("moxie: unreachable")
}

type SecTrustResultType int32

const (
	SecTrustResultInvalid                 SecTrustResultType = 0
	SecTrustResultProceed                                    = SecTrustResultType(1)
	SecTrustResultConfirm                                    = SecTrustResultType(2)
	SecTrustResultDeny                                       = SecTrustResultType(3)
	SecTrustResultUnspecified                                = SecTrustResultType(4)
	SecTrustResultRecoverableTrustFailure                    = SecTrustResultType(5)
	SecTrustResultFatalTrustFailure                          = SecTrustResultType(6)
	SecTrustResultOtherError                                 = SecTrustResultType(7)
)

type SecTrustSettingsDomain int32

const (
	SecTrustSettingsDomainUser   SecTrustSettingsDomain = 0
	SecTrustSettingsDomainAdmin                         = SecTrustSettingsDomain(1)
	SecTrustSettingsDomainSystem                        = SecTrustSettingsDomain(2)
)

type SecTrustSettingsResult int32

const (
	SecTrustSettingsResultInvalid     SecTrustSettingsResult = 0
	SecTrustSettingsResultTrustRoot                          = SecTrustSettingsResult(1)
	SecTrustSettingsResultTrustAsRoot                        = SecTrustSettingsResult(2)
	SecTrustSettingsResultDeny                               = SecTrustSettingsResult(3)
	SecTrustSettingsResultUnspecified                        = SecTrustSettingsResult(4)
)

func init() { ErrNoTrustSettings = errors.New(moxierun.Lit("no trust settings found")) }
