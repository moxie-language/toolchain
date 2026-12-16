target triple = "x86_64-unknown-linux-musleabihf"
@main.shared = hidden global i64 7
@llvm.used = appending global [1 x ptr] [ ptr @"x.a" ]
define internal i32 @"p.helper"() {
bb.entry:
  ret i32 21
}
define i32 @"x.a"() {
bb.entry:
  %v = call i32 @"p.helper"()
  ret i32 %v
}
