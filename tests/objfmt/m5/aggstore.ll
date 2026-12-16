target triple = "x86_64-unknown-linux-musleabihf"

; Store a three-word aggregate parameter into an object and read it back - the
; exact shape `errors.New` has (`store {ptr,i64,i64} %text, ptr %t4`), and the
; one the self-hosted compiler corrupts: the codec sees a length of 20,927,413
; where `len("unsupported operation")` = 21 belongs. If any word of the copy is
; misplaced the length comes back wrong and this exits with something other
; than 42.
define hidden i64 @roundtrip({ptr, i64, i64} %s) {
bb.entry:
  %slot = alloca {ptr, i64, i64}
  store {ptr, i64, i64} %s, ptr %slot
  %back = load {ptr, i64, i64}, ptr %slot
  %l = extractvalue {ptr, i64, i64} %back, 1
  %c = extractvalue {ptr, i64, i64} %back, 2
  %l7 = mul i64 %l, 4
  %sum = add i64 %l7, %c
  ret i64 %sum
}

define i32 @main() {
bb.entry:
  %buf = alloca [8 x i8]
  %s0 = insertvalue {ptr, i64, i64} undef, ptr %buf, 0
  %s1 = insertvalue {ptr, i64, i64} %s0, i64 7, 1
  %s2 = insertvalue {ptr, i64, i64} %s1, i64 14, 2
  %r = call i64 @roundtrip({ptr, i64, i64} %s2)
  %e = trunc i64 %r to i32
  ret i32 %e
}
