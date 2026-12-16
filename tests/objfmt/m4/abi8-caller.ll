target triple = "x86_64-unknown-linux-musleabihf"
declare i32 @"x.abi8callee"({i32, ptr})
define i32 @main() {
bb.entry:
  %s0 = insertvalue {i32, ptr} undef, i32 42, 0
  %s1 = insertvalue {i32, ptr} %s0, ptr null, 1
  %r = call i32 @"x.abi8callee"({i32, ptr} %s1)
  ret i32 %r
}
