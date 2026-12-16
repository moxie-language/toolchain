target triple = "x86_64-unknown-linux-musleabihf"
define i32 @"x.abi8callee"({i32, ptr} %s) {
bb.entry:
  %v = extractvalue {i32, ptr} %s, 0
  ret i32 %v
}
