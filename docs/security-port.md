# Security advisories and this port

The stdlib under `src/` is a port of Go's standard library, so every security
fix Go makes to that library is a fix this tree either inherited, inherited the
bug of, or cannot have because the package is not here. This document is that
ledger: what was checked, what was found, what was patched, and why the rest
cannot apply. Nothing in this window is left open.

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
| CVE-2026-56866 / GO-2026-6605 | `net/http` transport | The advisory's mechanism is "Transport returns the connection to the IDLE POOL". This port's transport is `dialAndExchange`: it dials, writes one request, reads one response, reads the whole body, and calls `tc.Close()`. There is no pool, no `persistConn`, no reuse, and `cm.scheme() != "http"` is refused outright ("TLS needs the concurrent transport"). Nothing to desynchronize. |
| CVE-2026-46600 / GO-2026-5942 | `net` / `vendor/golang.org/x/net/dns/dnsmessage` | The bug is `unpackSVCBResource` reading past the message buffer when a parameter value's declared size overflows it. There is **no SVCB or HTTPS record parsing in this port at all** - `grep -ri 'svcb\|httpsrr' src` is empty - so the function and its caller do not exist. |
| CVE-2026-97054 / GO-2026-6859 | `net/http` `MaxBytesReader` | The bug is an unsynchronised `Connection: close` header set racing a handler's own header write. This port already guards it (`server.mx:522`: `if !w.wroteHeader { w.Header().Set("Connection", "close") }`) and a domain is one thread, so there is neither the unlocked write nor a second locker. |
| encoding/asn1 recursion DoS | `encoding/asn1` | The bug is stack exhaustion from recursive `Unmarshal`. This port does not recurse: `parseFieldUnsafe` drives an explicit `parseFrame` STACK, and its own comment says "the descent is the frame stack above, so nothing here recurses: depth is bounded by the arena, not by the program stack". A deep nesting grows the arena, not the stack. |
| policy-mapping DoS | `crypto/x509` | Already bounded: `checkNameConstraints` carries `comparisonCount` against `maxConstraintComparisons`. |
| os.Root escapes (CVE-2025-22873 and the ReadDir/Readdir TOCTOU) | `os` | There is no `os.Root` in this port (`grep 'type Root\|OpenRoot' src/os/*.mx` is empty). Nothing to escape from. |

Absent packages, so their advisories are N/A by construction: `html/template`,
`encoding/json`, `encoding/json/v2`, `encoding/xml`, `net/mail`,
`net/http/httputil`.

## The rest of the window's advisories

Trawling the packages the release notes named but the first pass did not cover
(`mime`, `os`, `net`, `net/url`, `encoding/asn1`, `syscall`) found three more
inherited defects, all patched, and three more that cannot apply here.

### CVE-2026-42504 / GO-2026-5038 - quadratic `mime.WordDecoder.DecodeHeader`

On an undecodable encoded-word the loop advanced two bytes (`"=?") and rescanned
the whole header, so a header stuffed with invalid encoded-words was quadratic.
Fixed in `src/mime/encodedword.mx` in upstream's shape (cl/774481): skip the
ENTIRE word, so each byte is examined once. VERIFIED: `mxc-feat-a build -c
./src/mime` exits 0.

### net/url: an IP-literal must start the host (go1.26.1, 2026-03-05)

`parseHost` used `bytes.LastIndex(host, "[")`, so `garbage[::1]` parsed as an
IPv6 host and the garbage before the bracket was ignored - an invalid authority
accepted as valid. Fixed in `src/net/url/url.mx`: `bytes.Index`, and a `[` that
is not at index 0 is rejected with `invalid character "[" in host`.

### net/url: `OmitHost` and a path starting `//` (commit b8dea877, 2026-03-24)

With `OmitHost` set the authority is suppressed, so a Path beginning `//` was
emitted verbatim and read back AS the authority:
`{Scheme:"file", OmitHost:true, Path:"//host/path"}` printed `file://host/path`.
Fixed in `src/net/url/url.mx` by escaping the first slash (`%2F`), which is what
upstream does. Both net/url changes VERIFIED: `mxc-feat-a build -c ./src/net/url`
exits 0.

## The second patch

### CVE-2026-97047 / GO-2026-7052 - quadratic trailer deduplication

`net/http` HTTP/2 server. `declareTrailer` scanned the whole trailer list for
every trailer declared, so a response declaring N trailers cost O(N^2). A
malicious backend behind `ReverseProxy` can return a very large number of
trailers, which is the denial of service.

Fixed in `src/net/http/h2_bundle.mx` in upstream's shape (cl/862201):

- `declareTrailer` appends without the duplicate scan;
- `writeChunk` sorts and compacts the list ONCE, immediately before sending it,
  and folds `handlerDone` into `hasNonemptyTrailers` so the sort happens on the
  same condition that sends;
- the sort that used to run at the end of `promoteUndeclaredTrailers` is gone.

VERIFIED: `mxc-feat-a build -j 3 -c ./src/net/http` exits 0, "cache filled: 145
packages, 152 objects", with upstream's `slices.Compact` for the dedup. The
first attempt at this fix appeared to crash the compiler; R99 in
[decisions.md](decisions.md) records the A/B that cleared the generic and left
one unreproduced SIGSEGV under memory pressure.

## The last advisory: not a bug in this port

`CVE-2026-97049` (`mime/multipart`) - "a Content-Disposition header containing a
small field and/or file name in a long header value pinned the entire header in
memory while only counting the field and file name against parsing limits".

That is Go's substring aliasing: `consumeValue` returns a SLICE OF the header
string, so a 10-byte name keeps the 10 MB header alive. In this port a subslice
is a COPY - `v[off:end]` allocates and copies - so the value in
`ParseMediaType`'s parameter map is its own allocation of exactly its own
length, and the large header is released when `parseContentDisposition`
returns. There is no alias to pin. The same commit also moves the
`form-data` check and the `filepath.Base` call into the parse; that is a
behaviour change, not the vulnerability, and it is not needed here.

### CVE-2026-56860 / GO-2026-6218 - quadratic `resolvePath`

Resolving a relative path full of `..` segments rebuilt the destination through
`dst.String()` and `dst.WriteString()` per step, which is quadratic in time and
allocation. Fixed in `src/net/url/url.mx` with upstream's shape (commit
594b58aa): one presized buffer and an index cursor, with `..` backtracking by
scanning back for the previous `/`. The cursor matters more here than upstream -
a subslice is a COPY in Moxie, so upstream's `dst = dst[:i+1]` would allocate
per backtrack and reintroduce the quadratic; the port keeps an explicit length
and copies once, at the end. VERIFIED: `mxc-feat-a build -c ./src/net/url` exits
0.

## The 2026-10-08 batch

### CVE-2026-78667 - no limit on the number of `Range` ranges

`FileServer`, `ServeContent` and `ServeFile` seek and copy once per range, so a
header with hundreds of tiny ranges is CPU per request. Fixed in
`src/net/http/fs.mx`: past 200 ranges the header is ignored and the whole body
is sent, which is what upstream does (go1.26.9/go1.27.2, gated there by the
`httpservecontentmaxranges` GODEBUG).

### CVE-2026-94439 - HTTP/1 server reuses the connection after a 2xx CONNECT

A 2xx response to CONNECT turns the connection into a tunnel. If the handler
returns without hijacking it, the server went on reading HTTP requests from
bytes the proxy considers tunnel payload - a smuggling vector. Fixed in
`src/net/http/server.mx`: a 2xx to CONNECT sets `closeAfterReply`.

### CVE-2026-78659 - HTTP/2 server memory from a `Trailer` declaration

Every name in a `Trailer` request header becomes a map entry in
`Request.Trailer`, so 20 names cost ~250 bytes on the wire and ~900 bytes of
map. The framer charged the declaration against the ordinary header budget, at
its WIRE cost. Fixed in `src/net/http/h2_bundle.mx` with upstream's shape
(cl/847185): the `trailer` field has its own budget, each declared name is
charged at a full `HeaderField` (32 bytes of overhead), and the CONTINUATION
fragment check counts both budgets.

### CVE-2026-78660 - HTTP/2 transport forwards framing-related headers

RFC 9113 section 8.2.2 forbids connection-specific header fields in HTTP/2.
They cannot disturb HTTP/2 framing, so they were tolerated - but a reverse
proxy hands them to an HTTP/1 client, which is response smuggling. Fixed in
`src/net/http/h2_bundle.mx`: `http2checkValidHTTP2ResponseHeaders` rejects a
response whose regular fields name any of `_http2connHeaders()`, before the
response is built.

VERIFIED: `mxc-feat-a build -j 3 -c ./src/net/http` exits 0, "cache filled: 145
packages, 152 objects", with all five net/http changes in the tree.

## Coverage

Every advisory named by the Go release history for the six months to
2026-12-16 has been fetched and checked against this tree, with two caveats
stated rather than implied:

- `os`: every advisory in this window is an `os.Root` escape (CVE-2026-39822,
  CVE-2026-56857, the `ReadDir`/`Readdir` TOCTOU). There is no `os.Root` here,
  so the package is N/A as a whole rather than one advisory at a time.
- `syscall`: the advisories in this window are `go`-command and `pack`-tool
  fixes rather than library code. This package was not examined line by line.
