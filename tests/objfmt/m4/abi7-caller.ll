target triple = "x86_64-unknown-linux-musleabihf"
declare i32 @"x.abi7callee"(i8, i16, i32, i64)
define i32 @main() {
bb.entry:
  %r = call i32 @"x.abi7callee"(i8 40, i16 1, i32 1, i64 0)
  ret i32 %r
}
