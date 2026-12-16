target triple = "x86_64-unknown-linux-musleabihf"
%big = type { i64, i64, i64, i64 }
declare %big @"x.abi2callee"(%big, i64)
define i32 @main() {
bb.entry:
  %b0 = insertvalue %big undef, i64 1, 0
  %b1 = insertvalue %big %b0, i64 2, 1
  %b2 = insertvalue %big %b1, i64 3, 2
  %b3 = insertvalue %big %b2, i64 40, 3
  %r = call %big @"x.abi2callee"(%big %b3, i64 2)
  %r0 = extractvalue %big %r, 0
  %r1 = extractvalue %big %r, 1
  %r2 = extractvalue %big %r, 2
  %r3 = extractvalue %big %r, 3
  %t = add i64 %r0, %r1
  %u = add i64 %t, %r2
  %v = add i64 %u, %r3
  %w = trunc i64 %v to i32
  ret i32 %w
}
