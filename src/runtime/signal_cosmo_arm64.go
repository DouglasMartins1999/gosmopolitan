// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo && arm64

package runtime

import "unsafe"

type sigctxt struct {
	info *siginfo
	ctxt unsafe.Pointer
}

type darwinSigctxtRegsArm64 struct {
	x     [29]uint64
	fp    uint64
	lr    uint64
	sp    uint64
	pc    uint64
	cpsr  uint32
	__pad uint32
}

// darwinSigctxtMcontextArm64 mirrors __darwin_mcontext64 as laid out by the
// Darwin host: __es is __darwin_arm_exception_state64 (far uint64 + esr
// uint32 + exception uint32 = 16 bytes), so __ss starts at offset 16.  Using
// [4]uint64 here shifted every register by 16 bytes, which made sigpc() read
// pc out of the NEON state (always 0) and the kernel never inject the
// asyncPreempt call.
type darwinSigctxtMcontextArm64 struct {
	es [16]byte
	ss darwinSigctxtRegsArm64
	ns [66]uint64
}

type darwinSigctxtUcontextArm64 struct {
	uc_onstack  int32
	uc_sigmask  uint32
	uc_stack    stackt
	uc_link     uintptr
	uc_mcsize   uint64
	uc_mcontext *darwinSigctxtMcontextArm64
}

//go:nosplit
//go:nowritebarrierrec
func (c *sigctxt) regs() *sigcontext {
	return (*sigcontext)(unsafe.Pointer(&(*ucontext)(c.ctxt).uc_mcontext))
}

//go:nosplit
//go:nowritebarrierrec
func (c *sigctxt) darwinRegs() *darwinSigctxtRegsArm64 {
	return &(*darwinSigctxtUcontextArm64)(c.ctxt).uc_mcontext.ss
}

func (c *sigctxt) r0() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().x[0]
	}
	return c.regs().regs[0]
}
func (c *sigctxt) r1() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().x[1]
	}
	return c.regs().regs[1]
}
func (c *sigctxt) r2() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().x[2]
	}
	return c.regs().regs[2]
}
func (c *sigctxt) r3() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().x[3]
	}
	return c.regs().regs[3]
}
func (c *sigctxt) r4() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().x[4]
	}
	return c.regs().regs[4]
}
func (c *sigctxt) r5() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().x[5]
	}
	return c.regs().regs[5]
}
func (c *sigctxt) r6() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().x[6]
	}
	return c.regs().regs[6]
}
func (c *sigctxt) r7() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().x[7]
	}
	return c.regs().regs[7]
}
func (c *sigctxt) r8() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().x[8]
	}
	return c.regs().regs[8]
}
func (c *sigctxt) r9() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().x[9]
	}
	return c.regs().regs[9]
}
func (c *sigctxt) r10() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().x[10]
	}
	return c.regs().regs[10]
}
func (c *sigctxt) r11() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().x[11]
	}
	return c.regs().regs[11]
}
func (c *sigctxt) r12() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().x[12]
	}
	return c.regs().regs[12]
}
func (c *sigctxt) r13() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().x[13]
	}
	return c.regs().regs[13]
}
func (c *sigctxt) r14() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().x[14]
	}
	return c.regs().regs[14]
}
func (c *sigctxt) r15() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().x[15]
	}
	return c.regs().regs[15]
}
func (c *sigctxt) r16() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().x[16]
	}
	return c.regs().regs[16]
}
func (c *sigctxt) r17() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().x[17]
	}
	return c.regs().regs[17]
}
func (c *sigctxt) r18() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().x[18]
	}
	return c.regs().regs[18]
}
func (c *sigctxt) r19() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().x[19]
	}
	return c.regs().regs[19]
}
func (c *sigctxt) r20() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().x[20]
	}
	return c.regs().regs[20]
}
func (c *sigctxt) r21() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().x[21]
	}
	return c.regs().regs[21]
}
func (c *sigctxt) r22() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().x[22]
	}
	return c.regs().regs[22]
}
func (c *sigctxt) r23() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().x[23]
	}
	return c.regs().regs[23]
}
func (c *sigctxt) r24() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().x[24]
	}
	return c.regs().regs[24]
}
func (c *sigctxt) r25() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().x[25]
	}
	return c.regs().regs[25]
}
func (c *sigctxt) r26() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().x[26]
	}
	return c.regs().regs[26]
}
func (c *sigctxt) r27() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().x[27]
	}
	return c.regs().regs[27]
}
func (c *sigctxt) r28() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().x[28]
	}
	return c.regs().regs[28]
}
func (c *sigctxt) r29() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().fp
	}
	return c.regs().regs[29]
}
func (c *sigctxt) lr() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().lr
	}
	return c.regs().regs[30]
}
func (c *sigctxt) sp() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().sp
	}
	return c.regs().sp
}

//go:nosplit
//go:nowritebarrierrec
func (c *sigctxt) pc() uint64 {
	if cosmoIsDarwin() {
		return c.darwinRegs().pc
	}
	return c.regs().pc
}

func (c *sigctxt) fault() uintptr { return uintptr(c.regs().fault_address) }

func (c *sigctxt) sigcode() uint64 { return uint64(c.info.si_code) }
func (c *sigctxt) sigaddr() uint64 { return c.info.si_addr }

func (c *sigctxt) set_pc(x uint64) {
	if cosmoIsDarwin() {
		c.darwinRegs().pc = x
		return
	}
	c.regs().pc = x
}
func (c *sigctxt) set_sp(x uint64) {
	if cosmoIsDarwin() {
		c.darwinRegs().sp = x
		return
	}
	c.regs().sp = x
}
func (c *sigctxt) set_lr(x uint64) {
	if cosmoIsDarwin() {
		c.darwinRegs().lr = x
		return
	}
	c.regs().regs[30] = x
}
func (c *sigctxt) set_r28(x uint64) {
	if cosmoIsDarwin() {
		c.darwinRegs().x[28] = x
		return
	}
	c.regs().regs[28] = x
}

func (c *sigctxt) set_sigcode(x uint64) { c.info.si_code = int32(x) }
func (c *sigctxt) set_sigaddr(x uint64) {
	c.info.si_addr = x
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
