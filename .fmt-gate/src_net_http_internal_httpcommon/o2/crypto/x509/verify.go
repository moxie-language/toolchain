package x509

import (
	"moxieout/bytes"
	"moxieout/crypto"
	"moxieout/crypto/x509/pkix"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/moxierun"
	"moxieout/net"
	"moxieout/net/netip"
	"moxieout/net/url"
	"moxieout/strconv"

	"moxieout/time"
)

type InvalidReason int32

const (
	NotAuthorizedToSign InvalidReason = 0

	Expired = InvalidReason(1)

	CANotAuthorizedForThisName = InvalidReason(2)

	TooManyIntermediates = InvalidReason(3)

	IncompatibleUsage = InvalidReason(4)

	NameMismatch = InvalidReason(5)

	NameConstraintsWithoutSANs = InvalidReason(6)

	UnconstrainedName = InvalidReason(7)

	TooManyConstraints = InvalidReason(8)

	CANotAuthorizedForExtKeyUsage = InvalidReason(9)

	NoValidChains = InvalidReason(10)
)

type CertificateInvalidError struct {
	Cert   *Certificate
	Reason InvalidReason
	Detail []byte
}

func (e CertificateInvalidError) Error() (rs string) {
	switch e.Reason {
	case NotAuthorizedToSign:
		return string(moxierun.Lit("x509: certificate is not authorized to sign other certificates"))
	case Expired:
		return string(moxierun.Concat(moxierun.Lit("x509: certificate has expired or is not yet valid: "), []byte(e.Detail)))
	case CANotAuthorizedForThisName:
		return string(moxierun.Concat(moxierun.Lit("x509: a root or intermediate certificate is not authorized to sign for this name: "), []byte(e.Detail)))
	case CANotAuthorizedForExtKeyUsage:
		return string(moxierun.Concat(moxierun.Lit("x509: a root or intermediate certificate is not authorized for an extended key usage: "), []byte(e.Detail)))
	case TooManyIntermediates:
		return string(moxierun.Lit("x509: too many intermediates for path length constraint"))
	case IncompatibleUsage:
		return string(moxierun.Lit("x509: certificate specifies an incompatible key usage"))
	case NameMismatch:
		return string(moxierun.Lit("x509: issuer name does not match subject from issuing certificate"))
	case NameConstraintsWithoutSANs:
		return string(moxierun.Lit("x509: issuer has name constraints but leaf doesn't have a SAN extension"))
	case UnconstrainedName:
		return string(moxierun.Concat(moxierun.Lit("x509: issuer has name constraints but leaf contains unknown or unconstrained name: "), []byte(e.Detail)))
	case NoValidChains:
		s := moxierun.Lit("x509: no valid chains built")
		if int32(len(e.Detail)) != 0 {
			s = fmt.Sprintf(moxierun.Lit("%s: %s"), s, e.Detail)
		}
		return string(s)
	}
	return string(moxierun.Lit("x509: unknown error"))
}

func (e CertificateInvalidError) String() (rs string) { return string(e.Error()) }

type HostnameError struct {
	Certificate *Certificate
	Host        []byte
}

func (h HostnameError) Error() (rs string) {
	c := h.Certificate
	_ = c
	if !c.hasSANExtension() && matchHostnames([]byte(c.Subject.CommonName), []byte(h.Host)) {
		return string(moxierun.Lit("x509: certificate relies on legacy Common Name field, use SANs instead"))
	}
	var valid []byte
	_ = valid
	if ip := net.ParseIP(h.Host); !moxierun.BytesEqual(ip, nil) {

		if int32(len(c.IPAddresses)) == 0 {
			return string(moxierun.ConcatN([][]byte{moxierun.Lit("x509: cannot validate certificate for "), []byte(h.Host), moxierun.Lit(" because it doesn't contain any IP SANs")}))
		}
		for _, san := range c.IPAddresses {
			_ = san
			if int32(len(valid)) > 0 {
				valid = moxierun.Concat([]byte(valid), moxierun.Lit(", "))
			}
			valid = moxierun.Concat([]byte(valid), []byte(san.String()))
		}
	} else {
		valid = bytes.Join(c.DNSNames, moxierun.Lit(", "))
	}
	if int32(len(valid)) == 0 {
		return string(moxierun.Concat(moxierun.Lit("x509: certificate is not valid for any names, but wanted to match "), []byte(h.Host)))
	}
	return string(moxierun.ConcatN([][]byte{moxierun.Lit("x509: certificate is valid for "), []byte(valid), moxierun.Lit(", not "), []byte(h.Host)}))
}

func (h HostnameError) String() (rs string) { return string(h.Error()) }

type UnknownAuthorityError struct {
	Cert     *Certificate
	hintErr  error
	hintCert *Certificate
}

func (e UnknownAuthorityError) Error() (rs string) {
	s := moxierun.Lit("x509: certificate signed by unknown authority")
	_ = s
	if e.hintErr != nil {
		certName := []byte(e.hintCert.Subject.CommonName)
		_ = certName
		if int32(len(certName)) == 0 {
			if int32(len(e.hintCert.Subject.Organization)) > 0 {
				certName = e.hintCert.Subject.Organization[0]
			} else {
				certName = moxierun.Concat(moxierun.Lit("serial:"), []byte(e.hintCert.SerialNumber.String()))
			}
		}
		s = moxierun.Concat([]byte(s), []byte(fmt.Sprintf(moxierun.Lit(" (possibly because of %q while trying to verify candidate authority certificate %q)"), e.hintErr, certName)))
	}
	return string(s)
}

func (e UnknownAuthorityError) String() (rs string) { return string(e.Error()) }

type SystemRootsError struct {
	Err error
}

func (se SystemRootsError) Error() (rs string) {
	msg := moxierun.Lit("x509: failed to load system roots and no roots provided")
	_ = msg
	if se.Err != nil {
		return string(moxierun.ConcatN([][]byte{[]byte(msg), moxierun.Lit("; "), []byte(se.Err.Error())}))
	}
	return string(msg)
}

func (se SystemRootsError) String() (rs string) { return string(se.Error()) }

func (se *SystemRootsError) Unwrap() (rerr error) {
	if se == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*SystemRootsError).Unwrap called on nil"))
	}
	return se.Err
}

var errNotParsed error

type VerifyOptions struct {
	DNSName                   []byte
	Intermediates             *CertPool
	Roots                     *CertPool
	CurrentTime               time.Time
	KeyUsages                 []ExtKeyUsage
	MaxConstraintComparisions int32
	CertificatePolicies       []OID
	inhibitPolicyMapping      bool
	requireExplicitPolicy     bool
	inhibitAnyPolicy          bool
}

const (
	leafCertificate         = 0
	intermediateCertificate = 1
	rootCertificate         = 2
)

type rfc2821Mailbox struct {
	local  []byte
	domain []byte
}

func parseRFC2821Mailbox(in []byte) (mailbox rfc2821Mailbox, ok bool) {
	if int32(len(in)) == 0 {
		return mailbox, false
	}
	localPartBytes := make([]byte, 0, int32(len(in))/2)
	_ = localPartBytes
	if in[0] == '"' {

		in = []byte(in[1:])
	QuotedString:
		for {
			if int32(len(in)) == 0 {
				return mailbox, false
			}
			c := in[0]
			_ = c
			in = []byte(in[1:])
			switch {
			case c == '"':
				break QuotedString
			case c == '\\':

				if int32(len(in)) == 0 {
					return mailbox, false
				}
				if in[0] == 11 || in[0] == 12 || (1 <= in[0] && in[0] <= 9) || (14 <= in[0] && in[0] <= 127) {
					localPartBytes = moxierun.Push(localPartBytes, in[0])
					in = []byte(in[1:])
				} else {
					return mailbox, false
				}
			case c == 11 || c == 12 || c == 32 || c == 33 || c == 127 || (1 <= c && c <= 8) || (14 <= c && c <= 31) || (35 <= c && c <= 91) || (93 <= c && c <= 126):

				localPartBytes = moxierun.Push(localPartBytes, c)
			default:
				return mailbox, false
			}
		}
	} else {

	NextChar:
		for int32(len(in)) > 0 {

			c := in[0]
			_ = c
			switch {
			case c == '\\':

				in = []byte(in[1:])
				if int32(len(in)) == 0 {
					return mailbox, false
				}
				localPartBytes = moxierun.Push(localPartBytes, in[0])
				in = []byte(in[1:])
			case ('0' <= c && c <= '9') || ('a' <= c && c <= 'z') || ('A' <= c && c <= 'Z') || c == '!' || c == '#' || c == '$' || c == '%' || c == '&' || c == '\'' || c == '*' || c == '+' || c == '-' || c == '/' || c == '=' || c == '?' || c == '^' || c == '_' || c == '`' || c == '{' || c == '|' || c == '}' || c == '~' || c == '.':
				localPartBytes = moxierun.Push(localPartBytes, in[0])
				in = []byte(in[1:])
			default:
				break NextChar
			}
		}
		if int32(len(localPartBytes)) == 0 {
			return mailbox, false
		}

		twoDots := []byte{'.', '.'}
		_ = twoDots
		if localPartBytes[0] == '.' || localPartBytes[int32(len(localPartBytes))-1] == '.' || bytes.Contains(localPartBytes, twoDots) {
			return mailbox, false
		}
	}
	if int32(len(in)) == 0 || in[0] != '@' {
		return mailbox, false
	}
	in = []byte(in[1:])

	if _, ok1 := domainToReverseLabels([]byte(in)); !ok1 {
		return mailbox, false
	}
	mailbox.local = localPartBytes
	mailbox.domain = []byte(in)
	return mailbox, true
}

func domainToReverseLabels(domain []byte) (reverseLabels [][]byte, ok bool) {
	reverseLabels = make([][]byte, 0, bytes.Count([]byte(domain), moxierun.Lit("."))+1)
	for int32(len(domain)) > 0 {
		if i := bytes.LastIndexByte([]byte(domain), '.'); i == -1 {
			reverseLabels = moxierun.Push(reverseLabels, []byte(domain))
			domain = moxierun.Lit("")
		} else {
			reverseLabels = moxierun.Push(reverseLabels, []byte(domain[i+1:]))
			domain = []byte(moxierun.Resize(domain, i))
			if i == 0 {

				reverseLabels = moxierun.Push(reverseLabels, moxierun.Lit(""))
			}
		}
	}
	if int32(len(reverseLabels)) > 0 && int32(len(reverseLabels[0])) == 0 {

		return nil, false
	}
	for _, label := range reverseLabels {
		_ = label
		if int32(len(label)) == 0 {

			return nil, false
		}
		for _, c := range label {
			_ = c
			if c < 33 || c > 126 {

				return nil, false
			}
		}
	}
	return moxierun.Clone(reverseLabels), true
}

func matchEmailConstraint(mailbox rfc2821Mailbox, constraint []byte, reversedDomainsCache map[string][][]byte, reversedConstraintsCache map[string][][]byte) (rok bool, rerr error) {

	if bytes.Contains([]byte(constraint), moxierun.Lit("@")) {
		constraintMailbox, ok := parseRFC2821Mailbox([]byte(constraint))
		_ = constraintMailbox
		_ = ok
		if !ok {
			return false, fmt.Errorf(moxierun.Lit("x509: internal error: cannot parse constraint %q"), constraint)
		}
		return moxierun.BytesEqual([]byte(mailbox.local), []byte(constraintMailbox.local)) && bytes.EqualFold([]byte(mailbox.domain), []byte(constraintMailbox.domain)), nil
	}

	return matchDomainConstraint([]byte(mailbox.domain), []byte(constraint), reversedDomainsCache, reversedConstraintsCache)
}

func matchURIConstraint(uri *url.URL, constraint []byte, reversedDomainsCache map[string][][]byte, reversedConstraintsCache map[string][][]byte) (rok bool, rerr error) {

	host := []byte(uri.Host)
	_ = host
	if int32(len(host)) == 0 {
		return false, fmt.Errorf(moxierun.Lit("URI with empty host (%q) cannot be matched against constraints"), uri.String())
	}
	if bytes.Contains([]byte(host), moxierun.Lit(":")) && !bytes.HasSuffix([]byte(host), moxierun.Lit("]")) {
		var err error
		_ = err
		host, _, err = net.SplitHostPort(uri.Host)
		if err != nil {
			return false, err
		}
	}

	if _, err := netip.ParseAddr(host); err == nil || (bytes.HasPrefix([]byte(host), moxierun.Lit("[")) && bytes.HasSuffix([]byte(host), moxierun.Lit("]"))) {
		return false, fmt.Errorf(moxierun.Lit("URI with IP (%q) cannot be matched against constraints"), uri.String())
	}
	return matchDomainConstraint([]byte(host), []byte(constraint), reversedDomainsCache, reversedConstraintsCache)
}

func matchIPConstraint(ip net.IP, constraint *net.IPNet) (rok bool, rerr error) {
	if int32(len(ip)) != int32(len(constraint.IP)) {
		return false, nil
	}
	for __moxie_i := range ip {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		if mask := constraint.Mask[i]; ip[i]&mask != constraint.IP[i]&mask {
			return false, nil
		}
	}
	return true, nil
}

func matchDomainConstraint(domain []byte, constraint []byte, reversedDomainsCache map[string][][]byte, reversedConstraintsCache map[string][][]byte) (rok bool, rerr error) {

	if int32(len(constraint)) == 0 {
		return true, nil
	}
	domainLabels, found := reversedDomainsCache[string(domain)]
	_ = domainLabels
	_ = found
	if !found {
		var ok bool
		_ = ok
		domainLabels, ok = domainToReverseLabels([]byte(domain))
		if !ok {
			return false, fmt.Errorf(moxierun.Lit("x509: internal error: cannot parse domain %q"), domain)
		}
		reversedDomainsCache[string(domain)] = domainLabels
	}

	mustHaveSubdomains := false
	_ = mustHaveSubdomains
	if constraint[0] == '.' {
		mustHaveSubdomains = true
		constraint = []byte(constraint[1:])
	}
	constraintLabels, found := reversedConstraintsCache[string(constraint)]
	_ = constraintLabels
	_ = found
	if !found {
		var ok bool
		_ = ok
		constraintLabels, ok = domainToReverseLabels([]byte(constraint))
		if !ok {
			return false, fmt.Errorf(moxierun.Lit("x509: internal error: cannot parse domain %q"), constraint)
		}
		reversedConstraintsCache[string(constraint)] = constraintLabels
	}
	if int32(len(domainLabels)) < int32(len(constraintLabels)) || (mustHaveSubdomains && int32(len(domainLabels)) == int32(len(constraintLabels))) {
		return false, nil
	}
	for __moxie_i, constraintLabel := range constraintLabels {
		_ = __moxie_i
		_ = constraintLabel
		var i int32 = int32(__moxie_i)
		_ = i
		if !bytes.EqualFold(constraintLabel, domainLabels[i]) {
			return false, nil
		}
	}
	return true, nil
}

type constraintMatcher interface {
	match(constraint []byte) (matched bool, rerr error)
}

type emailConstraintMatcher struct {
	mailbox                  rfc2821Mailbox
	reversedDomainsCache     map[string][][]byte
	reversedConstraintsCache map[string][][]byte
}

func (m *emailConstraintMatcher) match(constraint []byte) (matched bool, rerr error) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*emailConstraintMatcher).match called on nil"))
	}
	return matchEmailConstraint(m.mailbox, []byte(constraint), m.reversedDomainsCache, m.reversedConstraintsCache)
}

type domainConstraintMatcher struct {
	domain                   []byte
	reversedDomainsCache     map[string][][]byte
	reversedConstraintsCache map[string][][]byte
}

func (m *domainConstraintMatcher) match(constraint []byte) (matched bool, rerr error) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*domainConstraintMatcher).match called on nil"))
	}
	return matchDomainConstraint([]byte(m.domain), []byte(constraint), m.reversedDomainsCache, m.reversedConstraintsCache)
}

type uriConstraintMatcher struct {
	uri                      *url.URL
	reversedDomainsCache     map[string][][]byte
	reversedConstraintsCache map[string][][]byte
}

func (m *uriConstraintMatcher) match(constraint []byte) (matched bool, rerr error) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*uriConstraintMatcher).match called on nil"))
	}
	return matchURIConstraint(m.uri, []byte(constraint), m.reversedDomainsCache, m.reversedConstraintsCache)
}

func checkNameConstraints(c *Certificate, count *int32, maxConstraintComparisons int32, nameType []byte, name []byte, match constraintMatcher, permitted [][]byte, excluded [][]byte) (rerr error) {
	excludedLen := int32(int32(len(excluded)))
	_ = excludedLen
	*count += excludedLen
	if *count > maxConstraintComparisons {
		return &CertificateInvalidError{c, TooManyConstraints, moxierun.Lit("")}
	}
	for i := int32(0); i < excludedLen; i++ {
		constraint := []byte(excluded[i])
		_ = constraint
		matched, err := match.match([]byte(constraint))
		_ = matched
		_ = err
		if err != nil {
			return &CertificateInvalidError{c, CANotAuthorizedForThisName, []byte(err.Error())}
		}
		if matched {
			return &CertificateInvalidError{c, CANotAuthorizedForThisName, fmt.Sprintf(moxierun.Lit("%s %q is excluded by constraint %q"), nameType, name, constraint)}
		}
	}
	permittedLen := int32(int32(len(permitted)))
	_ = permittedLen
	*count += permittedLen
	if *count > maxConstraintComparisons {
		return &CertificateInvalidError{c, TooManyConstraints, moxierun.Lit("")}
	}
	ok := true
	_ = ok
	for i := int32(0); i < permittedLen; i++ {
		constraint := []byte(permitted[i])
		_ = constraint
		var err error
		_ = err
		if ok, err = match.match([]byte(constraint)); err != nil {
			return &CertificateInvalidError{c, CANotAuthorizedForThisName, []byte(err.Error())}
		}
		if ok {
			break
		}
	}
	if !ok {
		return &CertificateInvalidError{c, CANotAuthorizedForThisName, fmt.Sprintf(moxierun.Lit("%s %q is not permitted by any constraint"), nameType, name)}
	}
	return nil
}

func checkIPNameConstraints(c *Certificate, count *int32, maxConstraintComparisons int32, nameType []byte, name []byte, ip net.IP, permitted []*net.IPNet, excluded []*net.IPNet) (rerr error) {
	excludedLen := int32(int32(len(excluded)))
	_ = excludedLen
	*count += excludedLen
	if *count > maxConstraintComparisons {
		return &CertificateInvalidError{c, TooManyConstraints, moxierun.Lit("")}
	}
	for i := int32(0); i < excludedLen; i++ {
		constraint := excluded[i]
		_ = constraint
		matched, err := matchIPConstraint(ip, constraint)
		_ = matched
		_ = err
		if err != nil {
			return &CertificateInvalidError{c, CANotAuthorizedForThisName, []byte(err.Error())}
		}
		if matched {
			return &CertificateInvalidError{c, CANotAuthorizedForThisName, fmt.Sprintf(moxierun.Lit("%s %q is excluded by constraint %q"), nameType, name, constraint)}
		}
	}
	permittedLen := int32(int32(len(permitted)))
	_ = permittedLen
	*count += permittedLen
	if *count > maxConstraintComparisons {
		return &CertificateInvalidError{c, TooManyConstraints, moxierun.Lit("")}
	}
	ok := true
	_ = ok
	for i := int32(0); i < permittedLen; i++ {
		constraint := permitted[i]
		_ = constraint
		var err error
		_ = err
		if ok, err = matchIPConstraint(ip, constraint); err != nil {
			return &CertificateInvalidError{c, CANotAuthorizedForThisName, []byte(err.Error())}
		}
		if ok {
			break
		}
	}
	if !ok {
		return &CertificateInvalidError{c, CANotAuthorizedForThisName, fmt.Sprintf(moxierun.Lit("%s %q is not permitted by any constraint"), nameType, name)}
	}
	return nil
}

func (c *Certificate) isValid(certType int32, currentChain []*Certificate, opts *VerifyOptions) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*Certificate).isValid called on nil"))
	}
	if int32(len(c.UnhandledCriticalExtensions)) > 0 {
		return &UnhandledCriticalExtension{}
	}
	if int32(len(currentChain)) > 0 {
		child := currentChain[int32(len(currentChain))-1]
		_ = child
		if !bytes.Equal(child.RawIssuer, c.RawSubject) {
			return &CertificateInvalidError{c, NameMismatch, moxierun.Lit("")}
		}
	}
	now := opts.CurrentTime
	_ = now
	if now.IsZero() {
		now = time.Now()
	}
	if now.Before(c.NotBefore) {
		return &CertificateInvalidError{Cert: c, Reason: Expired, Detail: fmt.Sprintf(moxierun.Lit("current time %s is before %s"), now.Format(time.RFC3339), c.NotBefore.Format(time.RFC3339))}
	} else if now.After(c.NotAfter) {
		return &CertificateInvalidError{Cert: c, Reason: Expired, Detail: fmt.Sprintf(moxierun.Lit("current time %s is after %s"), now.Format(time.RFC3339), c.NotAfter.Format(time.RFC3339))}
	}
	maxConstraintComparisons := opts.MaxConstraintComparisions
	_ = maxConstraintComparisons
	if maxConstraintComparisons == 0 {
		maxConstraintComparisons = 250000
	}
	var comparisonCount int32 = 0
	_ = comparisonCount
	if certType == intermediateCertificate || certType == rootCertificate {
		if int32(len(currentChain)) == 0 {
			return errors.New(moxierun.Lit("x509: internal error: empty chain when appending CA cert"))
		}
	}

	reversedDomainsCache := map[string][][]byte{}
	_ = reversedDomainsCache
	reversedConstraintsCache := map[string][][]byte{}
	_ = reversedConstraintsCache
	if (certType == intermediateCertificate || certType == rootCertificate) && c.hasNameConstraints() {
		toCheck := []*Certificate{}
		_ = toCheck
		for _, c1 := range currentChain {
			_ = c1
			if c1.hasSANExtension() {
				toCheck = moxierun.Push(toCheck, c1)
			}
		}
		for _, sanCert := range toCheck {
			_ = sanCert
			entries, err6 := forEachSAN(sanCert.getSANExtension())
			_ = entries
			_ = err6
			if err6 != nil {
				return err6
			}
			for _, entry := range entries {
				_ = entry
				tag := entry.tag
				_ = tag
				data := entry.data
				_ = data
				switch tag {
				case nameTypeEmail:
					name := data
					mailbox, ok := parseRFC2821Mailbox([]byte(name))
					if !ok {
						return fmt.Errorf(moxierun.Lit("x509: cannot parse rfc822Name %q"), name)
					}
					if err5 := checkNameConstraints(c, &comparisonCount, maxConstraintComparisons, moxierun.Lit("email address"), []byte(name), &emailConstraintMatcher{mailbox: mailbox, reversedDomainsCache: reversedDomainsCache, reversedConstraintsCache: reversedConstraintsCache}, c.PermittedEmailAddresses, c.ExcludedEmailAddresses); err5 != nil {
						return err5
					}
				case nameTypeDNS:
					name := data
					if !domainNameValid([]byte(name), false) {
						return fmt.Errorf(moxierun.Lit("x509: cannot parse dnsName %q"), name)
					}
					if err4 := checkNameConstraints(c, &comparisonCount, maxConstraintComparisons, moxierun.Lit("DNS name"), []byte(name), &domainConstraintMatcher{domain: []byte(name), reversedDomainsCache: reversedDomainsCache, reversedConstraintsCache: reversedConstraintsCache}, c.PermittedDNSDomains, c.ExcludedDNSDomains); err4 != nil {
						return err4
					}
				case nameTypeURI:
					name := data
					uri, err3 := url.Parse(name)
					if err3 != nil {
						return fmt.Errorf(moxierun.Lit("x509: internal error: URI SAN %q failed to parse"), name)
					}
					if err2 := checkNameConstraints(c, &comparisonCount, maxConstraintComparisons, moxierun.Lit("URI"), []byte(name), &uriConstraintMatcher{uri: uri, reversedDomainsCache: reversedDomainsCache, reversedConstraintsCache: reversedConstraintsCache}, c.PermittedURIDomains, c.ExcludedURIDomains); err2 != nil {
						return err2
					}
				case nameTypeIP:
					ip := net.IP(data)
					if l := int32(int32(len(ip))); l != net.IPv4len && l != net.IPv6len {
						return fmt.Errorf(moxierun.Lit("x509: internal error: IP SAN %x failed to parse"), data)
					}
					if err1 := checkIPNameConstraints(c, &comparisonCount, maxConstraintComparisons, moxierun.Lit("IP address"), []byte(ip.String()), ip, c.PermittedIPRanges, c.ExcludedIPRanges); err1 != nil {
						return err1
					}
				default:
				}

			}
		}
	}

	if certType == intermediateCertificate && (!c.BasicConstraintsValid || !c.IsCA) {
		return &CertificateInvalidError{c, NotAuthorizedToSign, moxierun.Lit("")}
	}
	if c.BasicConstraintsValid && c.MaxPathLen >= 0 {
		var numIntermediates int32 = int32(len(currentChain)) - 1
		_ = numIntermediates
		if numIntermediates > c.MaxPathLen {
			return &CertificateInvalidError{c, TooManyIntermediates, moxierun.Lit("")}
		}
	}
	return nil
}

func (c *Certificate) Verify(opts VerifyOptions) (chains [][]*Certificate, err error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*Certificate).Verify called on nil"))
	}

	if int32(len(c.Raw)) == 0 {
		return nil, errNotParsed
	}
	for i := int32(0); i < opts.Intermediates.len(); i++ {
		c1, _, err1 := opts.Intermediates.cert(i)
		_ = c1
		_ = err1
		if err1 != nil {
			return nil, fmt.Errorf(moxierun.Lit("crypto/x509: error fetching intermediate: %w"), err1)
		}
		if int32(len(c1.Raw)) == 0 {
			return nil, errNotParsed
		}
	}
	if opts.Roots == nil {
		opts.Roots = systemRootsPool()
		if opts.Roots == nil {
			return nil, &SystemRootsError{systemRootsErr}
		}
	}
	err = c.isValid(leafCertificate, nil, &opts)
	if err != nil {
		return chains, err
	}
	if int32(len(opts.DNSName)) > 0 {
		err = c.VerifyHostname([]byte(opts.DNSName))
		if err != nil {
			return chains, err
		}
	}
	var candidateChains [][]*Certificate
	_ = candidateChains
	if opts.Roots.contains(c) {
		candidateChains = [][]*Certificate{{c}}
	} else {
		candidateChains, err = c.buildChains([]*Certificate{c}, nil, &opts)
		if err != nil {
			return nil, err
		}
	}
	chains = make([][]*Certificate, 0, int32(len(candidateChains)))
	var invalidPoliciesChains int32
	_ = invalidPoliciesChains
	for _, candidate := range candidateChains {
		_ = candidate
		if !policiesValid(candidate, opts) {
			invalidPoliciesChains++
			continue
		}
		chains = moxierun.Push(chains, candidate)
	}
	if int32(len(chains)) == 0 {
		return nil, &CertificateInvalidError{c, NoValidChains, moxierun.Lit("all candidate chains have invalid policies")}
	}
	for _, eku := range opts.KeyUsages {
		_ = eku
		if eku == ExtKeyUsageAny {

			return moxierun.Clone(chains), nil
		}
	}
	if int32(len(opts.KeyUsages)) == 0 {
		opts.KeyUsages = []ExtKeyUsage{ExtKeyUsageServerAuth}
	}
	candidateChains = chains
	chains = moxierun.Resize(chains, 0)
	var incompatibleKeyUsageChains int32
	_ = incompatibleKeyUsageChains
	for _, candidate := range candidateChains {
		_ = candidate
		if !checkChainForKeyUsage(candidate, opts.KeyUsages) {
			incompatibleKeyUsageChains++
			continue
		}
		chains = moxierun.Push(chains, candidate)
	}
	if int32(len(chains)) == 0 {
		var details [][]byte
		_ = details
		if incompatibleKeyUsageChains > 0 {
			if invalidPoliciesChains == 0 {
				return nil, &CertificateInvalidError{c, IncompatibleUsage, moxierun.Lit("")}
			}
			details = moxierun.Push(details, fmt.Sprintf(moxierun.Lit("%d chains with incompatible key usage"), incompatibleKeyUsageChains))
		}
		if invalidPoliciesChains > 0 {
			details = moxierun.Push(details, fmt.Sprintf(moxierun.Lit("%d chains with invalid policies"), invalidPoliciesChains))
		}
		err = &CertificateInvalidError{c, NoValidChains, bytes.Join(details, moxierun.Lit(", "))}
		return nil, err
	}
	return moxierun.Clone(chains), nil
}

func appendToFreshChain(chain []*Certificate, cert *Certificate) (rcertificate []*Certificate) {
	n := make([]*Certificate, int32(len(chain))+1)
	_ = n
	copy(n, chain)
	n[int32(len(chain))] = cert
	return n
}

func alreadyInChain(candidate *Certificate, chain []*Certificate) (rok bool) {
	type pubKeyEqual interface {
		Equal(crypto.PublicKey) bool
	}

	var candidateSAN *pkix.Extension
	_ = candidateSAN
	for _, ext := range candidate.Extensions {
		_ = ext
		if ext.Id.Equal(_oidExtensionSubjectAltName()) {
			candidateSAN = &ext
			break
		}
	}
	for _, cert := range chain {
		_ = cert
		if !bytes.Equal(candidate.RawSubject, cert.RawSubject) {
			continue
		}

		if !bytes.Equal(candidate.RawSubjectPublicKeyInfo, cert.RawSubjectPublicKeyInfo) {
			continue
		}
		var certSAN *pkix.Extension
		_ = certSAN
		for _, ext := range cert.Extensions {
			_ = ext
			if ext.Id.Equal(_oidExtensionSubjectAltName()) {
				certSAN = &ext
				break
			}
		}
		if candidateSAN == nil && certSAN == nil {
			return true
		} else if candidateSAN == nil || certSAN == nil {
			return false
		}
		if bytes.Equal(candidateSAN.Value, certSAN.Value) {
			return true
		}
	}
	return false
}

var maxChainSignatureChecks int32 = 100

type chainBuilder struct {
	c            *Certificate
	currentChain []*Certificate
	sigChecks    *int32
	opts         *VerifyOptions
	chains       [][]*Certificate
	err          error
	hintErr      error
	hintCert     *Certificate
}

func (b *chainBuilder) considerCandidate(certType int32, candidate potentialParent) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*chainBuilder).considerCandidate called on nil"))
	}
	if candidate.cert.PublicKey == nil || alreadyInChain(candidate.cert, b.currentChain) {
		return
	}
	if b.sigChecks == nil {
		var sigChecks1 int32
		_ = sigChecks1
		b.sigChecks = &sigChecks1
	}
	*b.sigChecks = *b.sigChecks + 1
	if *b.sigChecks > maxChainSignatureChecks {
		b.err = errors.New(moxierun.Lit("x509: signature check attempts limit reached while verifying certificate chain"))
		return
	}
	if err2 := b.c.CheckSignatureFrom(candidate.cert); err2 != nil {
		if b.hintErr == nil {
			b.hintErr = err2
			b.hintCert = candidate.cert
		}
		return
	}
	b.err = candidate.cert.isValid(certType, b.currentChain, b.opts)
	if b.err != nil {
		if b.hintErr == nil {
			b.hintErr = b.err
			b.hintCert = candidate.cert
		}
		return
	}
	if candidate.constraint != nil {
		if err1 := candidate.constraint.constrain(b.currentChain); err1 != nil {
			if b.hintErr == nil {
				b.hintErr = err1
				b.hintCert = candidate.cert
			}
			return
		}
	}
	switch certType {
	case rootCertificate:
		b.chains = moxierun.Push(b.chains, appendToFreshChain(b.currentChain, candidate.cert))
	case intermediateCertificate:
		var childChains [][]*Certificate
		childChains, b.err = candidate.cert.buildChains(appendToFreshChain(b.currentChain, candidate.cert), b.sigChecks, b.opts)
		b.chains = moxierun.Push(b.chains, childChains...)
	}
}

func (c *Certificate) buildChains(currentChain []*Certificate, sigChecks *int32, opts *VerifyOptions) (chains [][]*Certificate, err error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*Certificate).buildChains called on nil"))
	}
	b := &chainBuilder{c: c, currentChain: currentChain, sigChecks: sigChecks, opts: opts}
	_ = b
	for _, root := range opts.Roots.findPotentialParents(c) {
		_ = root
		b.considerCandidate(rootCertificate, root)
	}
	for _, intermediate := range opts.Intermediates.findPotentialParents(c) {
		_ = intermediate
		b.considerCandidate(intermediateCertificate, intermediate)
	}
	chains = b.chains
	err = b.err
	if int32(len(chains)) > 0 {
		err = nil
	}
	if int32(len(chains)) == 0 && err == nil {
		err = &UnknownAuthorityError{c, b.hintErr, b.hintCert}
	}
	return moxierun.Clone(chains), err
}

func validHostnamePattern(host []byte) (rok bool) {
	return validHostname([]byte(host), true)
}

func validHostnameInput(host []byte) (rok bool) {
	return validHostname([]byte(host), false)
}

func validHostname(host []byte, isPattern bool) (rok bool) {
	if !isPattern {
		host = bytes.TrimSuffix([]byte(host), moxierun.Lit("."))
	}
	if int32(len(host)) == 0 {
		return false
	}
	if moxierun.BytesEqual([]byte(host), moxierun.Lit("*")) {

		return false
	}
	for __moxie_i, part := range bytes.Split([]byte(host), moxierun.Lit(".")) {
		_ = __moxie_i
		_ = part
		var i int32 = int32(__moxie_i)
		_ = i
		if int32(len(part)) == 0 {

			return false
		}
		if isPattern && i == 0 && moxierun.BytesEqual(part, moxierun.Lit("*")) {

			continue
		}
		for __moxie_i, c := range part {
			_ = __moxie_i
			_ = c
			var j int32 = int32(__moxie_i)
			_ = j
			if 'a' <= c && c <= 'z' {
				continue
			}
			if '0' <= c && c <= '9' {
				continue
			}
			if 'A' <= c && c <= 'Z' {
				continue
			}
			if c == '-' && j != 0 {
				continue
			}
			if c == '_' {

				continue
			}
			return false
		}
	}
	return true
}

func matchExactly(hostA []byte, hostB []byte) (rok bool) {
	if int32(len(hostA)) == 0 || moxierun.BytesEqual([]byte(hostA), moxierun.Lit(".")) || int32(len(hostB)) == 0 || moxierun.BytesEqual([]byte(hostB), moxierun.Lit(".")) {
		return false
	}
	return moxierun.BytesEqual([]byte(toLowerCaseASCII([]byte(hostA))), []byte(toLowerCaseASCII([]byte(hostB))))
}

func matchHostnames(pattern []byte, host []byte) (rok bool) {
	pattern = []byte(toLowerCaseASCII([]byte(pattern)))
	host = []byte(toLowerCaseASCII(bytes.TrimSuffix([]byte(host), moxierun.Lit("."))))
	if int32(len(pattern)) == 0 || int32(len(host)) == 0 {
		return false
	}
	patternParts := bytes.Split([]byte(pattern), moxierun.Lit("."))
	_ = patternParts
	hostParts := bytes.Split([]byte(host), moxierun.Lit("."))
	_ = hostParts
	if int32(len(patternParts)) != int32(len(hostParts)) {
		return false
	}
	for __moxie_i, patternPart := range patternParts {
		_ = __moxie_i
		_ = patternPart
		var i int32 = int32(__moxie_i)
		_ = i
		if i == 0 && moxierun.BytesEqual(patternPart, moxierun.Lit("*")) {
			continue
		}
		if !moxierun.BytesEqual(patternPart, hostParts[i]) {
			return false
		}
	}
	return true
}

func toLowerCaseASCII(in []byte) (rs []byte) {

	isAlreadyLowerCase := true
	_ = isAlreadyLowerCase

	for i := int32(0); i < int32(int32(len(in))); i++ {
		c := in[i]
		_ = c
		if c >= 0x80 {
			isAlreadyLowerCase = false
			break
		}
		if byte('A') <= c && c <= byte('Z') {
			isAlreadyLowerCase = false
			break
		}
	}
	if isAlreadyLowerCase {
		return []byte(in)
	}
	out := []byte(in)
	_ = out
	for __moxie_i, c := range out {
		_ = __moxie_i
		_ = c
		var i int32 = int32(__moxie_i)
		_ = i
		if byte('A') <= c && c <= byte('Z') {
			out[i] += byte('a') - byte('A')
		}
	}
	return []byte(out)
}

func (c *Certificate) VerifyHostname(h []byte) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*Certificate).VerifyHostname called on nil"))
	}

	candidateIP := []byte(h)
	_ = candidateIP
	if int32(len(h)) >= 3 && h[0] == '[' && h[int32(len(h))-1] == ']' {
		candidateIP = []byte(h[1 : int32(len(h))-1])
	}
	if ip := net.ParseIP(candidateIP); !moxierun.BytesEqual(ip, nil) {

		for _, candidate := range c.IPAddresses {
			_ = candidate
			if ip.Equal(candidate) {
				return nil
			}
		}
		return &HostnameError{c, []byte(candidateIP)}
	}
	candidateName := []byte(toLowerCaseASCII([]byte(h)))
	_ = candidateName
	validCandidateName := validHostnameInput([]byte(candidateName))
	_ = validCandidateName
	for _, match := range c.DNSNames {
		_ = match

		if validCandidateName && validHostnamePattern(match) {
			if matchHostnames(match, []byte(candidateName)) {
				return nil
			}
		} else {
			if matchExactly(match, []byte(candidateName)) {
				return nil
			}
		}
	}
	return &HostnameError{c, []byte(h)}
}

func checkChainForKeyUsage(chain []*Certificate, keyUsages []ExtKeyUsage) (rok bool) {
	usages := make([]ExtKeyUsage, int32(len(keyUsages)))
	_ = usages
	copy(usages, keyUsages)
	if int32(len(chain)) == 0 {
		return false
	}
	var usagesRemaining int32 = int32(len(usages))
	_ = usagesRemaining

NextCert:
	for i2 := int32(int32(len(chain)) - 1); i2 >= 0; i2-- {
		cert := chain[i2]
		_ = cert
		if int32(len(cert.ExtKeyUsage)) == 0 && int32(len(cert.UnknownExtKeyUsage)) == 0 {

			continue
		}
		for _, usage := range cert.ExtKeyUsage {
			_ = usage
			if usage == ExtKeyUsageAny {

				continue NextCert
			}
		}
		var invalidUsage ExtKeyUsage = -1
		_ = invalidUsage
	NextRequestedUsage:
		for __moxie_i, requestedUsage := range usages {
			var i1 int32 = int32(__moxie_i)
			_ = i1
			if requestedUsage == invalidUsage {
				continue
			}
			for _, usage := range cert.ExtKeyUsage {
				_ = usage
				if requestedUsage == usage {
					continue NextRequestedUsage
				}
			}
			usages[i1] = invalidUsage
			usagesRemaining--
			if usagesRemaining == 0 {
				return false
			}
		}
	}
	return true
}

func mustNewOIDFromInts(ints []uint64) (roID OID) {
	oid, err := OIDFromInts(ints)
	_ = oid
	_ = err
	if err != nil {
		moxierun.Fatal(fmt.Sprintf(moxierun.Lit("OIDFromInts(%s) unexpected error: %s"), uint64sText(ints), err.Error()))
	}
	return oid
}

type policyGraphNode struct {
	validPolicy       OID
	expectedPolicySet []OID
	parents           map[*policyGraphNode]bool
	children          map[*policyGraphNode]bool
}

func newPolicyGraphNode(valid OID, parents []*policyGraphNode) (rpolicyGraphNode *policyGraphNode) {
	n := &policyGraphNode{validPolicy: valid, expectedPolicySet: []OID{valid}, children: map[*policyGraphNode]bool{}, parents: map[*policyGraphNode]bool{}}
	_ = n
	for _, p := range parents {
		_ = p
		p.children[n] = true
		n.parents[p] = true
	}
	return n
}

type policyGraph struct {
	strata      []*map[string]*policyGraphNode
	parentIndex map[string][]*policyGraphNode
	depth       int32
}

func anyPolicyOID() (roID OID) {
	return mustNewOIDFromInts([]uint64{2, 5, 29, 32, 0})
}

func newPolicyGraph() (rpolicyGraph *policyGraph) {
	root := policyGraphNode{validPolicy: anyPolicyOID(), expectedPolicySet: []OID{anyPolicyOID()}, children: map[*policyGraphNode]bool{}, parents: map[*policyGraphNode]bool{}}
	_ = root
	first := map[string]*policyGraphNode{string(anyPolicyOID().der): &root}
	_ = first
	return &policyGraph{depth: 0, strata: []*map[string]*policyGraphNode{&first}}
}

func (pg *policyGraph) stratum(i int32) (m map[string]*policyGraphNode) {
	if pg == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*policyGraph).stratum called on nil"))
	}
	return *pg.strata[i]
}

func uint64sText(ints []uint64) (s []byte) {
	buf := make([]byte, 0, 32)
	_ = buf
	for __moxie_i, v := range ints {
		_ = __moxie_i
		_ = v
		var i int32 = int32(__moxie_i)
		_ = i
		if i > 0 {
			buf = moxierun.Push(buf, ',')
		}
		buf = strconv.AppendUint(buf, v, 10)
	}
	return []byte(buf)
}

func (pg *policyGraph) insert(n *policyGraphNode) {
	if pg == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*policyGraph).insert called on nil"))
	}
	pg.stratum(pg.depth)[string(n.validPolicy.der)] = n
}

func (pg *policyGraph) parentsWithExpected(expected OID) (rpolicyGraphNode []*policyGraphNode) {
	if pg == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*policyGraph).parentsWithExpected called on nil"))
	}
	if pg.depth == 0 {
		return nil
	}
	return pg.parentIndex[string(expected.der)]
}

func (pg *policyGraph) parentWithAnyPolicy() (rpolicyGraphNode *policyGraphNode) {
	if pg == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*policyGraph).parentWithAnyPolicy called on nil"))
	}
	if pg.depth == 0 {
		return nil
	}
	return pg.stratum(pg.depth - 1)[string(anyPolicyOID().der)]
}

func (pg *policyGraph) parents() (rpolicyGraphNode []*policyGraphNode) {
	if pg == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*policyGraph).parents called on nil"))
	}
	if pg.depth == 0 {
		return nil
	}
	var out []*policyGraphNode
	_ = out
	for _, __moxie_key := range moxierun.SortedKeys(pg.stratum(pg.depth - 1)) {
		_ = __moxie_key
		v := pg.stratum(pg.depth - 1)[__moxie_key]
		_ = v
		out = moxierun.Push(out, v)
	}
	return out
}

func (pg *policyGraph) leaves() (rm map[string]*policyGraphNode) {
	if pg == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*policyGraph).leaves called on nil"))
	}
	return pg.stratum(pg.depth)
}

func (pg *policyGraph) leafWithPolicy(policy OID) (rpolicyGraphNode *policyGraphNode) {
	if pg == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*policyGraph).leafWithPolicy called on nil"))
	}
	return pg.stratum(pg.depth)[string(policy.der)]
}

func (pg *policyGraph) deleteLeaf(policy OID) {
	if pg == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*policyGraph).deleteLeaf called on nil"))
	}
	n := pg.stratum(pg.depth)[string(policy.der)]
	_ = n
	if n == nil {
		return
	}
	for _, p := range moxierun.SortedKeys(n.parents) {
		_ = p
		delete(p.children, n)
	}
	for _, c := range moxierun.SortedKeys(n.children) {
		_ = c
		delete(c.parents, n)
	}
	delete(pg.stratum(pg.depth), string(policy.der))
}

func (pg *policyGraph) validPolicyNodes() (rpolicyGraphNode []*policyGraphNode) {
	if pg == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*policyGraph).validPolicyNodes called on nil"))
	}
	var validNodes []*policyGraphNode
	_ = validNodes
	for i := pg.depth; i >= 0; i-- {
		for _, __moxie_key := range moxierun.SortedKeys(pg.stratum(i)) {
			_ = __moxie_key
			n := pg.stratum(i)[__moxie_key]
			_ = n
			if n.validPolicy.Equal(anyPolicyOID()) {
				continue
			}
			if int32(len(n.parents)) == 1 {
				for _, p := range moxierun.SortedKeys(n.parents) {
					_ = p
					if p.validPolicy.Equal(anyPolicyOID()) {
						validNodes = moxierun.Push(validNodes, n)
					}
				}

			}
		}

	}
	return validNodes
}

func (pg *policyGraph) prune() {
	if pg == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*policyGraph).prune called on nil"))
	}
	for i := pg.depth - 1; i > 0; i-- {
		for _, __moxie_key := range moxierun.SortedKeys(pg.stratum(i)) {
			_ = __moxie_key
			n := pg.stratum(i)[__moxie_key]
			_ = n
			if int32(len(n.children)) == 0 {
				for _, p := range moxierun.SortedKeys(n.parents) {
					_ = p
					delete(p.children, n)
				}
				delete(pg.stratum(i), string(n.validPolicy.der))
			}
		}

	}
}

func (pg *policyGraph) incrDepth() {
	if pg == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: x509.(*policyGraph).incrDepth called on nil"))
	}
	pg.parentIndex = map[string][]*policyGraphNode{}
	for _, __moxie_key := range moxierun.SortedKeys(pg.stratum(pg.depth)) {
		_ = __moxie_key
		n := pg.stratum(pg.depth)[__moxie_key]
		_ = n
		for _, e := range n.expectedPolicySet {
			_ = e
			pg.parentIndex[string(e.der)] = moxierun.Push(pg.parentIndex[string(e.der)], n)
		}
	}

	pg.depth++
	next := map[string]*policyGraphNode{}
	_ = next
	pg.strata = moxierun.Push(pg.strata, &next)
}

func policiesValid(chain []*Certificate, opts VerifyOptions) (rok bool) {

	if int32(len(chain)) == 1 {
		return true
	}
	var n3 int32 = int32(len(chain)) - 1
	_ = n3
	pg := newPolicyGraph()
	_ = pg
	var inhibitAnyPolicy, explicitPolicy, policyMapping int32
	_ = inhibitAnyPolicy
	_ = explicitPolicy
	_ = policyMapping
	if !opts.inhibitAnyPolicy {
		inhibitAnyPolicy = n3 + 1
	}
	if !opts.requireExplicitPolicy {
		explicitPolicy = n3 + 1
	}
	if !opts.inhibitPolicyMapping {
		policyMapping = n3 + 1
	}
	initialUserPolicySet := map[string]bool{}
	_ = initialUserPolicySet
	for _, p := range opts.CertificatePolicies {
		_ = p
		initialUserPolicySet[string(p.der)] = true
	}

	if int32(len(initialUserPolicySet)) == 0 {
		initialUserPolicySet[string(anyPolicyOID().der)] = true
	}
	for i := int32(n3 - 1); i >= 0; i-- {
		cert := chain[i]
		_ = cert
		isSelfSigned := bytes.Equal(cert.RawIssuer, cert.RawSubject)
		_ = isSelfSigned

		if int32(len(cert.Policies)) == 0 {
			pg = nil
		}

		if explicitPolicy == 0 && pg == nil {
			return false
		}
		if pg != nil {
			pg.incrDepth()
			policies := map[string]bool{}
			_ = policies

			for _, policy := range cert.Policies {
				_ = policy
				policies[string(policy.der)] = true
				if policy.Equal(anyPolicyOID()) {
					continue
				}

				parents := pg.parentsWithExpected(policy)
				_ = parents
				if int32(len(parents)) == 0 {

					if anyParent := pg.parentWithAnyPolicy(); anyParent != nil {
						parents = []*policyGraphNode{anyParent}
					}
				}
				if int32(len(parents)) > 0 {
					pg.insert(newPolicyGraphNode(policy, parents))
				}
			}

			if policies[string(anyPolicyOID().der)] && (inhibitAnyPolicy > 0 || (n3-i < n3 && isSelfSigned)) {
				missing := map[string][]*policyGraphNode{}
				_ = missing
				leaves := pg.leaves()
				_ = leaves
				for _, p := range pg.parents() {
					_ = p
					for _, expected := range p.expectedPolicySet {
						_ = expected
						if leaves[string(expected.der)] == nil {
							missing[string(expected.der)] = moxierun.Push(missing[string(expected.der)], p)
						}
					}
				}
				for _, oidStr := range moxierun.SortedKeys(missing) {
					_ = oidStr
					parents := missing[oidStr]
					_ = parents
					pg.insert(newPolicyGraphNode(OID{der: []byte(oidStr)}, parents))
				}

			}

			pg.prune()
			if i != 0 {

				if int32(len(cert.PolicyMappings)) > 0 {

					mappings := map[string][]OID{}
					_ = mappings
					for _, mapping := range cert.PolicyMappings {
						_ = mapping
						if policyMapping > 0 {
							if mapping.IssuerDomainPolicy.Equal(anyPolicyOID()) || mapping.SubjectDomainPolicy.Equal(anyPolicyOID()) {

								return false
							}
							mappings[string(mapping.IssuerDomainPolicy.der)] = moxierun.Push(mappings[string(mapping.IssuerDomainPolicy.der)], mapping.SubjectDomainPolicy)
						} else {

							pg.deleteLeaf(mapping.IssuerDomainPolicy)

							pg.prune()
						}
					}
					for _, issuerStr := range moxierun.SortedKeys(mappings) {
						_ = issuerStr
						subjectPolicies := mappings[issuerStr]
						_ = subjectPolicies

						if matching1 := pg.leafWithPolicy(OID{der: []byte(issuerStr)}); matching1 != nil {
							matching1.expectedPolicySet = subjectPolicies
						} else if matching2 := pg.leafWithPolicy(anyPolicyOID()); matching2 != nil {

							n1 := newPolicyGraphNode(OID{der: []byte(issuerStr)}, []*policyGraphNode{matching2})
							_ = n1
							n1.expectedPolicySet = subjectPolicies
							pg.insert(n1)
						}
					}

				}
			}
		}
		if i != 0 {

			if !isSelfSigned {
				if explicitPolicy > 0 {
					explicitPolicy--
				}
				if policyMapping > 0 {
					policyMapping--
				}
				if inhibitAnyPolicy > 0 {
					inhibitAnyPolicy--
				}
			}

			if (cert.RequireExplicitPolicy > 0 || cert.RequireExplicitPolicyZero) && cert.RequireExplicitPolicy < explicitPolicy {
				explicitPolicy = cert.RequireExplicitPolicy
			}
			if (cert.InhibitPolicyMapping > 0 || cert.InhibitPolicyMappingZero) && cert.InhibitPolicyMapping < policyMapping {
				policyMapping = cert.InhibitPolicyMapping
			}

			if (cert.InhibitAnyPolicy > 0 || cert.InhibitAnyPolicyZero) && cert.InhibitAnyPolicy < inhibitAnyPolicy {
				inhibitAnyPolicy = cert.InhibitAnyPolicy
			}
		}
	}

	if explicitPolicy > 0 {
		explicitPolicy--
	}

	if chain[0].RequireExplicitPolicyZero {
		explicitPolicy = 0
	}

	var validPolicyNodeSet []*policyGraphNode
	_ = validPolicyNodeSet

	if pg != nil {
		validPolicyNodeSet = pg.validPolicyNodes()

		if currentAny := pg.leafWithPolicy(anyPolicyOID()); currentAny != nil {
			validPolicyNodeSet = moxierun.Push(validPolicyNodeSet, currentAny)
		}
	}

	authorityConstrainedPolicySet := map[string]bool{}
	_ = authorityConstrainedPolicySet
	for _, n2 := range validPolicyNodeSet {
		_ = n2
		authorityConstrainedPolicySet[string(n2.validPolicy.der)] = true
	}

	userConstrainedPolicySet := map[string]bool{}
	_ = userConstrainedPolicySet
	for _, k := range moxierun.SortedKeys(authorityConstrainedPolicySet) {
		_ = k
		v := authorityConstrainedPolicySet[k]
		_ = v
		userConstrainedPolicySet[string(k)] = v
	}

	if int32(len(initialUserPolicySet)) != 1 || !initialUserPolicySet[string(anyPolicyOID().der)] {
		for _, p := range moxierun.SortedKeys(userConstrainedPolicySet) {
			_ = p
			if !initialUserPolicySet[string(p)] {
				delete(userConstrainedPolicySet, string(p))
			}
		}

		if authorityConstrainedPolicySet[string(anyPolicyOID().der)] {
			for _, policy := range moxierun.SortedKeys(initialUserPolicySet) {
				_ = policy
				userConstrainedPolicySet[string(policy)] = true
			}

		}
	}
	if explicitPolicy == 0 && int32(len(userConstrainedPolicySet)) == 0 {
		return false
	}
	return true
}

//mxtogo:generated stringer
func (v VerifyOptions) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v rfc2821Mailbox) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v emailConstraintMatcher) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v domainConstraintMatcher) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v uriConstraintMatcher) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v chainBuilder) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v policyGraphNode) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v policyGraph) String() string {
	return string(moxierun.Render(v))
}
