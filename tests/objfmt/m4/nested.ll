target triple = "x86_64-unknown-linux-musleabihf"
%in = type { i32, i32 }
%out = type { %in, [2 x i32] }
define i32 @main() {
bb.entry:
  %v0 = insertvalue %out undef, i32 1, 0, 0
  %v1 = insertvalue %out %v0, i32 2, 0, 1
  %v2 = insertvalue %out %v1, i32 20, 1, 0
  %v3 = insertvalue %out %v2, i32 19, 1, 1
  %p = alloca %out
  store %out %v3, ptr %p
  %w = load %out, ptr %p
  %x = extractvalue %out %w, 0, 1
  %y = extractvalue %out %w, 1, 0
  %r = add i32 %x, %y
  %z = extractvalue %out %w, 0, 0
  %r2 = add i32 %r, %z
  %q = extractvalue %out %w, 1, 1
  %r3 = add i32 %r2, %q
  ret i32 %r3
}
