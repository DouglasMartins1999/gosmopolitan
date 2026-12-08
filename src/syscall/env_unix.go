// Copyright 2010 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build unix || (js && wasm) || plan9 || wasip1

// Unix environment variables.

package syscall

import (
	"internal/cosmo"
	"runtime"
	"strings"
	"sync"
)

var (
	// envLock guards env and envs.
	envLock sync.RWMutex

	// env maps from an environment variable to its first occurrence in envs.
	env map[string]int

	// envs is provided by the runtime. elements are expected to
	// be of the form "key=value". An empty string means deleted
	// (or a duplicate to be ignored).
	envs []string = runtime_envs()
)

func runtime_envs() []string // in package runtime

var copyenv = sync.OnceFunc(func() {
	env = make(map[string]int)
	for i, s := range envs {
		for j := 0; j < len(s); j++ {
			if s[j] == '=' {
				key := s[:j]
				if _, ok := env[key]; !ok {
					env[key] = i // first mention of key
				} else {
					// Clear duplicate keys. This permits Unsetenv to
					// safely delete only the first item without
					// worrying about unshadowing a later one,
					// which might be a security problem.
					envs[i] = ""
				}
				break
			}
		}
	}
})

// envLookupLocked returns the index of key in env.  Windows environment
// variable names are case-insensitive, but the names reported by the
// Cosmopolitan libc keep the spelling used by the parent process (for
// example "Path" instead of "PATH"), so fall back to a case-insensitive
// scan when running on a Windows host.
//
// envLock must be held.
func envLookupLocked(key string) (int, bool) {
	if i, ok := env[key]; ok {
		return i, true
	}
	if runtime.GOOS != "cosmo" || !cosmo.IsWindows() {
		return 0, false
	}
	for k, i := range env {
		if strings.EqualFold(k, key) {
			return i, true
		}
	}
	return 0, false
}

func Unsetenv(key string) error {
	copyenv()

	envLock.Lock()
	defer envLock.Unlock()

	if i, ok := envLookupLocked(key); ok {
		envs[i] = ""
		for k, v := range env {
			if v == i || runtime.GOOS == "cosmo" && cosmo.IsWindows() && strings.EqualFold(k, key) {
				delete(env, k)
			}
		}
	}
	runtimeUnsetenv(key)
	return nil
}

func Getenv(key string) (value string, found bool) {
	copyenv()
	if len(key) == 0 {
		return "", false
	}

	envLock.RLock()
	defer envLock.RUnlock()

	i, ok := envLookupLocked(key)
	if !ok {
		return "", false
	}
	s := envs[i]
	for i := 0; i < len(s); i++ {
		if s[i] == '=' {
			return s[i+1:], true
		}
	}
	return "", false
}

func Setenv(key, value string) error {
	copyenv()
	if len(key) == 0 {
		return EINVAL
	}
	for i := 0; i < len(key); i++ {
		if key[i] == '=' || key[i] == 0 {
			return EINVAL
		}
	}
	// On Plan 9, null is used as a separator, eg in $path.
	if runtime.GOOS != "plan9" {
		for i := 0; i < len(value); i++ {
			if value[i] == 0 {
				return EINVAL
			}
		}
	}

	envLock.Lock()
	defer envLock.Unlock()

	i, ok := envLookupLocked(key)
	if ok {
		// Preserve the spelling already present in the environment:
		// Windows variable names are case-insensitive.
		name := key
		if s := envs[i]; s != "" {
			if j := strings.IndexByte(s, '='); j >= 0 {
				name = s[:j]
			}
		}
		envs[i] = name + "=" + value
		env[name] = i
		runtimeSetenv(name, value)
		return nil
	}
	i = len(envs)
	envs = append(envs, key+"="+value)
	env[key] = i
	runtimeSetenv(key, value)
	return nil
}

func Clearenv() {
	copyenv()

	envLock.Lock()
	defer envLock.Unlock()

	runtimeClearenv(env)

	env = make(map[string]int)
	envs = []string{}
}

func Environ() []string {
	copyenv()
	envLock.RLock()
	defer envLock.RUnlock()
	a := make([]string, 0, len(envs))
	for _, env := range envs {
		if env != "" {
			a = append(a, env)
		}
	}
	return a
}
