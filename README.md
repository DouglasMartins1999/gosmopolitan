# Gosmopolitan

This is a fork of the [Go programming language](https://github.com/golang/go) that adds support for building **Actually Portable Executables (APE)** using [Cosmopolitan Libc](https://github.com/jart/cosmopolitan).

## What are APE binaries?

APE binaries are single executables that run natively on multiple operating systems—Linux, macOS, Windows, FreeBSD, OpenBSD, and NetBSD—without modification or recompilation. Build once, run anywhere.

## Building APE Binaries

```bash
# x86_64 (supports Linux, macOS, Windows, FreeBSD, OpenBSD, NetBSD)
GOOS=cosmo GOARCH=amd64 go build -o program.com main.go

# ARM64 (supports Linux, macOS, FreeBSD)
GOOS=cosmo GOARCH=arm64 go build -o program.com main.go
```

## Building the Toolchain

Build from the `src/` directory. Requires a Go 1.24.6+ bootstrap toolchain.

```bash
cd src && ./make.bash    # Unix
cd src && make.bat       # Windows
```

## Platform Support

| Platform | x86_64 (amd64) | ARM64 (arm64) |
|----------|:-:|:-:|
| Linux | ✅ | ✅ |
| macOS | ✅ | ✅ |
| Windows | ✅ | ❌ |
| FreeBSD | ✅ | ✅ |
| OpenBSD | ✅ | ❌ |
| NetBSD | ✅ | ❌ |

Windows ARM64 is not supported by Cosmopolitan Libc. See `WINDOWS_ARM64_ANALYSIS.md` for details.

## Current Status

This fork extends the Go standard library with `GOOS=cosmo` support:

- **Runtime detection** of host OS via Cosmopolitan's `__hostos` variable (`internal/cosmo`)
- **Syscall layer** with full Linux ABI syscall numbers for both amd64 and arm64
- **Network interfaces** via `getifaddrs()` with netlink fallback on Linux
- **Certificate loading** per platform:
  - Linux: `/etc/ssl/certs/` paths
  - macOS: Security.framework via `dlopen` (ARM64) or file paths + `/usr/bin/security` fallback
  - Windows: CryptoAPI via `crypt32.dll` dynamic loading
  - BSD: platform-specific paths
- **Windows NT API** access via `internal/nt` package (amd64 only)
- **Full stdlib compilation** with zero errors for `GOOS=cosmo`

Third-party packages that depend on `golang.org/x/sys/unix` are not yet supported. See `AGENTS.md` for development guidelines.

## Related Projects

- [Go](https://github.com/golang/go) - The official Go programming language repository
- [Cosmopolitan Libc](https://github.com/jart/cosmopolitan) - Build-once run-anywhere C library

## License

Unless otherwise noted, the Go source files are distributed under the BSD-style license found in the LICENSE file.

![Gopher image](https://golang.org/doc/gopher/fiveyears.jpg)
*Gopher image by [Renee French](https://reneefrench.blogspot.com/), licensed under [Creative Commons 4.0 Attribution license](https://creativecommons.org/licenses/by/4.0/).*
