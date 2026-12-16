target triple = "x86_64-unknown-linux-musleabihf"
@main.shared = external global i64
@llvm.used = appending global [1 x ptr] [ ptr @"x.b" ]
define internal i32 @"p.helper"() {
bb.entry:
  ret i32 21
}
define i32 @"x.b"() {
bb.entry:
  %v = call i32 @"p.helper"()
  ret i32 %v
}
