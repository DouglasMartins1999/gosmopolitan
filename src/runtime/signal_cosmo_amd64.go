// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && amd64

package runtime

import (
	"internal/goarch"
	"unsafe"
)

type sigctxt struct {
	info *siginfo
	ctxt unsafe.Pointer
}

type darwinSigctxtRegsAMD64 struct {
	rax    uint64
	rbx    uint64
	rcx    uint64
	rdx    uint64
	rdi    uint64
	rsi    uint64
	rbp    uint64
	rsp    uint64
	r8     uint64
	r9     uint64
	r10    uint64
	r11    uint64
	r12    uint64
	r13    uint64
	r14    uint64
	r15    uint64
	rip    uint64
	rflags uint64
	cs     uint64
	fs     uint64
	gs     uint64
}

type darwinSigctxtMcontextAMD64 struct {
	es [16]byte
	ss darwinSigctxtRegsAMD64
}

type darwinSigctxtUcontextAMD64 struct {
	uc_onstack  int32
	uc_sigmask  uint32
	uc_stack    stackt
	uc_link     uintptr
	uc_mcsize   uint64
	uc_mcontext *darwinSigctxtMcontextAMD64
}

//go:nosplit
//go:nowritebarrierrec
func (c *sigctxt) regs() *sigcontext {
	return (*sigcontext)(unsafe.Pointer(&(*ucontext)(c.ctxt).uc_mcontext))
}

//go:nosplit
//go:nowritebarrierrec
func (c *sigctxt) darwinRegs() *darwinSigctxtRegsAMD64 {
	return &(*darwinSigctxtUcontextAMD64)(c.ctxt).uc_mcontext.ss
}

func (c *sigctxt) rax() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().rax
	}
	return c.regs().rax
}
func (c *sigctxt) rbx() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().rbx
	}
	return c.regs().rbx
}
func (c *sigctxt) rcx() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().rcx
	}
	return c.regs().rcx
}
func (c *sigctxt) rdx() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().rdx
	}
	return c.regs().rdx
}
func (c *sigctxt) rdi() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().rdi
	}
	return c.regs().rdi
}
func (c *sigctxt) rsi() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().rsi
	}
	return c.regs().rsi
}
func (c *sigctxt) rbp() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().rbp
	}
	return c.regs().rbp
}
func (c *sigctxt) rsp() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().rsp
	}
	return c.regs().rsp
}
func (c *sigctxt) r8() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().r8
	}
	return c.regs().r8
}
func (c *sigctxt) r9() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().r9
	}
	return c.regs().r9
}
func (c *sigctxt) r10() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().r10
	}
	return c.regs().r10
}
func (c *sigctxt) r11() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().r11
	}
	return c.regs().r11
}
func (c *sigctxt) r12() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().r12
	}
	return c.regs().r12
}
func (c *sigctxt) r13() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().r13
	}
	return c.regs().r13
}
func (c *sigctxt) r14() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().r14
	}
	return c.regs().r14
}
func (c *sigctxt) r15() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().r15
	}
	return c.regs().r15
}

//go:nosplit
//go:nowritebarrierrec
func (c *sigctxt) rip() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().rip
	}
	return c.regs().rip
}

func (c *sigctxt) rflags() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().rflags
	}
	return c.regs().eflags
}
func (c *sigctxt) cs() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().cs
	}
	return uint64(c.regs().cs)
}
func (c *sigctxt) fs() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().fs
	}
	return uint64(c.regs().fs)
}
func (c *sigctxt) gs() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().gs
	}
	return uint64(c.regs().gs)
}
func (c *sigctxt) sigcode() uint64 { return uint64(c.info.si_code) }
func (c *sigctxt) sigaddr() uint64 { return c.info.si_addr }

func (c *sigctxt) set_rip(x uint64) {
	if cosmoIsDarwin() {
		c.darwinRegs().rip = x
		return
	}
	c.regs().rip = x
}
func (c *sigctxt) set_rsp(x uint64) {
	if cosmoIsDarwin() {
		c.darwinRegs().rsp = x
		return
	}
	c.regs().rsp = x
}
func (c *sigctxt) set_sigcode(x uint64) { c.info.si_code = int32(x) }
func (c *sigctxt) set_sigaddr(x uint64) {
	*(*uintptr)(add(unsafe.Pointer(c.info), 2*goarch.PtrSize)) = uintptr(x)
}

//go:nosplit
func minitSignalMaskCosmo() {
	mp := getg().m
	nmask := mp.sigmask
	for i := range sigtable {
		if !blockableSig(uint32(i)) {
			sigdelset(&nmask, i)
		}
	}
	sigprocmask(_SIG_SETMASK, &nmask, nil)
}
