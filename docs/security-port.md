# Security advisories and this port

The stdlib under `src/` is a port of Go's standard library, so every security
fix Go makes to that library is a fix this tree either inherited, inherited the
bug of, or cannot have because the package is not here. This document is that
ledger: what was checked, what was found, and what is still open.

Method: the Go release history (`https://go.dev/doc/devel/release`) names the
packages each minor revision patched; the per-advisory detail comes from
`https://vuln.go.dev/ID/GO-XXXX-XXXX.json`, which lists the affected symbols;
the fix itself comes from the CL patch
(`https://go-review.googlesource.com/changes/<cl>/revisions/current/patch`).
Every claim below was checked against the source in this tree, not against the
advisory text alone.

Window: the six months to 2026-12-16, plus the 2026-06-02 batch because it is
one week outside and the port predates it.

## Patched here

### CVE-2026-94440 / GO-2026-6608 - MIME header memory-limit bypass

`net/textproto`, `mime/multipart`. "Parsing a multipart form can bypass memory
limits and read an arbitrarily long line into memory when the remaining limit at
the start of a part is less than 400 bytes."

`readMIMEHeader` subtracted 400 from `maxMemory` for overhead accounting and did
not check the result. A caller with a budget under 400 bytes therefore passed a
NEGATIVE limit down to `readLineSlice`, whose contract is "unlimited if lim is
less than 0" - so the memory limit was disabled for exactly the callers that had
the least budget. `mime/multipart`'s `populateHeaders` is such a caller.

Fixed in `src/net/textproto/reader.mx` in the shape upstream used:

- `readMIMEHeader` refuses a negative budget at entry with `errMessageTooLarge`
  instead of passing it on;
- the 400-byte subtraction is gone;
- the 200-byte per-entry overhead is charged where the entry is added, as a
  literal (Moxie has no in-function constant declaration);
- `readContinuedLineSlice` returns the read error instead of breaking out and
  handing back a partial line.

VERIFIED: `mxc-feat-a build -c ./src/net/textproto` exits 0.

## Not applicable, with the reason

| advisory | package | why it cannot apply here |
|---|---|---|
| CVE-2026-32283 / GO-2026-4870 | `crypto/tls` | The bug is a mutex deadlock: `handleKeyUpdate` holds the write lock and `setReadTrafficSecret`'s failure path calls `sendAlert`, which takes the same lock. This port has **no mutexes** - `grep sync.Mutex src/crypto/tls/*.mx` is empty and `sendAlert` is `return c.sendAlertLocked(err)`. A domain is one thread; there is no second locker to deadlock with. |
| CVE-2026-33810 | `crypto/x509` | The bug is that excluded constraints applied to a wildcard DNS SAN compared case-sensitively. `matchDomainConstraint` here compares every label with `bytes.EqualFold` (`verify.mx:542`) and there is no second, case-sensitive wildcard path, so the defect has no site. |
| policy-mapping DoS | `crypto/x509` | Already bounded: `checkNameConstraints` carries `comparisonCount` against `maxConstraintComparisons`. |
| os.Root escapes (CVE-2025-22873 and the ReadDir/Readdir TOCTOU) | `os` | There is no `os.Root` in this port (`grep 'type Root\|OpenRoot' src/os/*.mx` is empty). Nothing to escape from. |

Absent packages, so their advisories are N/A by construction: `html/template`,
`encoding/json`, `encoding/json/v2`, `encoding/xml`, `net/mail`,
`net/http/httputil`.

## Open

These are inherited from the port and are not patched yet. Each names the fix
reference so the work is a porting job, not a re-investigation.

| advisory | package | what to change |
|---|---|---|
| CVE-2026-56866 / GO-2026-6605 (cl/847306) | `net/http` transport | Upstream adds `isConnect` to the keep-alive decision so a connection is never pooled after a CONNECT, and `httputil.ReverseProxy` answers CONNECT with 405. This port has no `readLoop`/`alive` decision - its transport is `dialAndExchange` - so the equivalent is a "never reuse after CONNECT" rule at the point the response is classified, plus the 405 in the proxy if that is ever ported. |
| CVE-2026-97047 / GO-2026-7052 (cl/862201, 868107, 868481, 868821) | `net/http`, `net/http/h2_bundle.mx` | Trailer deduplication is quadratic in the number of trailers; the fix is a map-based dedup in `declareTrailer`/`promoteUndeclaredTrailers`/`writeChunk`. |
| CVE-2026-97049 | `mime/multipart` | A large `Content-Disposition` header must not be pinned in memory by the header parser. |
| CVE-2026-46600 | `net` (dns message parser) | Out-of-bounds read; fixed in 1.26.6. |
| CVE-2026-97054 / GO-2026-6859 | `net/http` `MaxBytesReader` | The advisory is a data race on the `Connection: close` header. A domain is one thread, so the race as described cannot happen, but the header mutation should still be checked against a handler that has already written its header. Low severity here, recorded rather than dismissed. |

## Not yet trawled

The release history also names security fixes to `mime`, `os`, `net`, `net/url`,
`net/textproto` (a second one), `encoding/asn1` and `syscall` in this window for
which no advisory has been fetched yet. They are listed here so the ledger is
honest about its own coverage: the table above is what was checked, not
everything that was fixed upstream.
