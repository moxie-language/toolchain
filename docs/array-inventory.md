# Array declaration inventory

Measured by scanning `src/` and `pkg/` for `[LEN]T` in type position, with
string literals stripped, generic parameter lists (a space inside the
brackets) skipped, and doc-prose references (`[Reader.NextPart] and`) called
out separately. Regenerate rather than trusting a count in prose.

13 declarations in 5 files.


## src/syscall/js/js.mx

- line 32: `[0]func`

## src/crypto/internal/fips140/mlkem/field.mx

- line 124: `[n]fieldElement`
- line 127: `[n]fieldElement`
- line 135: `[n]fieldElement`
- line 145: `[n]fieldElement`
- line 163: `[n]fieldElement`
- line 438: `[n]fieldElement`

## src/crypto/internal/fips140/mlkem/mlkem768.mx

- line 175: `[k]nttElement`
- line 181: `[k]nttElement`

## src/crypto/internal/fips140/mlkem/mlkem1024.mx

- line 122: `[k1024]nttElement`
- line 128: `[k1024]nttElement`

## src/iter/iter.mx

- line 126: `[Pull]converts`
- line 128: `[Pull]starts`

2 further matches are documentation prose, not declarations:

- src/mime/multipart/multipart.mx:18 `[Reader.NextRawPart]limit`
- src/mime/multipart/multipart.mx:19 `[Reader.ReadForm]limits`
