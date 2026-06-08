#ifndef _LIBC_MACROS_H_
#define _LIBC_MACROS_H_

#define SupportsMetal()   (SUPPORT_VECTOR & _HOSTMETAL)
#define SupportsSystemv() (SUPPORT_VECTOR & _HOSTLINUX)
#define SupportsXnu()     (SUPPORT_VECTOR & _HOSTXNU)
#define SupportsFreebsd() (SUPPORT_VECTOR & _HOSTFREEBSD)
#define SupportsOpenbsd() (SUPPORT_VECTOR & _HOSTOPENBSD)
#define SupportsNetbsd()  (SUPPORT_VECTOR & _HOSTNETBSD)
#define SupportsWindows() (SUPPORT_VECTOR & _HOSTWINDOWS)

// Stub for Cosmopolitan's .endfn/.endobj - just no-op for our use case.
.macro .endfn name:req bnd vis
.endm

.macro .endobj name:req bnd vis
.endm

#endif
