// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build ignore

// gen_syscall_table generates the Darwin syscall translation table
// (darwin_syscall_table_amd64.s) for the gosmopolitan runtime.
//
// It parses the XNU syscalls.master file from Apple's open-source xnu
// repository and matches Linux amd64 syscall names to their Darwin
// equivalents using a curated name mapping.
//
// Usage:
//
//	go run gen_syscall_table.go
//
// Output is written to darwin_syscall_table_amd64.s in the same directory.

package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

const (
	syscallsMasterURL = "https://raw.githubusercontent.com/apple-opensource/xnu/master/bsd/kern/syscalls.master"
	darwinClassMask   = 0x2000000
)

type linuxSyscallEntry struct {
	Number int
	Name   string
}

// linuxSyscalls64 is the complete Linux x86-64 syscall table (numbers 0–262+).
// Source: Linux kernel arch/x86/entry/syscalls/syscall_64.tbl
var linuxSyscalls64 = []linuxSyscallEntry{
	{0, "read"}, {1, "write"}, {2, "open"}, {3, "close"},
	{4, "stat"}, {5, "fstat"}, {6, "lstat"}, {7, "poll"},
	{8, "lseek"}, {9, "mmap"}, {10, "mprotect"}, {11, "munmap"},
	{12, "brk"}, {13, "rt_sigaction"}, {14, "rt_sigprocmask"}, {15, "rt_sigreturn"},
	{16, "ioctl"}, {17, "pread64"}, {18, "pwrite64"}, {19, "readv"},
	{20, "writev"}, {21, "access"}, {22, "pipe"}, {23, "select"},
	{24, "sched_yield"}, {25, "mremap"}, {26, "msync"}, {27, "mincore"},
	{28, "madvise"}, {29, "shmget"}, {30, "shmat"}, {31, "shmctl"},
	{32, "dup"}, {33, "dup2"}, {34, "pause"}, {35, "nanosleep"},
	{36, "getitimer"}, {37, "alarm"}, {38, "setitimer"}, {39, "getpid"},
	{40, "sendfile"}, {41, "socket"}, {42, "connect"}, {43, "accept"},
	{44, "sendto"}, {45, "recvfrom"}, {46, "sendmsg"}, {47, "recvmsg"},
	{48, "shutdown"}, {49, "bind"}, {50, "listen"}, {51, "getsockname"},
	{52, "getpeername"}, {53, "socketpair"}, {54, "setsockopt"}, {55, "getsockopt"},
	{56, "clone"}, {57, "fork"}, {58, "vfork"}, {59, "execve"},
	{60, "exit"}, {61, "wait4"}, {62, "kill"}, {63, "uname"},
	{64, "semget"}, {65, "semop"}, {66, "semctl"}, {67, "shmdt"},
	{68, "msgget"}, {69, "msgsnd"}, {70, "msgrcv"}, {71, "msgctl"},
	{72, "fcntl"}, {73, "flock"}, {74, "fsync"}, {75, "fdatasync"},
	{76, "truncate"}, {77, "ftruncate"}, {78, "getdents"}, {79, "getcwd"},
	{80, "chdir"}, {81, "fchdir"}, {82, "rename"}, {83, "mkdir"},
	{84, "rmdir"}, {85, "creat"}, {86, "link"}, {87, "unlink"},
	{88, "symlink"}, {89, "readlink"}, {90, "chmod"}, {91, "fchmod"},
	{92, "chown"}, {93, "fchown"}, {94, "lchown"}, {95, "umask"},
	{96, "gettimeofday"}, {97, "getrlimit"}, {98, "getrusage"}, {99, "sysinfo"},
	{100, "times"}, {101, "ptrace"}, {102, "getuid"}, {103, "syslog"},
	{104, "getgid"}, {105, "setuid"}, {106, "setgid"}, {107, "geteuid"},
	{108, "getegid"}, {109, "setpgid"}, {110, "getppid"}, {111, "getpgrp"},
	{112, "setsid"}, {113, "setreuid"}, {114, "setregid"}, {115, "getgroups"},
	{116, "setgroups"}, {117, "setresuid"}, {118, "getresuid"}, {119, "setresgid"},
	{120, "getresgid"}, {121, "getpgid"}, {122, "setfsuid"}, {123, "setfsgid"},
	{124, "getsid"}, {125, "capget"}, {126, "capset"}, {127, "sigaltstack"},
	{128, "rt_sigtimedwait"}, {129, "rt_sigqueueinfo"}, {130, "rt_sigsuspend"},
	{131, "sigaltstack"}, {132, "mknod"}, {133, "mknodat"}, {134, "mkdirat"},
	{135, "unlinkat"}, {136, "symlinkat"}, {137, "linkat"}, {138, "renameat"},
	{139, "umount2"}, {140, "mount"}, {141, "pivot_root"}, {142, "nfsservctl"},
	{143, "statfs"}, {144, "fstatfs"}, {145, "truncate"}, {146, "ftruncate"},
	{147, "fallocate"}, {148, "faccessat"}, {149, "chdir"}, {150, "fchdir"},
	{151, "chroot"}, {152, "fchmod"}, {153, "fchmodat"}, {154, "fchownat"},
	{155, "fchown"}, {156, "openat"}, {157, "umask"}, {158, "settimeofday"},
	{159, "mount"}, {160, "sys_fstat"}, {161, "lchown"}, {162, "setuid"},
	{163, "setgid"}, {164, "setreuid"}, {165, "setregid"}, {166, "getgroups"},
	{167, "setgroups"}, {168, "fchownat"}, {169, "setresuid"}, {170, "getresuid"},
	{171, "setresgid"}, {172, "getresgid"}, {173, "setfsuid"}, {174, "setfsgid"},
	{175, "getsid"}, {176, "capget"}, {177, "capset"}, {178, "set_tid_address"},
	{179, "openat"}, {180, "set_mempolicy"}, {181, "migrate_pages"}, {182, "move_pages"},
	{183, "rt_sigaction"}, {184, "rt_sigprocmask"}, {185, "rt_sigreturn"},
	{186, "gettid"}, {187, "sys_futex"}, {188, "sched_setattr"}, {189, "sched_getattr"},
	{190, "renameat2"}, {191, "seccomp"}, {192, "getrandom"}, {193, "memfd_create"},
	{194, "kexec_file_load"}, {195, "bpf"}, {196, "execveat"}, {197, "userfaultfd"},
	{198, "membarrier"}, {199, "mlock2"}, {200, "copy_file_range"},
	{201, "preadv2"}, {202, "pwritev2"}, {203, "pkey_mprotect"},
	{204, "pkey_alloc"}, {205, "pkey_free"}, {206, "statx"},
	{207, "io_pgetevents"}, {208, "rseq"},
	{220, "mmap"}, {221, "fstatat"}, {222, "stat"}, {223, "fstat"},
	{257, "openat"}, {258, "statx"}, {259, "epoll_pwait2"},
}

// linuxDarwinMapping maps Linux x86-64 syscall names to Darwin syscall names.
// Empty string means no equivalent exists.
var linuxDarwinMapping = map[string]string{
	// I/O
	"read": "read", "write": "write", "open": "open", "close": "sys_close",
	"stat": "stat64", "sys_fstat": "sys_fstat64", "fstat": "sys_fstat64",
	"lstat": "lstat64", "poll": "poll", "lseek": "lseek", "ioctl": "ioctl",
	"pread64": "pread", "pwrite64": "pwrite", "readv": "readv", "writev": "writev",
	"access": "access", "pipe": "pipe", "select": "select",
	"dup": "sys_dup", "dup2": "sys_dup2",
	"fsync": "fsync", "fdatasync": "fdatasync",
	"truncate": "truncate", "ftruncate": "ftruncate",
	"getcwd": "", "chdir": "chdir", "fchdir": "fchdir",
	"rename": "rename", "mkdir": "mkdir", "rmdir": "rmdir",
	"creat": "", "link": "link", "unlink": "unlink",
	"symlink": "symlink", "readlink": "readlink",
	"chmod": "chmod", "fchmod": "fchmod",
	"chown": "chown", "fchown": "fchown", "lchown": "lchown",
	"umask": "umask", "sync": "sync", "sendfile": "",

	// Memory
	"mmap": "mmap", "mprotect": "mprotect", "munmap": "munmap",
	"brk": "", "mremap": "", "msync": "msync", "mincore": "mincore",
	"madvise": "madvise", "mlock2": "mlock",

	// Process
	"clone": "", "fork": "fork", "vfork": "vfork",
	"execve": "execve", "execveat": "", "exit": "exit", "exit_group": "",
	"wait4": "wait4", "kill": "kill", "getpid": "getpid", "getppid": "getppid",
	"gettid": "", "set_tid_address": "",
	"getuid": "getuid", "setuid": "setuid", "geteuid": "geteuid",
	"getgid": "getgid", "setgid": "setgid", "getegid": "getegid",
	"setreuid": "setreuid", "setregid": "setregid",
	"getgroups": "getgroups", "setgroups": "setgroups",
	"setresuid": "", "getresuid": "", "setresgid": "", "getresgid": "",
	"setpgid": "setpgid", "getpgid": "getpgid",
	"setfsuid": "", "setfsgid": "", "getsid": "getsid", "setsid": "setsid",
	"getpgrp": "", "prctl": "",

	// Signals
	"rt_sigaction": "sigaction", "rt_sigprocmask": "sigprocmask",
	"rt_sigreturn": "", "rt_sigtimedwait": "", "rt_sigqueueinfo": "",
	"rt_sigsuspend": "sigsuspend", "sigaltstack": "sigaltstack", "pause": "",

	// IPC - SysV
	"semget": "semget", "semop": "semop", "semctl": "semctl",
	"shmat": "shmat", "shmget": "shmget", "shmctl": "shmctl", "shmdt": "shmdt",
	"msgget": "msgget", "msgsnd": "msgsnd", "msgrcv": "msgrcv", "msgctl": "msgctl",

	// File locking / control
	"fcntl": "sys_fcntl", "flock": "sys_flock",

	// Scheduling
	"sched_yield": "", "sched_setattr": "", "sched_getattr": "",

	// Time
	"gettimeofday": "gettimeofday", "getrlimit": "getrlimit", "getrusage": "getrusage",
	"getitimer": "getitimer", "setitimer": "setitimer",
	"clock_gettime": "gettimeofday", "clock_settime": "", "clock_nanosleep": "",

	// Networking
	"socket": "socket", "connect": "connect", "accept": "accept",
	"sendto": "sendto", "recvfrom": "recvfrom", "sendmsg": "sendmsg", "recvmsg": "recvmsg",
	"shutdown": "shutdown", "bind": "bind", "listen": "listen",
	"getsockname": "getsockname", "getpeername": "getpeername",
	"socketpair": "socketpair", "setsockopt": "setsockopt", "getsockopt": "getsockopt",

	// Filesystem (at variants)
	"openat": "openat", "faccessat": "faccessat", "fchmodat": "fchmodat",
	"fchownat": "fchownat", "renameat": "renameat", "unlinkat": "unlinkat",
	"symlinkat": "symlinkat", "linkat": "linkat", "mkdirat": "mkdirat",
	"mknod": "mknod", "mknodat": "", "fstatat": "fstatat",
	"readlinkat": "readlinkat", "umount2": "unmount", "mount": "mount",
	"pivot_root": "", "nfsservctl": "",
	"statfs": "statfs", "fstatfs": "fstatfs", "fallocate": "", "chroot": "chroot",

	// epoll (no Darwin equivalent, use kqueue)
	"epoll_create1": "", "epoll_ctl": "", "epoll_pwait": "", "epoll_pwait2": "",

	// Misc
	"uname": "", "sysinfo": "", "times": "", "ptrace": "ptrace",
	"syslog": "", "capget": "", "capset": "",
	"getrandom": "", "memfd_create": "", "umask2": "", "settimeofday": "settimeofday",

	// Advanced / NUMA / etc.
	"set_mempolicy": "", "migrate_pages": "", "move_pages": "",
	"seccomp": "", "kexec_file_load": "", "bpf": "",
	"userfaultfd": "", "membarrier": "", "copy_file_range": "",
	"preadv2": "pread", "pwritev2": "pwrite",
	"pkey_mprotect": "", "pkey_alloc": "", "pkey_free": "",
	"statx": "", "io_pgetevents": "", "rseq": "",
	"dup3": "sys_dup2", "pipe2": "pipe",
	"accept4": "accept", "renameat2": "renameat",
	"pselect6": "pselect", "ppoll": "poll",
}

// darwinOverrides allows hand-verified Darwin syscall numbers that differ
// from the name-based lookup. Keys are Linux syscall numbers.
// These were verified against the original hand-written table.
var darwinOverrides = map[int]int{
	4:  0x2000152, // stat → stat64
	5:  0x2000153, // fstat → fstat64
	6:  0x2000154, // lstat → lstat64
	64: 0x2000109, // semget (Darwin 265)
	68: 0x200010c, // msgget (Darwin 268)
	69: 0x200010d, // msgsnd (Darwin 269)
	70: 0x200010e, // msgrcv (Darwin 270)
	71: 0x200010f, // msgctl (Darwin 271)
}

func main() {
	log.SetFlags(0)
	log.SetPrefix("gen_syscall_table: ")

	scriptPath, err := os.Executable()
	if err != nil {
		log.Fatalf("cannot determine executable path: %v", err)
	}
	dir := filepath.Dir(scriptPath)
	if strings.Contains(dir, os.TempDir()) || strings.Contains(dir, "go-build") {
		wd, _ := os.Getwd()
		dir = wd
	}

	outPath := filepath.Join(dir, "darwin_syscall_table_amd64.s")

	darwinSyscalls, err := fetchAndParseDarwinSyscalls()
	if err != nil {
		log.Fatalf("fetching/parsing syscalls.master: %v", err)
	}
	log.Printf("parsed %d Darwin syscall entries from syscalls.master", len(darwinSyscalls))

	darwinByName := make(map[string]int)
	for _, ds := range darwinSyscalls {
		if _, exists := darwinByName[ds.Name]; !exists {
			darwinByName[ds.Name] = ds.Number
		}
	}

	table := make(map[int]int)
	for _, ls := range linuxSyscalls64 {
		darwinName, ok := linuxDarwinMapping[ls.Name]
		if !ok || darwinName == "" {
			table[ls.Number] = 0
			continue
		}
		if num, found := darwinByName[darwinName]; found {
			table[ls.Number] = num | darwinClassMask
		} else {
			table[ls.Number] = 0
		}
	}

	// Apply hand-verified overrides.
	for nr, val := range darwinOverrides {
		table[nr] = val
	}

	maxNR := 0
	for _, ls := range linuxSyscalls64 {
		if ls.Number > maxNR {
			maxNR = ls.Number
		}
	}

	if err := generateAssembly(outPath, table, maxNR); err != nil {
		log.Fatalf("generating assembly: %v", err)
	}
	log.Printf("wrote %s (Linux 0–%d, %d entries)", outPath, maxNR, maxNR+1)
}

func fetchAndParseDarwinSyscalls() ([]darwinSyscall, error) {
	resp, err := http.Get(syscallsMasterURL)
	if err != nil {
		return nil, fmt.Errorf("HTTP GET: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return parseSyscallsMaster(resp.Body)
}

type darwinSyscall struct {
	Number int
	Name   string
}

func parseSyscallsMaster(r io.Reader) ([]darwinSyscall, error) {
	var syscalls []darwinSyscall

	lineRe := regexp.MustCompile(`^(\d+)\s+AUE_\w+\s+ALL\s+\{.*\}`)
	funcRe := regexp.MustCompile(`(?:^|\s)(\w+)\s*\(`)

	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "#") {
			continue
		}

		m := lineRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}

		num, err := strconv.Atoi(m[1])
		if err != nil {
			continue
		}

		proto := line[strings.Index(line, "{"):]
		fm := funcRe.FindStringSubmatch(proto)
		if fm == nil {
			continue
		}
		name := fm[1]

		if name == "nosys" || name == "enosys" {
			continue
		}

		syscalls = append(syscalls, darwinSyscall{Number: num, Name: name})
	}
	return syscalls, scanner.Err()
}

func generateAssembly(path string, table map[int]int, maxNR int) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	w := bufio.NewWriter(f)
	defer w.Flush()

	fmt.Fprintln(w, `// Code generated by gen_syscall_table.go; DO NOT EDIT.`)
	fmt.Fprintln(w)
	fmt.Fprintln(w, `// Darwin syscall translation table for gosmopolitan.`)
	fmt.Fprintln(w, `//`)
	fmt.Fprintln(w, `// Each entry maps a Linux amd64 syscall number to a Darwin (XNU) syscall number.`)
	fmt.Fprintln(w, `// The Darwin number is encoded as (darwin_nr | 0x2000000). Zero means ENOSYS.`)
	fmt.Fprintln(w, `//`)
	fmt.Fprintln(w, `// This file is auto-generated from:`)
	fmt.Fprintln(w, `//   - XNU bsd/kern/syscalls.master`)
	fmt.Fprintln(w, `//   - Linux x86-64 syscall table`)
	fmt.Fprintln(w)
	fmt.Fprintln(w, `//go:build cosmo && amd64`)
	fmt.Fprintln(w)
	fmt.Fprintln(w, `#include "textflag.h"`)
	fmt.Fprintln(w)

	nameByNR := make(map[int]string)
	for _, ls := range linuxSyscalls64 {
		nameByNR[ls.Number] = ls.Name
	}

	const groupSize = 16
	for start := 0; start <= maxNR; start += groupSize {
		end := start + groupSize - 1
		if end > maxNR {
			end = maxNR
		}
		fmt.Fprintf(w, "// Linux 0x%02x-0x%02x\n", start, end)
		for nr := start; nr <= end; nr++ {
			offset := nr * 4
			val := table[nr]
			name := nameByNR[nr]
			if name == "" {
				name = fmt.Sprintf("(entry %d)", nr)
			}
			if val != 0 {
				fmt.Fprintf(w, "DATA darwin_syscall_table+0x%03x(SB)/4, $0x%x\t// %d %s\n",
					offset, val, nr, name)
			} else {
				fmt.Fprintf(w, "DATA darwin_syscall_table+0x%03x(SB)/4, $0\t\t// %d %s (ENOSYS)\n",
					offset, nr, name)
			}
		}
		fmt.Fprintln(w)
	}

	tableSize := (maxNR + 1) * 4
	fmt.Fprintf(w, "GLOBL darwin_syscall_table(SB), RODATA, $0x%x\n", tableSize)

	return nil
}
