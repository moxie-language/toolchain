target triple = "x86_64-unknown-linux-musleabihf"
@llvm.used = appending global [1 x ptr] [ptr @keep]
define void @keep() {
bb.entry:
  ret void
}
define i32 @main() {
bb.entry:
  ret i32 0
}
