target triple = "x86_64-unknown-linux-musleabihf"
define i32 @main() {
bb.entry:
  %f = alloca [2 x i64]
  %r = call i64 asm sideeffect "leaq 1f(%rip), %rax\0Amovq %rax, 8($1)\0Axorq %rax, %rax\0A1:", "={rax},{rbx},~{rbx},~{rcx},~{rdx},~{memory}"(ptr %f)
  %p = getelementptr [2 x i64], ptr %f, i32 0, i32 1
  %v = load i64, ptr %p
  %c = icmp ne i64 %v, 0
  %z = zext i1 %c to i32
  %m = mul i32 %z, 42
  %zr = trunc i64 %r to i32
  %res = add i32 %m, %zr
  ret i32 %res
}
