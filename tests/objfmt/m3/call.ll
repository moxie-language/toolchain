target triple = "x86_64-unknown-linux-musleabihf"
define i32 @"main.helper"(i32 %x) {
bb.entry:
  %r = add i32 %x, 1
  ret i32 %r
}
define i32 @main() {
bb.entry:
  %v = call i32 @"main.helper"(i32 41)
  ret i32 %v
}
