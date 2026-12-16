target triple = "x86_64-unknown-linux-musleabihf"
%sl = type { ptr, i64, i64 }
define i32 @main() {
bb.entry:
  %s = alloca %sl
  %pp = getelementptr %sl, ptr %s, i32 0, i32 0
  %lp = getelementptr %sl, ptr %s, i32 0, i32 1
  store ptr null, ptr %pp
  store i64 42, ptr %lp
  %v = load %sl, ptr %s
  %len = extractvalue %sl %v, 1
  %r = trunc i64 %len to i32
  ret i32 %r
}
