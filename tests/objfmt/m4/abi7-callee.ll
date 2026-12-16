target triple = "x86_64-unknown-linux-musleabihf"
define i32 @"x.abi7callee"(i8 %a, i16 %b, i32 %c, i64 %d) {
bb.entry:
  %a2 = zext i8 %a to i32
  %b2 = zext i16 %b to i32
  %s = add i32 %a2, %b2
  %t = add i32 %s, %c
  ret i32 %t
}
