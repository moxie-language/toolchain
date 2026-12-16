target triple = "x86_64-unknown-linux-musleabihf"
%st = type {i64, i32, i64}
declare %st @"x.abi9callee"(%st)
define i32 @main() {
bb.entry:
  %x = insertvalue %st undef, i64 40, 0
  %y = insertvalue %st %x, i32 1, 1
  %z = insertvalue %st %y, i64 99, 2
  %q = call %st @"x.abi9callee"(%st %z)
  %r0 = extractvalue %st %q, 0
  %r1 = extractvalue %st %q, 1
  %r2 = extractvalue %st %q, 2
  %a = trunc i64 %r0 to i32
  %b = trunc i64 %r2 to i32
  %c = add i32 %a, %b
  %d = add i32 %c, %r1
  ret i32 %d
}
