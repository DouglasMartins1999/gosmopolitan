#ifndef _LIBC_MACHO_H_
#define _LIBC_MACHO_H_

#define MAC_ARCH_MASK     0xff000000
#define MAC_ARCH_ABI64    0x01000000

#define MAC_CPU_X86       7
#define MAC_CPU_NEXGEN32E (MAC_CPU_X86 | MAC_ARCH_ABI64)
#define MAC_CPU_NEXGEN32E_ALL 3

#define MAC_EXECUTE       0x2

#define MAC_NOUNDEFS      0x1
#define MAC_SPLIT_SEGS    0x200

#define MAC_LC_SEGMENT_64 0x19
#define MAC_LC_UUID       0x1b
#define MAC_LC_UNIXTHREAD 0x5

#define MAC_THREAD_NEXGEN32E 4

#define PROT_READ  0x1
#define PROT_WRITE 0x2
#define PROT_EXEC  0x4

#endif
