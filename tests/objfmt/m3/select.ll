target triple = "x86_64-unknown-linux-musleabihf"
define i32 @main() {
bb.entry:
  %s = select i1 true, i32 42, i32 7
  %t = select i1 false, i32 100, i32 %s
  ret i32 %t
}
