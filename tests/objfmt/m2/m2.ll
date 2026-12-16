; M2 fixture: three functions whose bodies are a single constant return.
; The runner emits an object, checks it with readelf, links it with musl's
; crt1 and libc through ld.lld (no clang, opt or llc involved) and runs it.
target triple = "x86_64-unknown-linux-musleabihf"

define i32 @main() {
bb.entry:
  ret i32 7
}

define i64 @wide() {
bb.entry:
  ret i64 4294967301
}

define void @nothing() {
bb.entry:
  ret void
}
