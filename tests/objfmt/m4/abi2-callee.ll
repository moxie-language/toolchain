target triple = "x86_64-unknown-linux-musleabihf"
%big = type { i64, i64, i64, i64 }
define %big @"x.abi2callee"(%big %b, i64 %x) {
bb.entry:
  %b0 = extractvalue %big %b, 0
  %b1 = extractvalue %big %b, 1
  %b3 = extractvalue %big %b, 3
  %r0 = insertvalue %big undef, i64 %b0, 0
  %r1 = insertvalue %big %r0, i64 %b1, 1
  %r2 = insertvalue %big %r1, i64 %b3, 2
  %r3 = insertvalue %big %r2, i64 %x, 3
  ret %big %r3
}
