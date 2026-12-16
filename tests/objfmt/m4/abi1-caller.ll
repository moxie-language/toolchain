target triple = "x86_64-unknown-linux-musleabihf"
%sl = type { i64, i64, i64 }
%rs = type { i64, i64, i64 }
declare %rs @"x.abi1callee"(%sl, i64)
define i32 @main() {
bb.entry:
  %s0 = insertvalue %sl undef, i64 0, 0
  %s1 = insertvalue %sl %s0, i64 35, 1
  %s2 = insertvalue %sl %s1, i64 0, 2
  %r = call %rs @"x.abi1callee"(%sl %s2, i64 5)
  %a = extractvalue %rs %r, 0
  %b = extractvalue %rs %r, 1
  %c = extractvalue %rs %r, 2
  %t = add i64 %a, %b
  %u = add i64 %t, %c
  %v = trunc i64 %u to i32
  ret i32 %v
}
