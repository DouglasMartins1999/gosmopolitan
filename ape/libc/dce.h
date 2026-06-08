#ifndef _LIBC_DCE_H_
#define _LIBC_DCE_H_

#define _HOSTLINUX   1
#define _HOSTMETAL   2
#define _HOSTWINDOWS 4
#define _HOSTXNU     8
#define _HOSTOPENBSD 16
#define _HOSTFREEBSD 32
#define _HOSTNETBSD  64

#ifndef SUPPORT_VECTOR
#define SUPPORT_VECTOR 255
#endif

#endif
