target triple = "x86_64-unknown-linux-musleabihf"
%s = type {i64, i64}
define i32 @main() {
bb.entry:
  %a0 = insertvalue %s undef, i64 40, 0
  %a1 = insertvalue %s %a0, i64 2, 1
  %b0 = insertvalue %s undef, i64 1, 0
  %b1 = insertvalue %s %b0, i64 1, 1
  %c = icmp slt i64 1, 2
  %v = select i1 %c, %s %a1, %s %b1
  %x = extractvalue %s %v, 0
  %y = extractvalue %s %v, 1
  %z = add i64 %x, %y
  %r = trunc i64 %z to i32
  ret i32 %r
}
