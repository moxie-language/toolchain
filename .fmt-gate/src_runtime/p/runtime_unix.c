//go:build none
//:build linux
//
// The //go:build none above is the upstream marker for a file that Go's
// toolchain must not compile on its own; these are included manually for
// Linux targets. Stage4 selects files with //:build, so without this it
// compiles them for every target - and they include Linux headers.

// This file is included on Darwin and Linux (despite the //go:build line above).

#define _GNU_SOURCE
#define _XOPEN_SOURCE
#include <fcntl.h>
#include <signal.h>
#include <stdint.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>
#include <sys/mman.h>

int moxie_addr_mapped(void *p);
#include <ucontext.h>

// Coverage dump support: read an environment variable and open a path for
// writing, with the mode bits taken from the C headers rather than hardcoded.
const char *moxie_cover_env(const char *name) {
	return getenv(name);
}

// moxie_cover_open opens the coverage dump for appending. One file accumulates
// every process and every spawn domain of a run: each test starts a fresh relay
// and a spawn domain is a fork whose copy of the counter table is private, so
// the dump has to be additive rather than a rewrite. O_APPEND makes each write
// land at the end atomically, so domains that exit at the same time cannot
// overwrite one another; the report tool sums the lines.
int32_t moxie_cover_open(const char *path) {
	return open(path, O_WRONLY | O_CREAT | O_APPEND, 0644);
}

int32_t moxie_cover_close(int32_t fd) {
	return close(fd);
}

void moxie_handle_fatal_signal(int sig, uintptr_t addr);
void moxie_secalloc_on_fatal_signal(void);
void moxie_register_fatal_signals(void);

// The handler's own stack, installed at registration. A fault raised while the
// handler runs - and this handler re-raises the signal itself - would otherwise
// run on the alternate stack too, and a SIGSEGV on the alternate stack becomes
// an immediate kernel abort with no report at all.
static char handler_stack[1 << 20] __attribute__((aligned(16)));

static void signal_handler(int sig, siginfo_t *info, void *context) {
	// Secure allocator defence: synchronously wipe every registered guarded
	// arena and notify the lockdown pipe BEFORE doing anything else. Must
	// happen before the handler returns so no attacker code can run between
	// fault detection and secret erasure. If no arenas are registered this
	// is a no-op and the existing fatal path is unchanged.
	moxie_secalloc_on_fatal_signal();

	ucontext_t *uctx = (ucontext_t *)context;
	// Report the INSTRUCTION that faulted, never si_addr. si_addr is the
	// operand: 0 for a jump or call through a wild pointer, the bad address for
	// a bad field read. It never resolves to a function, and every report in
	// this project that fed it to addr2line named a function that did not
	// fault - the symbol changed between builds because only the test harness
	// was changing. The instruction resolves to the function whose body
	// faulted whenever that body is not a leaf of -O2 inlining.
	uintptr_t fault_addr = 0;
	#if __APPLE__
		#if __arm64__
			fault_addr = uctx->uc_mcontext->__ss.__pc;
		#elif __x86_64__
			fault_addr = uctx->uc_mcontext->__ss.__rip;
		#endif
	#elif __linux__
		#if __arm__
			fault_addr = uctx->uc_mcontext.arm_pc;
		#elif __i386__
			fault_addr = uctx->uc_mcontext.gregs[REG_EIP];
		#elif __x86_64__
			fault_addr = uctx->uc_mcontext.gregs[REG_RIP];
		#else
			fault_addr = uctx->uc_mcontext.pc;
		#endif
	#endif
	// The OPERAND address, printed for the reader and never fed to addr2line
	// (see the note above): for a bad read or write it names the pointer that
	// was bad, which the instruction alone cannot, and it is the difference
	// between "the destination was wrong" and "the source was freed".
	// Hand-rolled because this file does not include stdio.
	{
		char msg[48];
		int n = 0;
		const char *pre = "  fault operand=0x";
		for (const char *p = pre; *p; p++) {
			msg[n++] = *p;
		}
		uintptr_t a = (uintptr_t)info->si_addr;
		int started = 0;
		for (int shift = (int)(sizeof(uintptr_t) * 8) - 4; shift >= 0; shift -= 4) {
			unsigned d = (unsigned)((a >> shift) & 0xf);
			if (d != 0 || started || shift == 0) {
				msg[n++] = (char)(d < 10 ? ('0' + (int)d) : ('a' + (int)d - 10));
				started = 1;
			}
		}
		msg[n++] = '\n';
		ssize_t wr = write(2, msg, (size_t)n);
		(void)wr;
	}
	// The STACK, printed here rather than from the Moxie side: the Moxie report
	// formats from the stack it is running on, which in a fault is the handler's
	// own, and the "from:" line came out empty on every worker-thread fault. The
	// faulting SP is in the ucontext, so the words that matter are reachable
	// without guessing. Sixty-four words, hex, one per line, because a reader
	// resolves them with addr2line and a decimal dump (the Moxie side) is
	// unreadable for that.
	{
		uintptr_t fsp = 0;
		ucontext_t *fuc = (ucontext_t *)uctx;
		#if __APPLE__
			#if __arm64__
				fsp = fuc->uc_mcontext->__ss.__sp;
			#elif __linux__ || __x86_64__
				fsp = fuc->uc_mcontext->__ss.__rsp;
			#endif
		#elif __linux__
			#if __x86_64__
				fsp = fuc->uc_mcontext.gregs[REG_RSP];
			#elif __i386__
				fsp = fuc->uc_mcontext.gregs[REG_ESP];
			#elif __arm__
				fsp = fuc->uc_mcontext.arm_sp;
			#else
				fsp = fuc->uc_mcontext.sp;
			#endif
		#endif
		if (fsp != 0 && moxie_addr_mapped((void *)fsp)) {
			uintptr_t *w = (uintptr_t *)fsp;
			for (int i = 0; i < 64; i++) {
				char line[24];
				int m = 0;
				const char *pre2 = "  sp+";
				for (const char *q = pre2; *q; q++) {
					line[m++] = *q;
				}
				unsigned off = (unsigned)(i * 8);
				char tmp[8];
				int tn = 0;
				if (off == 0) {
					tmp[tn++] = '0';
				}
				while (off > 0) {
					tmp[tn++] = (char)('0' + (int)(off % 10));
					off /= 10;
				}
				while (tn > 0) {
					line[m++] = tmp[--tn];
				}
				const char *mid2 = " 0x";
				for (const char *q = mid2; *q; q++) {
					line[m++] = *q;
				}
				uintptr_t v = w[i];
				int started = 0;
				for (int shift = (int)(sizeof(uintptr_t) * 8) - 4; shift >= 0; shift -= 4) {
					unsigned d = (unsigned)((v >> shift) & 0xf);
					if (d != 0 || started || shift == 0) {
						line[m++] = (char)(d < 10 ? ('0' + (int)d) : ('a' + (int)d - 10));
						started = 1;
					}
				}
				line[m++] = '\n';
				ssize_t wr2 = write(2, line, (size_t)m);
				(void)wr2;
			}
		}
	}
	moxie_handle_fatal_signal(sig, fault_addr);
}

// A STALL SAMPLE. SIGQUIT does not kill this process: it prints the interrupted
// program counter and stack pointer on stderr and returns, so a build that has
// stopped advancing can be asked where it is without attaching a debugger (which
// ptrace_scope forbids) and without changing the heap (which attaching also
// does). The stack is not printed here because a raw scan cannot tell a return
// address from a data word; the sp is, so the caller can read the words out of
// /proc/<pid>/mem while the process is still alive and resolve them with
// addr2line. Sixteen hex digits because that is what addr2line and a dd offset
// both take.
static void sample_handler(int sig, siginfo_t *info, void *uctx) {
	(void)sig;
	(void)info;
	uintptr_t pc = 0;
	uintptr_t sp = 0;
	ucontext_t *uc = (ucontext_t *)uctx;
	#if __APPLE__
		#if __arm64__
			pc = uc->uc_mcontext->__ss.__pc;
			sp = uc->uc_mcontext->__ss.__sp;
		#elif __x86_64__
			pc = uc->uc_mcontext->__ss.__rip;
			sp = uc->uc_mcontext->__ss.__rsp;
		#endif
	#elif __linux__
		#if __arm__
			pc = uc->uc_mcontext.arm_pc;
			sp = uc->uc_mcontext.arm_sp;
		#elif __i386__
			pc = uc->uc_mcontext.gregs[REG_EIP];
			sp = uc->uc_mcontext.gregs[REG_ESP];
		#elif __x86_64__
			pc = uc->uc_mcontext.gregs[REG_RIP];
			sp = uc->uc_mcontext.gregs[REG_RSP];
		#else
			pc = uc->uc_mcontext.pc;
			sp = uc->uc_mcontext.sp;
		#endif
	#endif
	char msg[64];
	int n = 0;
	const char *pre = "  sample pc=0x";
	for (const char *q = pre; *q; q++) {
		msg[n++] = *q;
	}
	uintptr_t vals[2];
	vals[0] = pc;
	vals[1] = sp;
	for (int v = 0; v < 2; v++) {
		int started = 0;
		for (int shift = (int)(sizeof(uintptr_t) * 8) - 4; shift >= 0; shift -= 4) {
			unsigned d = (unsigned)((vals[v] >> shift) & 0xf);
			if (d != 0 || started || shift == 0) {
				msg[n++] = (char)(d < 10 ? ('0' + (int)d) : ('a' + (int)d - 10));
				started = 1;
			}
		}
		if (v == 0) {
			const char *mid = " sp=0x";
			for (const char *q = mid; *q; q++) {
				msg[n++] = *q;
			}
		}
	}
	msg[n++] = '\n';
	ssize_t wr = write(2, msg, (size_t)n);
	(void)wr;
}

// moxie_addr_mapped reports whether the page containing p is mapped in this
// process. mincore answers for a mapped range and fails with ENOMEM for an
// unmapped one, which is the only cheap test that distinguishes "freed and
// returned to the kernel" from "mapped but stale" - a distinction every check in
// the arena code needs and none of them had. p must be readable to call this, so
// callers pass the ADDRESS, never a dereference.
int moxie_addr_mapped(void *p) {
	unsigned char vec = 0;
	long pg = sysconf(_SC_PAGESIZE);
	if (pg <= 0) {
		return 0;
	}
	uintptr_t a = (uintptr_t)p & ~((uintptr_t)pg - 1);
	if (mincore((void *)a, (size_t)pg, &vec) == 0) {
		return 1;
	}
	return 0;
}

void moxie_register_fatal_signals(void) {
	// Ignore SIGPIPE — network servers must not die on write-to-closed-socket.
	// Go's runtime does this; moxie must too.
	signal(SIGPIPE, SIG_IGN);

	struct sigaction act = { 0 };
	// SA_SIGINFO:   we want the 2 extra parameters
	// SA_RESETHAND: only catch the signal once (the handler will re-raise the signal)
	act.sa_flags = SA_SIGINFO | SA_RESETHAND;
	act.sa_sigaction = &signal_handler;

	// Register the signal handler for common issues. There are more signals,
	// which can be added if needed.
	// One alternate stack per thread, so a stack-overflow SIGSEGV can still be
	// reported, and so the report never runs on the faulting stack.
	stack_t ss = { 0 };
	ss.ss_sp = handler_stack;
	ss.ss_size = sizeof(handler_stack);
	ss.ss_flags = 0;
	sigaltstack(&ss, NULL);
	act.sa_flags |= SA_ONSTACK;

	sigaction(SIGBUS, &act, NULL);
	sigaction(SIGILL, &act, NULL);
	sigaction(SIGSEGV, &act, NULL);
	// SIGQUIT samples instead of dying: no SA_RESETHAND, so it can be asked
	// again while the same stall persists.
	struct sigaction sact = { 0 };
	sact.sa_flags = SA_SIGINFO | SA_ONSTACK;
	sact.sa_sigaction = &sample_handler;
	sigaction(SIGQUIT, &sact, NULL);
}
