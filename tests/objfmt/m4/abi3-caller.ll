target triple = "x86_64-unknown-linux-musleabihf"
%six = type { i64, i64, i64, i64, i64, i64 }
declare i64 @"x.abi3callee"(%six, i64)
define i32 @main() {
bb.entry:
  %b0 = insertvalue %six undef, i64 1, 0
  %b1 = insertvalue %six %b0, i64 0, 1
  %b2 = insertvalue %six %b1, i64 0, 2
  %b3 = insertvalue %six %b2, i64 0, 3
  %b4 = insertvalue %six %b3, i64 0, 4
  %b5 = insertvalue %six %b4, i64 40, 5
  %r = call i64 @"x.abi3callee"(%six %b5, i64 1)
  %t = trunc i64 %r to i32
  ret i32 %t
}
