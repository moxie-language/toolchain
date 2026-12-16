target triple = "x86_64-unknown-linux-musleabihf"
%sl = type { i64, i64, i64 }
%rs = type { i64, i64, i64 }
define %rs @"x.abi1callee"(%sl %s, i64 %x) {
bb.entry:
  %a = extractvalue %sl %s, 1
  %r0 = insertvalue %rs undef, i64 %a, 0
  %r1 = insertvalue %rs %r0, i64 %x, 1
  %r2 = insertvalue %rs %r1, i64 7, 2
  ret %rs %r2
}
