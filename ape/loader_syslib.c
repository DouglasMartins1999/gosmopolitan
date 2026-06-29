/* Unified APE loader core for phase4. */
#include "ape/loader_syslib.h"
#include "libc/dce.h"
#include "ape/ape.h"
#include <assert.h>
#include <errno.h>
#include <fcntl.h>
#include <limits.h>
#if defined(__APPLE__)
#include <libkern/OSCacheControl.h>
#endif
#include <pthread.h>
#include <semaphore.h>
#include <signal.h>
#include <spawn.h>
#include <string.h>
#include <sys/mman.h>
#include <sys/random.h>
#include <sys/resource.h>
#include <sys/select.h>
#include <sys/uio.h>
#include <time.h>
#include <unistd.h>

#ifdef __cplusplus
#define EXTERN_C extern "C"
#else
#define EXTERN_C
#endif

#define ASM_STR1(x) #x
#define ASM_STR(x) ASM_STR1(x)
#define ASM_CSYM(name) ASM_STR(__USER_LABEL_PREFIX__) #name

static int BuildTargetsAarch64(void) {
#if defined(__aarch64__)
  return 1;
#else
  return 0;
#endif
}

/* Contracts and ABI shims: shared loader/syslib types plus entry trampolines. */
void InitSyslibFromFields(struct Syslib *syslib, const struct SyslibInit *init) {
  *syslib = (struct Syslib){
      .magic = SYSLIB_MAGIC,
      .version = SYSLIB_VERSION,
      .fork = init->fork,
      .pipe = init->pipe,
      .clock_gettime = init->clock_gettime,
      .nanosleep = init->nanosleep,
      .mmap = init->mmap,
      .jitSupported = init->jitSupported,
      .jitProtect = init->jitProtect,
      .icacheInv = init->icacheInv,
      .pthread_create = init->pthread_create,
      .pthread_exit = init->pthread_exit,
      .pthread_kill = init->pthread_kill,
      .pthread_sigmask = init->pthread_sigmask,
      .pthread_setname = init->pthread_setname,
      .dispatch_sem_create = init->dispatch_sem_create,
      .dispatch_sem_signal = init->dispatch_sem_signal,
      .dispatch_sem_wait = init->dispatch_sem_wait,
      .dispatch_walltime = init->dispatch_walltime,
      .pthread_self = init->pthread_self,
      .dispatch_release = init->dispatch_release,
      .raise = init->raise,
      .pthread_join = init->pthread_join,
      .pthread_yield = init->pthread_yield,
      .pthread_stack_min = init->pthread_stack_min,
      .sizeof_pthread_attr = init->sizeof_pthread_attr,
      .pthread_attr_init = init->pthread_attr_init,
      .pthread_attr_destroy = init->pthread_attr_destroy,
      .pthread_attr_setstacksize = init->pthread_attr_setstacksize,
      .pthread_attr_setguardsize = init->pthread_attr_setguardsize,
      .exit = init->exit,
      .close = init->close,
      .munmap = init->munmap,
      .openat = init->openat,
      .write = init->write,
      .read = init->read,
      .sigaction = init->sigaction,
      .pselect = init->pselect,
      .mprotect = init->mprotect,
      .sigaltstack = init->sigaltstack,
      .getentropy = init->getentropy,
      .sem_open = init->sem_open,
      .sem_unlink = init->sem_unlink,
      .sem_close = init->sem_close,
      .sem_post = init->sem_post,
      .sem_wait = init->sem_wait,
      .sem_trywait = init->sem_trywait,
      .getrlimit = init->getrlimit,
      .setrlimit = init->setrlimit,
      .dlopen = init->dlopen,
      .dlsym = init->dlsym,
      .dlclose = init->dlclose,
      .dlerror = init->dlerror,
      .pthread_cpu_number_np = init->pthread_cpu_number_np,
      .sysctl = init->sysctl,
      .sysctlbyname = init->sysctlbyname,
      .sysctlnametomib = init->sysctlnametomib,
      .posix_spawn = init->posix_spawn,
      .posix_spawn_file_actions_init = init->posix_spawn_file_actions_init,
      .posix_spawn_file_actions_destroy = init->posix_spawn_file_actions_destroy,
      .posix_spawn_file_actions_addclose = init->posix_spawn_file_actions_addclose,
      .posix_spawn_file_actions_adddup2 = init->posix_spawn_file_actions_adddup2,
      .posix_spawn_file_actions_addchdir_np = init->posix_spawn_file_actions_addchdir_np,
      .sizeof_posix_spawn_file_actions = init->sizeof_posix_spawn_file_actions,
      .gosmo_posix_spawn = init->gosmo_posix_spawn,
      .pthread_key_create = init->pthread_key_create,
      .pthread_setspecific = init->pthread_setspecific,
      .pthread_mutex_init = init->pthread_mutex_init,
      .pthread_mutex_lock = init->pthread_mutex_lock,
      .pthread_mutex_unlock = init->pthread_mutex_unlock,
      .pthread_mutex_destroy = init->pthread_mutex_destroy,
      .pthread_cond_init = init->pthread_cond_init,
      .pthread_cond_wait = init->pthread_cond_wait,
      .pthread_cond_timedwait_relative_np = init->pthread_cond_timedwait_relative_np,
      .pthread_cond_signal = init->pthread_cond_signal,
      .pthread_cond_destroy = init->pthread_cond_destroy,
  };
}

static struct Syslib g_syslib;

static int LoaderIsSetugid(void) {
#if defined(__APPLE__)
  return issetugid();
#else
  return 0;
#endif
}

#if defined(__aarch64__)
__asm__(
".text\n"
".globl _start\n"
"_start:\n"
"  mov x0,#0\n"
"  mov x1,sp\n"
"  mov x2,#0\n"
"  and sp,x1,#-16\n"
"  mov x29,#0\n"
"  b " ASM_CSYM(ApeLoader) "\n"
".globl " ASM_CSYM(Launch) "\n"
ASM_CSYM(Launch) ":\n"
"  mov x16,x1\n"
"  mov sp,x4\n"
"  mov x1,#0\n"
"  mov x4,#0\n"
"  mov x5,#0\n"
"  mov x6,#0\n"
"  mov x7,#0\n"
"  mov x8,#0\n"
"  mov x9,#0\n"
"  mov x10,#0\n"
"  mov x11,#0\n"
"  mov x12,#0\n"
"  mov x13,#0\n"
"  mov x14,#0\n"
"  mov x15,#0\n"
"  mov x17,#0\n"
"  mov x19,#0\n"
"  mov x20,#0\n"
"  mov x21,#0\n"
"  mov x22,#0\n"
"  mov x23,#0\n"
"  mov x24,#0\n"
"  mov x25,#0\n"
"  mov x26,#0\n"
"  mov x27,#0\n"
"  mov x28,#0\n"
"  mov x29,#0\n"
"  mov x30,#0\n"
"  br x16\n"
".globl " ASM_CSYM(SystemCall) "\n"
ASM_CSYM(SystemCall) ":\n"
"  mov x8,x7\n"
"  mov x9,#0\n"
"  adds x9,x9,#0\n"
"  svc #0\n"
"  bcs 1f\n"
"  ret\n"
"1:\n"
"  neg x0,x0\n"
"  ret\n"
);
#elif defined(__x86_64__)
__asm__(
".text\n"
".globl _start\n"
"_start:\n"
"  xor %edi,%edi\n"
"  mov %rsp,%rsi\n"
"  xor %edx,%edx\n"
"  andq $-16,%rsp\n"
"  call " ASM_CSYM(ApeLoader) "\n"
".globl " ASM_CSYM(___chkstk_darwin) "\n"
ASM_CSYM(___chkstk_darwin) ":\n"
"  ret\n"
".globl " ASM_CSYM(XnuEntrypoint) "\n"
".globl " ASM_CSYM(ElfEntrypoint) "\n"
ASM_CSYM(XnuEntrypoint) ":\n"
"  mov $8,%dl\n"
"  leaq -8(%rsi), %rsi\n"
"  movq %rdi, (%rsi)\n"
ASM_CSYM(ElfEntrypoint) ":\n"
"  cmp $8,%dl\n"
"  je 1f\n"
"  mov %rsp,%rsi\n"
"1:\n"
"  andq $-16,%rsp\n"
"  call " ASM_CSYM(ApeLoader) "\n"
".globl " ASM_CSYM(Launch) "\n"
ASM_CSYM(Launch) ":\n"
"  mov %r8,%rsp\n"
"  mov %r9,%r15\n"
"  xor %r8d,%r8d\n"
"  xor %r9d,%r9d\n"
"  xor %r10d,%r10d\n"
"  xor %r11d,%r11d\n"
"  xor %r12d,%r12d\n"
"  xor %r13d,%r13d\n"
"  xor %r14d,%r14d\n"
"  push %rsi\n"
"  xor %esi,%esi\n"
"  xor %ebp,%ebp\n"
"  xor %ebx,%ebx\n"
"  xor %eax,%eax\n"
"  ret\n"
".globl " ASM_CSYM(SystemCall) "\n"
ASM_CSYM(SystemCall) ":\n"
"  mov %rcx,%r10\n"
"  mov 16(%rsp),%eax\n"
"  clc\n"
"  syscall\n"
"  jnc 1f\n"
"  neg %rax\n"
"1:\n"
"  ret\n"
);
#endif

#ifndef MIN
#define MIN(X, Y) ((Y) > (X) ? (X) : (Y))
#endif
#ifndef MAX
#define MAX(X, Y) ((Y) < (X) ? (X) : (Y))
#endif

#define ELFCLASS32                  1
#define ELFDATA2LSB                 1
#define EM_AARCH64                  183
#define ET_EXEC                     2
#define ET_DYN                      3
#define PT_LOAD                     1
#define PT_DYNAMIC                  2
#define PT_INTERP                   3
#define DT_NULL                     0
#define DT_RELA                     7
#define DT_RELASZ                   8
#define DT_RELAENT                  9
#define EI_CLASS                    4
#define EI_DATA                     5
#define PF_X                        1
#define PF_W                        2
#define PF_R                        4
#define AT_PHDR                     3
#define AT_PHENT                    4
#define AT_PHNUM                    5
#define AT_PAGESZ                   6
#define AT_ENTRY                    9
#define AT_UID                      11
#define AT_EUID                     12
#define AT_GID                      13
#define AT_EGID                     14
#define AT_HWCAP                    16
#define AT_HWCAP2                   16
#define AT_SECURE                   23
#define AT_RANDOM                   25
#define AT_EXECFN                   31
#define AT_FLAGS                    8
#define AT_FLAGS_PRESERVE_ARGV0_BIT 0
#define AT_FLAGS_PRESERVE_ARGV0     (1 << AT_FLAGS_PRESERVE_ARGV0_BIT)
#define DARWIN_ARM64_PAGESZ         16384
#define DARWIN_ARM64_AUXV_WORDS     31
#define EF_APE_MODERN      0x101ca75
#define EF_APE_MODERN_MASK 0x1ffffff

#define READ32(S)                                                      \
  ((unsigned)(255 & (S)[3]) << 030 | (unsigned)(255 & (S)[2]) << 020 | \
   (unsigned)(255 & (S)[1]) << 010 | (unsigned)(255 & (S)[0]) << 000)

#define READ64(S)                         \
  ((unsigned long)(255 & (S)[7]) << 070 | \
   (unsigned long)(255 & (S)[6]) << 060 | \
   (unsigned long)(255 & (S)[5]) << 050 | \
   (unsigned long)(255 & (S)[4]) << 040 | \
   (unsigned long)(255 & (S)[3]) << 030 | \
   (unsigned long)(255 & (S)[2]) << 020 | \
   (unsigned long)(255 & (S)[1]) << 010 | \
   (unsigned long)(255 & (S)[0]) << 000)

struct ElfEhdr {
  unsigned char e_ident[16];
  unsigned short e_type;
  unsigned short e_machine;
  unsigned e_version;
  unsigned long e_entry;
  unsigned long e_phoff;
  unsigned long e_shoff;
  unsigned e_flags;
  unsigned short e_ehsize;
  unsigned short e_phentsize;
  unsigned short e_phnum;
  unsigned short e_shentsize;
  unsigned short e_shnum;
  unsigned short e_shstrndx;
};

struct ElfPhdr {
  unsigned p_type;
  unsigned p_flags;
  unsigned long p_offset;
  unsigned long p_vaddr;
  unsigned long p_paddr;
  unsigned long p_filesz;
  unsigned long p_memsz;
  unsigned long p_align;
};

struct Elf64_Dyn {
  long d_tag;
  unsigned long d_val;
};

struct Elf64_Rela {
  unsigned long r_offset;
  unsigned long r_info;
  long r_addend;
};

union ElfEhdrBuf {
  struct ElfEhdr ehdr;
  char buf[8192];
};

union ElfPhdrBuf {
  struct ElfPhdr phdr;
  char buf[1024];
};

#ifndef PATH_MAX
#define PATH_MAX 1024
#endif

struct ElfSegmentPlan {
  int found_entry;
  unsigned long virtmin;
  unsigned long virtmax;
};

struct LoaderInputImage {
  int fd;
  int rc;
  char *exe;
  char *pe;
};

struct LoaderEntry {
  int argc;
  int os;
  int literally;
  int assimilated;
  unsigned long pagesz;
  long *sp;
  long *auxv;
  long *endp;
  long *copy_endp;
  char *prog;
  char *execfn;
  char **argv;
  char **envp;
};

struct LoaderEntryPolicy {
  int indirect;
  int rewrite_auxv;
  int assimilated_sets_prog0;
  int reject_host_options;
};

struct LoaderPathPolicy {
  int os;
  int literally;
  int indirect;
  const char *name;
  const char *syspath;
  unsigned long namelen;
  char path[PATH_MAX];
};

struct LoaderWorkspace {
  union ElfPhdrBuf phdr;
  struct LoaderPathPolicy ps;
  char path[PATH_MAX];
  char rando[16];
};

#define LINUX   1
#define XNU     8
#define OPENBSD 16
#define FREEBSD 32
#define NETBSD  64

#define EM_NEXGEN32E                62
#define AT_EXECFN_LINUX             31
#define AT_EXECFN_NETBSD            2014
#define R_X86_64_RELATIVE           8
#define R_AARCH64_RELATIVE          1027
#define APE_PAYLOAD_OFFSET          131072
#define MACHO_MAGIC_64              0xFEEDFACF

#define SupportsLinux()   (SUPPORT_VECTOR & LINUX)
#define SupportsXnu()     (SUPPORT_VECTOR & XNU)
#define SupportsFreebsd() (SUPPORT_VECTOR & FREEBSD)
#define SupportsOpenbsd() (SUPPORT_VECTOR & OPENBSD)
#define SupportsNetbsd()  (SUPPORT_VECTOR & NETBSD)

#define IsLinux()   (SupportsLinux() && os == LINUX)
#define IsXnu()     (SupportsXnu() && os == XNU)
#define IsFreebsd() (SupportsFreebsd() && os == FREEBSD)
#define IsOpenbsd() (SupportsOpenbsd() && os == OPENBSD)
#define IsNetbsd()  (SupportsNetbsd() && os == NETBSD)

struct ElfPipelineOps;

struct LoaderOps {
  int os;
  void (*show_usage)(int os, int fd, int rc);
  struct LoaderInputImage (*open_payload)(struct LoaderPathPolicy *ps,
                                      union ElfEhdrBuf *ebuf, char *prog,
                                      char **envp, int os);
  char (*is_assimilated)(int os, char *name, char **envp);
  int (*prepare_loader)(struct LoaderWorkspace *loader, union ElfEhdrBuf *ebuf,
                        struct LoaderInputImage *img, struct LoaderEntry *ctx);
  void (*fail)(int os, char *exe, long rc, const char *reason);
  const struct ElfPipelineOps *elf;
  const char *usage;
};

struct ElfSegmentMap {
  void *addr;
  unsigned long size;
  unsigned long wipe;
  unsigned long bss_start;
  unsigned long bss_end;
  int prot;
  int prot1;
  int prot2;
  int flags;
};

struct MappingOps {
  int os;
  long (*pread)(const struct MappingOps *ops, int fd, void *data,
                unsigned long size, long off);
  long (*map)(const struct MappingOps *ops, void *addr, unsigned long size,
              int prot, int flags, int fd, long off);
  long (*protect)(const struct MappingOps *ops, void *addr, unsigned long size,
                  int prot);
  long (*close)(const struct MappingOps *ops, int fd);
  void (*fail)(const struct MappingOps *ops, const char *exe, long rc,
               const char *reason);
};

struct ElfView {
  struct ElfEhdr *ehdr;
  struct ElfPhdr *phdr;
};

struct ElfMapState {
  unsigned long dynbase;
  unsigned long virtmin;
  unsigned long virtmax;
};

struct ElfLoadPolicy {
  unsigned long default_pagesz;
  unsigned long reloc_type;
  unsigned long rela_ent;
  int forbid_wx;
  int force_dyn;
  int use_noreserve;
  int exec_copy_fallback;
  int validate_pagesz;
  const char *modulo_msg;
};

struct ElfPipelineOps {
  unsigned short expect_machine;
  void (*init_mapping)(struct LoaderEntry *ctx, struct MappingOps *ops);
  void (*init_load)(struct LoaderEntry *ctx, struct ElfLoadPolicy *cfg);
  void (*prepare_auxv)(struct LoaderWorkspace *loader, union ElfEhdrBuf *ebuf,
                       struct LoaderEntry *ctx);
  void (*handoff)(struct LoaderEntry *ctx, const struct ElfPipelineOps *elf,
                  struct LoaderInputImage *img, struct MappingOps *mapping,
                  struct ElfView *loaded,
                  struct ElfMapState *map)
      __attribute__((__noreturn__));
};

static const char *RunElfPipeline(struct LoaderWorkspace *loader,
                                  union ElfEhdrBuf *ebuf,
                                  struct LoaderInputImage *img,
                                  struct LoaderEntry *ctx,
                                  const struct ElfPipelineOps *elf);

typedef int (*PathAccessFn)(const char *path, int mode, int os);
typedef int (*PathOpenFn)(const char *path, int flags, int mode, int os);
typedef long (*PathReadFn)(int fd, void *data, unsigned long size, long off,
                           int os);
typedef void (*PathDieFn)(int os, char *thing, long rc,
                          const char *reason);

static long sys_read(int fd, void *data, size_t size);
static long sys_openat(int fd, const char *path, int flags, int mode);
EXTERN_C long SystemCall(long, long, long, long, long, long, long, int);
EXTERN_C void Launch(void *, long, void *, int, void *, void *)
    __attribute__((__noreturn__));

__attribute__((__noinline__)) static long CallSystem(long arg1, long arg2,
                                                     long arg3, long arg4,
                                                     long arg5, long arg6,
                                                     long arg7, int numba,
                                                     char os) {
  if (IsXnu())
    numba |= 0x2000000;
  return SystemCall(arg1, arg2, arg3, arg4, arg5, arg6, arg7, numba);
}

__attribute__((__noreturn__)) static void Exit(long rc, int os) {
  int numba;
  if (IsLinux()) {
    if (BuildTargetsAarch64()) {
      numba = 94;
    } else {
      numba = 60;
    }
  } else {
    numba = 1;
  }
  CallSystem(rc, 0, 0, 0, 0, 0, 0, numba, os);
  __builtin_unreachable();
}

static long Write(int fd, const void *data, unsigned long size, int os) {
  if (!os)
    return write(fd, data, size);
  {
    int numba;
    if (IsLinux()) {
      if (BuildTargetsAarch64()) {
        numba = 64;
      } else {
        numba = 1;
      }
    } else {
      numba = 4;
    }
    return CallSystem(fd, (long)data, size, 0, 0, 0, 0, numba, os);
  }
}

static int Access(const char *path, int mode, int os) {
  if (!os)
    return access(path, mode);
  if (IsLinux() && BuildTargetsAarch64()) {
    return SystemCall(-100, (long)path, mode, 0, 0, 0, 0, 48);
  }
  return CallSystem((long)path, mode, 0, 0, 0, 0, 0, IsLinux() ? 21 : 33, os);
}

static int Msyscall(long p, unsigned long n, int os) {
  if (IsOpenbsd()) {
    return SystemCall(p, n, 0, 0, 0, 0, 0, 37);
  }
  return 0;
}

static int Open(const char *path, int flags, int mode, int os) {
  if (!os)
    return open(path, flags, mode);
  if (IsLinux() && BuildTargetsAarch64()) {
    return SystemCall(-100, (long)path, flags, mode, 0, 0, 0, 56);
  }
  return CallSystem((long)path, flags, mode, 0, 0, 0, 0, IsLinux() ? 2 : 5,
                    os);
}

static int DarwinPathAccess(const char *path, int mode, int os) {
  (void)os;
  return access(path, mode);
}

static int DarwinPathOpen(const char *path, int flags, int mode, int os) {
  (void)os;
  return sys_openat(AT_FDCWD, path, flags, mode);
}

static long DarwinPathRead(int fd, void *data, unsigned long size, long off,
                           int os) {
  (void)os;
  return pread(fd, data, size, off);
}

static long LoaderMap(void *addr, unsigned long size, int prot, int flags, int fd,
                      long off, int os);
static int LoaderProtect(void *addr, unsigned long size, int prot, int os);
static long LoaderPread(int fd, void *data, unsigned long size, long off, int os);
static int LoaderClose(int fd, int os);

#define StrLen __builtin_strlen
#define StrCmp __builtin_strcmp

/* Generic utilities: string, integer, stack, and tiny ELF normalization helpers. */
static char *GetEnv(char **p, const char *s) {
  unsigned long i, j;
  if (p) {
    for (i = 0; p[i]; ++i) {
      for (j = 0;; ++j) {
        if (!s[j]) {
          if (p[i][j] == '=') {
            return p[i] + j + 1;
          }
          break;
        }
        if (s[j] != p[i][j]) {
          break;
        }
      }
    }
  }
  return 0;
}

static char *Utoa(char p[21], unsigned long x) {
  char t;
  unsigned long i, a, b;
  i = 0;
  do {
    p[i++] = x % 10 + '0';
    x = x / 10;
  } while (x > 0);
  p[i] = '\0';
  if (i) {
    for (a = 0, b = i - 1; a < b; ++a, --b) {
      t = p[a];
      p[a] = p[b];
      p[b] = t;
    }
  }
  return p + i;
}

static char *Itoa(char p[21], long x) {
  if (x < 0)
    *p++ = '-', x = -(unsigned long)x;
  return Utoa(p, x);
}

static void NormalizePhdrs(struct ElfPhdr *p, unsigned short *phnum,
                           unsigned long pagesz) {
  long i;
  for (i = 0; i < *phnum;) {
    if (p[i].p_type == PT_LOAD && !p[i].p_memsz) {
      if (i + 1 < *phnum) {
        __builtin_memmove(p + i, p + i + 1,
                          (*phnum - (i + 1)) * sizeof(struct ElfPhdr));
      }
      --*phnum;
    } else {
      ++i;
    }
  }
  for (i = 0; i + 1 < *phnum;) {
    if (p[i].p_type == PT_LOAD && p[i + 1].p_type == PT_LOAD &&
        ((p[i].p_flags & (PF_R | PF_W | PF_X)) ==
         (p[i + 1].p_flags & (PF_R | PF_W | PF_X))) &&
        ((p[i].p_offset + p[i].p_filesz + (pagesz - 1)) & -pagesz) -
                (p[i + 1].p_offset & -pagesz) <=
            pagesz &&
        ((p[i].p_vaddr + p[i].p_memsz + (pagesz - 1)) & -pagesz) -
                (p[i + 1].p_vaddr & -pagesz) <=
            pagesz) {
      p[i].p_memsz = (p[i + 1].p_vaddr + p[i + 1].p_memsz) - p[i].p_vaddr;
      p[i].p_filesz = (p[i + 1].p_offset + p[i + 1].p_filesz) - p[i].p_offset;
      if (i + 2 < *phnum) {
        __builtin_memmove(p + i + 1, p + i + 2,
                          (*phnum - (i + 2)) * sizeof(struct ElfPhdr));
      }
      --*phnum;
    } else {
      ++i;
    }
  }
}

static const char *AnalyzeElfLoadSegments(struct ElfSegmentPlan *plan,
                                       struct ElfEhdr *e,
                                       struct ElfPhdr *p,
                                       unsigned long pagesz,
                                       int forbid_wx,
                                       const char *modulo_msg) {
  unsigned long a, b, c, d, i, j;
  plan->found_entry = 0;
  plan->virtmin = (unsigned long)-1;
  plan->virtmax = 0;
  for (i = 0; i < e->e_phnum; ++i) {
    if (p[i].p_type != PT_LOAD)
      continue;
    if (p[i].p_filesz > p[i].p_memsz)
      return "ELF p_filesz exceeds p_memsz";
    if (forbid_wx && (p[i].p_flags & (PF_W | PF_X)) == (PF_W | PF_X))
      return "Apple Silicon doesn't allow RWX memory";
    if ((p[i].p_vaddr & (pagesz - 1)) != (p[i].p_offset & (pagesz - 1)))
      return modulo_msg;
    if (p[i].p_vaddr + p[i].p_memsz < p[i].p_vaddr ||
        p[i].p_vaddr + p[i].p_memsz + (pagesz - 1) < p[i].p_vaddr)
      return "ELF p_vaddr + p_memsz overflow";
    if (p[i].p_offset + p[i].p_filesz < p[i].p_offset ||
        p[i].p_offset + p[i].p_filesz + (pagesz - 1) < p[i].p_offset)
      return "ELF p_offset + p_filesz overflow";
    a = p[i].p_vaddr & -pagesz;
    b = (p[i].p_vaddr + p[i].p_memsz + (pagesz - 1)) & -pagesz;
    for (j = i + 1; j < e->e_phnum; ++j) {
      if (p[j].p_type != PT_LOAD)
        continue;
      c = p[j].p_vaddr & -pagesz;
      d = (p[j].p_vaddr + p[j].p_memsz + (pagesz - 1)) & -pagesz;
      if (MAX(a, c) < MIN(b, d))
        return "ELF segments overlap each others virtual memory";
    }
    if ((p[i].p_flags & PF_X) &&
        p[i].p_vaddr <= e->e_entry &&
        e->e_entry < p[i].p_vaddr + p[i].p_memsz) {
      plan->found_entry = 1;
    }
    if (p[i].p_vaddr < plan->virtmin)
      plan->virtmin = p[i].p_vaddr;
    if (p[i].p_vaddr + p[i].p_memsz > plan->virtmax)
      plan->virtmax = p[i].p_vaddr + p[i].p_memsz;
  }
  if (!plan->found_entry)
    return "ELF entrypoint not found in PT_LOAD with PF_X";
  return 0;
}

static void ApplyRelativeRelocs(unsigned long dynbase, unsigned long virtmin,
                                struct ElfEhdr *e, struct ElfPhdr *p,
                                unsigned long reloc_type,
                                unsigned long rela_ent_default) {
  unsigned long i, j, k;
  for (i = 0; i < e->e_phnum; ++i) {
    struct Elf64_Dyn *dyn;
    unsigned long rela_off = 0;
    unsigned long rela_size = 0;
    unsigned long rela_ent = rela_ent_default;
    if (p[i].p_type != PT_DYNAMIC)
      continue;
    dyn = (struct Elf64_Dyn *)(dynbase + (p[i].p_vaddr - virtmin));
    for (j = 0; dyn[j].d_tag != DT_NULL; ++j) {
      switch (dyn[j].d_tag) {
        case DT_RELA:
          rela_off = dyn[j].d_val;
          break;
        case DT_RELASZ:
          rela_size = dyn[j].d_val;
          break;
        case DT_RELAENT:
          rela_ent = dyn[j].d_val;
          break;
      }
    }
    if (rela_off && rela_size && rela_ent) {
      struct Elf64_Rela *rela;
      unsigned long count;
      rela = (struct Elf64_Rela *)(dynbase + (rela_off - virtmin));
      count = rela_size / rela_ent;
      for (k = 0; k < count; ++k) {
        if ((rela[k].r_info & 0xffffffff) == reloc_type) {
          unsigned long *slot;
          slot = (unsigned long *)(dynbase + (rela[k].r_offset - virtmin));
          *slot = dynbase + ((unsigned long)rela[k].r_addend - virtmin);
        }
      }
    }
    break;
  }
}

static void TouchPages(void *mem, unsigned long n, unsigned long pagesz) {
  char *p;
  p = (char *)mem;
  while (n > 0) {
    p[n - 1] = 0;
    if (n <= pagesz)
      break;
    n -= pagesz;
  }
}

static long *AlignAlloca16(void *mem) {
  return (long *)(((unsigned long)mem + 15) & -16ul);
}

static void CloneLoaderStack(struct LoaderEntry *ctx, long *sp2) {
  long *copy_endp;
  unsigned long reserve_n;
  unsigned long copy_n;
  copy_endp = ctx->copy_endp ? ctx->copy_endp : ctx->endp;
  reserve_n = (ctx->endp - ctx->sp + 1) * sizeof(long);
  copy_n = (copy_endp - ctx->sp) * sizeof(long);
  TouchPages(sp2, reserve_n, ctx->pagesz);
  __builtin_memmove(sp2, ctx->sp, copy_n);
  ctx->argv = (char **)(sp2 + 1);
  ctx->envp = (char **)(sp2 + 1 + ctx->argc + 1);
  ctx->auxv = sp2 + (ctx->auxv - ctx->sp);
  ctx->sp = sp2;
}

static void CompactLiteralArgWindow(struct LoaderEntry *ctx, long delta) {
  __builtin_memmove(ctx->sp + 1, ctx->sp + 1 + delta,
                    (ctx->auxv - (ctx->sp + 1 + delta)) * sizeof(long));
  ctx->argc = ctx->sp[0] - delta;
  ctx->sp[0] = ctx->argc;
  ctx->argv = (char **)(ctx->sp + 1);
  ctx->envp = (char **)(ctx->sp + 1 + ctx->argc + 1);
  ctx->auxv -= delta;
}

static unsigned long ComputeEntry(struct ElfEhdr *e, unsigned long dynbase,
                                  unsigned long virtmin, int force_dyn) {
  return (e->e_type == ET_DYN || force_dyn)
             ? dynbase + (e->e_entry - virtmin)
             : e->e_entry;
}

static int DecodeApeScriptElf(union ElfEhdrBuf *ebuf, char *pe,
                              unsigned short expect_machine) {
  int c;
  unsigned i;
  char *p;
  union ElfEhdrBuf candidate;
  if (READ64(ebuf->buf) != READ64("MZqFpD='") &&
      READ64(ebuf->buf) != READ64("jartsr='") &&
      READ64(ebuf->buf) != READ64("APEDBG='")) {
    return 0;
  }
  for (p = ebuf->buf; p < pe; ++p) {
    if (READ64(p) != READ64("printf '"))
      continue;
    for (i = 0, p += 8; p + 3 < pe && (c = *p++) != '\'';) {
      if (c == '\\' && '0' <= *p && *p <= '7') {
        c = *p++ - '0';
        if ('0' <= *p && *p <= '7') {
          c *= 8;
          c += *p++ - '0';
          if ('0' <= *p && *p <= '7') {
            c *= 8;
            c += *p++ - '0';
          }
        }
      }
      candidate.buf[i++] = c;
      if (i >= sizeof(candidate.buf))
        break;
    }
    if (i < sizeof(candidate.ehdr))
      continue;
    if (READ32(candidate.buf) != READ32("\177ELF"))
      continue;
    if (candidate.ehdr.e_machine != expect_machine)
      continue;
    __builtin_memcpy(ebuf->buf, candidate.buf, sizeof(candidate.buf));
    return 1;
  }
  return 0;
}

static void ShiftLoaderEntryWindow(struct LoaderEntry *ctx, long delta,
                                     int rewrite_auxv) {
  ctx->argc = ctx->sp[0] - delta;
  ctx->sp[delta] = ctx->argc;
  ctx->sp += delta;
  ctx->argv = (char **)(ctx->sp + 1);
  if (rewrite_auxv) {
    ctx->envp = (char **)(ctx->sp + 1 + ctx->argc + 1);
    ctx->auxv -= delta;
  }
}

static void ApplyApeEntryPolicyOrDie(struct LoaderEntry *ctx, struct LoaderPathPolicy *ps,
                                  int indirect, int rewrite_auxv,
                                  int assimilated_sets_prog0,
                                  int reject_host_options,
                                  const struct LoaderOps *ops) {
  int rc;
  if (indirect) {
    ps->literally = 1;
    ctx->literally = 1;
    ctx->argc = ctx->sp[0];
    ctx->argv = (char **)(ctx->sp + 1);
    return;
  }
  if (ctx->assimilated) {
    ps->literally = 1;
    ctx->literally = 1;
    if (assimilated_sets_prog0)
      ctx->prog = ctx->argv[0];
    return;
  }
  if (ctx->literally) {
    ps->literally = 1;
    ctx->prog = (char *)ctx->sp[2];
    if (rewrite_auxv) {
      CompactLiteralArgWindow(ctx, 2);
    } else {
      ShiftLoaderEntryWindow(ctx, 2, 0);
    }
    return;
  }
  if (ctx->argc >= 3 && !StrCmp(ctx->argv[1], "-")) {
    ps->literally = 1;
    ctx->literally = 1;
    ctx->prog = (char *)ctx->sp[3];
    if (rewrite_auxv) {
      CompactLiteralArgWindow(ctx, 3);
    } else {
      ShiftLoaderEntryWindow(ctx, 3, 0);
    }
    return;
  }
  if (ctx->argc < 2) {
    ops->show_usage(ops->os, 2, 1);
  }
  if (reject_host_options && ctx->argv[1][0] == '-') {
    rc = !((ctx->argv[1][1] == 'h' && !ctx->argv[1][2]) ||
           !StrCmp(ctx->argv[1] + 1, "-help"));
    ops->show_usage(ops->os, 1 + rc, rc);
  }
  ctx->prog = (char *)ctx->sp[2];
  if (rewrite_auxv) {
    CompactLiteralArgWindow(ctx, 1);
  } else {
    ShiftLoaderEntryWindow(ctx, 1, 0);
  }
}

__attribute__((__noreturn__)) static void OpenPayloadAndRunElfOrDie(
    struct LoaderEntry *ctx, struct LoaderWorkspace *loader, const struct LoaderOps *ops,
    union ElfEhdrBuf *ebuf) {
  int rc;
  struct LoaderInputImage img;
  img = ops->open_payload(&loader->ps, ebuf, ctx->prog, ctx->envp, ctx->os);
  if (ops->prepare_loader) {
    rc = ops->prepare_loader(loader, ebuf, &img, ctx);
    if (rc < 0)
      ops->fail(ops->os, img.exe, rc, "prepare loader");
  }
  ops->fail(ops->os, img.exe, 0, RunElfPipeline(loader, ebuf, &img, ctx, ops->elf));
  __builtin_unreachable();
}

__attribute__((__noreturn__)) static void RunLoaderEntry(
    struct LoaderEntry *ctx, struct LoaderWorkspace *loader, union ElfEhdrBuf *ebuf,
    const struct LoaderOps *ops, const struct LoaderEntryPolicy *cfg) {
  unsigned long stack_n;
  long *sp2;
  ApplyApeEntryPolicyOrDie(ctx, &loader->ps, cfg->indirect, cfg->rewrite_auxv,
                        cfg->assimilated_sets_prog0, cfg->reject_host_options,
                        ops);
  stack_n = (ctx->endp - ctx->sp + 1) * sizeof(long);
  sp2 = AlignAlloca16(__builtin_alloca(stack_n + 15));
  CloneLoaderStack(ctx, sp2);
  TouchPages(ebuf, sizeof(*ebuf), ctx->pagesz);
  OpenPayloadAndRunElfOrDie(ctx, loader, ops, ebuf);
}

/* APE input policy: argument interpretation, PATH resolution, and payload open. */
static char SearchCommandPath(struct LoaderPathPolicy *ps, int os,
                             PathAccessFn accessfn) {
  const char *p;
  unsigned long i;
  for (p = ps->syspath;;) {
    for (i = 0; p[i] && p[i] != ':'; ++i) {
      if (i < sizeof(ps->path))
        ps->path[i] = p[i];
    }
    if (i + 1 + ps->namelen + 1 <= sizeof(ps->path)) {
      if (i && ps->path[i - 1] != '/')
        ps->path[i++] = '/';
      __builtin_memmove(ps->path + i, ps->name, ps->namelen);
      ps->path[i + ps->namelen] = 0;
    } else {
      ps->path[0] = 0;
    }
    if (ps->path[0] && !accessfn(ps->path, X_OK, os)) {
      return 1;
    } else if (p[i] == ':') {
      p += i + 1;
    } else {
      return 0;
    }
  }
}

static char *ResolveCommandPath(struct LoaderPathPolicy *ps, int os, const char *name,
                            int indirect, const char *syspath,
                            PathAccessFn accessfn) {
  ps->syspath = syspath ? syspath : "/bin:/usr/local/bin:/usr/bin";
  ps->name = name;
  if (!(ps->namelen = indirect ? indirect : StrLen(ps->name)))
    return 0;
  if (ps->namelen + 1 > sizeof(ps->path))
    return 0;
  ps->path[0] = 0;
  if (ps->literally || __builtin_memchr(ps->name, '/', ps->namelen)) {
    __builtin_memmove(ps->path, ps->name, ps->namelen);
    ps->path[ps->namelen] = 0;
    return ps->path;
  }
  if (SearchCommandPath(ps, os, accessfn))
    return ps->path;
  return 0;
}

static struct LoaderInputImage OpenPayloadFromPolicy(struct LoaderPathPolicy *ps,
                                             union ElfEhdrBuf *ebuf,
                                             char *prog, char **envp, int os,
                                             int indirect,
                                             const char *not_found_reason,
                                             PathAccessFn accessfn,
                                             PathOpenFn openfn,
                                             PathReadFn readfn,
                                             PathDieFn diefn) {
  struct LoaderInputImage img;
  img.exe = ResolveCommandPath(ps, os, prog, indirect, GetEnv(envp, "PATH"),
                           accessfn);
  if (!img.exe)
    diefn(os, prog, 0, not_found_reason);
  img.fd = openfn(img.exe, O_RDONLY, 0, os);
  if (img.fd < 0)
    diefn(os, img.exe, img.fd, "open");
  img.rc = readfn(img.fd, ebuf->buf, sizeof(ebuf->buf), 0, os);
  if (img.rc < 0)
    diefn(os, img.exe, img.rc, "read");
  if ((unsigned long)img.rc < sizeof(ebuf->ehdr))
    diefn(os, img.exe, 0, "too small");
  img.pe = ebuf->buf + img.rc;
  return img;
}

static int BuildElfSegmentMap(struct ElfSegmentMap *m, struct ElfPhdr *ph,
                         unsigned long dynbase, unsigned long virtmin,
                         unsigned long pagesz, int fixed_private,
                         int anon_flag) {
  unsigned long a, b, c;
  m->prot = 0;
  if (ph->p_flags & PF_R)
    m->prot |= PROT_READ;
  if (ph->p_flags & PF_W)
    m->prot |= PROT_WRITE;
  if (ph->p_flags & PF_X)
    m->prot |= PROT_EXEC;
  m->prot1 = m->prot;
  m->prot2 = m->prot;
  m->flags = fixed_private;
  m->addr = (void *)(dynbase + ((ph->p_vaddr - virtmin) & -pagesz));
  if (!ph->p_filesz) {
    m->size = (ph->p_vaddr & (pagesz - 1)) + ph->p_memsz;
    m->flags |= anon_flag;
    m->wipe = 0;
    m->bss_start = 0;
    m->bss_end = 0;
    return 0;
  }
  a = ph->p_vaddr + ph->p_filesz;
  b = (a + (pagesz - 1)) & -pagesz;
  c = ph->p_vaddr + ph->p_memsz;
  m->size = (ph->p_vaddr & (pagesz - 1)) + ph->p_filesz;
  m->wipe = MIN(b - a, c - a);
  if (m->wipe && (~m->prot1 & PROT_WRITE))
    m->prot1 = PROT_READ | PROT_WRITE;
  m->bss_start = b;
  m->bss_end = c;
  return 1;
}

static void ValidatePageSizeOrDie(const struct MappingOps *ops,
                                  const char *exe,
                                  unsigned long pagesz) {
  if (pagesz && !(pagesz & (pagesz - 1)))
    return;
  ops->fail(ops, exe, 0, "AT_PAGESZ isn't two power");
}

static unsigned long ReserveDynbase(const struct MappingOps *ops,
                                    const char *exe,
                                    struct ElfEhdr *e,
                                    unsigned long virtmin,
                                    unsigned long virtmax,
                                    unsigned long pagesz,
                                    int force_dyn,
                                    int use_noreserve) {
  long rc;
  int flags;
  unsigned long dynbase;
  if (!(e->e_type == ET_DYN || force_dyn))
    return 0;
  flags = MAP_PRIVATE | MAP_ANONYMOUS;
  if (use_noreserve)
    flags |= MAP_NORESERVE;
  rc = ops->map(ops, 0, virtmax - virtmin, PROT_NONE, flags, -1, 0);
  if (rc < 0)
    ops->fail(ops, exe, rc, "pie mmap");
  dynbase = rc;
  if (dynbase & (pagesz - 1))
    ops->fail(ops, exe, 0, "OS mmap incongruent w/ AT_PAGESZ");
  if (dynbase + virtmin < dynbase)
    ops->fail(ops, exe, 0, "ELF dynamic base overflow");
  return dynbase;
}

static void MapLoadSegments(const struct MappingOps *ops,
                            const char *exe,
                            int fd,
                            struct ElfEhdr *e,
                            struct ElfPhdr *p,
                            unsigned long dynbase,
                            unsigned long virtmin,
                            unsigned long pagesz,
                            int exec_copy_fallback) {
  long rc;
  unsigned long i;
  struct ElfSegmentMap m;
  for (i = 0; i < e->e_phnum; ++i) {
    if (p[i].p_type != PT_LOAD)
      continue;
    if (BuildElfSegmentMap(&m, &p[i], dynbase, virtmin, pagesz,
                      MAP_FIXED | MAP_PRIVATE, MAP_ANONYMOUS)) {
      if (exec_copy_fallback && (m.prot1 & PROT_EXEC)) {
        rc = ops->map(ops, m.addr, m.size, (m.prot1 = PROT_READ | PROT_WRITE),
                      MAP_PRIVATE | MAP_FIXED | MAP_ANONYMOUS, -1, 0);
        if (rc < 0)
          ops->fail(ops, exe, rc, "prog mmap anon");
        rc = ops->pread(ops, fd, m.addr, p[i].p_filesz, p[i].p_offset & -pagesz);
        if ((unsigned long)rc != p[i].p_filesz)
          ops->fail(ops, exe, -1, "prog pread");
      } else {
        rc = ops->map(ops, m.addr, m.size, m.prot1, m.flags, fd,
                      p[i].p_offset & -pagesz);
        if (rc < 0)
          ops->fail(ops, exe, rc, "prog mmap");
      }
      if (m.wipe) {
        __builtin_memset(
            (void *)(dynbase + (p[i].p_vaddr + p[i].p_filesz - virtmin)), 0,
            m.wipe);
      }
      if (m.prot2 != m.prot1) {
        rc = ops->protect(ops, m.addr, m.size, m.prot2);
        if (rc < 0)
          ops->fail(ops, exe, rc, "prog mprotect");
      }
      if (m.bss_end > m.bss_start) {
        rc = ops->map(ops, (void *)(dynbase + (m.bss_start - virtmin)),
                      m.bss_end - m.bss_start, m.prot,
                      m.flags | MAP_ANONYMOUS, -1, 0);
        if (rc < 0)
          ops->fail(ops, exe, rc, "extra bss mmap");
      }
    } else {
      rc = ops->map(ops, m.addr, m.size, m.prot, m.flags, -1, 0);
      if (rc < 0)
        ops->fail(ops, exe, rc, "bss mmap");
    }
  }
}

static void ReadProgramHeadersOrDie(const struct MappingOps *ops,
                                    const char *exe,
                                    int fd,
                                    union ElfPhdrBuf *phdrbuf,
                                    struct ElfEhdr *e,
                                    unsigned long phoff) {
  long rc;
  unsigned size;
  if (e->e_phentsize != sizeof(struct ElfPhdr))
    ops->fail(ops, exe, 0, "e_phentsize is wrong");
  size = e->e_phnum;
  if ((size *= sizeof(struct ElfPhdr)) > sizeof(phdrbuf->buf))
    ops->fail(ops, exe, 0, "too many ELF program headers");
  rc = ops->pread(ops, fd, phdrbuf->buf, size, phoff);
  if (rc < 0)
    ops->fail(ops, exe, rc, "failed to read ELF program headers");
  if ((unsigned long)rc != size)
    ops->fail(ops, exe, 0, "truncated read of ELF program headers");
}

static void ValidateElfHeaderOrReturn(struct ElfEhdr *e,
                                      const char *exe,
                                      long *sp,
                                      unsigned short expect_machine,
                                      const char **err) {
  if (READ32((char *)e) != READ32("\177ELF")) {
    *err = "didn't embed ELF magic";
    return;
  }
  if (e->e_ident[EI_CLASS] == ELFCLASS32) {
    *err = "32-bit ELF isn't supported";
    return;
  }
  if (e->e_type != ET_EXEC && e->e_type != ET_DYN) {
    *err = "ELF not ET_EXEC or ET_DYN";
    return;
  }
  if (e->e_machine != expect_machine) {
    *err = expect_machine == EM_AARCH64
               ? "couldn't find ELF header with ARM64 machine type"
               : "couldn't find ELF header with x86-64 machine type";
    return;
  }
  if (sp && (e->e_flags & EF_APE_MODERN_MASK) != EF_APE_MODERN && sp[0] > 0)
    ((char **)(sp + 1))[0] = (char *)exe;
  *err = 0;
}

static void PrepareElfViewOrReturn(
    const struct MappingOps *ops, const char *exe, int fd,
    union ElfEhdrBuf *ebuf, union ElfPhdrBuf *phdrbuf, unsigned long pagesz,
    unsigned short expect_machine, long *sp, struct ElfView *elf,
    const char **err) {
  ValidateElfHeaderOrReturn(&ebuf->ehdr, exe, sp, expect_machine, err);
  if (*err)
    return;
  ReadProgramHeadersOrDie(ops, exe, fd, phdrbuf, &ebuf->ehdr, ebuf->ehdr.e_phoff);
  elf->ehdr = &ebuf->ehdr;
  elf->phdr = &phdrbuf->phdr;
  NormalizePhdrs(elf->phdr, &elf->ehdr->e_phnum, pagesz);
}

static void AnalyzeElfLoadSegmentsOrDie(const struct MappingOps *ops,
                                     const char *exe,
                                     struct ElfSegmentPlan *plan,
                                     struct ElfEhdr *e,
                                     struct ElfPhdr *p,
                                     unsigned long pagesz,
                                     int forbid_wx,
                                     const char *modulo_msg) {
  const char *err;
  err = AnalyzeElfLoadSegments(plan, e, p, pagesz, forbid_wx, modulo_msg);
  if (err)
    ops->fail(ops, exe, 0, err);
}

static void ApplyReadOnlyRelocsOrDie(const struct MappingOps *ops,
                                     const char *exe,
                                     struct ElfEhdr *e,
                                     struct ElfPhdr *p,
                                     unsigned long dynbase,
                                     unsigned long virtmin,
                                     unsigned long pagesz,
                                     unsigned long reloc_type,
                                     unsigned long rela_ent) {
  long rc;
  unsigned long i;
  for (i = 0; i < e->e_phnum; ++i) {
    unsigned char *base;
    unsigned long len;
    if (p[i].p_type != PT_LOAD || !(p[i].p_flags & PF_R) ||
        (p[i].p_flags & PF_X) || (p[i].p_flags & PF_W))
      continue;
    base = (unsigned char *)(dynbase + ((p[i].p_vaddr - virtmin) & -pagesz));
    len = (p[i].p_vaddr & (pagesz - 1)) + p[i].p_memsz;
    rc = ops->protect(ops, base, (len + pagesz - 1) & -pagesz,
                      PROT_READ | PROT_WRITE);
    if (rc < 0)
      ops->fail(ops, exe, rc, "rela mprotect");
  }
  ApplyRelativeRelocs(dynbase, virtmin, e, p, reloc_type, rela_ent);
  for (i = 0; i < e->e_phnum; ++i) {
    unsigned char *base;
    unsigned long len;
    if (p[i].p_type != PT_LOAD || !(p[i].p_flags & PF_R) ||
        (p[i].p_flags & PF_X) || (p[i].p_flags & PF_W))
      continue;
    base = (unsigned char *)(dynbase + ((p[i].p_vaddr - virtmin) & -pagesz));
    len = (p[i].p_vaddr & (pagesz - 1)) + p[i].p_memsz;
    rc = ops->protect(ops, base, (len + pagesz - 1) & -pagesz, PROT_READ);
    if (rc < 0)
      ops->fail(ops, exe, rc, "rela restore");
  }
}

static void PatchDarwinAmd64TlsRefsOrDie(const struct MappingOps *ops,
                                         const char *exe,
                                         struct ElfEhdr *e,
                                         struct ElfPhdr *p,
                                         unsigned long dynbase,
                                         unsigned long virtmin,
                                         unsigned long pagesz,
                                         int os) {
  long rc;
  unsigned long i;
  unsigned long patched;

  if (os != XNU || e->e_machine != EM_NEXGEN32E)
    return;

  patched = 0;
  for (i = 0; i < e->e_phnum; ++i) {
    unsigned char *base;
    unsigned long len;
    unsigned long j;
    unsigned long pagesz_aligned;
    int prot;
    if (p[i].p_type != PT_LOAD || !(p[i].p_flags & PF_X))
      continue;
    base = (unsigned char *)(dynbase + ((p[i].p_vaddr - virtmin) & -pagesz));
    len = (p[i].p_vaddr & (pagesz - 1)) + p[i].p_memsz;
    pagesz_aligned = (len + pagesz - 1) & -pagesz;
    rc = ops->protect(ops, base, pagesz_aligned,
                      PROT_READ | PROT_WRITE | PROT_EXEC);
    if (rc < 0)
      ops->fail(ops, exe, rc, "tls patch mprotect");
    for (j = 0; j + 8 < len; ++j) {
      if (base[j] != 0x64)
        continue;
      if (base[j + 4] != 0x25)
        continue;
      if (base[j + 5] == 0xf8 && base[j + 6] == 0xff &&
          base[j + 7] == 0xff && base[j + 8] == 0xff) {
        base[j] = 0x65;
        base[j + 5] = 0x30;
        base[j + 6] = 0x00;
        base[j + 7] = 0x00;
        base[j + 8] = 0x00;
        ++patched;
        continue;
      }
      if (base[j + 5] == 0x00 && base[j + 6] == 0x00 &&
          base[j + 7] == 0x00 && base[j + 8] == 0x00) {
        base[j] = 0x65;
        base[j + 5] = 0x30;
        ++patched;
      }
    }
    prot = 0;
    if (p[i].p_flags & PF_R)
      prot |= PROT_READ;
    if (p[i].p_flags & PF_W)
      prot |= PROT_WRITE;
    if (p[i].p_flags & PF_X)
      prot |= PROT_EXEC;
    rc = ops->protect(ops, base, pagesz_aligned, prot);
    if (rc < 0)
      ops->fail(ops, exe, rc, "tls patch restore");
  }
  if (!patched)
    Write(2, "ape: warning: no TLS references patched\n", 39, os);
}

static struct ElfMapState MapElfSegmentsOrDie(const struct MappingOps *ops,
                                         const char *exe,
                                         int fd,
                                         struct ElfEhdr *e,
                                         struct ElfPhdr *p,
                                         unsigned long pagesz,
                                         int forbid_wx,
                                         const char *modulo_msg,
                                         int force_dyn,
                                         int use_noreserve,
                                         int exec_copy_fallback) {
  struct ElfSegmentPlan plan;
  struct ElfMapState res;
  AnalyzeElfLoadSegmentsOrDie(ops, exe, &plan, e, p, pagesz, forbid_wx,
                           modulo_msg);
  res.virtmin = plan.virtmin;
  res.virtmax = plan.virtmax;
  res.dynbase = ReserveDynbase(ops, exe, e, res.virtmin, res.virtmax, pagesz,
                               force_dyn, use_noreserve);
  MapLoadSegments(ops, exe, fd, e, p, res.dynbase, res.virtmin, pagesz,
                  exec_copy_fallback);
  return res;
}

static void LoadElfImageAndRelocateOrDie(struct LoaderEntry *ctx,
                              const struct MappingOps *mapping,
                              const struct ElfLoadPolicy *cfg,
                              struct LoaderInputImage *img,
                              struct ElfView *loaded,
                              struct ElfMapState *map) {
  map[0] = MapElfSegmentsOrDie(
      mapping, img->exe, img->fd, loaded->ehdr, loaded->phdr, ctx->pagesz,
      cfg->forbid_wx, cfg->modulo_msg, cfg->force_dyn, cfg->use_noreserve,
      cfg->exec_copy_fallback);
  if (loaded->ehdr->e_type == ET_DYN && map->dynbase != map->virtmin &&
      cfg->reloc_type) {
    ApplyReadOnlyRelocsOrDie(mapping, img->exe, loaded->ehdr, loaded->phdr,
                             map->dynbase, map->virtmin, ctx->pagesz,
                             cfg->reloc_type, cfg->rela_ent);
  }
  PatchDarwinAmd64TlsRefsOrDie(mapping, img->exe, loaded->ehdr, loaded->phdr,
                               map->dynbase, map->virtmin, ctx->pagesz,
                               ctx->os);
  mapping->close(mapping, img->fd);
}

/* Shared ELF pipeline: normalize headers, map segments, relocate, then hand off. */
static const char *RunElfPipeline(struct LoaderWorkspace *loader,
                                  union ElfEhdrBuf *ebuf,
                                  struct LoaderInputImage *img,
                                  struct LoaderEntry *ctx,
                                  const struct ElfPipelineOps *elf) {
  struct ElfView loaded;
  struct MappingOps mapping;
  struct ElfLoadPolicy cfg;
  struct ElfMapState map;
  const char *err;

  DecodeApeScriptElf(ebuf, img->pe, elf->expect_machine);
  elf->init_mapping(ctx, &mapping);
  elf->init_load(ctx, &cfg);

  if (!ctx->pagesz)
    ctx->pagesz = cfg.default_pagesz;
  if (cfg.validate_pagesz)
    ValidatePageSizeOrDie(&mapping, img->exe, ctx->pagesz);

  PrepareElfViewOrReturn(&mapping, img->exe, img->fd, ebuf,
                                    &loader->phdr, ctx->pagesz,
                                    elf->expect_machine, ctx->sp, &loaded,
                                    &err);
  if (err)
    return err;
  if (elf->prepare_auxv)
    elf->prepare_auxv(loader, ebuf, ctx);
  LoadElfImageAndRelocateOrDie(ctx, &mapping, &cfg, img, &loaded, &map);
  elf->handoff(ctx, elf, img, &mapping, &loaded, &map);
  __builtin_unreachable();
}

/* Auxiliary vector policy: host auxv rewrite vs Darwin synthetic auxv publish. */
static void RewriteHostAuxvProgramHeaders(long *auxv, struct ElfEhdr *e,
                                 union ElfPhdrBuf *phdrbuf) {
  for (; *auxv; auxv += 2) {
    switch (*auxv) {
      case AT_PHDR:
        auxv[1] = (unsigned long)&phdrbuf->phdr;
        break;
      case AT_PHENT:
        auxv[1] = e->e_phentsize;
        break;
      case AT_PHNUM:
        auxv[1] = e->e_phnum;
        break;
      default:
        break;
    }
  }
}

static void BuildDarwinAuxvImage(struct LoaderWorkspace *loader,
                                     union ElfEhdrBuf *ebuf,
                                     long *auxv,
                                     const char *execfn) {
  auxv[0] = AT_PHDR;
  auxv[1] = (long)&loader->phdr.phdr;
  auxv[2] = AT_PHENT;
  auxv[3] = ebuf->ehdr.e_phentsize;
  auxv[4] = AT_PHNUM;
  auxv[5] = ebuf->ehdr.e_phnum;
  auxv[6] = AT_ENTRY;
  auxv[7] = ebuf->ehdr.e_entry;
  auxv[8] = AT_PAGESZ;
  auxv[9] = DARWIN_ARM64_PAGESZ;
  auxv[10] = AT_FLAGS;
  auxv[11] = loader->ps.literally ? AT_FLAGS_PRESERVE_ARGV0 : 0;
  auxv[12] = AT_UID;
  auxv[13] = getuid();
  auxv[14] = AT_EUID;
  auxv[15] = geteuid();
  auxv[16] = AT_GID;
  auxv[17] = getgid();
  auxv[18] = AT_EGID;
  auxv[19] = getegid();
  auxv[20] = AT_HWCAP;
  auxv[21] = 0xffb3ffffu;
  auxv[22] = AT_HWCAP2;
  auxv[23] = 0x181;
  auxv[24] = AT_SECURE;
  auxv[25] = LoaderIsSetugid();
  auxv[26] = AT_RANDOM;
  auxv[27] = (long)loader->rando;
  auxv[28] = AT_EXECFN;
  auxv[29] = (long)execfn;
  auxv[30] = 0;
}

static void ExtractDarwinEntryState(struct LoaderEntry *ctx, int argc, char **argv,
                               char **envp) {
  unsigned i;
  __builtin_memset(ctx, 0, sizeof(*ctx));
  for (i = 0; envp[i]; ++i) {
    if (envp[i][0] == '_' && envp[i][1] == '=') {
      ctx->execfn = envp[i] + 2;
    }
  }
  ctx->prog = GetEnv(envp + i + 1, "executable_path");
  if (!ctx->execfn)
    ctx->execfn = ctx->prog;
  ctx->argc = argc;
  ctx->argv = argv;
  ctx->envp = envp;
  ctx->pagesz = DARWIN_ARM64_PAGESZ;
  ctx->sp = (long *)(argv - 1);
  ctx->auxv = (long *)(envp + i + 1);
  ctx->copy_endp = ctx->auxv;
  ctx->endp = ctx->auxv + DARWIN_ARM64_AUXV_WORDS + 1;
}

static int gosmo_posix_spawn(const struct GosmoSpawnReq *req) {
#if defined(__APPLE__)
  int rc;
  size_t i;
  posix_spawn_file_actions_t actions;
  posix_spawnattr_t attr;
  posix_spawnattr_t *attrp;

  if (!req || !req->pid || !req->path || !req->argv || !req->envp) return EINVAL;
  attrp = 0;
  rc = posix_spawn_file_actions_init(&actions);
  if (rc) return rc;

  if (req->setpgid || req->pgid) {
    rc = posix_spawnattr_init(&attr);
    if (rc) goto done;
    rc = posix_spawnattr_setflags(&attr, POSIX_SPAWN_SETPGROUP);
    if (rc) goto done_attr;
    rc = posix_spawnattr_setpgroup(&attr, req->pgid);
    if (rc) goto done_attr;
    attrp = &attr;
  }

  if (req->dir) {
    if (!posix_spawn_file_actions_addchdir_np) {
      rc = ENOSYS;
      goto done_attr;
    }
    rc = posix_spawn_file_actions_addchdir_np(&actions, req->dir);
    if (rc) goto done_attr;
  }

  for (i = 0; i < req->nfds; ++i) {
    if (req->fds[i] < 0)
      rc = posix_spawn_file_actions_addclose(&actions, (int)i);
    else
      rc = posix_spawn_file_actions_adddup2(&actions, req->fds[i], (int)i);
    if (rc) goto done_attr;
  }
  for (; i < 3; ++i) {
    rc = posix_spawn_file_actions_addclose(&actions, (int)i);
    if (rc) goto done_attr;
  }

  rc = posix_spawn(req->pid, req->path, &actions, attrp, req->argv, req->envp);

done_attr:
  if (attrp) posix_spawnattr_destroy(&attr);
done:
  posix_spawn_file_actions_destroy(&actions);
  return rc;
#else
  (void)req;
  return ENOSYS;
#endif
}

/* Darwin Syslib contract: publish libSystem-backed hooks and Darwin-only helpers. */
#if defined(__APPLE__)
static void *StripFnPtrImpl(void *fn) {
#if defined(__arm64e__) && __has_include(<ptrauth.h>)
  return __builtin_ptrauth_strip(fn, ptrauth_key_function_pointer);
#else
  return fn;
#endif
}

#define STRIP_FN_PTR(F) StripFnPtrImpl((void *)(F))

__attribute__((__noreturn__)) static void LoaderPexit(int os, const char *c,
                                                      long failed,
                                                      const char *s) {
  (void)os;
  char ibuf[21];
  ibuf[0] = 0;
  if (failed)
    Itoa(ibuf, -failed);
  write(2, "ape error: ", 11);
  write(2, c, StrLen(c));
  write(2, ": ", 2);
  write(2, s, StrLen(s));
  if (failed) {
    write(2, " failed w/ errno ", 17);
    write(2, ibuf, StrLen(ibuf));
  }
  write(2, "\n", 1);
  _exit(127);
}

#define DEFINE_SYSCALL_WRAPPER0(name, expr) \
  static long name(void) {                  \
    long rc;                                \
    rc = (long)(expr);                      \
    if (rc == -1)                           \
      return -errno;                        \
    return rc;                              \
  }

#define DEFINE_SYSCALL_WRAPPER1(name, type1, arg1, expr) \
  static long name(type1 arg1) {                         \
    long rc;                                             \
    rc = (long)(expr);                                   \
    if (rc == -1)                                        \
      return -errno;                                     \
    return rc;                                           \
  }

#define DEFINE_SYSCALL_WRAPPER2(name, type1, arg1, type2, arg2, expr) \
  static long name(type1 arg1, type2 arg2) {                           \
    long rc;                                                            \
    rc = (long)(expr);                                                  \
    if (rc == -1)                                                       \
      return -errno;                                                    \
    return rc;                                                          \
  }

#define DEFINE_SYSCALL_WRAPPER3(name, type1, arg1, type2, arg2, type3, arg3, expr) \
  static long name(type1 arg1, type2 arg2, type3 arg3) {                            \
    long rc;                                                                         \
    rc = (long)(expr);                                                               \
    if (rc == -1)                                                                    \
      return -errno;                                                                 \
    return rc;                                                                       \
  }

#define DEFINE_SYSCALL_WRAPPER4(name, type1, arg1, type2, arg2, type3, arg3, type4, arg4, expr) \
  static long name(type1 arg1, type2 arg2, type3 arg3, type4 arg4) {                              \
    long rc;                                                                                       \
    rc = (long)(expr);                                                                             \
    if (rc == -1)                                                                                  \
      return -errno;                                                                               \
    return rc;                                                                                     \
  }

#define DEFINE_SYSCALL_WRAPPER5(name, type1, arg1, type2, arg2, type3, arg3, type4, arg4, type5, arg5, expr) \
  static long name(type1 arg1, type2 arg2, type3 arg3, type4 arg4, type5 arg5) {                              \
    long rc;                                                                                                     \
    rc = (long)(expr);                                                                                           \
    if (rc == -1)                                                                                                \
      return -errno;                                                                                             \
    return rc;                                                                                                   \
  }

#define DEFINE_SYSCALL_WRAPPER6(name, type1, arg1, type2, arg2, type3, arg3, type4, arg4, type5, arg5, type6, arg6, expr) \
  static long name(type1 arg1, type2 arg2, type3 arg3, type4 arg4, type5 arg5, type6 arg6) {                              \
    long rc;                                                                                                                 \
    rc = (long)(expr);                                                                                                       \
    if (rc == -1)                                                                                                            \
      return -errno;                                                                                                         \
    return rc;                                                                                                               \
  }

DEFINE_SYSCALL_WRAPPER0(sys_fork, fork())
DEFINE_SYSCALL_WRAPPER1(sys_close, int, fd, close(fd))
DEFINE_SYSCALL_WRAPPER1(sys_raise, int, sig, raise(sig))

static int sys_pthread_key_create(pthread_key_t *key,
                                  void (*destructor)(void *)) {
  return pthread_key_create(key, destructor);
}

static int sys_pthread_setspecific(pthread_key_t key, const void *value) {
  return pthread_setspecific(key, value);
}
DEFINE_SYSCALL_WRAPPER1(sys_pipe, int *, pfds, pipe(pfds))
DEFINE_SYSCALL_WRAPPER2(sys_munmap, void *, addr, size_t, size, munmap(addr, size))
DEFINE_SYSCALL_WRAPPER3(sys_read, int, fd, void *, data, size_t, size, read(fd, data, size))
DEFINE_SYSCALL_WRAPPER3(sys_mprotect, void *, data, size_t, size, int, prot, mprotect(data, size, prot))
DEFINE_SYSCALL_WRAPPER2(sys_sigaltstack, const stack_t *, ss, stack_t *, oss, sigaltstack(ss, oss))
DEFINE_SYSCALL_WRAPPER2(sys_getentropy, void *, buf, size_t, buflen, getentropy(buf, buflen))

DEFINE_SYSCALL_WRAPPER4(sys_sem_open, const char *, name, int, oflags, mode_t,
                        mode, unsigned, value, sem_open(name, oflags, mode, value))

DEFINE_SYSCALL_WRAPPER1(sys_sem_unlink, const char *, name, sem_unlink(name))
DEFINE_SYSCALL_WRAPPER1(sys_sem_close, sem_t *, sem, sem_close(sem))
DEFINE_SYSCALL_WRAPPER1(sys_sem_post, sem_t *, sem, sem_post(sem))
DEFINE_SYSCALL_WRAPPER1(sys_sem_wait, sem_t *, sem, sem_wait(sem))
DEFINE_SYSCALL_WRAPPER1(sys_sem_trywait, sem_t *, sem, sem_trywait(sem))
DEFINE_SYSCALL_WRAPPER2(sys_getrlimit, int, which, struct rlimit *, rlim, getrlimit(which, rlim))
DEFINE_SYSCALL_WRAPPER2(sys_setrlimit, int, which, const struct rlimit *, rlim, setrlimit(which, rlim))
DEFINE_SYSCALL_WRAPPER3(sys_write, int, fd, const void *, data, size_t, size, write(fd, data, size))
DEFINE_SYSCALL_WRAPPER4(sys_openat, int, fd, const char *, path, int, flags, int, mode, openat(fd, path, flags, mode))

DEFINE_SYSCALL_WRAPPER6(sys_mmap, void *, addr, size_t, size, int, prot, int,
                        flags, int, fd, off_t, off,
                        mmap(addr, size, prot, flags, fd, off))
DEFINE_SYSCALL_WRAPPER3(sys_sigaction, int, sig, const struct sigaction *, act,
                        struct sigaction *, oact, sigaction(sig, act, oact))
DEFINE_SYSCALL_WRAPPER6(sys_pselect, int, nfds, fd_set *, readfds, fd_set *,
                        writefds, fd_set *, errorfds,
                        const struct timespec *, timeout,
                        const sigset_t *, sigmask,
                        pselect(nfds, readfds, writefds, errorfds, timeout, sigmask))
DEFINE_SYSCALL_WRAPPER6(sys_sysctl, int *, name, u_int, namelen, void *, oldp,
                        size_t *, oldlenp, void *, newp, size_t, newlen,
                        sysctl(name, namelen, oldp, oldlenp, newp, newlen))
DEFINE_SYSCALL_WRAPPER5(sys_sysctlbyname, const char *, name, void *, oldp,
                        size_t *, oldlenp, void *, newp, size_t, newlen,
                        sysctlbyname(name, oldp, oldlenp, newp, newlen))

DEFINE_SYSCALL_WRAPPER3(sys_sysctlnametomib, const char *, name, int *, mibp, size_t *, sizep,
                        sysctlnametomib(name, mibp, sizep))

static void *sys_dlopen(const char *path, int mode) {
  return STRIP_FN_PTR(dlopen(path, mode));
}

static void *sys_dlsym(void *handle, const char *name) {
  return STRIP_FN_PTR(dlsym(handle, name));
}

static int sys_dlclose(void *handle) {
  return dlclose(handle);
}

static char *sys_dlerror(void) {
  return dlerror();
}

static long DispatchMapOp(const struct MappingOps *ops, void *addr,
                          unsigned long size, int prot, int flags, int fd,
                          long off) {
  return LoaderMap(addr, size, prot, flags, fd, off, ops->os);
}

static long DispatchProtectOp(const struct MappingOps *ops, void *addr,
                              unsigned long size, int prot) {
  return LoaderProtect(addr, size, prot, ops->os);
}

static long DispatchPreadOp(const struct MappingOps *ops, int fd, void *data,
                            unsigned long size, long off) {
  return LoaderPread(fd, data, size, off, ops->os);
}

static long DispatchCloseOp(const struct MappingOps *ops, int fd) {
  return LoaderClose(fd, ops->os);
}

static void DispatchMappingFail(const struct MappingOps *ops, const char *exe,
                                long rc, const char *reason) {
  if (ops->os) {
    LoaderPexit(ops->os, exe, rc, reason);
    return;
  }
  LoaderPexit(0, exe, rc, reason);
}

static void DispatchLoaderFail(int os, char *exe, long rc,
                               const char *reason) {
  if (os) {
    LoaderPexit(os, exe, rc, reason);
    return;
  }
  LoaderPexit(0, exe, rc, reason);
}

static int LoaderClose(int fd, int os) {
  if (!os)
    return close(fd);
  {
    int numba;
    if (IsLinux()) {
      if (BuildTargetsAarch64()) {
        numba = 57;
      } else {
        numba = 3;
      }
    } else {
      numba = 6;
    }
    return CallSystem(fd, 0, 0, 0, 0, 0, 0, numba, os);
  }
}

static long LoaderPread(int fd, void *data, unsigned long size, long off, int os) {
  if (!os)
    return pread(fd, data, size, off);
  {
    long numba;
    if (IsLinux()) {
      if (BuildTargetsAarch64()) {
        numba = 0x043;
      } else {
        numba = 0x011;
      }
    } else if (IsXnu()) {
      numba = 0x2000099;
    } else if (IsFreebsd()) {
      numba = 0x1db;
    } else if (IsOpenbsd()) {
      numba = 0x0a9;
    } else if (IsNetbsd()) {
      numba = 0x0ad;
    } else {
      __builtin_unreachable();
    }
    return SystemCall(fd, (long)data, size, off, off, 0, 0, numba);
  }
}

static int LoaderProtect(void *addr, unsigned long size, int prot, int os) {
  if (!os)
    return mprotect(addr, size, prot);
  {
    int numba;
    if (IsLinux()) {
      if (BuildTargetsAarch64()) {
        numba = 226;
      } else {
        numba = 10;
      }
    } else {
      numba = 74;
    }
    return CallSystem((long)addr, size, prot, 0, 0, 0, 0, numba, os);
  }
}

static long LoaderMap(void *addr, unsigned long size, int prot, int flags, int fd,
                      long off, int os) {
  if (!os)
    return sys_mmap(addr, size, prot, flags, fd, off);
  {
    long numba;
    if (IsLinux()) {
      if (BuildTargetsAarch64()) {
        numba = 222;
      } else {
        numba = 9;
      }
    } else if (IsXnu()) {
      numba = 0x2000000 | 197;
    } else if (IsFreebsd()) {
      numba = 477;
    } else if (IsOpenbsd()) {
      numba = 49;
    } else if (IsNetbsd()) {
      numba = 197;
    } else {
      __builtin_unreachable();
    }
    return SystemCall((long)addr, size, prot, flags, fd, off, off, numba);
  }
}

static void DarwinShowUsage(int os, int fd, int rc) {
  (void)os;
  if (fd == 2) {
    write(2,
          "usage: ape   PROG [ARGV1,ARGV2,...]\n"
          "       ape - PROG [ARGV0,ARGV1,...]\n"
          "         PROG.ape [ARGV1,ARGV2,...]\n"
          "actually portable executable loader silicon 1.10\n"
          "copyrights 2023 justine alexandra roberts tunney\n"
          "https://justine.lol/ape.html\n",
          220);
  }
  _exit(rc);
}

static void InitDarwinSyslib(struct Syslib *syslib) {
  InitSyslibFromFields(syslib, &(struct SyslibInit){
                                   .fork = (long)sys_fork,
                                   .pipe = (long)sys_pipe,
                                   .clock_gettime = (long)STRIP_FN_PTR(clock_gettime),
                                   .nanosleep = (long)STRIP_FN_PTR(nanosleep),
                                   .mmap = (long)sys_mmap,
                                   .jitSupported = 0,
                                   .jitProtect = 0,
                                   .icacheInv = 0,
                                   .pthread_create = (long)STRIP_FN_PTR(pthread_create),
                                   .pthread_exit = (long)STRIP_FN_PTR(pthread_exit),
                                   .pthread_kill = (long)STRIP_FN_PTR(pthread_kill),
                                   .pthread_sigmask = (long)STRIP_FN_PTR(pthread_sigmask),
                                   .pthread_setname = (long)STRIP_FN_PTR(pthread_setname_np),
                                   .dispatch_sem_create = (long)STRIP_FN_PTR(dispatch_semaphore_create),
                                   .dispatch_sem_signal = (long)STRIP_FN_PTR(dispatch_semaphore_signal),
                                   .dispatch_sem_wait = (long)STRIP_FN_PTR(dispatch_semaphore_wait),
                                   .dispatch_walltime = (long)STRIP_FN_PTR(dispatch_walltime),
                                   .pthread_self = (long)STRIP_FN_PTR(pthread_self),
                                   .dispatch_release = (long)STRIP_FN_PTR(dispatch_release),
                                   .raise = (long)sys_raise,
                                   .pthread_join = (long)STRIP_FN_PTR(pthread_join),
                                   .pthread_yield = (long)STRIP_FN_PTR(sched_yield),
                                   .pthread_stack_min = PTHREAD_STACK_MIN,
                                   .sizeof_pthread_attr = sizeof(pthread_attr_t),
                                   .pthread_attr_init = (long)STRIP_FN_PTR(pthread_attr_init),
                                   .pthread_attr_destroy = (long)STRIP_FN_PTR(pthread_attr_destroy),
                                   .pthread_attr_setstacksize = (long)STRIP_FN_PTR(pthread_attr_setstacksize),
                                   .pthread_attr_setguardsize = (long)STRIP_FN_PTR(pthread_attr_setguardsize),
                                   .exit = (long)STRIP_FN_PTR(exit),
                                   .close = (long)sys_close,
                                   .munmap = (long)sys_munmap,
                                   .openat = (long)sys_openat,
                                   .write = (long)sys_write,
                                   .read = (long)sys_read,
                                   .sigaction = (long)sys_sigaction,
                                   .pselect = (long)sys_pselect,
                                   .mprotect = (long)sys_mprotect,
                                   .sigaltstack = (long)sys_sigaltstack,
                                   .getentropy = (long)sys_getentropy,
                                   .sem_open = (long)sys_sem_open,
                                   .sem_unlink = (long)sys_sem_unlink,
                                   .sem_close = (long)sys_sem_close,
                                   .sem_post = (long)sys_sem_post,
                                   .sem_wait = (long)sys_sem_wait,
                                   .sem_trywait = (long)sys_sem_trywait,
                                   .getrlimit = (long)sys_getrlimit,
                                   .setrlimit = (long)sys_setrlimit,
                                   .dlopen = (long)STRIP_FN_PTR(sys_dlopen),
                                   .dlsym = (long)STRIP_FN_PTR(sys_dlsym),
                                   .dlclose = (long)sys_dlclose,
                                   .dlerror = (long)sys_dlerror,
                                   .pthread_cpu_number_np = (long)STRIP_FN_PTR(pthread_cpu_number_np),
                                   .sysctl = (long)sys_sysctl,
                                   .sysctlbyname = (long)sys_sysctlbyname,
                                   .sysctlnametomib = (long)sys_sysctlnametomib,
                                   .posix_spawn = (long)STRIP_FN_PTR(posix_spawn),
                                   .posix_spawn_file_actions_init = (long)STRIP_FN_PTR(posix_spawn_file_actions_init),
                                   .posix_spawn_file_actions_destroy = (long)STRIP_FN_PTR(posix_spawn_file_actions_destroy),
                                   .posix_spawn_file_actions_addclose = (long)STRIP_FN_PTR(posix_spawn_file_actions_addclose),
                                   .posix_spawn_file_actions_adddup2 = (long)STRIP_FN_PTR(posix_spawn_file_actions_adddup2),
                                   .posix_spawn_file_actions_addchdir_np = (long)STRIP_FN_PTR(posix_spawn_file_actions_addchdir_np),
                                   .sizeof_posix_spawn_file_actions = sizeof(posix_spawn_file_actions_t),
                                   .gosmo_posix_spawn = (long)gosmo_posix_spawn,
                                   .pthread_key_create = (long)STRIP_FN_PTR(sys_pthread_key_create),
                                   .pthread_setspecific = (long)STRIP_FN_PTR(sys_pthread_setspecific),
                                   .pthread_mutex_init = (long)STRIP_FN_PTR(pthread_mutex_init),
                                   .pthread_mutex_lock = (long)STRIP_FN_PTR(pthread_mutex_lock),
                                   .pthread_mutex_unlock = (long)STRIP_FN_PTR(pthread_mutex_unlock),
                                   .pthread_mutex_destroy = (long)STRIP_FN_PTR(pthread_mutex_destroy),
                                   .pthread_cond_init = (long)STRIP_FN_PTR(pthread_cond_init),
                                   .pthread_cond_wait = (long)STRIP_FN_PTR(pthread_cond_wait),
                                   .pthread_cond_timedwait_relative_np = (long)STRIP_FN_PTR(pthread_cond_timedwait_relative_np),
                                   .pthread_cond_signal = (long)STRIP_FN_PTR(pthread_cond_signal),
                                   .pthread_cond_destroy = (long)STRIP_FN_PTR(pthread_cond_destroy),
                               });
}

static struct LoaderInputImage OpenPayloadDarwin(struct LoaderPathPolicy *ps,
                                             union ElfEhdrBuf *ebuf,
                                             char *prog, char **envp, int os) {
  return OpenPayloadFromPolicy(ps, ebuf, prog, envp, os, ps->indirect,
                               "not found (maybe chmod +x)", DarwinPathAccess,
                               DarwinPathOpen, DarwinPathRead,
                               DispatchLoaderFail);
}

static int DarwinPrepareLoader(struct LoaderWorkspace *loader, union ElfEhdrBuf *ebuf,
                               struct LoaderInputImage *img,
                               struct LoaderEntry *ctx) {
  int rc;
  (void)ebuf;
  (void)img;
  (void)ctx;
  rc = sys_getentropy(loader->rando, sizeof(loader->rando));
  return rc < 0 ? rc : 0;
}

/* Darwin arm64 pipeline: synthetic auxv, JIT policy, and final JumpToPayload. */
/* from the xnu codebase */
#define _COMM_PAGE_START_ADDRESS      0x0000000FFFFFC000ul
#define _COMM_PAGE_APRR_SUPPORT       (_COMM_PAGE_START_ADDRESS + 0x10C)
#define _COMM_PAGE_APRR_WRITE_ENABLE  (_COMM_PAGE_START_ADDRESS + 0x110)
#define _COMM_PAGE_APRR_WRITE_DISABLE (_COMM_PAGE_START_ADDRESS + 0x118)

static void pthread_jit_write_protect_np_workaround(int enabled) {
#if defined(__aarch64__)
  int count_start = 8192;
  volatile int count = count_start;
  unsigned long *addr, val, val2, reread = -1;
  addr = (unsigned long *)(!enabled ? _COMM_PAGE_APRR_WRITE_ENABLE
                                    : _COMM_PAGE_APRR_WRITE_DISABLE);
  switch (*(volatile unsigned char *)_COMM_PAGE_APRR_SUPPORT) {
    case 1:
      do {
        val = *addr;
        reread = -1;
        __asm__ volatile("msr\tS3_4_c15_c2_7,%0\n"
                         "isb\tsy\n"
                         : /* no outputs */
                         : "r"(val)
                         : "memory");
        val2 = *addr;
        __asm__ volatile("mrs\t%0,S3_4_c15_c2_7\n"
                         : "=r"(reread)
                         : /* no inputs */
                         : "memory");
        if (val2 == reread) {
          return;
        }
        usleep(10);
      } while (count-- > 0);
      break;
    case 3:
      do {
        val = *addr;
        reread = -1;
        __asm__ volatile("msr\tS3_6_c15_c1_5,%0\n"
                         "isb\tsy\n"
                         : /* no outputs */
                         : "r"(val)
                         : "memory");
        val2 = *addr;
        __asm__ volatile("mrs\t%0,S3_6_c15_c1_5\n"
                         : "=r"(reread)
                         : /* no inputs */
                         : "memory");
        if (val2 == reread) {
          return;
        }
        usleep(10);
      } while (count-- > 0);
      break;
    default:
      pthread_jit_write_protect_np_workaround(enabled);
      return;
  }
  LoaderPexit(0, "ape", 0, "failed to set jit write protection");
#else
  (void)enabled;
  LoaderPexit(0, "ape", 0, "jit write protection requires arm64 backend");
#endif
}

static void InitDarwinArm64Syslib(struct Syslib *syslib) {
  InitDarwinSyslib(syslib);
  syslib->jitSupported =
      (long)STRIP_FN_PTR(pthread_jit_write_protect_supported_np);
  syslib->jitProtect = (long)pthread_jit_write_protect_np_workaround;
  syslib->icacheInv = (long)sys_icache_invalidate;
}

#if defined(__aarch64__)
extern __attribute__((__noreturn__)) void JumpToPayload(
    long *stack, char *path, unsigned long entry, struct Syslib *syslib);
#else
__attribute__((__noreturn__)) static void JumpToPayload(
    long *stack, char *path, unsigned long entry, struct Syslib *syslib) {
  (void)stack;
  (void)path;
  (void)entry;
  (void)syslib;
  __builtin_trap();
}
#endif

__attribute__((used)) static void EmitDarwinArm64JumpToPayload(void) {
#if defined(__aarch64__)
  __asm__(
      ".text\n"
      ".p2align 2\n"
      ".private_extern _JumpToPayload\n"
      "_JumpToPayload:\n"
      "mov\tx16,x2\n"
      "mov\tx15,x3\n"
      "mov\tx2,x1\n"
      "mov\tw3,#8\n"
      "mov\tx1,#0\n"
      "mov\tx4,#0\n"
      "mov\tx5,#0\n"
      "mov\tx6,#0\n"
      "mov\tx7,#0\n"
      "mov\tx8,#0\n"
      "mov\tx9,#0\n"
      "mov\tx10,#0\n"
      "mov\tx11,#0\n"
      "mov\tx12,#0\n"
      "mov\tx13,#0\n"
      "mov\tx14,#0\n"
      "mov\tx17,#0\n"
      "mov\tx19,#0\n"
      "mov\tx20,#0\n"
      "mov\tx21,#0\n"
      "mov\tx22,#0\n"
      "mov\tx23,#0\n"
      "mov\tx24,#0\n"
      "mov\tx25,#0\n"
      "mov\tx26,#0\n"
      "mov\tx27,#0\n"
      "mov\tx28,#0\n"
      "mov\tx29,#0\n"
      "mov\tx30,#0\n"
      "mov\tsp,x0\n"
      "mov\tx0,#0\n"
      "br\tx16\n");
#endif
}

static void PrepareDarwinAuxv(struct LoaderWorkspace *loader, union ElfEhdrBuf *ebuf,
                              struct LoaderEntry *ctx) {
  BuildDarwinAuxvImage(loader, ebuf, ctx->auxv, ctx->execfn);
}

static void InitDarwinMapping(struct LoaderEntry *ctx, struct MappingOps *ops) {
  (void)ctx;
  *ops = (struct MappingOps){
      .os = 0,
      .pread = DispatchPreadOp,
      .map = DispatchMapOp,
      .protect = DispatchProtectOp,
      .close = DispatchCloseOp,
      .fail = DispatchMappingFail,
  };
}

static void InitDarwinArm64ElfLoadPolicy(struct LoaderEntry *ctx, struct ElfLoadPolicy *cfg) {
  (void)ctx;
  *cfg = (struct ElfLoadPolicy){
      .default_pagesz = DARWIN_ARM64_PAGESZ,
      .reloc_type = R_AARCH64_RELATIVE,
      .rela_ent = sizeof(struct Elf64_Rela),
      .forbid_wx = 1,
      .force_dyn = 0,
      .use_noreserve = 0,
      .exec_copy_fallback = 1,
      .validate_pagesz = 0,
      .modulo_msg = "ELF p_vaddr incongruent w/ p_offset modulo 16384",
  };
}

__attribute__((__noreturn__)) static void DarwinArm64Handoff(
    struct LoaderEntry *ctx, const struct ElfPipelineOps *elf,
    struct LoaderInputImage *img, struct MappingOps *mapping,
    struct ElfView *loaded, struct ElfMapState *map) {
  unsigned long entry;
  (void)mapping;
  (void)elf;
  entry = ComputeEntry(loaded->ehdr, map->dynbase, map->virtmin, 0);
  JumpToPayload(ctx->sp, img->exe, entry, &g_syslib);
}

static const struct ElfPipelineOps kDarwinArm64ElfPipeline = {
    .expect_machine = EM_AARCH64,
    .init_mapping = InitDarwinMapping,
    .init_load = InitDarwinArm64ElfLoadPolicy,
    .prepare_auxv = PrepareDarwinAuxv,
    .handoff = DarwinArm64Handoff,
};

int main(int argc, char **argv, char **envp) {
  static const struct LoaderOps ops = {
      .os = 0,
      .show_usage = DarwinShowUsage,
      .open_payload = OpenPayloadDarwin,
      .is_assimilated = 0,
      .prepare_loader = DarwinPrepareLoader,
      .fail = DispatchLoaderFail,
      .elf = &kDarwinArm64ElfPipeline,
      .usage = "darwin-arm64",
  };
  struct LoaderEntry ctx;
  struct LoaderEntryPolicy cfg;
  struct LoaderWorkspace *M;
  union ElfEhdrBuf *ebuf;

  /* allocate loader memory in program's arg block */
  M = (struct LoaderWorkspace *)__builtin_alloca(sizeof(struct LoaderWorkspace));
  __builtin_memset(&cfg, 0, sizeof(cfg));

  /* expose apple libs */
  InitDarwinArm64Syslib(&g_syslib);
  ExtractDarwinEntryState(&ctx, argc, argv, envp);
  {
    char *tail = strrchr(ctx.prog, '.');
    M->ps.indirect = tail && !StrCmp(tail + 1, "ape") ? tail - ctx.prog : 0;
  }
  cfg.indirect = M->ps.indirect;
  cfg.rewrite_auxv = 1;
  ebuf = (union ElfEhdrBuf *)AlignAlloca16(
      __builtin_alloca(sizeof(union ElfEhdrBuf) + 15));
  RunLoaderEntry(&ctx, M, ebuf, &ops, &cfg);
}
#endif

#if !defined(__APPLE__)
__attribute__((__noreturn__)) static void LoaderPexit(int os, const char *c,
                                                      long failed,
                                                      const char *s) {
  char ibuf[21];
  ibuf[0] = 0;
  if (failed)
    Itoa(ibuf, -failed);
  Write(2, "ape error: ", 11, os);
  Write(2, c, StrLen(c), os);
  Write(2, ": ", 2, os);
  Write(2, s, StrLen(s), os);
  if (failed)
    Write(2, " failed w/ errno ", 17, os), Write(2, ibuf, StrLen(ibuf), os);
  Write(2, "\n", 1, os);
  Exit(127, os);
}
#endif

static void *HostSyslibPointer(const struct LoaderEntry *ctx) {
#if defined(__APPLE__)
  if (ctx->os == XNU) {
    InitDarwinSyslib(&g_syslib);
    return &g_syslib;
  }
#endif
  (void)ctx;
  return 0;
}

#if !defined(__APPLE__)

static long sys_openat(int fd, const char *path, int flags, int mode) {
  long rc;
  rc = (long)openat(fd, path, flags, mode);
  if (rc == -1)
    return -errno;
  return rc;
}

static long sys_mmap(void *addr, size_t size, int prot, int flags, int fd,
                     off_t off) {
  void *rc;
  rc = mmap(addr, size, prot, flags, fd, off);
  if (rc == MAP_FAILED)
    return -errno;
  return (long)rc;
}

static long DispatchMapOp(const struct MappingOps *ops, void *addr,
                          unsigned long size, int prot, int flags, int fd,
                          long off) {
  return LoaderMap(addr, size, prot, flags, fd, off, ops->os);
}

static long DispatchProtectOp(const struct MappingOps *ops, void *addr,
                              unsigned long size, int prot) {
  return LoaderProtect(addr, size, prot, ops->os);
}

static long DispatchPreadOp(const struct MappingOps *ops, int fd, void *data,
                            unsigned long size, long off) {
  return LoaderPread(fd, data, size, off, ops->os);
}

static long DispatchCloseOp(const struct MappingOps *ops, int fd) {
  return LoaderClose(fd, ops->os);
}

static void DispatchMappingFail(const struct MappingOps *ops, const char *exe,
                                long rc, const char *reason) {
  LoaderPexit(ops->os, exe, rc, reason);
}

static void DispatchLoaderFail(int os, char *exe, long rc,
                               const char *reason) {
  LoaderPexit(os, exe, rc, reason);
}

static int LoaderClose(int fd, int os) {
  if (!os)
    return close(fd);
  if (IsLinux())
    return CallSystem(fd, 0, 0, 0, 0, 0, 0, BuildTargetsAarch64() ? 57 : 3, os);
  return CallSystem(fd, 0, 0, 0, 0, 0, 0, 6, os);
}

static long LoaderPread(int fd, void *data, unsigned long size, long off, int os) {
  if (!os)
    return pread(fd, data, size, off);
  if (IsLinux())
    return SystemCall(fd, (long)data, size, off, off, 0, 0,
                      BuildTargetsAarch64() ? 0x043 : 0x011);
  if (IsXnu())
    return SystemCall(fd, (long)data, size, off, off, 0, 0, 0x2000099);
  if (IsFreebsd())
    return SystemCall(fd, (long)data, size, off, off, 0, 0, 0x1db);
  if (IsOpenbsd())
    return SystemCall(fd, (long)data, size, off, off, 0, 0, 0x0a9);
  return SystemCall(fd, (long)data, size, off, off, 0, 0, 0x0ad);
}

static int LoaderProtect(void *addr, unsigned long size, int prot, int os) {
  if (!os)
    return mprotect(addr, size, prot);
  if (IsLinux())
    return CallSystem((long)addr, size, prot, 0, 0, 0, 0,
                      BuildTargetsAarch64() ? 226 : 10, os);
  return CallSystem((long)addr, size, prot, 0, 0, 0, 0, 74, os);
}

static long LoaderMap(void *addr, unsigned long size, int prot, int flags, int fd,
                      long off, int os) {
  if (!os)
    return (long)mmap(addr, size, prot, flags, fd, off);
  if (IsLinux())
    return SystemCall((long)addr, size, prot, flags, fd, off, off,
                      BuildTargetsAarch64() ? 222 : 9);
  if (IsXnu())
    return SystemCall((long)addr, size, prot, flags, fd, off, off, 0x2000000 | 197);
  if (IsFreebsd())
    return SystemCall((long)addr, size, prot, flags, fd, off, off, 477);
  if (IsOpenbsd())
    return SystemCall((long)addr, size, prot, flags, fd, off, off, 49);
  return SystemCall((long)addr, size, prot, flags, fd, off, off, 197);
}

#endif

static void PrepareHostAuxv(struct LoaderWorkspace *loader, union ElfEhdrBuf *ebuf,
                            struct LoaderEntry *ctx) {
  RewriteHostAuxvProgramHeaders(ctx->auxv, &ebuf->ehdr, &loader->phdr);
}

static void InitHostMapping(struct LoaderEntry *ctx, struct MappingOps *ops) {
  *ops = (struct MappingOps){
      .os = ctx->os,
      .pread = DispatchPreadOp,
      .map = DispatchMapOp,
      .protect = DispatchProtectOp,
      .close = DispatchCloseOp,
      .fail = DispatchMappingFail,
  };
}

static void InitHostElfLoadPolicy(struct LoaderEntry *ctx, struct ElfLoadPolicy *cfg) {
  *cfg = (struct ElfLoadPolicy){
      .default_pagesz = 4096,
      .reloc_type = BuildTargetsAarch64() ? R_AARCH64_RELATIVE : R_X86_64_RELATIVE,
      .rela_ent = sizeof(struct Elf64_Rela),
      .forbid_wx = 0,
      .force_dyn = ctx->os == XNU,
      .use_noreserve = 1,
      .exec_copy_fallback = 0,
      .validate_pagesz = 1,
      .modulo_msg = "ELF p_vaddr incongruent w/ p_offset modulo AT_PAGESZ",
  };
}

/* Host diagnostics and payload-open helpers: keep multi-host error flow compact. */
static long Print(int os, int fd, const char *s, ...) {
  int c;
  unsigned n;
  char b[512];
  __builtin_va_list va;
  __builtin_va_start(va, s);
  for (n = 0; s; s = __builtin_va_arg(va, const char *)) {
    while ((c = *s++)) {
      if (n < sizeof(b)) {
        b[n++] = c;
      }
    }
  }
  __builtin_va_end(va);
  return Write(fd, b, n, os);
}

__attribute__((__noreturn__)) static void Pexit(int os, char *c, long rc,
                                                const char *s) {
  LoaderPexit(os, c, rc, s);
}

__attribute__((__noreturn__)) static void ShowUsage(int os, int fd, int rc);

static struct LoaderInputImage OpenPayloadHost(struct LoaderPathPolicy *ps,
                                           union ElfEhdrBuf *ebuf, char *prog,
                                           char **envp, int os) {
  return OpenPayloadFromPolicy(ps, ebuf, prog, envp, os, 0,
                               "not found (maybe chmod +x or ./ needed)",
                               Access, Open, LoaderPread, Pexit);
}

static char IsAssimilatedApe(int os, char *name, char **envp) {
  int fd;
  char *path;
  unsigned magic;
  char buf[4];
  struct LoaderPathPolicy ps = {0};
  if (!IsXnu())
    return 0;
  path = name;
  if ((fd = Open(path, O_RDONLY, 0, os)) < 0) {
    if (!(path = ResolveCommandPath(&ps, os, name, 0, GetEnv(envp, "PATH"),
                                Access)))
      return 0;
    fd = Open(path, O_RDONLY, 0, os);
  }
  if (fd < 0)
    return 0;
  if (LoaderPread(fd, buf, 4, 0, os) != 4) {
    LoaderClose(fd, os);
    return 0;
  }
  magic = READ32(buf);
  if (magic != MACHO_MAGIC_64) {
    LoaderClose(fd, os);
    return 0;
  }
  if (LoaderPread(fd, buf, 4, APE_PAYLOAD_OFFSET, os) != 4) {
    LoaderClose(fd, os);
    return 0;
  }
  LoaderClose(fd, os);
  return READ32(buf) == READ32("\177ELF");
}

static int HostPrepareLoader(struct LoaderWorkspace *loader, union ElfEhdrBuf *ebuf,
                             struct LoaderInputImage *img, struct LoaderEntry *ctx) {
  int rc;
  (void)loader;
  if (!ctx->assimilated)
    return 0;
  rc = LoaderPread(img->fd, ebuf->buf, sizeof(ebuf->ehdr), APE_PAYLOAD_OFFSET,
                   ctx->os);
  if (rc < 0) {
    return rc;
  } else if ((unsigned long)rc < sizeof(ebuf->ehdr)) {
    Pexit(ctx->os, img->exe, 0, "truncated assimilated ELF header");
  }
  ebuf->ehdr.e_phoff += APE_PAYLOAD_OFFSET;
  return 0;
}

static int DetectHostBootstrapEnv(long di, long **sp, char dl) {
  if (SupportsXnu() && dl == XNU)
    return XNU;
  if (SupportsFreebsd() && di) {
    *sp = (long *)di;
    return FREEBSD;
  }
  return 0;
}

static void ExtractHostEntryState(struct LoaderEntry *ctx, int os, long di, long *sp) {
  long *ap;
  __builtin_memset(ctx, 0, sizeof(*ctx));
  ctx->os = os;
  if (os == XNU) {
    ctx->argc = di;
    ctx->argv = (char **)(sp + 1);
    ctx->envp = ctx->argv + ctx->argc + 1;
    ctx->auxv = (long *)ctx->envp;
    while (*(char **)ctx->auxv)
      ++ctx->auxv;
    ++ctx->auxv;
    *ctx->auxv = 0;
  } else {
    ctx->argc = *sp;
    ctx->argv = (char **)(sp + 1);
    ap = sp + 1;
    while (*ap++) {
    }
    ctx->envp = (char **)ap;
    ctx->auxv = ap;
    for (;;) {
      if (!*ctx->auxv++) {
        break;
      }
    }
  }
  ctx->sp = sp;
}

static void FinalizeHostEntryState(struct LoaderEntry *ctx,
                              const struct LoaderOps *ops) {
  long *ap;
  int os = ctx->os;
  if (SupportsOpenbsd() && !os && !ctx->auxv[0])
    os = OPENBSD;
  ctx->pagesz = 0;
  for (ap = ctx->auxv; ap[0]; ap += 2) {
    if (ap[0] == AT_PAGESZ) {
      ctx->pagesz = ap[1];
    } else if (SupportsNetbsd() && !os && ap[0] == AT_EXECFN_NETBSD) {
      os = NETBSD;
    } else if (SupportsLinux() && ap[0] == AT_FLAGS) {
      ctx->literally = !!(ap[1] & AT_FLAGS_PRESERVE_ARGV0);
    }
  }
  if (!ctx->pagesz)
    ctx->pagesz = 4096;
  ctx->endp = ap + 1;
  if (!os)
    os = LINUX;
  ctx->os = os;
  ctx->assimilated = ops->is_assimilated(ctx->os, ctx->argv[0], ctx->envp);
}

__attribute__((__noreturn__)) static void HostElfHandoff(
    struct LoaderEntry *ctx, const struct ElfPipelineOps *elf,
    struct LoaderInputImage *img, struct MappingOps *mapping,
    struct ElfView *loaded, struct ElfMapState *map) {
  int found_code;
  long code, codesize;
  unsigned long i;
  (void)elf;
  (void)mapping;

  code = 0;
  codesize = 0;
  found_code = 0;
  for (i = 0; i < loaded->ehdr->e_phnum; ++i) {
    if (loaded->phdr[i].p_type != PT_LOAD)
      continue;
    if (loaded->phdr[i].p_flags & PF_X) {
      if (!found_code) {
        code = loaded->phdr[i].p_vaddr;
        codesize = loaded->phdr[i].p_filesz;
        found_code = 1;
      }
    }
  }
  Msyscall(map->dynbase + code, codesize, ctx->os);
  {
    long entry = ComputeEntry(loaded->ehdr, map->dynbase, map->virtmin,
                              ctx->os == XNU);
    void *syslib_ptr = HostSyslibPointer(ctx);
    Launch(ctx->os == FREEBSD ? ctx->sp : 0, entry, img->exe, ctx->os, ctx->sp,
           syslib_ptr);
  }
}

static const struct ElfPipelineOps kHostElfPipelineAmd64 = {
    .expect_machine = EM_NEXGEN32E,
    .init_mapping = InitHostMapping,
    .init_load = InitHostElfLoadPolicy,
    .prepare_auxv = PrepareHostAuxv,
    .handoff = HostElfHandoff,
};

static const struct ElfPipelineOps kHostElfPipelineArm64 = {
    .expect_machine = EM_AARCH64,
    .init_mapping = InitHostMapping,
    .init_load = InitHostElfLoadPolicy,
    .prepare_auxv = PrepareHostAuxv,
    .handoff = HostElfHandoff,
};

__attribute__((__noreturn__)) static void ShowUsage(int os, int fd, int rc) {
  Print(os, fd,
        "NAME\n"
        "\n"
        "  actually portable executable loader version " APE_VERSION_STR "\n"
        "  copyrights 2024 justine alexandra roberts tunney\n"
        "  https://justine.lol/ape.html\n"
        "\n"
        "USAGE\n"
        "\n"
        "  ape   PROG [ARGV1,ARGV2,...]\n"
        "  ape - PROG [ARGV0,ARGV1,...]\n"
        "\n",
        0l);
  Exit(rc, os);
}

EXTERN_C __attribute__((__noreturn__)) void ApeLoader(long di, long *sp,
                                                      char dl) {
  struct LoaderOps loader_ops;
  struct LoaderEntryPolicy cfg;
  struct LoaderEntry ctx;
  int n;
  int os;
  struct LoaderWorkspace *M;
  union ElfEhdrBuf *ebuf;

  __builtin_memset(&cfg, 0, sizeof(cfg));
  os = DetectHostBootstrapEnv(di, &sp, dl);
  ExtractHostEntryState(&ctx, os, di, sp);

  loader_ops = (struct LoaderOps){
      .os = os,
      .show_usage = ShowUsage,
      .open_payload = OpenPayloadHost,
      .is_assimilated = IsAssimilatedApe,
      .prepare_loader = HostPrepareLoader,
      .fail = DispatchLoaderFail,
      .elf = BuildTargetsAarch64() ? &kHostElfPipelineArm64 : &kHostElfPipelineAmd64,
      .usage = "host-generic",
  };

  FinalizeHostEntryState(&ctx, &loader_ops);
  loader_ops.os = ctx.os;

  /* allocate loader memory in program's arg block */
  n = sizeof(struct LoaderWorkspace);
  M = (struct LoaderWorkspace *)__builtin_alloca(n);
  cfg.assimilated_sets_prog0 = 1;
  cfg.reject_host_options = 1;
  ebuf = (union ElfEhdrBuf *)AlignAlloca16(
      __builtin_alloca(sizeof(union ElfEhdrBuf) + 15));
  RunLoaderEntry(&ctx, M, ebuf, &loader_ops, &cfg);
}
