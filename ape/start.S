/*-*- mode:unix-assembly; indent-tabs-mode:t; tab-width:8; coding:utf-8     -*-│
│ vi: set noet ft=asm ts=8 sw=8 fenc=utf-8 nofixeol                        :vi │
╞══════════════════════════════════════════════════════════════════════════════╡
│ Copyright 2023 Justine Alexandra Roberts Tunney                              │
│                                                                              │
│ Permission to use, copy, modify, and/or distribute this software for         │
│ any purpose with or without fee is hereby granted, provided that the         │
│ above copyright notice and this permission notice appear in all copies.      │
│                                                                              │
│ THE SOFTWARE IS PROVIDED "AS IS" AND THE AUTHOR DISCLAIMS ALL                │
│ WARRANTIES WITH REGARD TO THIS SOFTWARE INCLUDING ALL IMPLIED                │
│ WARRANTIES OF MERCHANTABILITY AND FITNESS. IN NO EVENT SHALL THE             │
│ AUTHOR BE LIABLE FOR ANY SPECIAL, DIRECT, INDIRECT, OR CONSEQUENTIAL         │
│ DAMAGES OR ANY DAMAGES WHATSOEVER RESULTING FROM LOSS OF USE, DATA OR        │
│ PROFITS, WHETHER IN AN ACTION OF CONTRACT, NEGLIGENCE OR OTHER               │
│ TORTIOUS ACTION, ARISING OUT OF OR IN CONNECTION WITH THE USE OR             │
│ PERFORMANCE OF THIS SOFTWARE.                                                │
╚─────────────────────────────────────────────────────────────────────────────*/
#include "libc/dce.h"
#include "ape/ape.h"
#include "libc/macros.h"

#ifdef __aarch64__

_start:	mov	x1,sp
	and     sp,x1,#-16
	mov	x29,0
	bl	_ApeLoader

#else

// Stub symbols needed by loader.c
.globl ____chkstk_darwin
____chkstk_darwin:
	ret

.globl _XnuEntrypoint
.globl _ElfEntrypoint
_XnuEntrypoint:
	mov	$_HOSTXNU,%dl			// xnu's not unix!
	// On macOS x86_64, the entrypoint is invoked with the C ABI:
	// RDI=argc, RSI=argv. Build the Linux-style stack pointer expected by
	// ApeLoader so the loader core can share one parser path.
	leaq	-8(%rsi), %rsi		// &argc slot just before argv[0]
	movq	%rdi, (%rsi)
_ElfEntrypoint:
	// On x86_64, ApeLoader(di, sp, dl) expects RSI=stack pointer.
	// XNU reaches here after synthesizing one from argc/argv above.
	cmp	$_HOSTXNU,%dl
	je	1f
	mov	%rsp,%rsi			// save real stack
1:
	andq    $-16,%rsp                       // force SSE alignment
	call	_ApeLoader

#endif
