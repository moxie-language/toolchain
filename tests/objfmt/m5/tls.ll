target triple = "x86_64-unknown-linux-musleabihf"
@main.tls = hidden thread_local(initialexec) global i64 0
define i32 @main() {
bb.entry:
  store i64 42, ptr @main.tls
  %v = load i64, ptr @main.tls
  %r = trunc i64 %v to i32
  ret i32 %r
}
