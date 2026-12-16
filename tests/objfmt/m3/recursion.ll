target triple = "x86_64-unknown-linux-musleabihf"
define i32 @"main.fact"(i32 %n) {
bb.entry:
  %c = icmp slt i32 %n, 2
  br i1 %c, label %base, label %rec
base:
  ret i32 1
rec:
  %m = sub i32 %n, 1
  %r = call i32 @"main.fact"(i32 %m)
  %p = mul i32 %n, %r
  ret i32 %p
}
define i32 @main() {
bb.entry:
  %v = call i32 @"main.fact"(i32 5)
  ret i32 %v
}
