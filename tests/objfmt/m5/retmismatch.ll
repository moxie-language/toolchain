target triple = "x86_64-unknown-linux-musleabihf"
define i1 @bad() {
bb.entry:
  ret ptr null
}
define i32 @main() {
bb.entry:
  ret i32 0
}
