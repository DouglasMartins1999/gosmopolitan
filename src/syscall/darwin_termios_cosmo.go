// Darwin termios struct conversion for cosmo host.
//
// The cosmo Termios struct uses Linux layout (uint32 flags, Cc[19], Line field),
// but the Darwin kernel expects Darwin layout (uint64 flags, Cc[20], no Line field).
// This file provides conversion between the two layouts.

package syscall

import "unsafe"

// Darwin termios memory layout (76 bytes):
// offset 0:  Iflag  uint64 (8)
// offset 8:  Oflag  uint64 (8)
// offset 16: Cflag  uint64 (8)
// offset 24: Lflag  uint64 (8)
// offset 32: Cc     [20]uint8 (20)
// offset 52: _      [4]byte padding (4)
// offset 56: Ispeed uint64 (8)
// offset 64: Ospeed uint64 (8)

const darwinTermiosSize = 76

// lflagLinuxToDarwin converts a Linux Lflag to a Darwin Lflag.
func lflagLinuxToDarwin(lf uint32) uint64 {
	var out uint64
	if lf&0x0001 != 0 { out |= 0x0080 } // ISIG
	if lf&0x0002 != 0 { out |= 0x0100 } // ICANON
	if lf&0x0008 != 0 { out |= 0x0008 } // ECHO
	if lf&0x0010 != 0 { out |= 0x0002 } // ECHOE
	if lf&0x0020 != 0 { out |= 0x0004 } // ECHOK
	if lf&0x0040 != 0 { out |= 0x0010 } // ECHONL
	if lf&0x0080 != 0 { out |= 0x80000000 } // NOFLSH
	if lf&0x0100 != 0 { out |= 0x400000 } // TOSTOP
	if lf&0x0400 != 0 { out |= 0x0400 } // IEXTEN
	if lf&0x0800 != 0 { out |= 0x0001 } // ECHOKE
	if lf&0x1000 != 0 { out |= 0x800000 } // FLUSHO
	if lf&0x4000 != 0 { out |= 0x20000000 } // PENDIN
	return out
}

// darwinLflagToLinux converts a Darwin Lflag to a Linux Lflag.
func darwinLflagToLinux(lf uint64) uint32 {
	var out uint32
	if lf&0x0080 != 0 { out |= 0x0001 } // ISIG
	if lf&0x0100 != 0 { out |= 0x0002 } // ICANON
	if lf&0x0008 != 0 { out |= 0x0008 } // ECHO
	if lf&0x0002 != 0 { out |= 0x0010 } // ECHOE
	if lf&0x0004 != 0 { out |= 0x0020 } // ECHOK
	if lf&0x0010 != 0 { out |= 0x0040 } // ECHONL
	if lf&0x80000000 != 0 { out |= 0x0080 } // NOFLSH
	if lf&0x400000 != 0 { out |= 0x0100 } // TOSTOP
	if lf&0x0400 != 0 { out |= 0x0400 } // IEXTEN
	if lf&0x0001 != 0 { out |= 0x0800 } // ECHOKE
	if lf&0x800000 != 0 { out |= 0x1000 } // FLUSHO
	if lf&0x20000000 != 0 { out |= 0x4000 } // PENDIN
	return out
}

//go:nosplit
func darwinToLinuxTermios(dt uintptr, lt *Termios) {
	lt.Iflag = uint32(*(*uint64)(unsafe.Pointer(dt + 0)))
	lt.Oflag = uint32(*(*uint64)(unsafe.Pointer(dt + 8)))
	lt.Cflag = uint32(*(*uint64)(unsafe.Pointer(dt + 16)))
	lt.Lflag = darwinLflagToLinux(*(*uint64)(unsafe.Pointer(dt + 24)))
	lt.Ispeed = uint32(*(*uint64)(unsafe.Pointer(dt + 56)))
	lt.Ospeed = uint32(*(*uint64)(unsafe.Pointer(dt + 64)))
	lt.Line = 0
	// Cc conversion: Darwin offset 32, Linux offset 17 (after Line)
	dcc := (*[20]uint8)(unsafe.Pointer(dt + 32))
	lcc := &lt.Cc
	lcc[4] = dcc[0]   // VEOF
	lcc[2] = dcc[3]   // VERASE
	lcc[3] = dcc[5]   // VKILL
	lcc[0] = dcc[8]   // VINTR
	lcc[1] = dcc[9]   // VQUIT
	lcc[10] = dcc[10] // VSUSP
	lcc[8] = dcc[12]  // VSTART
	lcc[9] = dcc[13]  // VSTOP
	lcc[6] = dcc[16]  // VMIN
	lcc[5] = dcc[17]  // VTIME
}

//go:nosplit
func linuxToDarwinTermios(lt *Termios, dt uintptr) {
	*(*uint64)(unsafe.Pointer(dt + 0)) = uint64(lt.Iflag)
	*(*uint64)(unsafe.Pointer(dt + 8)) = uint64(lt.Oflag)
	*(*uint64)(unsafe.Pointer(dt + 16)) = uint64(lt.Cflag)
	*(*uint64)(unsafe.Pointer(dt + 24)) = lflagLinuxToDarwin(lt.Lflag)
	*(*uint64)(unsafe.Pointer(dt + 56)) = uint64(lt.Ispeed)
	*(*uint64)(unsafe.Pointer(dt + 64)) = uint64(lt.Ospeed)
	// Cc conversion
	dcc := (*[20]uint8)(unsafe.Pointer(dt + 32))
	lcc := &lt.Cc
	dcc[8] = lcc[0]   // VINTR
	dcc[9] = lcc[1]   // VQUIT
	dcc[3] = lcc[2]   // VERASE
	dcc[5] = lcc[3]   // VKILL
	dcc[0] = lcc[4]   // VEOF
	dcc[17] = lcc[5]  // VTIME
	dcc[16] = lcc[6]  // VMIN
	dcc[12] = lcc[8]  // VSTART
	dcc[13] = lcc[9]  // VSTOP
	dcc[10] = lcc[10] // VSUSP
}
