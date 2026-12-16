target triple = "x86_64-unknown-linux-musleabihf"
%six = type { i64, i64, i64, i64, i64, i64 }
define i64 @"x.abi3callee"(%six %b, i64 %x) {
bb.entry:
  %b0 = extractvalue %six %b, 0
  %b5 = extractvalue %six %b, 5
  %t = add i64 %b0, %b5
  %u = add i64 %t, %x
  ret i64 %u
}
