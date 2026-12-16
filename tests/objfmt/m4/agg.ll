target triple = "x86_64-unknown-linux-musleabihf"
%st = type { i32, i32 }
define i32 @main() {
bb.entry:
  %p = alloca %st
  %v0 = insertvalue %st undef, i32 40, 0
  %v1 = insertvalue %st %v0, i32 2, 1
  store %st %v1, ptr %p
  %w = load %st, ptr %p
  %a = extractvalue %st %w, 0
  %b = extractvalue %st %w, 1
  %r = add i32 %a, %b
  ret i32 %r
}
