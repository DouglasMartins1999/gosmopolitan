/*-*- mode:c;indent-tabs-mode:nil;c-basic-offset:2;tab-width:8;coding:utf-8 -*-│
│ vi: set et ft=c ts=2 sts=2 sw=2 fenc=utf-8                               :vi │
╞══════════════════════════════════════════════════════════════════════════════╡
│ Copyright 2026 The Gosmopolitan Authors                                    │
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
#ifndef GOSMOPOLITAN_APE_LOADER_SYSLIB_H_
#define GOSMOPOLITAN_APE_LOADER_SYSLIB_H_

#include <stdint.h>
#include <sys/types.h>

struct GosmoSpawnReq {
  pid_t *pid;
  const char *path;
  const int *fds;
  size_t nfds;
  const char *dir;
  char *const *argv;
  char *const *envp;
  int setpgid;
  int pgid;
};

#define SYSLIB_MAGIC   0x62696c73
#define SYSLIB_VERSION 14

struct Syslib {
  int magic;
  int version;
  long fork;
  long pipe;
  long clock_gettime;
  long nanosleep;
  long mmap;
  long jitSupported;
  long jitProtect;
  long icacheInv;
  long pthread_create;
  long pthread_exit;
  long pthread_kill;
  long pthread_sigmask;
  long pthread_setname;
  long dispatch_sem_create;
  long dispatch_sem_signal;
  long dispatch_sem_wait;
  long dispatch_walltime;
  long pthread_self;
  long dispatch_release;
  long raise;
  long pthread_join;
  long pthread_yield;
  int pthread_stack_min;
  int sizeof_pthread_attr;
  long pthread_attr_init;
  long pthread_attr_destroy;
  long pthread_attr_setstacksize;
  long pthread_attr_setguardsize;
  long exit;
  long close;
  long munmap;
  long openat;
  long write;
  long read;
  long sigaction;
  long pselect;
  long mprotect;
  long sigaltstack;
  long getentropy;
  long sem_open;
  long sem_unlink;
  long sem_close;
  long sem_post;
  long sem_wait;
  long sem_trywait;
  long getrlimit;
  long setrlimit;
  long dlopen;
  long dlsym;
  long dlclose;
  long dlerror;
  long pthread_cpu_number_np;
  long sysctl;
  long sysctlbyname;
  long sysctlnametomib;
  long posix_spawn;
  long posix_spawn_file_actions_init;
  long posix_spawn_file_actions_destroy;
  long posix_spawn_file_actions_addclose;
  long posix_spawn_file_actions_adddup2;
  long posix_spawn_file_actions_addchdir_np;
  int sizeof_posix_spawn_file_actions;
  int _pad492;
  long gosmo_posix_spawn;
  long pthread_key_create;
  long pthread_setspecific;
  long pthread_mutex_init;
  long pthread_mutex_lock;
  long pthread_mutex_unlock;
  long pthread_mutex_destroy;
  long pthread_cond_init;
  long pthread_cond_wait;
  long pthread_cond_timedwait_relative_np;
  long pthread_cond_signal;
  long pthread_cond_destroy;
};

struct SyslibInit {
  long fork;
  long pipe;
  long clock_gettime;
  long nanosleep;
  long mmap;
  long jitSupported;
  long jitProtect;
  long icacheInv;
  long pthread_create;
  long pthread_exit;
  long pthread_kill;
  long pthread_sigmask;
  long pthread_setname;
  long dispatch_sem_create;
  long dispatch_sem_signal;
  long dispatch_sem_wait;
  long dispatch_walltime;
  long pthread_self;
  long dispatch_release;
  long raise;
  long pthread_join;
  long pthread_yield;
  int pthread_stack_min;
  int sizeof_pthread_attr;
  long pthread_attr_init;
  long pthread_attr_destroy;
  long pthread_attr_setstacksize;
  long pthread_attr_setguardsize;
  long exit;
  long close;
  long munmap;
  long openat;
  long write;
  long read;
  long sigaction;
  long pselect;
  long mprotect;
  long sigaltstack;
  long getentropy;
  long sem_open;
  long sem_unlink;
  long sem_close;
  long sem_post;
  long sem_wait;
  long sem_trywait;
  long getrlimit;
  long setrlimit;
  long dlopen;
  long dlsym;
  long dlclose;
  long dlerror;
  long pthread_cpu_number_np;
  long sysctl;
  long sysctlbyname;
  long sysctlnametomib;
  long posix_spawn;
  long posix_spawn_file_actions_init;
  long posix_spawn_file_actions_destroy;
  long posix_spawn_file_actions_addclose;
  long posix_spawn_file_actions_adddup2;
  long posix_spawn_file_actions_addchdir_np;
  int sizeof_posix_spawn_file_actions;
  long gosmo_posix_spawn;
  long pthread_key_create;
  long pthread_setspecific;
  long pthread_mutex_init;
  long pthread_mutex_lock;
  long pthread_mutex_unlock;
  long pthread_mutex_destroy;
  long pthread_cond_init;
  long pthread_cond_wait;
  long pthread_cond_timedwait_relative_np;
  long pthread_cond_signal;
  long pthread_cond_destroy;
};

void InitSyslibFromFields(struct Syslib *syslib, const struct SyslibInit *init);

#if defined(__APPLE__)

#include <dispatch/dispatch.h>
#include <dlfcn.h>
#include <errno.h>
#include <fcntl.h>
#include <pthread.h>
#include <semaphore.h>
#include <signal.h>
#include <spawn.h>
#include <sys/mman.h>
#include <sys/random.h>
#include <sys/resource.h>
#include <sys/select.h>
#include <sys/sysctl.h>
#include <time.h>
#include <unistd.h>

extern int posix_spawn_file_actions_addchdir_np(posix_spawn_file_actions_t *,
                                                const char *)
    __attribute__((weak_import));

#endif /* __APPLE__ */

#endif /* GOSMOPOLITAN_APE_LOADER_SYSLIB_H_ */
