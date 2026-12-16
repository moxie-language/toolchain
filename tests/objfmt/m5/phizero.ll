target triple = "x86_64-unknown-linux-musleabihf"
%s = type {i64, i64}

; An aggregate phi joined to a zeroinitializer incoming. The front end emits
; this shape for a value that is assigned on one path and left zero on
; another (fmt.doPrint and ed25519.Equal in the stdlib corpus). Both edges
; have to be copied: the real one from memory, the zero one as zeros.
define hidden i64 @pick(i32 %sel) {
bb.entry:
  %st = alloca %s
  %f0 = getelementptr %s, ptr %st, i32 0, i32 0
  store i64 7, ptr %f0
  %f1 = getelementptr %s, ptr %st, i32 0, i32 1
  store i64 5, ptr %f1
  %c = icmp eq i32 %sel, 0
  br i1 %c, label %bb.real, label %bb.zero
bb.real:
  %v = load %s, ptr %st
  br label %bb.join
bb.zero:
  br label %bb.join
bb.join:
  %p = phi %s [ %v, %bb.real ], [ zeroinitializer, %bb.zero ]
  %x = extractvalue %s %p, 0
  %y = extractvalue %s %p, 1
  %z = add i64 %x, %y
  ret i64 %z
}

define i32 @main() {
bb.entry:
  %a = call i64 @pick(i32 0)
  %b = call i64 @pick(i32 1)
  %t = add i64 %a, %b
  %r = trunc i64 %t to i32
  %e = add i32 %r, 30
  ret i32 %e
}
