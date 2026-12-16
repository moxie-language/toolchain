target triple = "x86_64-unknown-linux-musleabihf"
define i32 @"main.sum6"(i32 %a, i32 %b, i32 %c, i32 %d, i32 %e, i32 %f) {
bb.entry:
  %1 = add i32 %a, %b
  %2 = add i32 %1, %c
  %3 = add i32 %2, %d
  %4 = add i32 %3, %e
  %5 = add i32 %4, %f
  ret i32 %5
}
define i32 @main() {
bb.entry:
  %v = call i32 @"main.sum6"(i32 1, i32 2, i32 3, i32 4, i32 5, i32 6)
  ret i32 %v
}
