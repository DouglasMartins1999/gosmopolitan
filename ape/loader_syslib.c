/* Unified APE loader core for phase4. */
#include "ape/loader_syslib.h"
#include "libc/dce.h"
#include "ape/ape.h"

#ifdef __cplusplus
#define EXTERN_C extern "C"
#else
#define EXTERN_C
#endif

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

#if defined(__APPLE__)
static struct Syslib g_syslib;
#endif

#if defined(__x86_64__)
__asm__(
".text\n"
".globl ____chkstk_darwin\n"
"____chkstk_darwin:\n"
"  ret\n"
".globl _XnuEntrypoint\n"
".globl _ElfEntrypoint\n"
"_XnuEntrypoint:\n"
"  mov $8,%dl\n"
"  leaq -8(%rsi), %rsi\n"
"  movq %rdi, (%rsi)\n"
"_ElfEntrypoint:\n"
"  cmp $8,%dl\n"
"  je 1f\n"
"  mov %rsp,%rsi\n"
"1:\n"
"  andq $-16,%rsp\n"
"  call _ApeLoader\n"
".globl _Launch\n"
"_Launch:\n"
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
".globl _SystemCall\n"
"_SystemCall:\n"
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
#define AT_FLAGS                    8
#define AT_FLAGS_PRESERVE_ARGV0_BIT 0
#define AT_FLAGS_PRESERVE_ARGV0     (1 << AT_FLAGS_PRESERVE_ARGV0_BIT)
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

struct LoadPlan {
  int found_entry;
  unsigned long virtmin;
  unsigned long virtmax;
};

struct PayloadImage {
  int fd;
  int rc;
  char *exe;
  char *pe;
};

struct HostEnv {
  int os;
  int literally;
  int assimilated;
  unsigned long pagesz;
};

struct EntryCtx {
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

struct RunCtx {
  struct ApeLoader *loader;
  union ElfEhdrBuf *ebuf;
  struct PayloadImage img;
  long *sp;
  long *auxv;
};

struct PathSearcher {
  int os;
  int literally;
  int indirect;
  const char *name;
  const char *syspath;
  unsigned long namelen;
  char path[PATH_MAX];
};

struct ApeLoader {
  union ElfPhdrBuf phdr;
  struct PathSearcher ps;
  char path[PATH_MAX];
  char rando[16];
};

struct LoaderOps {
  int os;
  void (*show_usage)(const struct LoaderOps *ops, int fd, int rc);
  struct PayloadImage (*open_payload)(struct PathSearcher *ps,
                                      union ElfEhdrBuf *ebuf, char *prog,
                                      char **envp, int os);
  char (*is_assimilated)(int os, char *name, char **envp);
  int (*prepare_loader)(struct ApeLoader *loader, union ElfEhdrBuf *ebuf,
                        struct PayloadImage *img, struct EntryCtx *ctx);
  const char *(*run_payload)(struct ApeLoader *loader, union ElfEhdrBuf *ebuf,
                             struct PayloadImage *img, struct EntryCtx *ctx);
  void (*fail)(const struct LoaderOps *ops, char *exe, long rc,
               const char *reason);
  const char *usage;
};

#if defined(__aarch64__)
static const char *TryElf(struct ApeLoader *M, union ElfEhdrBuf *ebuf,
                          char *exe, int fd, long *sp, long *auxv,
                          char *execfn);
#else
static const char *TryElf(struct ApeLoader *M, union ElfEhdrBuf *ebuf,
                          char *exe, int fd, long *sp, long *auxv,
                          unsigned long pagesz, int os);
#endif

struct SegmentMap {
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

static unsigned long StrLen(const char *s) {
  unsigned long n = 0;
  while (*s++)
    ++n;
  return n;
}

static int StrCmp(const char *l, const char *r) {
  unsigned long i = 0;
  while (l[i] == r[i] && r[i])
    ++i;
  return (l[i] & 255) - (r[i] & 255);
}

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

static void InitLoadPlan(struct LoadPlan *plan) {
  plan->found_entry = 0;
  plan->virtmin = (unsigned long)-1;
  plan->virtmax = 0;
}

static const char *AnalyzeLoadSegments(struct LoadPlan *plan,
                                       struct ElfEhdr *e,
                                       struct ElfPhdr *p,
                                       unsigned long pagesz,
                                       int forbid_wx,
                                       const char *modulo_msg) {
  unsigned long a, b, c, d, i, j;
  InitLoadPlan(plan);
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

static void InitEntryCtx(struct EntryCtx *ctx) {
  __builtin_memset(ctx, 0, sizeof(*ctx));
}

static void FinalizeEntryPagesz(struct EntryCtx *ctx, unsigned long fallback) {
  if (!ctx->pagesz)
    ctx->pagesz = fallback;
}

static void CloneEntryStack(struct EntryCtx *ctx, long *sp2) {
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

static void CloneHostEntryStack(struct EntryCtx *ctx, long *sp2) {
  unsigned long n;
  n = (ctx->endp - ctx->sp + 1) * sizeof(long);
  TouchPages(sp2, n, ctx->pagesz);
  __builtin_memmove(sp2, ctx->sp, (ctx->endp - ctx->sp) * sizeof(long));
  ctx->argv = (char **)(sp2 + 1);
  ctx->envp = (char **)(sp2 + 1 + ctx->argc + 1);
  ctx->auxv = sp2 + (ctx->auxv - ctx->sp);
  ctx->sp = sp2;
}

static void NormalizeLiteralArgs(struct EntryCtx *ctx, long delta) {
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

static int DecodeApeScriptElf(union ElfEhdrBuf *ebuf, char *pe) {
  int c;
  unsigned i;
  char *p;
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
      ebuf->buf[i++] = c;
      if (i >= sizeof(ebuf->buf))
        break;
    }
    if (i >= sizeof(ebuf->ehdr))
      return 1;
  }
  return 0;
}

static void NormalizeApeModeOrDie(struct EntryCtx *ctx, struct PathSearcher *ps,
                                  int indirect, const struct LoaderOps *ops) {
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
    return;
  }
  if (ctx->literally) {
    ps->literally = 1;
    ctx->prog = (char *)ctx->sp[2];
    ctx->argc = ctx->sp[0] - 2;
    ctx->sp[2] = ctx->argc;
    ctx->sp += 2;
    ctx->argv = (char **)(ctx->sp + 1);
    ctx->envp = (char **)(ctx->sp + 1 + ctx->argc + 1);
    ctx->auxv -= 2;
    return;
  }
  if (ctx->argc >= 3 && !StrCmp(ctx->argv[1], "-")) {
    ps->literally = 1;
    ctx->literally = 1;
    ctx->prog = (char *)ctx->sp[3];
    NormalizeLiteralArgs(ctx, 3);
    return;
  }
  if (ctx->argc < 2) {
    ops->show_usage(ops, 2, 1);
  }
  ctx->prog = (char *)ctx->sp[2];
  NormalizeLiteralArgs(ctx, 1);
}

static void HostNormalizeApeModeOrDie(struct EntryCtx *ctx,
                                      struct PathSearcher *ps,
                                      const struct LoaderOps *ops) {
  int rc;
  ps->literally = 0;
  if (ctx->assimilated) {
    ps->literally = 1;
    ctx->literally = 1;
    ctx->prog = ctx->argv[0];
    return;
  }
  if (ctx->literally) {
    ps->literally = 1;
    ctx->prog = (char *)ctx->sp[2];
    ctx->argc = ctx->sp[2] = ctx->sp[0] - 2;
    ctx->sp += 2;
    ctx->argv = (char **)(ctx->sp + 1);
    return;
  }
  if (ctx->argc >= 3 && !StrCmp(ctx->argv[1], "-")) {
    ps->literally = 1;
    ctx->literally = 1;
    ctx->prog = (char *)ctx->sp[3];
    ctx->argc = ctx->sp[3] = ctx->sp[0] - 3;
    ctx->sp += 3;
    ctx->argv = (char **)(ctx->sp + 1);
    return;
  }
  if (ctx->argc < 2) {
    ops->show_usage(ops, 2, 1);
  }
  if (ctx->argv[1][0] == '-') {
    rc = !((ctx->argv[1][1] == 'h' && !ctx->argv[1][2]) ||
           !StrCmp(ctx->argv[1] + 1, "-help"));
    ops->show_usage(ops, 1 + rc, rc);
  }
  ctx->prog = (char *)ctx->sp[2];
  ctx->argc = ctx->sp[1] = ctx->sp[0] - 1;
  ctx->sp += 1;
  ctx->argv = (char **)(ctx->sp + 1);
}

__attribute__((__noreturn__)) static void LoadProgramOrDie(
    struct EntryCtx *ctx, struct ApeLoader *loader, const struct LoaderOps *ops,
    union ElfEhdrBuf *ebuf) {
  int rc;
  struct PayloadImage img;
  img = ops->open_payload(&loader->ps, ebuf, ctx->prog, ctx->envp, ctx->os);
  if (ops->prepare_loader) {
    rc = ops->prepare_loader(loader, ebuf, &img, ctx);
    if (rc < 0)
      ops->fail(ops, img.exe, rc, "prepare loader");
  }
  ops->fail(ops, img.exe, 0, ops->run_payload(loader, ebuf, &img, ctx));
  __builtin_unreachable();
}

#if defined(__aarch64__)
static const char *RunParsedPayload(struct RunCtx *rc, char *execfn) {
  if (DecodeApeScriptElf(rc->ebuf, rc->img.pe))
    TryElf(rc->loader, rc->ebuf, rc->img.exe, rc->img.fd, rc->sp, rc->auxv,
           execfn);
  return TryElf(rc->loader, rc->ebuf, rc->img.exe, rc->img.fd, rc->sp,
                rc->auxv, execfn);
}
#else
static const char *RunParsedPayload(struct RunCtx *rc, unsigned long pagesz,
                                    int os) {
  if (DecodeApeScriptElf(rc->ebuf, rc->img.pe))
    TryElf(rc->loader, rc->ebuf, rc->img.exe, rc->img.fd, rc->sp, rc->auxv,
           pagesz, os);
  return TryElf(rc->loader, rc->ebuf, rc->img.exe, rc->img.fd, rc->sp,
                rc->auxv, pagesz, os);
}
#endif

#if defined(__aarch64__)
static const char *RunParsedPayloadArm64(struct ApeLoader *loader,
                                         union ElfEhdrBuf *ebuf,
                                         struct PayloadImage *img,
                                         struct EntryCtx *ctx) {
  struct RunCtx rc;
  rc.loader = loader;
  rc.ebuf = ebuf;
  rc.img = *img;
  rc.sp = ctx->sp;
  rc.auxv = ctx->auxv;
  return RunParsedPayload(&rc, ctx->execfn);
}
#else
static const char *RunParsedPayloadHost(struct ApeLoader *loader,
                                        union ElfEhdrBuf *ebuf,
                                        struct PayloadImage *img,
                                        struct EntryCtx *ctx) {
  struct RunCtx rc;
  rc.loader = loader;
  rc.ebuf = ebuf;
  rc.img = *img;
  rc.sp = ctx->sp;
  rc.auxv = ctx->auxv;
  return RunParsedPayload(&rc, ctx->pagesz, ctx->os);
}
#endif

static int GetSegmentMap(struct SegmentMap *m, struct ElfPhdr *ph,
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
  struct SegmentMap m;
  for (i = 0; i < e->e_phnum; ++i) {
    if (p[i].p_type != PT_LOAD)
      continue;
    if (GetSegmentMap(&m, &p[i], dynbase, virtmin, pagesz,
                      MAP_FIXED | MAP_PRIVATE, MAP_ANONYMOUS)) {
      if (exec_copy_fallback && (m.prot1 & PROT_EXEC)) {
        rc = ops->map(ops, m.addr, m.size, (m.prot1 = PROT_READ | PROT_WRITE),
                      MAP_PRIVATE | MAP_FIXED | MAP_ANONYMOUS, -1, 0);
        if (rc < 0)
          ops->fail(ops, exe, rc, "prog mmap anon");
        rc = ops->pread(ops, fd, m.addr, p[i].p_filesz, p[i].p_offset & -pagesz);
        if (rc != p[i].p_filesz)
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

static void AnalyzeLoadSegmentsOrDie(const struct MappingOps *ops,
                                     const char *exe,
                                     struct LoadPlan *plan,
                                     struct ElfEhdr *e,
                                     struct ElfPhdr *p,
                                     unsigned long pagesz,
                                     int forbid_wx,
                                     const char *modulo_msg) {
  const char *err;
  err = AnalyzeLoadSegments(plan, e, p, pagesz, forbid_wx, modulo_msg);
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

static int gosmo_posix_spawn(const struct GosmoSpawnReq *req) {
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
}

#if defined(__aarch64__)
/*-*- mode:c;indent-tabs-mode:nil;c-basic-offset:2;tab-width:8;coding:utf-8 -*-│
│ vi: set et ft=c ts=2 sts=2 sw=2 fenc=utf-8                               :vi │
╞══════════════════════════════════════════════════════════════════════════════╡
│ Copyright 2021 Justine Alexandra Roberts Tunney                              │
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
#include <assert.h>
#include <dispatch/dispatch.h>
#include <dlfcn.h>
#include <errno.h>
#include <fcntl.h>
#include <libkern/OSCacheControl.h>
#include <limits.h>
#include <pthread.h>
#include <semaphore.h>
#include <signal.h>
#include <spawn.h>
#include <stdarg.h>
#include <stdint.h>
#include <string.h>
#include <sys/mman.h>
#include <sys/random.h>
#include <sys/sysctl.h>
#include <sys/types.h>
#include <sys/uio.h>
#include <time.h>
#include <unistd.h>
#if defined(__arm64e__) && __has_include(<ptrauth.h>)
#include <ptrauth.h>
#endif
#include "ape/loader_syslib.h"

#define DARWIN_ARM64_PAGESZ 16384
/* maximum path size that cosmo can take */
#define PATHSIZE       (PATH_MAX < 1024 ? PATH_MAX : 1024)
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
#define R_AARCH64_RELATIVE          1027
#define EI_CLASS                    4
#define EI_DATA                     5
#define PF_X                        1
#define PF_W                        2
#define PF_R                        4
#define AT_PHDR                     3
#define AT_PHENT                    4
#define AT_PHNUM                    5
#define AT_PAGESZ                   6
#define AT_BASE                     7
#define AT_FLAGS                    8
#define AT_FLAGS_PRESERVE_ARGV0_BIT 0
#define AT_FLAGS_PRESERVE_ARGV0     (1 << AT_FLAGS_PRESERVE_ARGV0_BIT)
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

#define EF_APE_MODERN      0x101ca75
#define EF_APE_MODERN_MASK 0x1ffffff

#define AUXV_WORDS 31

/* from the xnu codebase */
#define _COMM_PAGE_START_ADDRESS      0x0000000FFFFFC000ul
#define _COMM_PAGE_APRR_SUPPORT       (_COMM_PAGE_START_ADDRESS + 0x10C)
#define _COMM_PAGE_APRR_WRITE_ENABLE  (_COMM_PAGE_START_ADDRESS + 0x110)
#define _COMM_PAGE_APRR_WRITE_DISABLE (_COMM_PAGE_START_ADDRESS + 0x118)

#define Min(X, Y) ((Y) > (X) ? (X) : (Y))
#define Max(X, Y) ((Y) < (X) ? (X) : (Y))

#if defined(__arm64e__) && __has_include(<ptrauth.h>)
#define STRIP_FN_PTR(F) __builtin_ptrauth_strip((void *)(F), ptrauth_key_function_pointer)
#else
#define STRIP_FN_PTR(F) ((void *)(F))
#endif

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

static void Emit(const char *s) {
  write(2, s, StrLen(s));
}

static long Print(int fd, const char *s, ...) {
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
  return write(fd, b, n);
}

static int GetIndirectOffset(const char *arg0) {
  char *tail = strrchr(arg0, '.');
  if (tail && !StrCmp(tail + 1, "ape")) {
    return tail - arg0;
  }
  return 0;
}

static void Perror(const char *thing, long rc, const char *reason) {
  char ibuf[21];
  ibuf[0] = 0;
  if (rc)
    Itoa(ibuf, -rc);
  Print(2, "ape error: ", thing, ": ", reason, rc ? " failed w/ errno " : "",
        ibuf, "\n", 0l);
}

__attribute__((__noreturn__)) static void Pexit(const char *c, int failed,
                                                const char *s) {
  Perror(c, failed, s);
  _exit(127);
}

static char AccessCommand(struct PathSearcher *ps, unsigned long pathlen) {
  if (pathlen + 1 + ps->namelen + 1 > sizeof(ps->path)) {
    return 0;
  }
  if (pathlen && ps->path[pathlen - 1] != '/')
    ps->path[pathlen++] = '/';
  memmove(ps->path + pathlen, ps->name, ps->namelen);
  ps->path[pathlen + ps->namelen] = 0;
  return !access(ps->path, X_OK);
}

static char SearchPath(struct PathSearcher *ps) {
  const char *p;
  unsigned long i;
  for (p = ps->syspath;;) {
    for (i = 0; p[i] && p[i] != ':'; ++i) {
      if (i < sizeof(ps->path)) {
        ps->path[i] = p[i];
      }
    }
    if (AccessCommand(ps, i)) {
      return 1;
    } else if (p[i] == ':') {
      p += i + 1;
    } else {
      return 0;
    }
  }
}

static char FindCommand(struct PathSearcher *ps) {
  ps->path[0] = 0;

  /* paths are always 100% taken literally when a slash exists
       $ ape foo/bar.com arg1 arg2
     we don't run files in the current directory
       $ ape foo.com arg1 arg2
     unless $PATH has an empty string entry, e.g.
       $ expert PATH=":/bin"
       $ ape foo.com arg1 arg2
     however we will execute this
       $ ape - foo.com foo.com arg1 arg2
     because cosmo's execve needs it */
  if (ps->literally || memchr(ps->name, '/', ps->namelen)) {
    return AccessCommand(ps, 0);
  }

  /* otherwise search for name on $PATH */
  return SearchPath(ps);
}

static char *Commandv(struct PathSearcher *ps, const char *name,
                      const char *syspath) {
  ps->syspath = syspath ? syspath : "/bin:/usr/local/bin:/usr/bin";
  ps->name = name;
  if (!(ps->namelen = ps->indirect ? ps->indirect : StrLen(ps->name)))
    return 0;
  if (ps->namelen + 1 > sizeof(ps->path))
    return 0;
  if (ps->literally || memchr(ps->name, '/', ps->namelen)) {
    __builtin_memmove(ps->path, ps->name, ps->namelen);
    ps->path[ps->namelen] = 0;
    return ps->path;
  }
  if (FindCommand(ps)) {
    return ps->path;
  } else {
    return 0;
  }
}

static void pthread_jit_write_protect_np_workaround(int enabled) {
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
  Pexit("ape", 0, "failed to set jit write protection");
}

__attribute__((__noinline__)) static long sysret(long rc) {
  return rc == -1 ? -errno : rc;
}

static long sys_fork(void) {
  return sysret(fork());
}

static long sys_close(int fd) {
  return sysret(close(fd));
}

static long sys_raise(int sig) {
  return sysret(raise(sig));
}

static int sys_pthread_key_create(pthread_key_t *key, void (*destructor)(void *)) {
  return pthread_key_create(key, destructor);
}

static int sys_pthread_setspecific(pthread_key_t key, const void *value) {
  return pthread_setspecific(key, value);
}

static long sys_pipe(int pfds[2]) {
  return sysret(pipe(pfds));
}

static long sys_munmap(void *addr, size_t size) {
  return sysret(munmap(addr, size));
}

static long sys_read(int fd, void *data, size_t size) {
  return sysret(read(fd, data, size));
}

static long sys_mprotect(void *data, size_t size, int prot) {
  return sysret(mprotect(data, size, prot));
}

static long sys_sigaltstack(const stack_t *ss, stack_t *oss) {
  return sysret(sigaltstack(ss, oss));
}

static long sys_getentropy(void *buf, size_t buflen) {
  return sysret(getentropy(buf, buflen));
}

static long sys_sem_open(const char *name, int oflags, mode_t mode,
                         unsigned value) {
  return sysret((long)sem_open(name, oflags, mode, value));
}

static long sys_sem_unlink(const char *name) {
  return sysret(sem_unlink(name));
}

static long sys_sem_close(sem_t *sem) {
  return sysret(sem_close(sem));
}

static long sys_sem_post(sem_t *sem) {
  return sysret(sem_post(sem));
}

static long sys_sem_wait(sem_t *sem) {
  return sysret(sem_wait(sem));
}

static long sys_sem_trywait(sem_t *sem) {
  return sysret(sem_trywait(sem));
}

static long sys_getrlimit(int which, struct rlimit *rlim) {
  return sysret(getrlimit(which, rlim));
}

static long sys_setrlimit(int which, const struct rlimit *rlim) {
  return sysret(setrlimit(which, rlim));
}

static long sys_write(int fd, const void *data, size_t size) {
  return sysret(write(fd, data, size));
}

static long sys_clock_gettime(int clock, struct timespec *ts) {
  return sysret(clock_gettime((clockid_t)clock, ts));
}

static long sys_openat(int fd, const char *path, int flags, int mode) {
  return sysret(openat(fd, path, flags, mode));
}

static long sys_nanosleep(const struct timespec *req, struct timespec *rem) {
  return sysret(nanosleep(req, rem));
}

static long sys_mmap(void *addr, size_t size, int prot, int flags, int fd,
                     off_t off) {
  return sysret((long)mmap(addr, size, prot, flags, fd, off));
}

static long sys_sigaction(int sig, const struct sigaction *act,
                          struct sigaction *oact) {
  return sysret(sigaction(sig, act, oact));
}

static long sys_pselect(int nfds, fd_set *readfds, fd_set *writefds,
                        fd_set *errorfds, const struct timespec *timeout,
                        const sigset_t *sigmask) {
  return sysret(pselect(nfds, readfds, writefds, errorfds, timeout, sigmask));
}

static long sys_sysctl(int *name, u_int namelen, void *oldp, size_t *oldlenp,
                       void *newp, size_t newlen) {
  return sysret(sysctl(name, namelen, oldp, oldlenp, newp, newlen));
}

static long sys_sysctlbyname(const char *name, void *oldp, size_t *oldlenp,
                             void *newp, size_t newlen) {
  return sysret(sysctlbyname(name, oldp, oldlenp, newp, newlen));
}

static long sys_sysctlnametomib(const char *name, int *mibp, size_t *sizep) {
  return sysret(sysctlnametomib(name, mibp, sizep));
}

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

static void InitDarwinSyslib(struct Syslib *syslib) {
  InitSyslibFromFields(syslib, &(struct SyslibInit){
                                   .fork = (long)sys_fork,
                                   .pipe = (long)sys_pipe,
                                   .clock_gettime = (long)STRIP_FN_PTR(clock_gettime),
                                   .nanosleep = (long)STRIP_FN_PTR(nanosleep),
                                   .mmap = (long)sys_mmap,
                                   .jitSupported = (long)STRIP_FN_PTR(pthread_jit_write_protect_supported_np),
                                   .jitProtect = (long)pthread_jit_write_protect_np_workaround,
                                   .icacheInv = (long)sys_icache_invalidate,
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

static struct PayloadImage OpenPayloadDarwin(struct PathSearcher *ps,
                                             union ElfEhdrBuf *ebuf,
                                             char *prog, char **envp, int os) {
  (void)os;
  struct PayloadImage img;
  img.exe = Commandv(ps, prog, GetEnv(envp, "PATH"));
  if (!img.exe) {
    Pexit(prog, 0, "not found (maybe chmod +x)");
  }
  img.fd = sys_openat(AT_FDCWD, img.exe, O_RDONLY, 0);
  if (img.fd < 0) {
    Pexit(img.exe, img.fd, "open");
  }
  img.rc = sys_read(img.fd, ebuf->buf, sizeof(ebuf->buf));
  if (img.rc < 0) {
    Pexit(img.exe, img.rc, "read");
  }
  if ((unsigned long)img.rc < sizeof(ebuf->ehdr)) {
    Pexit(img.exe, 0, "too small");
  }
  img.pe = ebuf->buf + img.rc;
  return img;
}

static long DarwinMapOp(const struct MappingOps *ops, void *addr,
                        unsigned long size, int prot, int flags, int fd,
                        long off) {
  (void)ops;
  return sys_mmap(addr, size, prot, flags, fd, off);
}

static long DarwinProtectOp(const struct MappingOps *ops, void *addr,
                            unsigned long size, int prot) {
  (void)ops;
  return sys_mprotect(addr, size, prot);
}

static long DarwinPreadOp(const struct MappingOps *ops, int fd, void *data,
                          unsigned long size, long off) {
  (void)ops;
  return pread(fd, data, size, off);
}

static long DarwinCloseOp(const struct MappingOps *ops, int fd) {
  (void)ops;
  return close(fd);
}

static void DarwinFailOp(const struct MappingOps *ops, const char *exe, long rc,
                         const char *reason) {
  (void)ops;
  Pexit(exe, rc, reason);
}

static void DarwinLoaderFail(const struct LoaderOps *ops, char *exe, long rc,
                             const char *reason) {
  (void)ops;
  Pexit(exe, rc, reason);
}

static void DarwinShowUsage(const struct LoaderOps *ops, int fd, int rc) {
  (void)ops;
  if (fd == 2) {
    Emit("usage: ape   PROG [ARGV1,ARGV2,...]\n"
         "       ape - PROG [ARGV0,ARGV1,...]\n"
         "         PROG.ape [ARGV1,ARGV2,...]\n"
         "actually portable executable loader silicon 1.10\n"
         "copyrights 2023 justine alexandra roberts tunney\n"
         "https://justine.lol/ape.html\n");
  }
  _exit(rc);
}

static int DarwinPrepareLoader(struct ApeLoader *loader, union ElfEhdrBuf *ebuf,
                               struct PayloadImage *img,
                               struct EntryCtx *ctx) {
  int rc;
  (void)ebuf;
  (void)img;
  (void)ctx;
  rc = sys_getentropy(loader->rando, sizeof(loader->rando));
  return rc < 0 ? rc : 0;
}

extern __attribute__((__noreturn__)) void JumpToPayload(
    long *stack, char *path, unsigned long entry, struct Syslib *syslib);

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

__attribute__((__noreturn__)) static void Spawn(const char *exe, int fd,
                                                long *sp, struct ElfEhdr *e,
                                                struct ElfPhdr *p, char *path) {
  static const struct MappingOps ops = {
      .os = 0,
      .pread = DarwinPreadOp,
      .map = DarwinMapOp,
      .protect = DarwinProtectOp,
      .close = DarwinCloseOp,
      .fail = DarwinFailOp,
  };
  unsigned long dynbase;
  unsigned long entry;
  unsigned long virtmin, virtmax;
  struct LoadPlan plan;

  AnalyzeLoadSegmentsOrDie(&ops, exe, &plan, e, p, DARWIN_ARM64_PAGESZ, 1,
                           "ELF p_vaddr incongruent w/ p_offset modulo 16384");
  virtmin = plan.virtmin;
  virtmax = plan.virtmax;

  dynbase = ReserveDynbase(&ops, exe, e, virtmin, virtmax, DARWIN_ARM64_PAGESZ,
                           0, 0);
  MapLoadSegments(&ops, exe, fd, e, p, dynbase, virtmin, DARWIN_ARM64_PAGESZ,
                  1);

  if (e->e_type == ET_DYN && dynbase != virtmin) {
    ApplyReadOnlyRelocsOrDie(&ops, exe, e, p, dynbase, virtmin,
                             DARWIN_ARM64_PAGESZ,
                             R_AARCH64_RELATIVE, sizeof(struct Elf64_Rela));
  }

  ops.close(&ops, fd);

  entry = ComputeEntry(e, dynbase, virtmin, 0);
  JumpToPayload(sp, path, entry, &g_syslib);
}

static const char *TryElf(struct ApeLoader *M, union ElfEhdrBuf *ebuf,
                          char *exe, int fd, long *sp, long *auxv,
                          char *execfn) {
  long i, rc;
  unsigned size;
  struct ElfEhdr *e;
  struct ElfPhdr *p;

  /* validate elf header */
  e = &ebuf->ehdr;
  if (READ32(ebuf->buf) != READ32("\177ELF")) {
    return "didn't embed ELF magic";
  }
  if (e->e_ident[EI_CLASS] == ELFCLASS32) {
    return "32-bit ELF isn't supported";
  }
  if (e->e_type != ET_EXEC && e->e_type != ET_DYN) {
    return "ELF not ET_EXEC or ET_DYN";
  }
  if (e->e_machine != EM_AARCH64) {
    return "couldn't find ELF header with ARM64 machine type";
  }
  if ((e->e_flags & EF_APE_MODERN_MASK) != EF_APE_MODERN && sp[0] > 0) {
    /* change argv[0] to resolved path for older binaries */
    ((char **)(sp + 1))[0] = exe;
  }
  if (e->e_phentsize != sizeof(struct ElfPhdr)) {
    Pexit(exe, 0, "e_phentsize is wrong");
  }
  size = e->e_phnum;
  if ((size *= sizeof(struct ElfPhdr)) > sizeof(M->phdr.buf)) {
    Pexit(exe, 0, "too many ELF program headers");
  }

  /* read program headers */
  rc = pread(fd, M->phdr.buf, size, ebuf->ehdr.e_phoff);
  if (rc < 0)
    return "failed to read ELF program headers";
  if (rc != size)
    return "truncated read of ELF program headers";

  p = &M->phdr.phdr;

  /* PT_INTERP and PT_DYNAMIC are allowed for PIE builds. */

  NormalizePhdrs(p, &e->e_phnum, DARWIN_ARM64_PAGESZ);

  /* simulate linux auxiliary values */
  auxv[0] = AT_PHDR;
  auxv[1] = (long)&M->phdr.phdr;
  auxv[2] = AT_PHENT;
  auxv[3] = ebuf->ehdr.e_phentsize;
  auxv[4] = AT_PHNUM;
  auxv[5] = ebuf->ehdr.e_phnum;
  auxv[6] = AT_ENTRY;
  auxv[7] = ebuf->ehdr.e_entry;
  auxv[8] = AT_PAGESZ;
  auxv[9] = DARWIN_ARM64_PAGESZ;
  auxv[10] = AT_FLAGS;
  auxv[11] = M->ps.literally ? AT_FLAGS_PRESERVE_ARGV0 : 0;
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
  auxv[25] = issetugid();
  auxv[26] = AT_RANDOM;
  auxv[27] = (long)M->rando;
  auxv[28] = AT_EXECFN;
  auxv[29] = (long)execfn;
  auxv[30] = 0;

  /* we're now ready to load */
  Spawn(exe, fd, sp, e, p, M->ps.path);
}

int main(int argc, char **argv, char **envp) {
  static const struct LoaderOps ops = {
      .os = 0,
      .show_usage = DarwinShowUsage,
      .open_payload = OpenPayloadDarwin,
      .is_assimilated = 0,
      .prepare_loader = DarwinPrepareLoader,
      .run_payload = RunParsedPayloadArm64,
      .fail = DarwinLoaderFail,
      .usage = "darwin-arm64",
  };
  struct EntryCtx ctx;
  unsigned i;
  struct ApeLoader *M;
  long *sp2;
  union ElfEhdrBuf *ebuf;
  unsigned long stack_n;

  /* allocate loader memory in program's arg block */
  M = (struct ApeLoader *)__builtin_alloca(sizeof(struct ApeLoader));
  InitEntryCtx(&ctx);

  /* expose apple libs */
  InitDarwinSyslib(&g_syslib);

  /* getenv("_") is close enough to at_execfn */
  for (i = 0; envp[i]; ++i) {
    if (envp[i][0] == '_' && envp[i][1] == '=') {
      ctx.execfn = envp[i] + 2;
    }
  }
  ctx.prog = GetEnv(envp + i + 1, "executable_path");
  if (!ctx.execfn)
    ctx.execfn = ctx.prog;

  /* sneak the system five abi back out of args */
  ctx.argc = argc;
  ctx.argv = argv;
  ctx.envp = envp;
  ctx.pagesz = DARWIN_ARM64_PAGESZ;
  ctx.sp = (long *)(argv - 1);
  ctx.auxv = (long *)(envp + i + 1);
  ctx.copy_endp = ctx.auxv;
  ctx.endp = ctx.auxv + AUXV_WORDS + 1;
  stack_n = (ctx.endp - ctx.sp + 1) * sizeof(long);
  sp2 = AlignAlloca16(__builtin_alloca(stack_n + 15));
  CloneEntryStack(&ctx, sp2);
  M->ps.indirect = GetIndirectOffset(ctx.prog);
  NormalizeApeModeOrDie(&ctx, &M->ps, M->ps.indirect, &ops);
  ebuf = (union ElfEhdrBuf *)AlignAlloca16(
      __builtin_alloca(sizeof(union ElfEhdrBuf) + 15));
  TouchPages(ebuf, sizeof(union ElfEhdrBuf), ctx.pagesz);
  LoadProgramOrDie(&ctx, M, &ops, ebuf);
}

#else
/*-*- mode:c;indent-tabs-mode:nil;c-basic-offset:2;tab-width:8;coding:utf-8 -*-│
│ vi: set et ft=c ts=2 sts=2 sw=2 fenc=utf-8                               :vi │
╞══════════════════════════════════════════════════════════════════════════════╡
│ Copyright 2021 Justine Alexandra Roberts Tunney                              │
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


/**
 * @fileoverview APE Loader for GNU/Systemd/XNU/FreeBSD/NetBSD/OpenBSD
 *
 * We recommend using the normal APE design, where binaries assimilate
 * themselves once by self-modifying the first 64 bytes. If that can't
 * meet your requirements then we provide an excellent alternative.
 *
 *     m=tiny
 *     make -j8 MODE=$m o/$m/ape o/$m/examples/printargs.com
 *     o/$m/ape/ape.elf o/$m/examples/printargs.com
 *
 * This is an embeddable Actually Portable Executable interpreter. The
 * `ape/ape.S` bootloader embeds this binary inside each binary that's
 * linked using `$(APE_NO_MODIFY_SELF)` so it is an automated seamless
 * process. the shell script at the top of the .COM files will copy it
 * to `${TMPDIR:-${HOME:-.}}/.ape` and call execve(). It's a zero copy
 * operation in praxis since this payload uses mmap() to load the rest
 * of your executable the same way the kernel does, based on ELF phdrs
 * which are located in accordance with the first sh printf statement.
 *
 * APE executables will look for this program on the system path first
 * so your APE loader may be installed to your system as follows:
 *
 *     m=tiny
 *     make -j8 MODE=$m o/$m/ape/ape.elf
 *     sudo cp o/$m/ape/ape.elf /usr/bin/ape
 *
 * For Mac OS X systems you should install the `ape.macho` executable:
 *
 *     sudo cp o/$m/ape/ape.macho /usr/bin/ape
 *
 * Your APE loader may be used as a shebang interpreter by doing this:
 *
 *     #!/usr/bin/ape python.com
 *     # -*- python -*-
 *     print("hello world")
 *
 * However you won't need to do that, if your APE Loader is registered
 * as a binfmt_misc interpreter. You can do that as follows with root:
 *
 *     sudo cp -f o/$m/ape/ape.elf /usr/bin
 *     f=/proc/sys/fs/binfmt_misc/register
 *     sudo sh -c "echo ':APE:M::MZqFpD::/usr/bin/ape:' >$f"
 *
 * If the register file doesn't exist on your Linux machine then you'd
 * load it using the following commands:
 *
 *     sudo modprobe binfmt_misc
 *     sudo mount -t binfmt_misc none /proc/sys/fs/binfmt_misc
 *
 * You should now experience a performance boost, and you can also now
 * use the regular shebang form:
 *
 *     #!/usr/bin/python.com
 *     # -*- python -*-
 *     print("hello world")
 *
 * @note this can probably be used as a binfmt_misc interpreter
 */

#define LINUX   1
#define XNU     8
#define OPENBSD 16
#define FREEBSD 32
#define NETBSD  64

#ifndef MIN
#endif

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

#ifdef __aarch64__
#define IsAarch64() 1
#else
#define IsAarch64() 0
#endif

#ifdef __cplusplus
#define EXTERN_C extern "C"
#else
#define EXTERN_C
#endif

#define EM_NEXGEN32E                62
#define EM_AARCH64                  183
#define AT_PAGESZ                   6
#define AT_EXECFN_LINUX             31
#define AT_EXECFN_NETBSD            2014
#define XCR0_SSE                    2
#define XCR0_AVX                    4
#define PR_SET_MM                   35
#define PR_SET_MM_EXE_FILE          13
#define R_X86_64_RELATIVE           8
#define APE_PAYLOAD_OFFSET          131072
#define MACHO_MAGIC_64              0xFEEDFACF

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
    if (IsAarch64()) {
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

static int Close(int fd, int os) {
  int numba;
  if (IsLinux()) {
    if (IsAarch64()) {
      numba = 57;
    } else {
      numba = 3;
    }
  } else {
    numba = 6;
  }
  return CallSystem(fd, 0, 0, 0, 0, 0, 0, numba, os);
}

static long Pread(int fd, void *data, unsigned long size, long off, int os) {
  long numba;
  if (IsLinux()) {
    if (IsAarch64()) {
      numba = 0x043;
    } else {
      numba = 0x011;
    }
  } else if (IsXnu()) {
    numba = 0x2000099;
  } else if (IsFreebsd()) {
    numba = 0x1db;
  } else if (IsOpenbsd()) {
    numba = 0x0a9; /* OpenBSD v7.3+ */
  } else if (IsNetbsd()) {
    numba = 0x0ad;
  } else {
    __builtin_unreachable();
  }
  return SystemCall(fd, (long)data, size, off, off, 0, 0, numba);
}

static long Write(int fd, const void *data, unsigned long size, int os) {
  int numba;
  if (IsLinux()) {
    if (IsAarch64()) {
      numba = 64;
    } else {
      numba = 1;
    }
  } else {
    numba = 4;
  }
  return CallSystem(fd, (long)data, size, 0, 0, 0, 0, numba, os);
}

#if defined(__APPLE__) && defined(__x86_64__)
static void InitSyslib(void) {
  void *h;
  __builtin_memset(&g_syslib, 0, sizeof(g_syslib));
  g_syslib.magic = SYSLIB_MAGIC;
  g_syslib.version = SYSLIB_VERSION;
  h = dlopen("/usr/lib/libSystem.B.dylib", RTLD_LAZY);
  if (!h) {
    const char msg[] = "ape: dlopen(libSystem) failed\n";
    Write(2, msg, sizeof(msg) - 1, XNU);
    return;
  }
#define RESOLVE(field, name) g_syslib.field = (long)dlsym(h, name)
  RESOLVE(fork, "fork");
  RESOLVE(pipe, "pipe");
  RESOLVE(clock_gettime, "clock_gettime");
  RESOLVE(nanosleep, "nanosleep");
  RESOLVE(mmap, "mmap");
  RESOLVE(jitSupported, "pthread_jit_write_protect_supported_np");
  RESOLVE(jitProtect, "pthread_jit_write_protect_np");
  RESOLVE(icacheInv, "sys_icache_invalidate");
  RESOLVE(pthread_create, "pthread_create");
  RESOLVE(pthread_exit, "pthread_exit");
  RESOLVE(pthread_kill, "pthread_kill");
  RESOLVE(pthread_sigmask, "pthread_sigmask");
  RESOLVE(pthread_setname, "pthread_setname_np");
  RESOLVE(dispatch_sem_create, "dispatch_semaphore_create");
  RESOLVE(dispatch_sem_signal, "dispatch_semaphore_signal");
  RESOLVE(dispatch_sem_wait, "dispatch_semaphore_wait");
  RESOLVE(dispatch_walltime, "dispatch_walltime");
  RESOLVE(pthread_self, "pthread_self");
  RESOLVE(dispatch_release, "dispatch_release");
  RESOLVE(raise, "raise");
  RESOLVE(pthread_join, "pthread_join");
  RESOLVE(pthread_yield, "pthread_yield_np");
  g_syslib.pthread_stack_min = PTHREAD_STACK_MIN;
  g_syslib.sizeof_pthread_attr = sizeof(pthread_attr_t);
  RESOLVE(pthread_attr_init, "pthread_attr_init");
  RESOLVE(pthread_attr_destroy, "pthread_attr_destroy");
  RESOLVE(pthread_attr_setstacksize, "pthread_attr_setstacksize");
  RESOLVE(pthread_attr_setguardsize, "pthread_attr_setguardsize");
  RESOLVE(exit, "exit");
  RESOLVE(close, "close");
  RESOLVE(munmap, "munmap");
  RESOLVE(openat, "openat");
  RESOLVE(write, "write");
  RESOLVE(read, "read");
  RESOLVE(sigaction, "sigaction");
  RESOLVE(pselect, "pselect");
  RESOLVE(mprotect, "mprotect");
  RESOLVE(sigaltstack, "sigaltstack");
  RESOLVE(getentropy, "getentropy");
  RESOLVE(sem_open, "sem_open");
  RESOLVE(sem_unlink, "sem_unlink");
  RESOLVE(sem_close, "sem_close");
  RESOLVE(sem_post, "sem_post");
  RESOLVE(sem_wait, "sem_wait");
  RESOLVE(sem_trywait, "sem_trywait");
  RESOLVE(getrlimit, "getrlimit");
  RESOLVE(setrlimit, "setrlimit");
  g_syslib.dlopen = (long)dlopen;
  g_syslib.dlsym = (long)dlsym;
  g_syslib.dlclose = (long)dlclose;
  g_syslib.dlerror = (long)dlerror;
  RESOLVE(pthread_cpu_number_np, "pthread_cpu_number_np");
  RESOLVE(sysctl, "sysctl");
  RESOLVE(sysctlbyname, "sysctlbyname");
  RESOLVE(sysctlnametomib, "sysctlnametomib");
  RESOLVE(posix_spawn, "posix_spawn");
  RESOLVE(posix_spawn_file_actions_init, "posix_spawn_file_actions_init");
  RESOLVE(posix_spawn_file_actions_destroy, "posix_spawn_file_actions_destroy");
  RESOLVE(posix_spawn_file_actions_addclose,
          "posix_spawn_file_actions_addclose");
  RESOLVE(posix_spawn_file_actions_adddup2,
          "posix_spawn_file_actions_adddup2");
  RESOLVE(posix_spawn_file_actions_addchdir_np,
          "posix_spawn_file_actions_addchdir_np");
  g_syslib.sizeof_posix_spawn_file_actions =
      sizeof(posix_spawn_file_actions_t);
  g_syslib.gosmo_posix_spawn = (long)gosmo_posix_spawn;
  RESOLVE(pthread_key_create, "pthread_key_create");
  RESOLVE(pthread_setspecific, "pthread_setspecific");
  RESOLVE(pthread_mutex_init, "pthread_mutex_init");
  RESOLVE(pthread_mutex_lock, "pthread_mutex_lock");
  RESOLVE(pthread_mutex_unlock, "pthread_mutex_unlock");
  RESOLVE(pthread_mutex_destroy, "pthread_mutex_destroy");
  RESOLVE(pthread_cond_init, "pthread_cond_init");
  RESOLVE(pthread_cond_wait, "pthread_cond_wait");
  RESOLVE(pthread_cond_timedwait_relative_np,
          "pthread_cond_timedwait_relative_np");
  RESOLVE(pthread_cond_signal, "pthread_cond_signal");
  RESOLVE(pthread_cond_destroy, "pthread_cond_destroy");
#undef RESOLVE
}
#endif

static int Access(const char *path, int mode, int os) {
  if (IsLinux() && IsAarch64()) {
    return SystemCall(-100, (long)path, mode, 0, 0, 0, 0, 48);
  } else {
    return CallSystem((long)path, mode, 0, 0, 0, 0, 0, IsLinux() ? 21 : 33, os);
  }
}

static int Msyscall(long p, unsigned long n, int os) {
  if (IsOpenbsd()) {
    return SystemCall(p, n, 0, 0, 0, 0, 0, 37);
  } else {
    return 0;
  }
}

static int Open(const char *path, int flags, int mode, int os) {
  if (IsLinux() && IsAarch64()) {
    return SystemCall(-100, (long)path, flags, mode, 0, 0, 0, 56);
  } else {
    return CallSystem((long)path, flags, mode, 0, 0, 0, 0, IsLinux() ? 2 : 5,
                      os);
  }
}

static int Mprotect(void *addr, unsigned long size, int prot, int os) {
  int numba;
  if (IsLinux()) {
    if (IsAarch64()) {
      numba = 226;
    } else {
      numba = 10;
    }
  } else {
    numba = 74;
  }
  return CallSystem((long)addr, size, prot, 0, 0, 0, 0, numba, os);
}

static long Mmap(void *addr, unsigned long size, int prot, int flags, int fd,
                 long off, int os) {
  long numba;
  if (IsLinux()) {
    if (IsAarch64()) {
      numba = 222;
    } else {
      numba = 9;
    }
  } else if (IsXnu()) {
    numba = 0x2000000 | 197;
  } else if (IsFreebsd()) {
    numba = 477;
  } else if (IsOpenbsd()) {
    numba = 49; /* OpenBSD v7.3+ */
  } else if (IsNetbsd()) {
    numba = 197;
  } else {
    __builtin_unreachable();
  }
  return SystemCall((long)addr, size, prot, flags, fd, off, off, numba);
}

static long HostMapOp(const struct MappingOps *ops, void *addr,
                      unsigned long size, int prot, int flags, int fd,
                      long off) {
  return Mmap(addr, size, prot, flags, fd, off, ops->os);
}

static long HostProtectOp(const struct MappingOps *ops, void *addr,
                          unsigned long size, int prot) {
  return Mprotect(addr, size, prot, ops->os);
}

static long HostPreadOp(const struct MappingOps *ops, int fd, void *data,
                        unsigned long size, long off) {
  return Pread(fd, data, size, off, ops->os);
}

static long HostCloseOp(const struct MappingOps *ops, int fd) {
  return Close(fd, ops->os);
}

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

static void Perror(int os, const char *thing, long rc, const char *reason) {
  char ibuf[21];
  ibuf[0] = 0;
  if (rc)
    Itoa(ibuf, -rc);
  Print(os, 2, "ape error: ", thing, ": ", reason,
        rc ? " failed w/ errno " : "", ibuf, "\n", 0l);
}

__attribute__((__noreturn__)) static void Pexit(int os, const char *c, int rc,
                                                const char *s) {
  Perror(os, c, rc, s);
  Exit(127, os);
}

static void HostFailOp(const struct MappingOps *ops, const char *exe, long rc,
                       const char *reason) {
  Pexit(ops->os, exe, rc, reason);
}

static void HostLoaderFail(const struct LoaderOps *ops, char *exe, long rc,
                           const char *reason) {
  Pexit(ops->os, exe, rc, reason);
}

__attribute__((__noreturn__)) static void ShowUsage(int os, int fd, int rc);

static void HostShowUsage(const struct LoaderOps *ops, int fd, int rc) {
  ShowUsage(ops->os, fd, rc);
}

static char AccessCommand(struct PathSearcher *ps, unsigned long pathlen) {
  if (pathlen + 1 + ps->namelen + 1 > sizeof(ps->path))
    return 0;
  if (pathlen && ps->path[pathlen - 1] != '/')
    ps->path[pathlen++] = '/';
  __builtin_memmove(ps->path + pathlen, ps->name, ps->namelen);
  ps->path[pathlen + ps->namelen] = 0;
  return !Access(ps->path, X_OK, ps->os);
}

static char SearchPath(struct PathSearcher *ps) {
  const char *p;
  unsigned long i;
  for (p = ps->syspath;;) {
    for (i = 0; p[i] && p[i] != ':'; ++i) {
      if (i < sizeof(ps->path)) {
        ps->path[i] = p[i];
      }
    }
    if (AccessCommand(ps, i)) {
      return 1;
    } else if (p[i] == ':') {
      p += i + 1;
    } else {
      return 0;
    }
  }
}

static char *Commandv(struct PathSearcher *ps, int os, char *name,
                      const char *syspath) {
  if (!(ps->namelen = StrLen((ps->name = name))))
    return 0;
  if (ps->namelen + 1 > sizeof(ps->path))
    return 0;
  if (ps->literally || __builtin_memchr(ps->name, '/', ps->namelen)) {
    __builtin_memmove(ps->path, ps->name, ps->namelen);
    ps->path[ps->namelen] = 0;
    return ps->path;
  }
  ps->os = os;
  ps->syspath = syspath ? syspath : "/bin:/usr/local/bin:/usr/bin";
  ps->path[0] = 0;
  if (SearchPath(ps)) {
    return ps->path;
  } else {
    return 0;
  }
}

static struct PayloadImage OpenPayloadHost(struct PathSearcher *ps,
                                           union ElfEhdrBuf *ebuf, char *prog,
                                           char **envp, int os) {
  struct PayloadImage img;
  img.exe = Commandv(ps, os, prog, GetEnv(envp, "PATH"));
  if (!img.exe) {
    Pexit(os, prog, 0, "not found (maybe chmod +x or ./ needed)");
  }
  img.fd = Open(img.exe, O_RDONLY, 0, os);
  if (img.fd < 0) {
    Pexit(os, img.exe, img.fd, "open");
  }
  img.rc = Pread(img.fd, ebuf->buf, sizeof(ebuf->buf), 0, os);
  if (img.rc < 0) {
    Pexit(os, img.exe, img.rc, "read");
  }
  if ((unsigned long)img.rc < sizeof(ebuf->ehdr)) {
    Pexit(os, img.exe, 0, "too small");
  }
  img.pe = ebuf->buf + img.rc;
  return img;
}

static char IsAssimilatedApe(int os, char *name, char **envp) {
  int fd;
  char *path;
  unsigned magic;
  char buf[4];
  struct PathSearcher ps = {0};
  if (!IsXnu())
    return 0;
  path = name;
  if ((fd = Open(path, O_RDONLY, 0, os)) < 0) {
    if (!(path = Commandv(&ps, os, name, GetEnv(envp, "PATH"))))
      return 0;
    fd = Open(path, O_RDONLY, 0, os);
  }
  if (fd < 0)
    return 0;
  if (Pread(fd, buf, 4, 0, os) != 4) {
    Close(fd, os);
    return 0;
  }
  magic = READ32(buf);
  if (magic != MACHO_MAGIC_64) {
    Close(fd, os);
    return 0;
  }
  if (Pread(fd, buf, 4, APE_PAYLOAD_OFFSET, os) != 4) {
    Close(fd, os);
    return 0;
  }
  Close(fd, os);
  return READ32(buf) == READ32("\177ELF");
}

static int HostPrepareLoader(struct ApeLoader *loader, union ElfEhdrBuf *ebuf,
                             struct PayloadImage *img, struct EntryCtx *ctx) {
  int rc;
  (void)loader;
  if (!ctx->assimilated)
    return 0;
  rc = Pread(img->fd, ebuf->buf, sizeof(ebuf->ehdr), APE_PAYLOAD_OFFSET,
             ctx->os);
  if (rc < 0) {
    return rc;
  } else if ((unsigned long)rc < sizeof(ebuf->ehdr)) {
    Pexit(ctx->os, img->exe, 0, "truncated assimilated ELF header");
  }
  ebuf->ehdr.e_phoff += APE_PAYLOAD_OFFSET;
  return 0;
}

static int DetectHostBootstrap(long di, long **sp, char dl) {
  if (SupportsXnu() && dl == XNU)
    return XNU;
  if (SupportsFreebsd() && di) {
    *sp = (long *)di;
    return FREEBSD;
  }
  return 0;
}

static void ExtractHostRawEntry(struct EntryCtx *ctx, int os, long di,
                                long *sp) {
  long *ap;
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

static int FinalizeHostEnv(struct EntryCtx *ctx, int os) {
  long *ap;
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
  FinalizeEntryPagesz(ctx, 4096);
  ctx->endp = ap + 1;
  if (!os)
    os = LINUX;
  return os;
}

static struct HostEnv BuildHostEnv(struct EntryCtx *ctx, int os,
                                   const struct LoaderOps *ops) {
  struct HostEnv env;
  env.os = FinalizeHostEnv(ctx, os);
  ctx->os = env.os;
  env.pagesz = ctx->pagesz;
  env.literally = ctx->literally;
  env.assimilated = ops->is_assimilated(env.os, ctx->argv[0], ctx->envp);
  ctx->assimilated = env.assimilated;
  return env;
}

static void PatchXnuAmd64TlsOrWarn(const struct MappingOps *ops,
                                   struct ElfEhdr *e, struct ElfPhdr *p,
                                   unsigned long dynbase,
                                   unsigned long virtmin,
                                   unsigned long pagesz) {
  unsigned long i, j, patched;
  patched = 0;
  for (i = 0; i < e->e_phnum; ++i) {
    unsigned char *base;
    unsigned long len, pagesz_aligned;
    int prot;
    long rc;
    if (p[i].p_type != PT_LOAD || !(p[i].p_flags & PF_X))
      continue;
    base = (unsigned char *)(dynbase + ((p[i].p_vaddr - virtmin) & -pagesz));
    len = (p[i].p_vaddr & (pagesz - 1)) + p[i].p_memsz;
    pagesz_aligned = (len + pagesz - 1) & -pagesz;
    rc = ops->protect(ops, base, pagesz_aligned,
                      PROT_READ | PROT_WRITE | PROT_EXEC);
    if (rc < 0)
      ops->fail(ops, "ape", rc, "tls patch mprotect");
    for (j = 0; j + 8 < len; ++j) {
      if (base[j] != 0x64)
        continue;
      if (base[j + 4] != 0x25)
        continue;
      if (base[j + 5] == 0xf8 && base[j + 6] == 0xff && base[j + 7] == 0xff &&
          base[j + 8] == 0xff) {
        base[j] = 0x65;
        base[j + 5] = 0x30;
        base[j + 6] = 0x00;
        base[j + 7] = 0x00;
        base[j + 8] = 0x00;
        patched++;
        continue;
      }
      if (base[j + 5] == 0x00 && base[j + 6] == 0x00 && base[j + 7] == 0x00 &&
          base[j + 8] == 0x00) {
        base[j] = 0x65;
        base[j + 5] = 0x30;
        patched++;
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
      ops->fail(ops, "ape", rc, "tls patch restore");
  }
  if (!patched) {
    static const char msg[] = "ape: warning: no TLS references patched\n";
    Write(2, msg, sizeof(msg) - 1, ops->os);
  }
}

__attribute__((__noreturn__)) static void Spawn(int os, char *exe, int fd,
                                                long *sp, unsigned long pagesz,
                                                struct ElfEhdr *e,
                                                struct ElfPhdr *p) {
  const struct MappingOps ops = {
      .os = os,
      .pread = HostPreadOp,
      .map = HostMapOp,
      .protect = HostProtectOp,
      .close = HostCloseOp,
      .fail = HostFailOp,
  };
  int found_code;
  long code, codesize;
  unsigned long dynbase;
  unsigned long virtmin, virtmax;
  unsigned long i;
  struct LoadPlan plan;

  /* validate elf */
  code = 0;
  codesize = 0;
  found_code = 0;
  ValidatePageSizeOrDie(&ops, exe, pagesz);
  AnalyzeLoadSegmentsOrDie(&ops, exe, &plan, e, p, pagesz, 0,
                           "ELF p_vaddr incongruent w/ p_offset modulo AT_PAGESZ");
  virtmin = plan.virtmin;
  virtmax = plan.virtmax;
  for (i = 0; i < e->e_phnum; ++i) {
    if (p[i].p_type != PT_LOAD)
      continue;
    if (p[i].p_flags & PF_X) {
      if (!found_code) {
        code = p[i].p_vaddr;
        codesize = p[i].p_filesz;
      }
    }
  }

  dynbase = ReserveDynbase(&ops, exe, e, virtmin, virtmax, pagesz, IsXnu(), 1);
  MapLoadSegments(&ops, exe, fd, e, p, dynbase, virtmin, pagesz, 0);

  if (IsXnu() && e->e_type == ET_DYN && dynbase != virtmin) {
    ApplyReadOnlyRelocsOrDie(&ops, exe, e, p, dynbase, virtmin, pagesz,
                             R_X86_64_RELATIVE, sizeof(struct Elf64_Rela));
  }

  ops.close(&ops, fd);
  Msyscall(dynbase + code, codesize, os);

  if (IsXnu()) {
    PatchXnuAmd64TlsOrWarn(&ops, e, p, dynbase, virtmin, pagesz);
  }

  /* call program entrypoint */
  {
    long entry = ComputeEntry(e, dynbase, virtmin, IsXnu());
    void *syslib_ptr = 0;
#if defined(__APPLE__) && defined(__x86_64__)
    if (IsXnu()) {
      InitSyslib();
      syslib_ptr = &g_syslib;
    }
#endif
    Launch(IsFreebsd() ? sp : 0, entry, exe, os, sp, syslib_ptr);
  }
}

static const char *TryElf(struct ApeLoader *M, union ElfEhdrBuf *ebuf,
                          char *exe, int fd, long *sp, long *auxv,
                          unsigned long pagesz, int os) {
  const struct MappingOps ops = {
      .os = os,
      .pread = HostPreadOp,
      .map = HostMapOp,
      .protect = HostProtectOp,
      .close = HostCloseOp,
      .fail = HostFailOp,
  };
  long i;
  struct ElfEhdr *e;
  struct ElfPhdr *p;

  /* validate page size */
  if (!pagesz)
    pagesz = 4096;
  ValidatePageSizeOrDie(&ops, exe, pagesz);

  /* validate elf header */
  e = &ebuf->ehdr;
  if (READ32(ebuf->buf) != READ32("\177ELF")) {
    return "didn't embed ELF magic";
  }
  if (e->e_ident[EI_CLASS] == ELFCLASS32) {
    return "32-bit ELF isn't supported";
  }
  if (e->e_type != ET_EXEC && e->e_type != ET_DYN) {
    return "ELF not ET_EXEC or ET_DYN";
  }
#ifdef __aarch64__
  if (e->e_machine != EM_AARCH64) {
    return "couldn't find ELF header with AARCH64 machine type";
  }
#else
  if (e->e_machine != EM_NEXGEN32E) {
    return "couldn't find ELF header with x86-64 machine type";
  }
#endif
  if ((e->e_flags & EF_APE_MODERN_MASK) != EF_APE_MODERN && sp[0] > 0) {
    /* change argv[0] to resolved path for older binaries */
    ((char **)(sp + 1))[0] = exe;
  }
  ReadProgramHeadersOrDie(&ops, exe, fd, &M->phdr, e, e->e_phoff);

  p = &M->phdr.phdr;

  /* PT_INTERP and PT_DYNAMIC are allowed for PIE builds */

  NormalizePhdrs(p, &e->e_phnum, pagesz);

  /* fixup operating system provided auxiliary values */
  for (; *auxv; auxv += 2) {
    switch (*auxv) {
      case AT_PHDR:
        auxv[1] = (unsigned long)&M->phdr;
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

  /* we're now ready to load */
  Spawn(os, exe, fd, sp, pagesz, e, p);
}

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
  struct EntryCtx ctx;
  struct HostEnv env;
  int n;
  int os;
  struct ApeLoader *M;
  long *sp2;
  union ElfEhdrBuf *ebuf;
  unsigned long stack_n;

  InitEntryCtx(&ctx);
  os = DetectHostBootstrap(di, &sp, dl);
  ctx.os = os;
  ExtractHostRawEntry(&ctx, os, di, sp);

  loader_ops = (struct LoaderOps){
      .os = os,
      .show_usage = HostShowUsage,
      .open_payload = OpenPayloadHost,
      .is_assimilated = IsAssimilatedApe,
      .prepare_loader = HostPrepareLoader,
      .run_payload = RunParsedPayloadHost,
      .fail = HostLoaderFail,
      .usage = "host-generic",
  };

  env = BuildHostEnv(&ctx, os, &loader_ops);
  loader_ops.os = env.os;
  ctx.os = env.os;

  if (env.assimilated)
    ctx.prog = ctx.argv[0];
  ctx.sp = sp;

  /* allocate loader memory in program's arg block */
  n = sizeof(struct ApeLoader);
  M = (struct ApeLoader *)__builtin_alloca(n);
  HostNormalizeApeModeOrDie(&ctx, &M->ps, &loader_ops);
  /* create new bottom of stack for spawned program
     system v abi aligns this on a 16-byte boundary
     grows down the alloc by poking the guard pages */
  stack_n = (ctx.endp - ctx.sp + 1) * sizeof(long);
  sp2 = AlignAlloca16(__builtin_alloca(stack_n + 15));
  CloneHostEntryStack(&ctx, sp2);

  ebuf = (union ElfEhdrBuf *)AlignAlloca16(
      __builtin_alloca(sizeof(union ElfEhdrBuf) + 15));
  TouchPages(ebuf, sizeof(union ElfEhdrBuf), ctx.pagesz);
  LoadProgramOrDie(&ctx, M, &loader_ops, ebuf);
}

#endif
