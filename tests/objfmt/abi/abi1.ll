target triple = "x86_64-unknown-linux-musleabihf"
define {i64, i64, i64} @f24({i64, i64, i64} %x, {i64, i64, i64} %y, ptr %ctx) {
  %r = insertvalue {i64, i64, i64} %x, i64 7, 0
  ret {i64, i64, i64} %r
}
define {i64, i64} @f16(i64 %a, i64 %b) {
  %r0 = insertvalue {i64, i64} undef, i64 %a, 0
  %r1 = insertvalue {i64, i64} %r0, i64 %b, 1
  ret {i64, i64} %r1
}
define ptr @f24arg({i64, i64, i64} %x, ptr %ctx) {
  ret ptr %ctx
}
