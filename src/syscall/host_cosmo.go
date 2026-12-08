// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package syscall

import (
	"internal/goarch"
	"internal/runtime/syscall/cosmo"
	"strconv"
	"sync"
	"sync/atomic"
	"unicode/utf16"
	"unsafe"
)

type stdFunction unsafe.Pointer

var (
	_WSAStartup                        stdFunction
	_WSASocketW                        stdFunction
	_WSAGetLastError                   stdFunction
	_GetAddrInfoW                      stdFunction
	_FreeAddrInfoW                     stdFunction
	_CloseHandle                       stdFunction
	_CreatePipe                        stdFunction
	_CreateFileW                       stdFunction
	_CreateFileMappingW                stdFunction
	_CreateProcessW                    stdFunction
	_CreateDirectoryW                  stdFunction
	_DeleteFileW                       stdFunction
	_DeleteProcThreadAttributeList     stdFunction
	_DuplicateHandle                   stdFunction
	_FindClose                         stdFunction
	_FindFirstFileW                    stdFunction
	_FindNextFileW                     stdFunction
	_FlushFileBuffers                  stdFunction
	_GetCurrentDirectoryW              stdFunction
	_GetCurrentProcessId               stdFunction
	_GetExitCodeProcess                stdFunction
	_GetFileAttributesW                stdFunction
	_GetFileInformationByHandle        stdFunction
	_GetConsoleMode                    stdFunction
	_GetConsoleScreenBufferInfo        stdFunction
	_GetNumberOfConsoleInputEvents     stdFunction
	_SetConsoleMode                    stdFunction
	_WriteConsoleW                     stdFunction
	_GetLastError                      stdFunction
	_GetModuleFileNameW                stdFunction
	_GetStdHandle                      stdFunction
	_GetSystemTimeAsFileTime           stdFunction
	_GetTempPathW                      stdFunction
	_QueryPerformanceCounter           stdFunction
	_QueryPerformanceFrequency         stdFunction
	_InitializeProcThreadAttributeList stdFunction
	_LockFileEx                        stdFunction
	_MapViewOfFile                     stdFunction
	_MoveFileExW                       stdFunction
	_OpenFileMappingW                  stdFunction
	_PeekNamedPipe                     stdFunction
	_ReadFile                          stdFunction
	_ReadConsoleW                      stdFunction
	_RemoveDirectoryW                  stdFunction
	_SetEndOfFile                      stdFunction
	_SetFileTime                       stdFunction
	_SetFilePointerEx                  stdFunction
	_SetHandleInformation              stdFunction
	_SetCurrentDirectoryW              stdFunction
	_Sleep                             stdFunction
	_TerminateProcess                  stdFunction
	_UnmapViewOfFile                   stdFunction
	_UnlockFileEx                      stdFunction
	_VirtualAlloc                      stdFunction
	_VirtualFree                       stdFunction
	_VirtualProtect                    stdFunction
	_UpdateProcThreadAttribute         stdFunction
	_WaitForSingleObject               stdFunction
	_WriteFile                         stdFunction
	_ProcessPrng                       stdFunction
	_GetAdaptersInfo                   stdFunction
	_GetNetworkParams                  stdFunction
	_accept                            stdFunction
	_bind                              stdFunction
	_closesocket                       stdFunction
	_connect                           stdFunction
	_getpeername                       stdFunction
	_getsockname                       stdFunction
	_getsockopt                        stdFunction
	_ioctlsocket                       stdFunction
	_listen                            stdFunction
	_recv                              stdFunction
	_recvfrom                          stdFunction
	_select                            stdFunction
	_send                              stdFunction
	_sendto                            stdFunction
	_setsockopt                        stdFunction
	_shutdown                          stdFunction
)

//go:uintptrescapes
func runtimeCosmoStdcallNoG(fn stdFunction, args ...uintptr) uintptr

//go:uintptrescapes
func runtimeCosmoStdcall5NoG(fn stdFunction, a0, a1, a2, a3, a4 uintptr) uintptr

//go:uintptrescapes
func runtimeCosmoStdcall10NoG(fn stdFunction, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 uintptr) uintptr

//go:uintptrescapes
func runtimeCosmoStdcallErr(fn stdFunction, args ...uintptr) (uintptr, uintptr)

//go:uintptrescapes
func runtimeCosmoStdcallBlockingErr(fn stdFunction, args ...uintptr) (uintptr, uintptr)

func runtimeCosmoLoadSystemLibraryProc(lib *uint16, name *byte) uintptr
func runtimeCosmoNetpollReady(fd uintptr, mode int32)

//go:linkname runtimeWrite runtime.write
func runtimeWrite(fd uintptr, p unsafe.Pointer, n int32) int32

const (
	winAF_INET                             = 2
	winAF_INET6                            = 23
	winInvalidSocket                       = ^uintptr(0)
	winSocketError                         = ^uintptr(0)
	winSocketError32                       = 0xffffffff
	winFIONBIO                             = 0x8004667e
	winWSAFlagOverlapped                   = 0x01
	winWSADESCRIPTION_LEN                  = 256
	winWSASYS_STATUS_LEN                   = 128
	winWaitTimeout                   Errno = 258
	winSOL_SOCKET                          = 0xffff
	winSO_REUSEADDR                        = 0x0004
	winSO_KEEPALIVE                        = 0x0008
	winSO_BROADCAST                        = 0x0020
	winSO_LINGER                           = 0x0080
	winSO_SNDBUF                           = 0x1001
	winSO_RCVBUF                           = 0x1002
	winSO_ERROR                            = 0x1007
	winSO_TYPE                             = 0x1008
	winIPPROTO_IP                          = 0
	winIP_MULTICAST_IF                     = 9
	winIPPROTO_TCP                         = 6
	winTCP_NODELAY                         = 1
	winIPPROTO_IPV6                        = 41
	winIPV6_V6ONLY                         = 27
	winWSAEWOULDBLOCK                Errno = 10035
	winWSAEINPROGRESS                Errno = 10036
	winWSAEALREADY                   Errno = 10037
	winWSAENOTSOCK                   Errno = 10038
	winWSAECONNABORTED               Errno = 10053
	winWSAECONNRESET                 Errno = 10054
	winWSAECONNREFUSED               Errno = 10061
	winWSAEISCONN                    Errno = 10056
	winWSAENOTCONN                   Errno = 10057
	winWSAESHUTDOWN                  Errno = 10058
	winGenericRead                         = 0x80000000
	winGenericWrite                        = 0x40000000
	winFileAppendData                      = 0x00000004
	winFileWriteAttributes                 = 0x00000100
	winFileShareRead                       = 0x00000001
	winFileShareWrite                      = 0x00000002
	winFileShareDelete                     = 0x00000004
	winEnableProcessedInput                = 0x0001
	winEnableLineInput                     = 0x0002
	winEnableEchoInput                     = 0x0004
	winEnableWindowInput                   = 0x0008
	winEnableMouseInput                    = 0x0010
	winEnableInsertMode                    = 0x0020
	winEnableQuickEditMode                 = 0x0040
	winEnableExtendedFlags                 = 0x0080
	winEnableVirtualTerminalInput          = 0x0200
	winEnableProcessedOutput               = 0x0001
	winEnableWrapAtEolOutput               = 0x0002
	winEnableVirtualTerminalProcessing     = 0x0004
	winDisableNewlineAutoReturn            = 0x0008
	winCreateNew                           = 1
	winCreateAlways                        = 2
	winOpenExisting                        = 3
	winOpenAlways                          = 4
	winTruncateExisting                    = 5
	winFileAttributeNormal                 = 0x00000080
	winFileAttributeDirectory              = 0x00000010
	winFileFlagBackupSemantics             = 0x02000000
	winFileMapRead                         = 0x00000004
	winFileMapWrite                        = 0x00000002
	winInvalidFileAttributes               = 0xffffffff
	winPageNoAccess                        = 0x01
	winPageReadOnly                        = 0x02
	winPageReadWrite                       = 0x04
	winPageExecuteRead                     = 0x20
	winPageExecuteReadWrite                = 0x40
	winMemCommit                           = 0x1000
	winMemReserve                          = 0x2000
	winMemDecommit                         = 0x4000
	winMemRelease                          = 0x8000
	winMoveFileReplaceExisting             = 0x00000001
	winErrorFileNotFound                   = 2
	winErrorPathNotFound                   = 3
	winErrorAccessDenied                   = 5
	winErrorLockViolation                  = 33
	winErrorHandleEOF                      = 38
	winErrorStaleConnect             Errno = 187
	winErrorTimeout                  Errno = 1460
	winErrorBrokenPipe                     = 109
	winErrorNoData                         = 232
	winErrorBufferOverflow                 = 111
	winFileBegin                           = 0
	winFileCurrent                         = 1
	winFileEnd                             = 2
	winLockFileFailImmediately             = 0x00000001
	winLockFileExclusiveLock               = 0x00000002
	winStartfUseStdHandles                 = 0x00000100
	winCreateUnicodeEnvironment            = 0x00000400
	winExtendedStartupinfoPresent          = 0x00080000
	winProcessTerminate                    = 0x00000001
	winDuplicateSameAccess                 = 0x00000002
	winProcThreadAttributeHandleList       = 0x00020002
	winErrorInsufficientBuffer             = 122
	winInfinite                            = 0xffffffff
	winWaitObject0                         = 0
	winWaitFailed                          = 0xffffffff
	winStillActive                         = 259
	winStdInputHandle                      = ^uintptr(9)
	winStdOutputHandle                     = ^uintptr(10)
	winStdErrorHandle                      = ^uintptr(11)
)

var (
	ws2dllName                            = [...]uint16{'w', 's', '2', '_', '3', '2', '.', 'd', 'l', 'l', 0}
	kernel32dllName                       = [...]uint16{'k', 'e', 'r', 'n', 'e', 'l', '3', '2', '.', 'd', 'l', 'l', 0}
	bcryptprimitivesdllName               = [...]uint16{'b', 'c', 'r', 'y', 'p', 't', 'p', 'r', 'i', 'm', 'i', 't', 'i', 'v', 'e', 's', '.', 'd', 'l', 'l', 0}
	iphlpapidllName                       = [...]uint16{'i', 'p', 'h', 'l', 'p', 'a', 'p', 'i', '.', 'd', 'l', 'l', 0}
	wsaStartupName                        = [...]byte{'W', 'S', 'A', 'S', 't', 'a', 'r', 't', 'u', 'p', 0}
	wsaSocketWName                        = [...]byte{'W', 'S', 'A', 'S', 'o', 'c', 'k', 'e', 't', 'W', 0}
	wsaGetLastErrorName                   = [...]byte{'W', 'S', 'A', 'G', 'e', 't', 'L', 'a', 's', 't', 'E', 'r', 'r', 'o', 'r', 0}
	getAddrInfoWName                      = [...]byte{'G', 'e', 't', 'A', 'd', 'd', 'r', 'I', 'n', 'f', 'o', 'W', 0}
	freeAddrInfoWName                     = [...]byte{'F', 'r', 'e', 'e', 'A', 'd', 'd', 'r', 'I', 'n', 'f', 'o', 'W', 0}
	closeHandleName                       = [...]byte{'C', 'l', 'o', 's', 'e', 'H', 'a', 'n', 'd', 'l', 'e', 0}
	createPipeName                        = [...]byte{'C', 'r', 'e', 'a', 't', 'e', 'P', 'i', 'p', 'e', 0}
	createFileMappingWName                = [...]byte{'C', 'r', 'e', 'a', 't', 'e', 'F', 'i', 'l', 'e', 'M', 'a', 'p', 'p', 'i', 'n', 'g', 'W', 0}
	createProcessWName                    = [...]byte{'C', 'r', 'e', 'a', 't', 'e', 'P', 'r', 'o', 'c', 'e', 's', 's', 'W', 0}
	createFileWName                       = [...]byte{'C', 'r', 'e', 'a', 't', 'e', 'F', 'i', 'l', 'e', 'W', 0}
	createDirectoryWName                  = [...]byte{'C', 'r', 'e', 'a', 't', 'e', 'D', 'i', 'r', 'e', 'c', 't', 'o', 'r', 'y', 'W', 0}
	deleteFileWName                       = [...]byte{'D', 'e', 'l', 'e', 't', 'e', 'F', 'i', 'l', 'e', 'W', 0}
	deleteProcThreadAttributeListName     = [...]byte{'D', 'e', 'l', 'e', 't', 'e', 'P', 'r', 'o', 'c', 'T', 'h', 'r', 'e', 'a', 'd', 'A', 't', 't', 'r', 'i', 'b', 'u', 't', 'e', 'L', 'i', 's', 't', 0}
	duplicateHandleName                   = [...]byte{'D', 'u', 'p', 'l', 'i', 'c', 'a', 't', 'e', 'H', 'a', 'n', 'd', 'l', 'e', 0}
	findCloseName                         = [...]byte{'F', 'i', 'n', 'd', 'C', 'l', 'o', 's', 'e', 0}
	findFirstFileWName                    = [...]byte{'F', 'i', 'n', 'd', 'F', 'i', 'r', 's', 't', 'F', 'i', 'l', 'e', 'W', 0}
	findNextFileWName                     = [...]byte{'F', 'i', 'n', 'd', 'N', 'e', 'x', 't', 'F', 'i', 'l', 'e', 'W', 0}
	flushFileBuffersName                  = [...]byte{'F', 'l', 'u', 's', 'h', 'F', 'i', 'l', 'e', 'B', 'u', 'f', 'f', 'e', 'r', 's', 0}
	getCurrentDirectoryWName              = [...]byte{'G', 'e', 't', 'C', 'u', 'r', 'r', 'e', 'n', 't', 'D', 'i', 'r', 'e', 'c', 't', 'o', 'r', 'y', 'W', 0}
	getCurrentProcessIdName               = [...]byte{'G', 'e', 't', 'C', 'u', 'r', 'r', 'e', 'n', 't', 'P', 'r', 'o', 'c', 'e', 's', 's', 'I', 'd', 0}
	getExitCodeProcessName                = [...]byte{'G', 'e', 't', 'E', 'x', 'i', 't', 'C', 'o', 'd', 'e', 'P', 'r', 'o', 'c', 'e', 's', 's', 0}
	getFileAttributesWName                = [...]byte{'G', 'e', 't', 'F', 'i', 'l', 'e', 'A', 't', 't', 'r', 'i', 'b', 'u', 't', 'e', 's', 'W', 0}
	getFileInformationByHandleName        = [...]byte{'G', 'e', 't', 'F', 'i', 'l', 'e', 'I', 'n', 'f', 'o', 'r', 'm', 'a', 't', 'i', 'o', 'n', 'B', 'y', 'H', 'a', 'n', 'd', 'l', 'e', 0}
	getConsoleModeName                    = [...]byte{'G', 'e', 't', 'C', 'o', 'n', 's', 'o', 'l', 'e', 'M', 'o', 'd', 'e', 0}
	getConsoleScreenBufferInfoName        = [...]byte{'G', 'e', 't', 'C', 'o', 'n', 's', 'o', 'l', 'e', 'S', 'c', 'r', 'e', 'e', 'n', 'B', 'u', 'f', 'f', 'e', 'r', 'I', 'n', 'f', 'o', 0}
	getNumberOfConsoleInputEventsName     = [...]byte{'G', 'e', 't', 'N', 'u', 'm', 'b', 'e', 'r', 'O', 'f', 'C', 'o', 'n', 's', 'o', 'l', 'e', 'I', 'n', 'p', 'u', 't', 'E', 'v', 'e', 'n', 't', 's', 0}
	setConsoleModeName                    = [...]byte{'S', 'e', 't', 'C', 'o', 'n', 's', 'o', 'l', 'e', 'M', 'o', 'd', 'e', 0}
	writeConsoleWName                     = [...]byte{'W', 'r', 'i', 't', 'e', 'C', 'o', 'n', 's', 'o', 'l', 'e', 'W', 0}
	getLastErrorName                      = [...]byte{'G', 'e', 't', 'L', 'a', 's', 't', 'E', 'r', 'r', 'o', 'r', 0}
	getModuleFileNameWName                = [...]byte{'G', 'e', 't', 'M', 'o', 'd', 'u', 'l', 'e', 'F', 'i', 'l', 'e', 'N', 'a', 'm', 'e', 'W', 0}
	getStdHandleName                      = [...]byte{'G', 'e', 't', 'S', 't', 'd', 'H', 'a', 'n', 'd', 'l', 'e', 0}
	getSystemTimeAsFileTimeName           = [...]byte{'G', 'e', 't', 'S', 'y', 's', 't', 'e', 'm', 'T', 'i', 'm', 'e', 'A', 's', 'F', 'i', 'l', 'e', 'T', 'i', 'm', 'e', 0}
	getTempPathWName                      = [...]byte{'G', 'e', 't', 'T', 'e', 'm', 'p', 'P', 'a', 't', 'h', 'W', 0}
	queryPerformanceCounterName           = [...]byte{'Q', 'u', 'e', 'r', 'y', 'P', 'e', 'r', 'f', 'o', 'r', 'm', 'a', 'n', 'c', 'e', 'C', 'o', 'u', 'n', 't', 'e', 'r', 0}
	queryPerformanceFrequencyName         = [...]byte{'Q', 'u', 'e', 'r', 'y', 'P', 'e', 'r', 'f', 'o', 'r', 'm', 'a', 'n', 'c', 'e', 'F', 'r', 'e', 'q', 'u', 'e', 'n', 'c', 'y', 0}
	initializeProcThreadAttributeListName = [...]byte{'I', 'n', 'i', 't', 'i', 'a', 'l', 'i', 'z', 'e', 'P', 'r', 'o', 'c', 'T', 'h', 'r', 'e', 'a', 'd', 'A', 't', 't', 'r', 'i', 'b', 'u', 't', 'e', 'L', 'i', 's', 't', 0}
	lockFileExName                        = [...]byte{'L', 'o', 'c', 'k', 'F', 'i', 'l', 'e', 'E', 'x', 0}
	mapViewOfFileName                     = [...]byte{'M', 'a', 'p', 'V', 'i', 'e', 'w', 'O', 'f', 'F', 'i', 'l', 'e', 0}
	moveFileExWName                       = [...]byte{'M', 'o', 'v', 'e', 'F', 'i', 'l', 'e', 'E', 'x', 'W', 0}
	openFileMappingWName                  = [...]byte{'O', 'p', 'e', 'n', 'F', 'i', 'l', 'e', 'M', 'a', 'p', 'p', 'i', 'n', 'g', 'W', 0}
	peekNamedPipeName                     = [...]byte{'P', 'e', 'e', 'k', 'N', 'a', 'm', 'e', 'd', 'P', 'i', 'p', 'e', 0}
	readFileName                          = [...]byte{'R', 'e', 'a', 'd', 'F', 'i', 'l', 'e', 0}
	readConsoleWName                      = [...]byte{'R', 'e', 'a', 'd', 'C', 'o', 'n', 's', 'o', 'l', 'e', 'W', 0}
	removeDirectoryWName                  = [...]byte{'R', 'e', 'm', 'o', 'v', 'e', 'D', 'i', 'r', 'e', 'c', 't', 'o', 'r', 'y', 'W', 0}
	setEndOfFileName                      = [...]byte{'S', 'e', 't', 'E', 'n', 'd', 'O', 'f', 'F', 'i', 'l', 'e', 0}
	setFileTimeName                       = [...]byte{'S', 'e', 't', 'F', 'i', 'l', 'e', 'T', 'i', 'm', 'e', 0}
	setFilePointerExName                  = [...]byte{'S', 'e', 't', 'F', 'i', 'l', 'e', 'P', 'o', 'i', 'n', 't', 'e', 'r', 'E', 'x', 0}
	setHandleInformationName              = [...]byte{'S', 'e', 't', 'H', 'a', 'n', 'd', 'l', 'e', 'I', 'n', 'f', 'o', 'r', 'm', 'a', 't', 'i', 'o', 'n', 0}
	setCurrentDirectoryWName              = [...]byte{'S', 'e', 't', 'C', 'u', 'r', 'r', 'e', 'n', 't', 'D', 'i', 'r', 'e', 'c', 't', 'o', 'r', 'y', 'W', 0}
	sleepName                             = [...]byte{'S', 'l', 'e', 'e', 'p', 0}
	terminateProcessName                  = [...]byte{'T', 'e', 'r', 'm', 'i', 'n', 'a', 't', 'e', 'P', 'r', 'o', 'c', 'e', 's', 's', 0}
	unmapViewOfFileName                   = [...]byte{'U', 'n', 'm', 'a', 'p', 'V', 'i', 'e', 'w', 'O', 'f', 'F', 'i', 'l', 'e', 0}
	unlockFileExName                      = [...]byte{'U', 'n', 'l', 'o', 'c', 'k', 'F', 'i', 'l', 'e', 'E', 'x', 0}
	virtualAllocName                      = [...]byte{'V', 'i', 'r', 't', 'u', 'a', 'l', 'A', 'l', 'l', 'o', 'c', 0}
	virtualFreeName                       = [...]byte{'V', 'i', 'r', 't', 'u', 'a', 'l', 'F', 'r', 'e', 'e', 0}
	virtualProtectName                    = [...]byte{'V', 'i', 'r', 't', 'u', 'a', 'l', 'P', 'r', 'o', 't', 'e', 'c', 't', 0}
	updateProcThreadAttributeName         = [...]byte{'U', 'p', 'd', 'a', 't', 'e', 'P', 'r', 'o', 'c', 'T', 'h', 'r', 'e', 'a', 'd', 'A', 't', 't', 'r', 'i', 'b', 'u', 't', 'e', 0}
	waitForSingleObjectName               = [...]byte{'W', 'a', 'i', 't', 'F', 'o', 'r', 'S', 'i', 'n', 'g', 'l', 'e', 'O', 'b', 'j', 'e', 'c', 't', 0}
	writeFileName                         = [...]byte{'W', 'r', 'i', 't', 'e', 'F', 'i', 'l', 'e', 0}
	processPrngName                       = [...]byte{'P', 'r', 'o', 'c', 'e', 's', 's', 'P', 'r', 'n', 'g', 0}
	getAdaptersInfoName                   = [...]byte{'G', 'e', 't', 'A', 'd', 'a', 'p', 't', 'e', 'r', 's', 'I', 'n', 'f', 'o', 0}
	getNetworkParamsName                  = [...]byte{'G', 'e', 't', 'N', 'e', 't', 'w', 'o', 'r', 'k', 'P', 'a', 'r', 'a', 'm', 's', 0}
	acceptName                            = [...]byte{'a', 'c', 'c', 'e', 'p', 't', 0}
	bindName                              = [...]byte{'b', 'i', 'n', 'd', 0}
	closesocketName                       = [...]byte{'c', 'l', 'o', 's', 'e', 's', 'o', 'c', 'k', 'e', 't', 0}
	connectName                           = [...]byte{'c', 'o', 'n', 'n', 'e', 'c', 't', 0}
	getpeernameName                       = [...]byte{'g', 'e', 't', 'p', 'e', 'e', 'r', 'n', 'a', 'm', 'e', 0}
	getsocknameName                       = [...]byte{'g', 'e', 't', 's', 'o', 'c', 'k', 'n', 'a', 'm', 'e', 0}
	getsockoptName                        = [...]byte{'g', 'e', 't', 's', 'o', 'c', 'k', 'o', 'p', 't', 0}
	ioctlsocketName                       = [...]byte{'i', 'o', 'c', 't', 'l', 's', 'o', 'c', 'k', 'e', 't', 0}
	listenName                            = [...]byte{'l', 'i', 's', 't', 'e', 'n', 0}
	recvName                              = [...]byte{'r', 'e', 'c', 'v', 0}
	recvfromName                          = [...]byte{'r', 'e', 'c', 'v', 'f', 'r', 'o', 'm', 0}
	sendName                              = [...]byte{'s', 'e', 'n', 'd', 0}
	selectName                            = [...]byte{'s', 'e', 'l', 'e', 'c', 't', 0}
	sendtoName                            = [...]byte{'s', 'e', 'n', 'd', 't', 'o', 0}
	setsockoptName                        = [...]byte{'s', 'e', 't', 's', 'o', 'c', 'k', 'o', 'p', 't', 0}
	shutdownName                          = [...]byte{'s', 'h', 'u', 't', 'd', 'o', 'w', 'n', 0}
)

type cosmoHostWSAData struct {
	Version      uint16
	HighVersion  uint16
	MaxSockets   uint16
	MaxUdpDg     uint16
	VendorInfo   *byte
	Description  [winWSADESCRIPTION_LEN + 1]byte
	SystemStatus [winWSASYS_STATUS_LEN + 1]byte
}

type cosmoHostSockaddrInet4 struct {
	Family uint16
	Port   uint16
	Addr   [4]byte
	Zero   [8]byte
}

type cosmoHostSockaddrInet6 struct {
	Family   uint16
	Port     uint16
	Flowinfo uint32
	Addr     [16]byte
	ScopeId  uint32
}

type cosmoHostAddrinfoW struct {
	Flags     int32
	Family    int32
	Socktype  int32
	Protocol  int32
	Addrlen   uintptr
	Canonname *uint16
	Addr      unsafe.Pointer
	Next      *cosmoHostAddrinfoW
}

var cosmoHostWSAOnce sync.Once
var cosmoHostWSAErr Errno
var cosmoHostSocketMu sync.Mutex
var cosmoHostSockets = make(map[int]*cosmoHostSocketState)
var cosmoHostSocketCount atomic.Uint32
var cosmoHostSocketGeneration atomic.Uint64
var cosmoHostFileMu sync.Mutex
var cosmoHostFiles = make(map[int]cosmoHostFileState)
var cosmoHostPositionedIOMu sync.Mutex
var cosmoHostMmapMu sync.Mutex
var cosmoHostMmaps = make(map[uintptr]cosmoHostMmapState)
var cosmoHostFixedMmaps = make(map[uintptr]cosmoHostMmapState)
var cosmoHostProcMu sync.Mutex
var cosmoHostProcGroups = make(map[int]int)
var cosmoHostProcHandles = make(map[int]uintptr)
var cosmoHostProcSignals = make(map[int]Signal)
var cosmoHostSignalBits *uint64
var cosmoHostWindowsRoot string
var cosmoHostWindowsTemp string
var cosmoHostLockMu sync.Mutex
var cosmoHostLocks = make(map[int][]cosmoHostFileLock)

type cosmoHostDirentEntry struct {
	name  string
	isDir bool
}

type cosmoHostCoord struct {
	X int16
	Y int16
}

type cosmoHostSmallRect struct {
	Left   int16
	Top    int16
	Right  int16
	Bottom int16
}

type cosmoHostConsoleScreenBufferInfo struct {
	Size              cosmoHostCoord
	CursorPosition    cosmoHostCoord
	Attributes        uint16
	Window            cosmoHostSmallRect
	MaximumWindowSize cosmoHostCoord
}

type cosmoHostFileState struct {
	path         string
	mode         uint32
	isDir        bool
	isNull       bool
	isConsole    bool
	consoleIn    uintptr
	consoleOut   uintptr
	consoleHeld  bool
	consolePoll  bool
	nonblock     bool
	direntRead   bool
	direntLoaded bool
	direntIndex  uint64
	dirents      []cosmoHostDirentEntry
	offset       int64
}

type cosmoHostMmapState struct {
	fd            int
	path          string
	offset        int64
	length        uintptr
	remain        uintptr
	shared        bool
	write         bool
	direct        bool
	mappingHandle uintptr
	mappingView   uintptr
	mappingDelta  uintptr
}

type cosmoHostFileLock struct {
	start  uint64
	length uint64
	typ    int16
}

const (
	CosmoHostIfFlagUp = 1 << iota
	CosmoHostIfFlagBroadcast
	CosmoHostIfFlagLoopback
	CosmoHostIfFlagPointToPoint
	CosmoHostIfFlagMulticast
)

type CosmoHostNetAddr struct {
	IP     [16]byte
	IPLen  int
	Prefix int
}

type CosmoHostNetInterface struct {
	Index        int
	Name         string
	Flags        int
	MTU          int
	HardwareAddr []byte
	Addrs        []CosmoHostNetAddr
}

type CosmoHostIPAddr struct {
	IP     [16]byte
	IPLen  int
	ZoneID uint32
}

type cosmoHostIPAddrString struct {
	Next      *cosmoHostIPAddrString
	IPAddress [16]byte
	IPMask    [16]byte
	Context   uint32
}

type cosmoHostIPAdapterInfo struct {
	Next                *cosmoHostIPAdapterInfo
	ComboIndex          uint32
	AdapterName         [260]byte
	Description         [132]byte
	AddressLength       uint32
	Address             [8]byte
	Index               uint32
	Type                uint32
	DhcpEnabled         uint32
	CurrentIPAddress    *cosmoHostIPAddrString
	IPAddressList       cosmoHostIPAddrString
	GatewayList         cosmoHostIPAddrString
	DhcpServer          cosmoHostIPAddrString
	HaveWins            bool
	PrimaryWinsServer   cosmoHostIPAddrString
	SecondaryWinsServer cosmoHostIPAddrString
	LeaseObtained       int64
	LeaseExpires        int64
}

type cosmoHostFixedInfo struct {
	HostName         [132]byte
	DomainName       [132]byte
	CurrentDnsServer *cosmoHostIPAddrString
	DnsServerList    cosmoHostIPAddrString
	NodeType         uint32
	ScopeId          [260]byte
	EnableRouting    uint32
	EnableProxy      uint32
	EnableDns        uint32
}

type cosmoHostByHandleFileInformation struct {
	FileAttributes     uint32
	CreationTimeLow    uint32
	CreationTimeHigh   uint32
	LastAccessTimeLow  uint32
	LastAccessTimeHigh uint32
	LastWriteTimeLow   uint32
	LastWriteTimeHigh  uint32
	VolumeSerialNumber uint32
	FileSizeHigh       uint32
	FileSizeLow        uint32
	NumberOfLinks      uint32
	FileIndexHigh      uint32
	FileIndexLow       uint32
}

type cosmoHostFindData struct {
	FileAttributes     uint32
	CreationTimeLow    uint32
	CreationTimeHigh   uint32
	LastAccessTimeLow  uint32
	LastAccessTimeHigh uint32
	LastWriteTimeLow   uint32
	LastWriteTimeHigh  uint32
	FileSizeHigh       uint32
	FileSizeLow        uint32
	Reserved0          uint32
	Reserved1          uint32
	FileName           [260]uint16
	AlternateFileName  [14]uint16
	FileType           uint32
	CreatorType        uint32
	FinderFlags        uint16
}

type cosmoHostSocketState struct {
	mu           sync.Mutex
	generation   uint64
	peer         int
	readPending  bool
	writePending bool
	connecting   bool
	closing      bool
	listening    bool
	waiters      int
	unregistered bool
	oobQueue     [][]byte
	keepalive    int32
}

type cosmoHostFdSet struct {
	Count uint32
	Array [64]uintptr
}

type cosmoHostTimeval struct {
	Sec  int32
	Usec int32
}

type cosmoHostStartupInfo struct {
	Cb            uint32
	Reserved      *uint16
	Desktop       *uint16
	Title         *uint16
	X             uint32
	Y             uint32
	XSize         uint32
	YSize         uint32
	XCountChars   uint32
	YCountChars   uint32
	FillAttribute uint32
	Flags         uint32
	ShowWindow    uint16
	Reserved2     uint16
	Reserved2Ptr  *byte
	StdInput      uintptr
	StdOutput     uintptr
	StdErr        uintptr
}

type cosmoHostStartupInfoEx struct {
	StartupInfo             cosmoHostStartupInfo
	ProcThreadAttributeList uintptr
}

type cosmoHostProcessInformation struct {
	Process   uintptr
	Thread    uintptr
	ProcessID uint32
	ThreadID  uint32
}

func cosmoHostWindows() bool {
	return goarch.ArchFamily == goarch.AMD64 && cosmoRefreshHostState()&cosmo.HOSTWINDOWS != 0
}

func CosmoHostWindows() bool {
	return cosmoHostWindows()
}

func cosmoHostLoadKernel32Proc(dst *stdFunction, name *byte) bool {
	if *dst != nil {
		return true
	}
	p := runtimeCosmoLoadSystemLibraryProc(&kernel32dllName[0], name)
	if p == 0 {
		return false
	}
	*dst = stdFunction(unsafe.Pointer(p))
	return true
}

func cosmoHostLoadBcryptPrimitivesProc(dst *stdFunction, name *byte) bool {
	if *dst != nil {
		return true
	}
	p := runtimeCosmoLoadSystemLibraryProc(&bcryptprimitivesdllName[0], name)
	if p == 0 {
		return false
	}
	*dst = stdFunction(unsafe.Pointer(p))
	return true
}

func cosmoHostLoadIphlpapiProc(dst *stdFunction, name *byte) bool {
	if *dst != nil {
		return true
	}
	p := runtimeCosmoLoadSystemLibraryProc(&iphlpapidllName[0], name)
	if p == 0 {
		return false
	}
	*dst = stdFunction(unsafe.Pointer(p))
	return true
}

func cosmoHostWSAInit() Errno {
	if !cosmoHostWindows() {
		return ENOSYS
	}
	cosmoHostWSAOnce.Do(func() {
		load := func(dst *stdFunction, name *byte) {
			if cosmoHostWSAErr != 0 {
				return
			}
			p := runtimeCosmoLoadSystemLibraryProc(&ws2dllName[0], name)
			if p == 0 {
				cosmoHostWSAErr = ENOSYS
				return
			}
			*dst = stdFunction(unsafe.Pointer(p))
		}
		load(&_WSAStartup, &wsaStartupName[0])
		load(&_WSASocketW, &wsaSocketWName[0])
		load(&_WSAGetLastError, &wsaGetLastErrorName[0])
		load(&_GetAddrInfoW, &getAddrInfoWName[0])
		load(&_FreeAddrInfoW, &freeAddrInfoWName[0])
		load(&_accept, &acceptName[0])
		load(&_bind, &bindName[0])
		load(&_closesocket, &closesocketName[0])
		load(&_connect, &connectName[0])
		load(&_getpeername, &getpeernameName[0])
		load(&_getsockname, &getsocknameName[0])
		load(&_getsockopt, &getsockoptName[0])
		load(&_ioctlsocket, &ioctlsocketName[0])
		load(&_listen, &listenName[0])
		load(&_recv, &recvName[0])
		load(&_recvfrom, &recvfromName[0])
		load(&_select, &selectName[0])
		load(&_send, &sendName[0])
		load(&_sendto, &sendtoName[0])
		load(&_setsockopt, &setsockoptName[0])
		load(&_shutdown, &shutdownName[0])
		if cosmoHostWSAErr != 0 {
			return
		}
		var data cosmoHostWSAData
		r := runtimeCosmoStdcallNoG(_WSAStartup, 0x202, uintptr(unsafe.Pointer(&data)))
		if r != 0 {
			cosmoHostWSAErr = cosmoHostSockErr(Errno(r))
		}
	})
	return cosmoHostWSAErr
}

func cosmoHostRegisterSocket(fd int) {
	st := &cosmoHostSocketState{generation: cosmoHostSocketGeneration.Add(1)}
	cosmoHostSocketMu.Lock()
	cosmoHostSockets[fd] = st
	cosmoHostSocketMu.Unlock()
	cosmoHostSocketCount.Add(1)
}

func cosmoHostSetSocketPeer(fd int, peer int) {
	if st := cosmoHostSocketStateFor(fd); st != nil {
		st.mu.Lock()
		st.peer = peer
		st.mu.Unlock()
	}
}

func cosmoHostSetSocketConnecting(fd int, connecting bool) {
	if st := cosmoHostSocketStateFor(fd); st != nil {
		st.mu.Lock()
		st.connecting = connecting
		st.mu.Unlock()
	}
}

func cosmoHostSocketConnecting(fd int) bool {
	if st := cosmoHostSocketStateFor(fd); st != nil {
		st.mu.Lock()
		connecting := st.connecting
		st.mu.Unlock()
		return connecting
	}
	return false
}

func cosmoHostUnregisterSocket(fd int) {
	var st *cosmoHostSocketState
	cosmoHostSocketMu.Lock()
	if current, ok := cosmoHostSockets[fd]; ok {
		st = current
		delete(cosmoHostSockets, fd)
		cosmoHostSocketCount.Add(^uint32(0))
	}
	cosmoHostSocketMu.Unlock()
	if st != nil {
		st.mu.Lock()
		st.unregistered = true
		st.mu.Unlock()
	}
}

func cosmoHostIsSocket(fd int) bool {
	return cosmoHostSocketStateFor(fd) != nil
}

func cosmoHostRegisterFile(fd int, st cosmoHostFileState) {
	cosmoHostFileMu.Lock()
	cosmoHostFiles[fd] = st
	cosmoHostFileMu.Unlock()
}

func cosmoHostUnregisterFile(fd int) {
	cosmoHostFileMu.Lock()
	delete(cosmoHostFiles, fd)
	cosmoHostFileMu.Unlock()
	cosmoHostLockMu.Lock()
	delete(cosmoHostLocks, fd)
	cosmoHostLockMu.Unlock()
}

func cosmoHostFileStateFor(fd int) (cosmoHostFileState, bool) {
	cosmoHostFileMu.Lock()
	st, ok := cosmoHostFiles[fd]
	cosmoHostFileMu.Unlock()
	return st, ok
}

func cosmoHostUpdateFileState(fd int, fn func(*cosmoHostFileState)) bool {
	cosmoHostFileMu.Lock()
	st, ok := cosmoHostFiles[fd]
	if ok {
		fn(&st)
		cosmoHostFiles[fd] = st
	}
	cosmoHostFileMu.Unlock()
	return ok
}

func cosmoHostSocketStateFor(fd int) *cosmoHostSocketState {
	cosmoHostSocketMu.Lock()
	st := cosmoHostSockets[fd]
	cosmoHostSocketMu.Unlock()
	return st
}

func cosmoHostSocketStateCurrent(fd int, st *cosmoHostSocketState) bool {
	cosmoHostSocketMu.Lock()
	current := cosmoHostSockets[fd]
	cosmoHostSocketMu.Unlock()
	return current == st
}

func cosmoHostSocketGenerationCurrent(fd int, st *cosmoHostSocketState, generation uint64) bool {
	cosmoHostSocketMu.Lock()
	current := cosmoHostSockets[fd]
	cosmoHostSocketMu.Unlock()
	return current == st && st.generation == generation
}

func cosmoHostSocketWaitStart(st *cosmoHostSocketState) (closing bool) {
	st.mu.Lock()
	st.waiters++
	closing = st.closing || st.unregistered
	st.mu.Unlock()
	return
}

func cosmoHostSocketWaitDone(st *cosmoHostSocketState) (closing bool) {
	st.mu.Lock()
	st.waiters--
	closing = st.closing || st.unregistered
	st.mu.Unlock()
	return closing
}

func cosmoHostSockErr(e Errno) Errno {
	switch e {
	case 0:
		return 0
	case winWSAEWOULDBLOCK:
		return EAGAIN
	case winWSAEINPROGRESS:
		return EINPROGRESS
	case winWaitTimeout, winErrorStaleConnect, winErrorTimeout:
		return EINPROGRESS
	case winWSAEALREADY:
		return EALREADY
	case winWSAEISCONN:
		return EISCONN
	case winWSAENOTCONN:
		return ENOTCONN
	case winWSAENOTSOCK:
		return EBADF
	case 10022: // WSAEINVAL
		return EINVAL
	case winWSAECONNABORTED:
		return ECONNABORTED
	case winWSAECONNRESET:
		return ECONNRESET
	case winWSAECONNREFUSED:
		return ECONNREFUSED
	case winWSAESHUTDOWN:
		return EPIPE
	default:
		return e
	}
}

func cosmoHostLastSockErr() Errno {
	raw := Errno(runtimeCosmoStdcallNoG(_WSAGetLastError))
	if raw < 10_000 {
		// A failed Winsock call must set an error. If the host-call trampoline
		// loses the thread-local value, it may expose zero or an unrelated Win32
		// error. Retry instead of reporting a false EOF or Linux errno.
		return EAGAIN
	}
	return cosmoHostSockErr(raw)
}

func cosmoHostRetrySockErr(errno Errno) bool {
	return errno == EAGAIN || errno == EINPROGRESS || errno == EALREADY
}

func cosmoHostSocketError(r uintptr) bool {
	return r == winSocketError || r == winSocketError32
}

func cosmoHostArmSocket(fd int, mode int32) {
	st := cosmoHostSocketStateFor(fd)
	if st == nil {
		return
	}
	st.mu.Lock()
	generation := st.generation
	if st.closing {
		st.mu.Unlock()
		runtimeCosmoNetpollReady(uintptr(fd), mode)
		return
	}
	if mode == 'r' {
		if st.readPending {
			st.mu.Unlock()
			return
		}
		st.readPending = true
	} else {
		if st.writePending {
			st.mu.Unlock()
			return
		}
		st.writePending = true
	}
	st.mu.Unlock()
	go cosmoHostSocketWait(fd, mode, st, generation)
}

//go:linkname runtimeCosmoNetpollArm syscall.runtimeCosmoNetpollArm
func runtimeCosmoNetpollArm(fd uintptr, mode int32) {
	cosmoHostArmSocket(int(fd), mode)
}

func cosmoHostSocketWait(fd int, mode int32, st *cosmoHostSocketState, generation uint64) {
	var stackReserve [32 << 10]byte
	stackReserve[0] = byte(fd)
	stackReserve[len(stackReserve)-1] = byte(mode)
	cosmoHostWaitSocket(fd, mode, st, generation)
	if stackReserve[0] == 0xff {
		runtimeWrite(2, unsafe.Pointer(&stackReserve[0]), 1)
	}
	st.mu.Lock()
	if mode == 'r' {
		st.readPending = false
	} else {
		st.writePending = false
	}
	st.mu.Unlock()
	closing := cosmoHostSocketWaitDone(st)
	if closing || !cosmoHostSocketGenerationCurrent(fd, st, generation) {
		return
	}
	runtimeCosmoNetpollReady(uintptr(fd), mode)
}

func cosmoHostWaitSocket(fd int, mode int32, st *cosmoHostSocketState, generation uint64) bool {
	closing := cosmoHostSocketWaitStart(st)
	if closing {
		return false
	}
	st.mu.Lock()
	listening := st.listening
	st.mu.Unlock()
	var readfds, writefds, exceptfds cosmoHostFdSet
	if mode == 'r' {
		readfds.Count = 1
		readfds.Array[0] = uintptr(fd)
	} else {
		writefds.Count = 1
		writefds.Array[0] = uintptr(fd)
		if cosmoHostSocketConnecting(fd) {
			exceptfds.Count = 1
			exceptfds.Array[0] = uintptr(fd)
		}
	}
	var rptr, wptr, eptr uintptr
	if mode == 'r' {
		rptr = uintptr(unsafe.Pointer(&readfds))
	} else {
		wptr = uintptr(unsafe.Pointer(&writefds))
		if exceptfds.Count != 0 {
			eptr = uintptr(unsafe.Pointer(&exceptfds))
		}
	}
	var tv cosmoHostTimeval
	tv.Usec = 10 * 1000
	tptr := uintptr(unsafe.Pointer(&tv))
	var r uintptr
	for {
		runtime_entersyscallblock()
		r = runtimeCosmoStdcall5NoG(_select, 0, rptr, wptr, eptr, tptr)
		runtime_exitsyscall()
		if r != 0 {
			break
		}
		st.mu.Lock()
		closing := st.closing || st.unregistered
		st.mu.Unlock()
		if closing || !cosmoHostSocketGenerationCurrent(fd, st, generation) {
			return false
		}
		if listening {
			continue
		}
		return false
	}
	if r == 0 || cosmoHostSocketError(r) {
		return false
	}
	return true
}

func cosmoHostConnectStatus(fd int) (Errno, bool) {
	var writefds, exceptfds cosmoHostFdSet
	writefds.Count = 1
	writefds.Array[0] = uintptr(fd)
	exceptfds.Count = 1
	exceptfds.Array[0] = uintptr(fd)
	var tv cosmoHostTimeval
	r := runtimeCosmoStdcall5NoG(_select, 0, 0, uintptr(unsafe.Pointer(&writefds)), uintptr(unsafe.Pointer(&exceptfds)), uintptr(unsafe.Pointer(&tv)))
	if r == 0 {
		return EINPROGRESS, false
	}
	if cosmoHostSocketError(r) {
		return cosmoHostLastSockErr(), true
	}
	var serr int32
	vallen := _Socklen(unsafe.Sizeof(serr))
	if cosmoHostSocketError(runtimeCosmoStdcallNoG(_getsockopt, uintptr(fd), uintptr(winSOL_SOCKET), uintptr(winSO_ERROR), uintptr(unsafe.Pointer(&serr)), uintptr(unsafe.Pointer(&vallen)))) {
		return cosmoHostLastSockErr(), true
	}
	return cosmoHostSockErr(Errno(serr)), true
}

func cosmoHostDomain(domain int) (int, Errno) {
	switch domain {
	case AF_INET:
		return winAF_INET, 0
	case AF_INET6:
		return winAF_INET6, 0
	case AF_UNSPEC:
		return AF_UNSPEC, 0
	default:
		return 0, EAFNOSUPPORT
	}
}

func cosmoHostSockaddr(addr unsafe.Pointer, addrlen _Socklen) (unsafe.Pointer, _Socklen, Errno) {
	if addr == nil {
		return nil, 0, 0
	}
	switch (*RawSockaddr)(addr).Family {
	case AF_INET:
		in := (*RawSockaddrInet4)(addr)
		out := (*cosmoHostSockaddrInet4)(addr)
		*out = cosmoHostSockaddrInet4{Family: winAF_INET, Port: in.Port, Addr: in.Addr}
		return unsafe.Pointer(out), _Socklen(unsafe.Sizeof(*out)), 0
	case AF_INET6:
		in := (*RawSockaddrInet6)(addr)
		out := (*cosmoHostSockaddrInet6)(addr)
		*out = cosmoHostSockaddrInet6{Family: winAF_INET6, Port: in.Port, Flowinfo: in.Flowinfo, Addr: in.Addr, ScopeId: in.Scope_id}
		return unsafe.Pointer(out), _Socklen(unsafe.Sizeof(*out)), 0
	default:
		return nil, addrlen, EAFNOSUPPORT
	}
}

func cosmoHostSockaddrFromHost(rsa *RawSockaddrAny) {
	switch (*RawSockaddr)(unsafe.Pointer(rsa)).Family {
	case winAF_INET:
		in := (*cosmoHostSockaddrInet4)(unsafe.Pointer(rsa))
		out := (*RawSockaddrInet4)(unsafe.Pointer(rsa))
		*out = RawSockaddrInet4{Family: AF_INET, Port: in.Port, Addr: in.Addr}
	case winAF_INET6:
		in := (*cosmoHostSockaddrInet6)(unsafe.Pointer(rsa))
		out := (*RawSockaddrInet6)(unsafe.Pointer(rsa))
		*out = RawSockaddrInet6{Family: AF_INET6, Port: in.Port, Flowinfo: in.Flowinfo, Addr: in.Addr, Scope_id: in.ScopeId}
	}
}

func cosmoHostSetNonblockSocket(fd int, nonblocking bool) (Errno, bool) {
	if !cosmoHostWindows() {
		return 0, false
	}
	if st, ok := cosmoHostFileStateFor(fd); ok && st.isConsole {
		// Console handles have no overlapped/non-blocking mode. Report
		// success so os.newFile leaves the descriptor in blocking mode;
		// the read path polls the input queue itself and can be
		// interrupted through VMIN=0.
		return 0, true
	}
	if !cosmoHostIsSocket(fd) {
		return 0, false
	}
	var v uint32
	if nonblocking {
		v = 1
	}
	r := runtimeCosmoStdcallNoG(_ioctlsocket, uintptr(fd), winFIONBIO, uintptr(unsafe.Pointer(&v)))
	if cosmoHostSocketError(r) {
		return EINVAL, true
	}
	return 0, true
}

func cosmoHostSocket(domain, typ, proto int) (int, Errno, bool) {
	if err := cosmoHostWSAInit(); err != 0 {
		return -1, err, cosmoHostWindows()
	}
	af, errno := cosmoHostDomain(domain)
	if errno != 0 {
		return -1, errno, true
	}
	base := typ &^ (SOCK_NONBLOCK | SOCK_CLOEXEC)
	s := runtimeCosmoStdcallNoG(_WSASocketW, uintptr(af), uintptr(base), uintptr(proto), 0, 0, winWSAFlagOverlapped)
	if s == winInvalidSocket {
		return -1, EINVAL, true
	}
	cosmoHostRegisterSocket(int(s))
	if errno, _ := cosmoHostSetNonblockSocket(int(s), true); errno != 0 {
		runtimeCosmoStdcallNoG(_closesocket, s)
		cosmoHostUnregisterSocket(int(s))
		return -1, errno, true
	}
	return int(s), 0, true
}

func cosmoHostBind(s int, addr unsafe.Pointer, addrlen _Socklen) (Errno, bool) {
	if !cosmoHostWindows() || !cosmoHostIsSocket(s) {
		return 0, false
	}
	a, n, errno := cosmoHostSockaddr(addr, addrlen)
	if errno != 0 {
		return errno, true
	}
	if cosmoHostSocketError(runtimeCosmoStdcallNoG(_bind, uintptr(s), uintptr(a), uintptr(n))) {
		return EINVAL, true
	}
	return 0, true
}

func cosmoHostConnect(s int, addr unsafe.Pointer, addrlen _Socklen) (Errno, bool) {
	if !cosmoHostWindows() || !cosmoHostIsSocket(s) {
		return 0, false
	}
	a, n, errno := cosmoHostSockaddr(addr, addrlen)
	if errno != 0 {
		return errno, true
	}
	r := runtimeCosmoStdcallNoG(_connect, uintptr(s), uintptr(a), uintptr(n))
	if cosmoHostSocketError(r) {
		errno := cosmoHostLastSockErr()
		if errno == 0 || errno == EAGAIN {
			errno = EINPROGRESS
		}
		if cosmoHostRetrySockErr(errno) {
			cosmoHostSetSocketConnecting(s, true)
			return errno, true
		}
		return errno, true
	}
	cosmoHostSetSocketConnecting(s, false)
	return 0, true
}

func cosmoHostListen(s int, backlog int) (Errno, bool) {
	if !cosmoHostWindows() || !cosmoHostIsSocket(s) {
		return 0, false
	}
	if cosmoHostSocketError(runtimeCosmoStdcallNoG(_listen, uintptr(s), uintptr(backlog))) {
		return EINVAL, true
	}
	if st := cosmoHostSocketStateFor(s); st != nil {
		st.mu.Lock()
		st.listening = true
		st.mu.Unlock()
	}
	return 0, true
}

func cosmoHostAccept4(s int, rsa *RawSockaddrAny, addrlen *_Socklen, flags int) (int, Errno, bool) {
	if !cosmoHostWindows() || !cosmoHostIsSocket(s) {
		return -1, 0, false
	}
	if st := cosmoHostSocketStateFor(s); st != nil {
		st.mu.Lock()
		closing := st.closing
		st.mu.Unlock()
		if closing {
			return -1, EBADF, true
		}
	}
	for {
		var peer cosmoHostSockaddrInet6
		peerLen := _Socklen(unsafe.Sizeof(peer))
		fd := runtimeCosmoStdcallNoG(_accept, uintptr(s), uintptr(unsafe.Pointer(&peer)), uintptr(unsafe.Pointer(&peerLen)))
		if fd != winInvalidSocket && !cosmoHostSocketError(fd) {
			cosmoHostRegisterSocket(int(fd))
			if rsa != nil && addrlen != nil {
				switch peer.Family {
				case winAF_INET:
					in := (*cosmoHostSockaddrInet4)(unsafe.Pointer(&peer))
					*rsa = RawSockaddrAny{}
					*(*RawSockaddrInet4)(unsafe.Pointer(rsa)) = RawSockaddrInet4{Family: AF_INET, Port: in.Port, Addr: in.Addr}
					*addrlen = _Socklen(unsafe.Sizeof(RawSockaddrInet4{}))
				case winAF_INET6:
					*rsa = RawSockaddrAny{}
					*(*RawSockaddrInet6)(unsafe.Pointer(rsa)) = RawSockaddrInet6{Family: AF_INET6, Port: peer.Port, Flowinfo: peer.Flowinfo, Addr: peer.Addr, Scope_id: peer.ScopeId}
					*addrlen = _Socklen(unsafe.Sizeof(RawSockaddrInet6{}))
				default:
					runtimeCosmoStdcallNoG(_closesocket, fd)
					cosmoHostUnregisterSocket(int(fd))
					return -1, EAFNOSUPPORT, true
				}
			}
			return int(fd), 0, true
		}
		if errno := cosmoHostLastSockErr(); !cosmoHostRetrySockErr(errno) {
			st := cosmoHostSocketStateFor(s)
			if st == nil {
				return -1, errno, true
			}
			st.mu.Lock()
			retry := st.listening && !st.closing && !st.unregistered
			st.mu.Unlock()
			if !retry {
				return -1, errno, true
			}
		}
		cosmoHostArmSocket(s, 'r')
		return -1, EAGAIN, true
	}
}

func cosmoHostClose(fd int) (Errno, bool) {
	if !cosmoHostWindows() {
		return 0, false
	}
	st := cosmoHostSocketStateFor(fd)
	if st == nil {
		if fd <= 2 {
			return 0, false
		}
		if fileState, ok := cosmoHostFileStateFor(fd); ok && fileState.isConsole {
			cosmoHostUnregisterFile(fd)
			cosmoHostConsoleClose(fileState)
			return 0, true
		}
		cosmoHostUnregisterFile(fd)
		if !cosmoHostLoadKernel32Proc(&_CloseHandle, &closeHandleName[0]) {
			return ENOSYS, true
		}
		if runtimeCosmoStdcallNoG(_CloseHandle, uintptr(fd)) == 0 {
			return EIO, true
		}
		return 0, true
	}
	st.mu.Lock()
	st.closing = true
	st.readPending = false
	st.writePending = false
	st.mu.Unlock()
	runtimeCosmoNetpollReady(uintptr(fd), 'r')
	runtimeCosmoNetpollReady(uintptr(fd), 'w')
	r := runtimeCosmoStdcallNoG(_closesocket, uintptr(fd))
	if cosmoHostSocketError(r) {
		return 0, false
	}
	runtimeCosmoNetpollReady(uintptr(fd), 'r')
	runtimeCosmoNetpollReady(uintptr(fd), 'w')
	cosmoHostUnregisterSocket(fd)
	return 0, true
}

func cosmoHostReadSocket(fd int, p []byte) (int, Errno, bool) {
	if !cosmoHostWindows() || !cosmoHostIsSocket(fd) {
		return 0, 0, false
	}
	if st := cosmoHostSocketStateFor(fd); st != nil {
		st.mu.Lock()
		closing := st.closing
		st.mu.Unlock()
		if closing {
			return 0, EBADF, true
		}
	}
	var ptr unsafe.Pointer
	if len(p) != 0 {
		ptr = unsafe.Pointer(&p[0])
	}
	for {
		r := runtimeCosmoStdcallNoG(_recv, uintptr(fd), uintptr(ptr), uintptr(len(p)), 0)
		if !cosmoHostSocketError(r) {
			return int(r), 0, true
		}
		if errno := cosmoHostLastSockErr(); !cosmoHostRetrySockErr(errno) {
			return 0, errno, true
		}
		cosmoHostArmSocket(fd, 'r')
		return 0, EAGAIN, true
	}
}

func cosmoHostWriteSocket(fd int, p []byte) (int, Errno, bool) {
	if !cosmoHostWindows() || !cosmoHostIsSocket(fd) {
		return 0, 0, false
	}
	if st := cosmoHostSocketStateFor(fd); st != nil {
		st.mu.Lock()
		closing := st.closing
		st.mu.Unlock()
		if closing {
			return 0, EBADF, true
		}
	}
	var ptr unsafe.Pointer
	if len(p) != 0 {
		ptr = unsafe.Pointer(&p[0])
	}
	for {
		r := runtimeCosmoStdcallNoG(_send, uintptr(fd), uintptr(ptr), uintptr(len(p)), 0)
		if !cosmoHostSocketError(r) {
			return int(r), 0, true
		}
		if errno := cosmoHostLastSockErr(); !cosmoHostRetrySockErr(errno) {
			return 0, errno, true
		}
		cosmoHostArmSocket(fd, 'w')
		return 0, EAGAIN, true
	}
}

func cosmoHostRecvfrom(fd int, p []byte, flags int, from *RawSockaddrAny, fromlen *_Socklen) (int, Errno, bool) {
	if !cosmoHostWindows() || !cosmoHostIsSocket(fd) {
		return 0, 0, false
	}
	var ptr unsafe.Pointer
	if len(p) != 0 {
		ptr = unsafe.Pointer(&p[0])
	}
	for {
		r := runtimeCosmoStdcallNoG(_recvfrom, uintptr(fd), uintptr(ptr), uintptr(len(p)), uintptr(flags), uintptr(unsafe.Pointer(from)), uintptr(unsafe.Pointer(fromlen)))
		if !cosmoHostSocketError(r) {
			if from != nil {
				cosmoHostSockaddrFromHost(from)
			}
			return int(r), 0, true
		}
		if errno := cosmoHostLastSockErr(); !cosmoHostRetrySockErr(errno) {
			return 0, errno, true
		}
		cosmoHostArmSocket(fd, 'r')
		return 0, EAGAIN, true
	}
}

func cosmoHostSendto(s int, buf []byte, flags int, to unsafe.Pointer, addrlen _Socklen) (Errno, bool) {
	if !cosmoHostWindows() || !cosmoHostIsSocket(s) {
		return 0, false
	}
	var ptr unsafe.Pointer
	if len(buf) != 0 {
		ptr = unsafe.Pointer(&buf[0])
	}
	a, n, errno := cosmoHostSockaddr(to, addrlen)
	if errno != 0 {
		return errno, true
	}
	for {
		r := runtimeCosmoStdcallNoG(_sendto, uintptr(s), uintptr(ptr), uintptr(len(buf)), uintptr(flags), uintptr(a), uintptr(n))
		if !cosmoHostSocketError(r) {
			return 0, true
		}
		if errno := cosmoHostLastSockErr(); !cosmoHostRetrySockErr(errno) {
			return errno, true
		}
		cosmoHostArmSocket(s, 'w')
		return EAGAIN, true
	}
}

func cosmoHostMsgIovBytes(msg *Msghdr) []byte {
	if msg == nil || msg.Iov == nil || msg.Iovlen == 0 || msg.Iov.Base == nil || msg.Iov.Len == 0 {
		return nil
	}
	return unsafe.Slice(msg.Iov.Base, int(msg.Iov.Len))
}

func cosmoHostMsgControlBytes(msg *Msghdr) []byte {
	if msg == nil || msg.Control == nil || msg.Controllen == 0 {
		return nil
	}
	return unsafe.Slice(msg.Control, int(msg.Controllen))
}

func cosmoHostSendmsg(s int, msg *Msghdr, flags int) (int, Errno, bool) {
	if !cosmoHostWindows() || !cosmoHostIsSocket(s) {
		return 0, 0, false
	}
	data := cosmoHostMsgIovBytes(msg)
	control := cosmoHostMsgControlBytes(msg)
	if len(control) != 0 {
		var errno Errno
		control, errno = cosmoHostCopyRights(control)
		if errno != 0 {
			return 0, errno, true
		}
		st := cosmoHostSocketStateFor(s)
		if st == nil {
			return 0, EBADF, true
		}
		st.mu.Lock()
		peer := st.peer
		st.mu.Unlock()
		if peer == 0 {
			return 0, ENOTSUP, true
		}
		if pst := cosmoHostSocketStateFor(peer); pst != nil {
			oob := append([]byte(nil), control...)
			pst.mu.Lock()
			pst.oobQueue = append(pst.oobQueue, oob)
			pst.mu.Unlock()
		} else {
			return 0, EBADF, true
		}
	}
	n, errno, _ := cosmoHostWriteSocket(s, data)
	if errno != 0 {
		return 0, errno, true
	}
	return n, 0, true
}

func cosmoHostCopyRights(control []byte) ([]byte, Errno) {
	msgs, err := ParseSocketControlMessage(control)
	if err != nil {
		return nil, EINVAL
	}
	out := append([]byte(nil), control...)
	var duped []int
	for _, m := range msgs {
		if m.Header.Level != SOL_SOCKET || m.Header.Type != SCM_RIGHTS {
			continue
		}
		if len(m.Data)&3 != 0 {
			return nil, EINVAL
		}
		if len(m.Data) == 0 {
			continue
		}
		off := uintptr(unsafe.Pointer(&m.Data[0])) - uintptr(unsafe.Pointer(&control[0]))
		for i := 0; i < len(m.Data); i += 4 {
			src := int(*(*int32)(unsafe.Pointer(&m.Data[i])))
			dst, errno := cosmoHostDuplicateDescriptor(src)
			if errno != 0 {
				for _, fd := range duped {
					cosmoHostClose(fd)
				}
				return nil, errno
			}
			duped = append(duped, dst)
			*(*int32)(unsafe.Pointer(&out[int(off)+i])) = int32(dst)
		}
	}
	return out, 0
}

func cosmoHostDuplicateDescriptor(fd int) (int, Errno) {
	if !cosmoHostLoadKernel32Proc(&_DuplicateHandle, &duplicateHandleName[0]) {
		return -1, ENOSYS
	}
	currentProcess := ^uintptr(0)
	var dup uintptr
	if runtimeCosmoStdcallNoG(
		_DuplicateHandle,
		currentProcess,
		uintptr(fd),
		currentProcess,
		uintptr(unsafe.Pointer(&dup)),
		0,
		0,
		winDuplicateSameAccess,
	) == 0 {
		return -1, cosmoHostLastFileErr()
	}
	if cosmoHostIsSocket(fd) {
		cosmoHostRegisterSocket(int(dup))
		if st := cosmoHostSocketStateFor(fd); st != nil {
			st.mu.Lock()
			peer := st.peer
			st.mu.Unlock()
			cosmoHostSetSocketPeer(int(dup), peer)
		}
	} else if st, ok := cosmoHostFileStateFor(fd); ok {
		if st.isConsole {
			if cosmoHostLoadKernel32Proc(&_CloseHandle, &closeHandleName[0]) {
				runtimeCosmoStdcallNoG(_CloseHandle, dup)
			}
			return cosmoHostDuplicateConsole(st)
		}
		cosmoHostRegisterFile(int(dup), st)
	}
	return int(dup), 0
}

func cosmoHostRecvmsg(s int, msg *Msghdr, flags int) (int, Errno, bool) {
	if !cosmoHostWindows() || !cosmoHostIsSocket(s) {
		return 0, 0, false
	}
	data := cosmoHostMsgIovBytes(msg)
	n, errno, _ := cosmoHostReadSocket(s, data)
	if errno != 0 {
		return 0, errno, true
	}
	if msg != nil {
		msg.Flags = 0
		if msg.Name != nil && msg.Namelen >= uint32(SizeofSockaddrAny) {
			(*RawSockaddrAny)(unsafe.Pointer(msg.Name)).Addr.Family = AF_UNSPEC
		}
		if msg.Control != nil && msg.Controllen != 0 {
			st := cosmoHostSocketStateFor(s)
			if st != nil {
				var oob []byte
				st.mu.Lock()
				if len(st.oobQueue) != 0 {
					oob = st.oobQueue[0]
					copy(st.oobQueue, st.oobQueue[1:])
					st.oobQueue[len(st.oobQueue)-1] = nil
					st.oobQueue = st.oobQueue[:len(st.oobQueue)-1]
				}
				st.mu.Unlock()
				if len(oob) != 0 {
					copied := copy(unsafe.Slice(msg.Control, int(msg.Controllen)), oob)
					msg.Controllen = uint64(copied)
					if copied < len(oob) {
						msg.Flags |= MSG_CTRUNC
					}
				} else {
					msg.Controllen = 0
				}
			}
		}
	}
	return n, 0, true
}

func cosmoHostShutdown(s int, how int) (Errno, bool) {
	if !cosmoHostWindows() || !cosmoHostIsSocket(s) {
		return 0, false
	}
	if st := cosmoHostSocketStateFor(s); st != nil {
		st.mu.Lock()
		listening := st.listening
		st.mu.Unlock()
		if listening {
			return ENOTCONN, true
		}
	}
	if cosmoHostSocketError(runtimeCosmoStdcallNoG(_shutdown, uintptr(s), uintptr(how))) {
		return EINVAL, true
	}
	return 0, true
}

func cosmoHostGetsockopt(s int, level int, name int, val unsafe.Pointer, vallen *_Socklen) (Errno, bool) {
	if !cosmoHostWindows() || !cosmoHostIsSocket(s) {
		return 0, false
	}
	if val == nil || vallen == nil {
		return EFAULT, true
	}
	if level == IPPROTO_TCP && (name == TCP_KEEPIDLE || name == darwinTCP_KEEPALIVE) {
		if *vallen < _Socklen(unsafe.Sizeof(int32(0))) {
			return EINVAL, true
		}
		v := int32(30)
		if st := cosmoHostSocketStateFor(s); st != nil {
			st.mu.Lock()
			if st.keepalive > 0 {
				v = st.keepalive
			}
			st.mu.Unlock()
		}
		*(*int32)(val) = v
		*vallen = _Socklen(unsafe.Sizeof(v))
		return 0, true
	}
	if level == SOL_SOCKET && name == SO_ERROR && cosmoHostSocketConnecting(s) {
		if *vallen < _Socklen(unsafe.Sizeof(int32(0))) {
			return EINVAL, true
		}
		errno, ready := cosmoHostConnectStatus(s)
		if ready && errno == 0 {
			cosmoHostSetSocketConnecting(s, false)
		}
		*(*int32)(val) = int32(errno)
		*vallen = _Socklen(unsafe.Sizeof(int32(0)))
		return 0, true
	}
	hostLevel, hostName, ok := cosmoHostSockopt(level, name)
	if !ok {
		return ENOPROTOOPT, true
	}
	if cosmoHostSocketError(runtimeCosmoStdcallNoG(_getsockopt, uintptr(s), uintptr(hostLevel), uintptr(hostName), uintptr(val), uintptr(unsafe.Pointer(vallen)))) {
		return cosmoHostLastSockErr(), true
	}
	if level == SOL_SOCKET && name == SO_ERROR && *vallen >= _Socklen(unsafe.Sizeof(int32(0))) {
		*(*int32)(val) = int32(cosmoHostSockErr(Errno(*(*int32)(val))))
	}
	return 0, true
}

func cosmoHostSetsockopt(s int, level int, name int, val unsafe.Pointer, vallen uintptr) (Errno, bool) {
	if !cosmoHostWindows() || !cosmoHostIsSocket(s) {
		return 0, false
	}
	if val == nil && vallen != 0 {
		return EFAULT, true
	}
	if level == IPPROTO_TCP && (name == TCP_KEEPIDLE || name == darwinTCP_KEEPALIVE) {
		if vallen >= unsafe.Sizeof(int32(0)) {
			v := *(*int32)(val)
			if v > 0 {
				if st := cosmoHostSocketStateFor(s); st != nil {
					st.mu.Lock()
					st.keepalive = v
					st.mu.Unlock()
				}
			}
		}
		return 0, true
	}
	hostLevel, hostName, ok := cosmoHostSockopt(level, name)
	if !ok {
		return ENOPROTOOPT, true
	}
	if cosmoHostSocketError(runtimeCosmoStdcallNoG(_setsockopt, uintptr(s), uintptr(hostLevel), uintptr(hostName), uintptr(val), vallen)) {
		return cosmoHostLastSockErr(), true
	}
	return 0, true
}

func cosmoHostSockopt(level int, name int) (int, int, bool) {
	switch level {
	case SOL_SOCKET:
		switch name {
		case SO_KEEPALIVE:
			return winSOL_SOCKET, winSO_KEEPALIVE, true
		case SO_BROADCAST:
			return winSOL_SOCKET, winSO_BROADCAST, true
		case SO_REUSEADDR:
			return winSOL_SOCKET, winSO_REUSEADDR, true
		case SO_RCVBUF:
			return winSOL_SOCKET, winSO_RCVBUF, true
		case SO_SNDBUF:
			return winSOL_SOCKET, winSO_SNDBUF, true
		case SO_ERROR:
			return winSOL_SOCKET, winSO_ERROR, true
		case SO_TYPE:
			return winSOL_SOCKET, winSO_TYPE, true
		}
	case IPPROTO_IP:
		if name == IP_MULTICAST_IF {
			return winIPPROTO_IP, winIP_MULTICAST_IF, true
		}
	case IPPROTO_TCP:
		if name == TCP_NODELAY {
			return winIPPROTO_TCP, winTCP_NODELAY, true
		}
	case IPPROTO_IPV6:
		if name == IPV6_V6ONLY {
			return winIPPROTO_IPV6, winIPV6_V6ONLY, true
		}
	}
	return level, name, true
}

func cosmoHostSocketpair(domain int, typ int, proto int, fd *[2]int32) (Errno, bool) {
	if !cosmoHostWindows() {
		return 0, false
	}
	base := typ &^ (SOCK_NONBLOCK | SOCK_CLOEXEC)
	if domain != AF_UNIX || base != SOCK_STREAM || proto != 0 {
		return EAFNOSUPPORT, true
	}
	lsn, errno, _ := cosmoHostSocket(AF_INET, SOCK_STREAM, 0)
	if errno != 0 {
		return errno, true
	}
	defer func() {
		if lsn >= 0 {
			cosmoHostClose(lsn)
		}
	}()
	if errno, _ = cosmoHostSetNonblockSocket(lsn, false); errno != 0 {
		return errno, true
	}
	bindAddr := RawSockaddrInet4{Family: AF_INET, Addr: [4]byte{127, 0, 0, 1}}
	if errno, _ = cosmoHostBind(lsn, unsafe.Pointer(&bindAddr), _Socklen(unsafe.Sizeof(bindAddr))); errno != 0 {
		return errno, true
	}
	if errno, _ = cosmoHostListen(lsn, 1); errno != 0 {
		return errno, true
	}
	var got RawSockaddrAny
	gotLen := _Socklen(SizeofSockaddrAny)
	if errno, _ = cosmoHostGetsockname(lsn, &got, &gotLen); errno != 0 {
		return errno, true
	}
	cli, errno, _ := cosmoHostSocket(AF_INET, SOCK_STREAM, 0)
	if errno != 0 {
		return errno, true
	}
	if errno, _ = cosmoHostSetNonblockSocket(cli, false); errno != 0 {
		cosmoHostClose(cli)
		return errno, true
	}
	if errno, _ = cosmoHostConnect(cli, unsafe.Pointer(&got), gotLen); errno != 0 && errno != EISCONN {
		cosmoHostClose(cli)
		return errno, true
	}
	var peer RawSockaddrAny
	peerLen := _Socklen(SizeofSockaddrAny)
	acc := runtimeCosmoStdcallNoG(_accept, uintptr(lsn), uintptr(unsafe.Pointer(&peer)), uintptr(unsafe.Pointer(&peerLen)))
	if acc == winInvalidSocket || cosmoHostSocketError(acc) {
		cosmoHostClose(cli)
		return cosmoHostLastSockErr(), true
	}
	cosmoHostRegisterSocket(int(acc))
	if typ&SOCK_NONBLOCK == 0 {
		cosmoHostSetNonblockSocket(int(acc), false)
	} else {
		cosmoHostSetNonblockSocket(cli, true)
	}
	fd[0] = int32(cli)
	fd[1] = int32(acc)
	cosmoHostSetSocketPeer(cli, int(acc))
	cosmoHostSetSocketPeer(int(acc), cli)
	lsnfd := lsn
	lsn = -1
	cosmoHostClose(lsnfd)
	return 0, true
}

func cosmoHostGetpeername(fd int, rsa *RawSockaddrAny, addrlen *_Socklen) (Errno, bool) {
	if !cosmoHostWindows() || !cosmoHostIsSocket(fd) {
		return 0, false
	}
	if cosmoHostSocketError(runtimeCosmoStdcallNoG(_getpeername, uintptr(fd), uintptr(unsafe.Pointer(rsa)), uintptr(unsafe.Pointer(addrlen)))) {
		return ENOTCONN, true
	}
	if rsa != nil {
		switch (*RawSockaddr)(unsafe.Pointer(rsa)).Family {
		case winAF_INET:
			in := (*cosmoHostSockaddrInet4)(unsafe.Pointer(rsa))
			if in.Port == 0 && in.Addr == [4]byte{} {
				return ENOTCONN, true
			}
		case winAF_INET6:
			in := (*cosmoHostSockaddrInet6)(unsafe.Pointer(rsa))
			if in.Port == 0 && in.Addr == [16]byte{} {
				return ENOTCONN, true
			}
		}
	}
	cosmoHostSockaddrFromHost(rsa)
	return 0, true
}

func cosmoHostGetsockname(fd int, rsa *RawSockaddrAny, addrlen *_Socklen) (Errno, bool) {
	if !cosmoHostWindows() || !cosmoHostIsSocket(fd) {
		return 0, false
	}
	if cosmoHostSocketError(runtimeCosmoStdcallNoG(_getsockname, uintptr(fd), uintptr(unsafe.Pointer(rsa)), uintptr(unsafe.Pointer(addrlen)))) {
		return EINVAL, true
	}
	cosmoHostSockaddrFromHost(rsa)
	return 0, true
}

func cosmoHostWrite(fd int, p unsafe.Pointer, n int) (int, Errno, bool) {
	if !cosmoHostWindows() || fd > 2 {
		return 0, 0, false
	}
	ret := runtimeWrite(uintptr(fd), p, int32(n))
	if ret < 0 {
		return 0, EIO, true
	}
	return int(ret), 0, true
}

func cosmoHostGettimeofday(tv *Timeval) (Errno, bool) {
	if !cosmoHostWindows() {
		return 0, false
	}
	if tv == nil {
		return 0, true
	}
	if !cosmoHostLoadKernel32Proc(&_GetSystemTimeAsFileTime, &getSystemTimeAsFileTimeName[0]) {
		return ENOSYS, true
	}
	var ticks uint64
	runtimeCosmoStdcallNoG(_GetSystemTimeAsFileTime, uintptr(unsafe.Pointer(&ticks)))
	const windowsToUnixTicks = uint64(116444736000000000)
	if ticks < windowsToUnixTicks {
		return EIO, true
	}
	ticks -= windowsToUnixTicks
	tv.Sec = int64(ticks / 10_000_000)
	tv.Usec = int64(ticks%10_000_000) / 10
	return 0, true
}

func cosmoHostClockGettime(clockid int, ts *Timespec) (Errno, bool) {
	if !cosmoHostWindows() {
		return 0, false
	}
	if ts == nil {
		return EFAULT, true
	}
	switch clockid {
	case 0, 5: // CLOCK_REALTIME, CLOCK_REALTIME_COARSE
		if !cosmoHostLoadKernel32Proc(&_GetSystemTimeAsFileTime, &getSystemTimeAsFileTimeName[0]) {
			return ENOSYS, true
		}
		var ticks uint64
		runtimeCosmoStdcallNoG(_GetSystemTimeAsFileTime, uintptr(unsafe.Pointer(&ticks)))
		const windowsToUnixTicks = uint64(116444736000000000)
		if ticks < windowsToUnixTicks {
			return EIO, true
		}
		ticks -= windowsToUnixTicks
		ts.Sec = int64(ticks / 10_000_000)
		ts.Nsec = int64(ticks%10_000_000) * 100
		return 0, true
	case 1, 4, 6, 7: // CLOCK_MONOTONIC, RAW, COARSE, BOOTTIME
		if !cosmoHostLoadKernel32Proc(&_QueryPerformanceCounter, &queryPerformanceCounterName[0]) ||
			!cosmoHostLoadKernel32Proc(&_QueryPerformanceFrequency, &queryPerformanceFrequencyName[0]) {
			return ENOSYS, true
		}
		var counter, frequency int64
		if runtimeCosmoStdcallNoG(_QueryPerformanceFrequency, uintptr(unsafe.Pointer(&frequency))) == 0 || frequency <= 0 {
			return EIO, true
		}
		if runtimeCosmoStdcallNoG(_QueryPerformanceCounter, uintptr(unsafe.Pointer(&counter))) == 0 || counter < 0 {
			return EIO, true
		}
		ts.Sec = counter / frequency
		ts.Nsec = (counter % frequency) * 1_000_000_000 / frequency
		return 0, true
	default:
		// Process and thread CPU clocks need their own accounting source. Returning
		// EINVAL is preferable to silently substituting wall or elapsed time.
		return EINVAL, true
	}
}

func cosmoHostReadFile(fd int, p []byte) (int, Errno, bool) {
	if !cosmoHostWindows() || cosmoHostIsSocket(fd) || fd == 1 || fd == 2 {
		return 0, 0, false
	}
	h := uintptr(fd)
	if fd == 0 {
		h = cosmoHostProcFileHandle(0)
		if h == 0 || h == winInvalidSocket {
			return 0, EBADF, true
		}
	}
	st, tracked := cosmoHostFileStateFor(fd)
	if tracked && st.isNull {
		return 0, 0, true
	}
	if tracked && st.isConsole {
		h = st.consoleIn
		if h == 0 {
			return 0, EIO, true
		}
		// Console handles do not support overlapped I/O, so they cannot be
		// registered with the netpoller, and a blocking ReadFile could never
		// be interrupted: tcell's devTty.Drain relies on VMIN/VTIME, which
		// Win32 does not have. Wait on the input queue instead (it becomes
		// signaled as soon as records are available) and honor the POSIX
		// polling mode that the termios translation records.
		if len(p) == 0 {
			return 0, 0, true
		}
		if !cosmoHostWaitConsoleInput(fd, h) {
			return 0, EAGAIN, true
		}
		return cosmoHostConsoleReadUTF8(h, p)
	}
	if fd == 0 && cosmoHostConsoleIsConsole(h) {
		// stdin connected to the console but not opened through /dev/tty:
		// same encoding problem, same translation (bubbletea reads os.Stdin
		// directly when it already is a terminal).
		if len(p) == 0 {
			return 0, 0, true
		}
		return cosmoHostConsoleReadUTF8(h, p)
	}
	cosmoHostLoadKernel32Proc(&_ReadFile, &readFileName[0])
	cosmoHostLoadKernel32Proc(&_GetLastError, &getLastErrorName[0])
	var ptr unsafe.Pointer
	if len(p) != 0 {
		ptr = unsafe.Pointer(&p[0])
	}
	var done uint32
	r1, werr := runtimeCosmoStdcallBlockingErr(_ReadFile, h, uintptr(ptr), uintptr(len(p)), uintptr(unsafe.Pointer(&done)), 0)
	if r1 == 0 {
		// A synchronous anonymous pipe reports ERROR_BROKEN_PIPE when the
		// last writer closed; that is EOF, not an error.
		if cosmoHostErrnoFromWin32(werr) == EPIPE {
			return 0, 0, true
		}
		return 0, cosmoHostErrnoFromWin32(werr), true
	}
	if done != 0 && tracked && !st.isConsole {
		cosmoHostOverlayMmaps(fd, p[:done], st.offset)
		cosmoHostUpdateFileState(fd, func(cur *cosmoHostFileState) {
			cur.offset = st.offset + int64(done)
		})
	}
	return int(done), 0, true
}

func cosmoHostWriteFile(fd int, p []byte) (int, Errno, bool) {
	if !cosmoHostWindows() || cosmoHostIsSocket(fd) {
		return 0, 0, false
	}
	if fd <= 2 {
		// Standard output is not backed by a tracked descriptor, but it is
		// frequently a console. WriteFile() would encode the UTF-8 bytes with
		// the console code page and mangle every box-drawing character, so
		// use WriteConsoleW there as well.
		h := cosmoHostProcFileHandle(uintptr(fd))
		if h != 0 && h != winInvalidSocket && cosmoHostConsoleIsConsole(h) {
			cosmoHostConsoleEnableOutputVT(h)
			if n, errno := cosmoHostConsoleWriteBytes(h, p); errno == 0 {
				return n, 0, true
			}
		}
		return 0, 0, false
	}
	st, tracked := cosmoHostFileStateFor(fd)
	if tracked && st.isNull {
		return len(p), 0, true
	}
	h := uintptr(fd)
	if tracked && st.isConsole {
		h = st.consoleOut
		if h == 0 {
			return 0, EIO, true
		}
		cosmoHostConsoleEnableOutputVT(h)
		if n, errno := cosmoHostConsoleWriteBytes(h, p); errno == 0 {
			return n, 0, true
		}
		// Fall back to WriteFile when the handle is not a real console.
	}
	if !cosmoHostLoadKernel32Proc(&_WriteFile, &writeFileName[0]) {
		return 0, ENOSYS, true
	}
	var ptr unsafe.Pointer
	if len(p) != 0 {
		ptr = unsafe.Pointer(&p[0])
	}
	var done uint32
	r1, werr := runtimeCosmoStdcallBlockingErr(_WriteFile, h, uintptr(ptr), uintptr(len(p)), uintptr(unsafe.Pointer(&done)), 0)
	if r1 == 0 {
		return 0, cosmoHostErrnoFromWin32(werr), true
	}
	if done != 0 && !(tracked && st.isConsole) {
		cosmoHostUpdateFileState(fd, func(cur *cosmoHostFileState) {
			cur.offset += int64(done)
		})
	}
	return int(done), 0, true
}

// cosmoHostGetcwd copies the current directory into buf.
//
// buf is unsafe.Pointer, not uintptr: see the note in cosmoHostIoctlDispatch.
func cosmoHostGetcwd(buf unsafe.Pointer, size uintptr) (uintptr, uintptr, Errno, bool) {
	if !cosmoHostWindows() {
		return 0, 0, 0, false
	}
	if buf == nil || size == 0 {
		return 0, 0, EINVAL, true
	}
	if !cosmoHostLoadKernel32Proc(&_GetCurrentDirectoryW, &getCurrentDirectoryWName[0]) {
		return 0, 0, ENOSYS, true
	}
	var wbuf [4096]uint16
	n := runtimeCosmoStdcallNoG(_GetCurrentDirectoryW, uintptr(len(wbuf)), uintptr(unsafe.Pointer(&wbuf[0])))
	if n == 0 || n >= uintptr(len(wbuf)) {
		return 0, 0, EIO, true
	}
	path := cosmoHostWindowsPathToAPE(wbuf[:n])
	if uintptr(len(path)+1) > size {
		return 0, 0, ERANGE, true
	}
	dst := unsafe.Slice((*byte)(buf), len(path)+1)
	copy(dst, path)
	dst[len(path)] = 0
	return uintptr(len(path) + 1), 0, 0, true
}

func cosmoHostWindowsPathToAPE(wpath []uint16) string {
	s := string(utf16.Decode(wpath))
	if temp := cosmoHostWindowsTemp; temp != "" {
		if len(s) >= len(temp) && cosmoHostWindowsPathEqualFold(s[:len(temp)], temp) && (len(s) == len(temp) || s[len(temp)] == '\\' || s[len(temp)] == '/') {
			if len(s) == len(temp) {
				return "/tmp"
			}
			s = "/tmp" + s[len(temp):]
		}
	}
	out := make([]byte, 0, len(s)+2)
	if len(s) >= 2 && s[1] == ':' {
		out = append(out, '/')
		c := s[0]
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		out = append(out, c)
		s = s[2:]
	}
	if len(out) == 0 && (len(s) == 0 || s[0] != '/' && s[0] != '\\') {
		out = append(out, '/')
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '\\' {
			c = '/'
		}
		out = append(out, c)
	}
	return string(out)
}

func cosmoHostSetWindowsRoot() {
	if !cosmoHostWindows() || cosmoHostWindowsRoot != "" {
		return
	}
	if !cosmoHostLoadKernel32Proc(&_GetCurrentDirectoryW, &getCurrentDirectoryWName[0]) {
		return
	}
	var wbuf [4096]uint16
	n := runtimeCosmoStdcallNoG(_GetCurrentDirectoryW, uintptr(len(wbuf)), uintptr(unsafe.Pointer(&wbuf[0])))
	if n == 0 || n >= uintptr(len(wbuf)) {
		return
	}
	s := string(utf16.Decode(wbuf[:n]))
	for len(s) > 3 && (s[len(s)-1] == '\\' || s[len(s)-1] == '/') {
		s = s[:len(s)-1]
	}
	cosmoHostWindowsRoot = s
}

func cosmoHostSetWindowsTemp() {
	if !cosmoHostWindows() {
		return
	}
	if !cosmoHostLoadKernel32Proc(&_GetTempPathW, &getTempPathWName[0]) {
		return
	}
	var wbuf [4096]uint16
	n := runtimeCosmoStdcallNoG(_GetTempPathW, uintptr(len(wbuf)), uintptr(unsafe.Pointer(&wbuf[0])))
	if n == 0 || n >= uintptr(len(wbuf)) {
		return
	}
	s := string(utf16.Decode(wbuf[:n]))
	for len(s) > 3 && (s[len(s)-1] == '\\' || s[len(s)-1] == '/') {
		s = s[:len(s)-1]
	}
	cosmoHostWindowsTemp = s
}

// cosmoHostDNSServers returns the IPv4 name servers configured on the
// Windows host, using GetNetworkParams(FIXED_INFO).
func cosmoHostDNSServers() []string {
	if !cosmoHostWindows() {
		return nil
	}
	if !cosmoHostLoadIphlpapiProc(&_GetNetworkParams, &getNetworkParamsName[0]) {
		return nil
	}
	var size uint32
	r := runtimeCosmoStdcallNoG(_GetNetworkParams, 0, uintptr(unsafe.Pointer(&size)))
	if size == 0 {
		size = 8 << 10
	}
	if r != 0 && Errno(r) != winErrorBufferOverflow && Errno(r) != winErrorInsufficientBuffer {
		return nil
	}
	buf := make([]byte, size)
	r = runtimeCosmoStdcallNoG(_GetNetworkParams, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)))
	if r != 0 {
		return nil
	}
	fi := (*cosmoHostFixedInfo)(unsafe.Pointer(&buf[0]))
	var out []string
	seen := make(map[string]bool, 4)
	for p := &fi.DnsServerList; p != nil; p = p.Next {
		ip := cosmoHostByteString(p.IPAddress[:])
		if ip == "" || seen[ip] {
			continue
		}
		seen[ip] = true
		out = append(out, ip)
		if len(out) == 3 {
			break
		}
	}
	return out
}

var (
	cosmoHostResolvConfOnce sync.Once
	cosmoHostResolvConfWin  string
)

// cosmoHostWindowsResolvConfPath lazily materializes the host name servers
// as a resolv.conf-compatible file and returns its Windows path.  Programs
// that read /etc/resolv.conf directly (instead of using package net) then
// work on Windows as they do on Unix.
func cosmoHostWindowsResolvConfPath() string {
	cosmoHostResolvConfOnce.Do(func() {
		if !cosmoHostWindows() || cosmoHostWindowsTemp == "" {
			return
		}
		servers := cosmoHostDNSServers()
		if len(servers) == 0 {
			return
		}
		var b []byte
		for _, s := range servers {
			b = append(b, "nameserver "...)
			b = append(b, s...)
			b = append(b, '\n')
		}
		p := cosmoHostWindowsTemp + `\cosmo-resolv.conf`
		wpath, errno := cosmoHostAPEPathToWindows(p)
		if errno != 0 {
			return
		}
		if !cosmoHostWriteFileWindows(wpath, b) {
			return
		}
		cosmoHostResolvConfWin = p
	})
	return cosmoHostResolvConfWin
}

func cosmoHostWriteFileWindows(wpath []uint16, data []byte) bool {
	if !cosmoHostLoadKernel32Proc(&_CreateFileW, &createFileWName[0]) ||
		!cosmoHostLoadKernel32Proc(&_WriteFile, &writeFileName[0]) ||
		!cosmoHostLoadKernel32Proc(&_CloseHandle, &closeHandleName[0]) {
		return false
	}
	h := runtimeCosmoStdcallNoG(
		_CreateFileW,
		uintptr(unsafe.Pointer(&wpath[0])),
		winGenericWrite,
		winFileShareRead|winFileShareWrite|winFileShareDelete,
		0,
		winCreateAlways,
		winFileAttributeNormal,
		0,
	)
	if h == winInvalidSocket {
		return false
	}
	defer runtimeCosmoStdcallNoG(_CloseHandle, h)
	var done uint32
	if runtimeCosmoStdcallNoG(_WriteFile, h, uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)), uintptr(unsafe.Pointer(&done)), 0) == 0 {
		return false
	}
	return int(done) == len(data)
}

func cosmoHostWindowsPathEqualFold(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		ca, cb := a[i], b[i]
		if 'A' <= ca && ca <= 'Z' {
			ca += 'a' - 'A'
		}
		if 'A' <= cb && cb <= 'Z' {
			cb += 'a' - 'A'
		}
		if ca != cb {
			return false
		}
	}
	return true
}

func cosmoHostRootedWindowsPath(path string) string {
	root := cosmoHostWindowsRoot
	if root == "" {
		root = "."
	}
	switch {
	case path == "/tmp":
		return root
	case len(path) > 5 && path[:5] == "/tmp/":
		return root + path[4:]
	default:
		return root + path
	}
}

// cosmoHostWindowsTempPath maps the virtual "/tmp" tree onto the Windows
// per-user temporary directory.  Unlike the startup directory, %TEMP% is
// stable across processes, so paths derived from it (notably GOROOT and
// GOPATH computed by the Go toolchain) remain valid in child processes.
func cosmoHostWindowsTempPath(path string) string {
	temp := cosmoHostWindowsTemp
	if temp == "" {
		return cosmoHostRootedWindowsPath(path)
	}
	if path == "/tmp" {
		return temp
	}
	return temp + path[4:]
}

func cosmoHostReadlinkat(dirfd int, path string, buf []byte) (int, Errno, bool) {
	if !cosmoHostWindows() {
		return 0, 0, false
	}
	if dirfd != _AT_FDCWD || path != "/proc/self/exe" {
		return 0, EINVAL, true
	}
	if !cosmoHostLoadKernel32Proc(&_GetModuleFileNameW, &getModuleFileNameWName[0]) {
		return 0, ENOSYS, true
	}
	var wbuf [4096]uint16
	n := runtimeCosmoStdcallNoG(_GetModuleFileNameW, 0, uintptr(unsafe.Pointer(&wbuf[0])), uintptr(len(wbuf)))
	if n == 0 {
		return 0, cosmoHostLastFileErr(), true
	}
	if n >= uintptr(len(wbuf)) {
		return 0, ERANGE, true
	}
	exe := cosmoHostWindowsPathToAPE(wbuf[:n])
	if len(exe) > len(buf) {
		copy(buf, exe[:len(buf)])
		return len(buf), 0, true
	}
	copy(buf, exe)
	return len(exe), 0, true
}

func cosmoHostOpenat(dirfd int, path string, flags int, mode uint32) (int, Errno, bool) {
	if !cosmoHostWindows() {
		return -1, 0, false
	}
	switch path {
	case "/dev/tty", "/dev/console", "/dev/tty0", "CONIN$", "CONOUT$":
		return cosmoHostOpenConsole(path, flags, mode)
	}
	var stdfd int
	switch path {
	case "/dev/stdin":
		stdfd = 0
	case "/dev/stdout":
		stdfd = 1
	case "/dev/stderr":
		stdfd = 2
	default:
		stdfd = -1
	}
	if stdfd >= 0 {
		h := cosmoHostProcFileHandle(uintptr(stdfd))
		if h == 0 || h == winInvalidSocket {
			return -1, EBADF, true
		}
		fd, errno := cosmoHostDuplicateDescriptor(int(h))
		if errno != 0 {
			return -1, errno, true
		}
		cosmoHostRegisterFile(fd, cosmoHostFileState{path: path, mode: mode})
		return fd, 0, true
	}
	if !cosmoHostLoadKernel32Proc(&_CreateFileW, &createFileWName[0]) {
		return -1, ENOSYS, true
	}
	if path == "/dev/null" {
		path = `\\.\NUL`
	}
	resolved, errno := cosmoHostResolveAPEPath(dirfd, path)
	if errno != 0 {
		return -1, errno, true
	}
	wpathSource := resolved
	if resolved == `\\.\NUL` {
		wpathSource = path
	}
	wpath, errno := cosmoHostAPEPathToWindows(wpathSource)
	if errno != 0 {
		return -1, errno, true
	}
	access := uintptr(winGenericRead)
	switch flags & O_ACCMODE {
	case O_WRONLY:
		access = winGenericWrite
	case O_RDWR:
		access = winGenericRead | winGenericWrite
	}
	if flags&O_APPEND != 0 {
		// FILE_APPEND_DATA makes every WriteFile append at end-of-file,
		// which is what O_APPEND means. Using GENERIC_WRITE alone would
		// start at offset 0 and overwrite existing content.
		if flags&O_ACCMODE == O_RDWR {
			access = winGenericRead | winFileAppendData
		} else {
			access = winFileAppendData
		}
	}
	createMode := uintptr(winOpenExisting)
	if flags&O_CREAT != 0 {
		if flags&O_EXCL != 0 {
			createMode = winCreateNew
		} else if flags&O_TRUNC != 0 {
			createMode = winCreateAlways
		} else {
			createMode = winOpenAlways
		}
	} else if flags&O_TRUNC != 0 {
		createMode = winTruncateExisting
	}
	attrs := uintptr(winFileAttributeNormal)
	var isDir bool
	if flags&O_DIRECTORY != 0 || cosmoHostPathIsDir(wpath) {
		isDir = true
		attrs = winFileFlagBackupSemantics
	}
	h := runtimeCosmoStdcallNoG(
		_CreateFileW,
		uintptr(unsafe.Pointer(&wpath[0])),
		access,
		winFileShareRead|winFileShareWrite|winFileShareDelete,
		0,
		createMode,
		attrs,
		0,
	)
	if h == winInvalidSocket {
		return -1, cosmoHostLastFileErr(), true
	}
	cosmoHostRegisterFile(int(h), cosmoHostFileState{
		path:   resolved,
		mode:   mode,
		isDir:  isDir,
		isNull: isNullPath(path),
	})
	return int(h), 0, true
}

// isNullPath reports whether path names the Windows NUL device. The open path
// rewrites "/dev/null" to `\\.\NUL`, so comparing against "NUL" alone never
// matched and the null device was registered as a regular file. That made
// os.Open("/dev/null") fall through to fstat/GetFileInformationByHandle (which
// fails for device handles) and then register the handle with the IOCP
// netpoller, which only understands sockets.
func isNullPath(path string) bool {
	switch path {
	case "/dev/null", "NUL", `\\.\NUL`:
		return true
	}
	return false
}

func cosmoHostRenameat(olddirfd int, oldpath string, newdirfd int, newpath string) (Errno, bool) {
	if !cosmoHostWindows() {
		return 0, false
	}
	if !cosmoHostLoadKernel32Proc(&_MoveFileExW, &moveFileExWName[0]) {
		return ENOSYS, true
	}
	oldResolved, errno := cosmoHostResolveAPEPath(olddirfd, oldpath)
	if errno != 0 {
		return errno, true
	}
	newResolved, errno := cosmoHostResolveAPEPath(newdirfd, newpath)
	if errno != 0 {
		return errno, true
	}
	oldw, errno := cosmoHostAPEPathToWindows(oldResolved)
	if errno != 0 {
		return errno, true
	}
	neww, errno := cosmoHostAPEPathToWindows(newResolved)
	if errno != 0 {
		return errno, true
	}
	if runtimeCosmoStdcallNoG(
		_MoveFileExW,
		uintptr(unsafe.Pointer(&oldw[0])),
		uintptr(unsafe.Pointer(&neww[0])),
		winMoveFileReplaceExisting,
	) == 0 {
		return cosmoHostLastFileErr(), true
	}
	return 0, true
}

func cosmoHostMkdir(path string, mode uint32) (Errno, bool) {
	if !cosmoHostWindows() {
		return 0, false
	}
	if !cosmoHostLoadKernel32Proc(&_CreateDirectoryW, &createDirectoryWName[0]) {
		return ENOSYS, true
	}
	wpath, errno := cosmoHostAPEPathToWindows(path)
	if errno != 0 {
		return errno, true
	}
	if runtimeCosmoStdcallNoG(_CreateDirectoryW, uintptr(unsafe.Pointer(&wpath[0])), 0) == 0 {
		return cosmoHostLastFileErr(), true
	}
	_ = mode
	return 0, true
}

func cosmoHostUnlinkat(dirfd int, path string, flags int) (Errno, bool) {
	if !cosmoHostWindows() {
		return 0, false
	}
	resolved, errno := cosmoHostResolveAPEPath(dirfd, path)
	if errno != 0 {
		return errno, true
	}
	wpath, errno := cosmoHostAPEPathToWindows(resolved)
	if errno != 0 {
		return errno, true
	}
	if flags&_AT_REMOVEDIR != 0 {
		if !cosmoHostLoadKernel32Proc(&_RemoveDirectoryW, &removeDirectoryWName[0]) {
			return ENOSYS, true
		}
		if runtimeCosmoStdcallNoG(_RemoveDirectoryW, uintptr(unsafe.Pointer(&wpath[0]))) == 0 {
			return cosmoHostLastFileErr(), true
		}
		return 0, true
	}
	if !cosmoHostLoadKernel32Proc(&_DeleteFileW, &deleteFileWName[0]) {
		return ENOSYS, true
	}
	if runtimeCosmoStdcallNoG(_DeleteFileW, uintptr(unsafe.Pointer(&wpath[0]))) == 0 {
		return cosmoHostLastFileErr(), true
	}
	return 0, true
}

func cosmoHostStat(path string, stat *Stat_t) (Errno, bool) {
	if !cosmoHostWindows() {
		return 0, false
	}
	if path == "/bin/sh" {
		cosmoHostFillStat(stat, 0, 0, 0755)
		return 0, true
	}
	if !cosmoHostLoadKernel32Proc(&_GetFileAttributesW, &getFileAttributesWName[0]) {
		return ENOSYS, true
	}
	if !cosmoHostLoadKernel32Proc(&_GetLastError, &getLastErrorName[0]) {
		return ENOSYS, true
	}
	wpath, errno := cosmoHostAPEPathToWindows(path)
	if errno != 0 {
		return errno, true
	}
	attrs := runtimeCosmoStdcallNoG(_GetFileAttributesW, uintptr(unsafe.Pointer(&wpath[0])))
	if attrs == winInvalidFileAttributes {
		switch runtimeCosmoStdcallNoG(_GetLastError) {
		case winErrorFileNotFound, winErrorPathNotFound:
			return ENOENT, true
		default:
			return EIO, true
		}
	}
	if !cosmoHostLoadKernel32Proc(&_CreateFileW, &createFileWName[0]) ||
		!cosmoHostLoadKernel32Proc(&_GetFileInformationByHandle, &getFileInformationByHandleName[0]) ||
		!cosmoHostLoadKernel32Proc(&_CloseHandle, &closeHandleName[0]) {
		return ENOSYS, true
	}
	openAttrs := uintptr(winFileAttributeNormal)
	if attrs&winFileAttributeDirectory != 0 {
		openAttrs = winFileFlagBackupSemantics
	}
	h := runtimeCosmoStdcallNoG(
		_CreateFileW,
		uintptr(unsafe.Pointer(&wpath[0])),
		0,
		winFileShareRead|winFileShareWrite|winFileShareDelete,
		0,
		winOpenExisting,
		openAttrs,
		0,
	)
	if h == winInvalidSocket {
		return cosmoHostLastFileErr(), true
	}
	defer runtimeCosmoStdcallNoG(_CloseHandle, h)
	var info cosmoHostByHandleFileInformation
	if runtimeCosmoStdcallNoG(_GetFileInformationByHandle, h, uintptr(unsafe.Pointer(&info))) == 0 {
		return cosmoHostLastFileErr(), true
	}
	cosmoHostFillStat(stat, uintptr(info.FileAttributes), int64(uint64(info.FileSizeLow)|uint64(info.FileSizeHigh)<<32), 0755)
	cosmoHostFillStatTimes(stat, info)
	stat.Nlink = 0
	for i := uint32(0); i < info.NumberOfLinks; i++ {
		stat.Nlink++
	}
	if stat.Nlink == 0 {
		stat.Nlink = 1
	}
	stat.Ino = uint64(info.FileIndexLow) | uint64(info.FileIndexHigh)<<32
	stat.Dev = uint64(info.VolumeSerialNumber)
	return 0, true
}

func cosmoHostFstat(fd int, stat *Stat_t) (Errno, bool) {
	if !cosmoHostWindows() || cosmoHostIsSocket(fd) {
		return 0, false
	}
	st, ok := cosmoHostFileStateFor(fd)
	if !ok {
		return 0, false
	}
	if st.isNull {
		*stat = Stat_t{Nlink: 1, Blksize: 4096, Mode: S_IFREG | 0666}
		return 0, true
	}
	if st.isConsole {
		*stat = Stat_t{Nlink: 1, Blksize: 4096, Mode: S_IFCHR | 0666, Rdev: 1}
		return 0, true
	}
	if !cosmoHostLoadKernel32Proc(&_GetFileInformationByHandle, &getFileInformationByHandleName[0]) {
		return ENOSYS, true
	}
	var info cosmoHostByHandleFileInformation
	if runtimeCosmoStdcallNoG(_GetFileInformationByHandle, uintptr(fd), uintptr(unsafe.Pointer(&info))) == 0 {
		return cosmoHostLastFileErr(), true
	}
	cosmoHostFillStat(stat, uintptr(info.FileAttributes), int64(uint64(info.FileSizeLow)|uint64(info.FileSizeHigh)<<32), st.mode)
	cosmoHostFillStatTimes(stat, info)
	stat.Nlink = 0
	for i := uint32(0); i < info.NumberOfLinks; i++ {
		stat.Nlink++
	}
	if stat.Nlink == 0 {
		stat.Nlink = 1
	}
	stat.Ino = uint64(info.FileIndexLow) | uint64(info.FileIndexHigh)<<32
	stat.Dev = uint64(info.VolumeSerialNumber)
	return 0, true
}

func cosmoHostFstatfs(fd int, stat *Statfs_t) (Errno, bool) {
	if !cosmoHostWindows() || cosmoHostIsSocket(fd) {
		return 0, false
	}
	if _, ok := cosmoHostFileStateFor(fd); !ok {
		return 0, false
	}
	cosmoHostFillStatfs(stat)
	return 0, true
}

func cosmoHostStatfs(path string, stat *Statfs_t) (Errno, bool) {
	if !cosmoHostWindows() {
		return 0, false
	}
	var st Stat_t
	errno, ok := cosmoHostFstatat(_AT_FDCWD, path, &st, 0)
	if errno != 0 || !ok {
		return errno, ok
	}
	cosmoHostFillStatfs(stat)
	return 0, true
}

func cosmoHostUtimesNano(path string, times *[2]Timespec) (Errno, bool) {
	if !cosmoHostWindows() {
		return 0, false
	}
	if times == nil {
		return EFAULT, true
	}
	if !cosmoHostLoadKernel32Proc(&_CreateFileW, &createFileWName[0]) ||
		!cosmoHostLoadKernel32Proc(&_SetFileTime, &setFileTimeName[0]) ||
		!cosmoHostLoadKernel32Proc(&_CloseHandle, &closeHandleName[0]) {
		return ENOSYS, true
	}
	resolved, errno := cosmoHostResolveAPEPath(_AT_FDCWD, path)
	if errno != 0 {
		return errno, true
	}
	wpath, errno := cosmoHostAPEPathToWindows(resolved)
	if errno != 0 {
		return errno, true
	}
	attrs := uintptr(winFileAttributeNormal)
	if cosmoHostPathIsDir(wpath) {
		attrs = winFileFlagBackupSemantics
	}
	h := runtimeCosmoStdcallNoG(
		_CreateFileW,
		uintptr(unsafe.Pointer(&wpath[0])),
		winFileWriteAttributes,
		winFileShareRead|winFileShareWrite|winFileShareDelete,
		0,
		winOpenExisting,
		attrs,
		0,
	)
	if h == winInvalidSocket {
		return cosmoHostLastFileErr(), true
	}
	defer runtimeCosmoStdcallNoG(_CloseHandle, h)
	const windowsToUnixTicks = int64(116444736000000000)
	toFiletime := func(ts Timespec) (uint64, Errno) {
		if ts.Nsec < 0 || ts.Nsec >= 1_000_000_000 {
			return 0, EINVAL
		}
		seconds := ts.Sec*10_000_000 + windowsToUnixTicks
		if seconds < 0 {
			return 0, EINVAL
		}
		return uint64(seconds) + uint64(ts.Nsec/100), 0
	}
	atime, errno := toFiletime(times[0])
	if errno != 0 {
		return errno, true
	}
	mtime, errno := toFiletime(times[1])
	if errno != 0 {
		return errno, true
	}
	if runtimeCosmoStdcallNoG(_SetFileTime, h, 0, uintptr(unsafe.Pointer(&atime)), uintptr(unsafe.Pointer(&mtime))) == 0 {
		return cosmoHostLastFileErr(), true
	}
	return 0, true
}

func cosmoHostFaccessat(dirfd int, path string, mode uint32, flags int) (Errno, bool) {
	if !cosmoHostWindows() {
		return 0, false
	}
	var st Stat_t
	errno, ok := cosmoHostFstatat(dirfd, path, &st, flags)
	if errno != 0 || !ok {
		return errno, ok
	}
	_ = mode
	return 0, true
}

func cosmoHostChmod(path string, mode uint32) (Errno, bool) {
	if !cosmoHostWindows() {
		return 0, false
	}
	var st Stat_t
	errno, ok := cosmoHostFstatat(_AT_FDCWD, path, &st, 0)
	if errno != 0 || !ok {
		return errno, ok
	}
	_ = mode
	return 0, true
}

func cosmoHostFchmod(fd int, mode uint32) (Errno, bool) {
	if !cosmoHostWindows() || cosmoHostIsSocket(fd) {
		return 0, false
	}
	if !cosmoHostUpdateFileState(fd, func(st *cosmoHostFileState) {
		st.mode = mode
	}) {
		return 0, false
	}
	return 0, true
}

func cosmoHostFstatat(dirfd int, path string, stat *Stat_t, flags int) (Errno, bool) {
	if !cosmoHostWindows() {
		return 0, false
	}
	if flags&^(_AT_SYMLINK_NOFOLLOW|_AT_EACCESS) != 0 {
		return EINVAL, true
	}
	resolved, errno := cosmoHostResolveAPEPath(dirfd, path)
	if errno != 0 {
		return errno, true
	}
	return cosmoHostStat(resolved, stat)
}

func cosmoHostPreadFile(fd int, p []byte, offset int64) (int, Errno, bool) {
	if !cosmoHostWindows() || cosmoHostIsSocket(fd) || fd <= 2 {
		return 0, 0, false
	}
	if st, ok := cosmoHostFileStateFor(fd); ok && st.isNull {
		return 0, 0, true
	}
	cosmoHostPositionedIOMu.Lock()
	defer cosmoHostPositionedIOMu.Unlock()
	current, errno, ok := cosmoHostSeek(fd, 0, winFileCurrent)
	if !ok {
		return 0, 0, false
	}
	if errno != 0 {
		return 0, errno, true
	}
	if _, errno, _ := cosmoHostSeek(fd, offset, winFileBegin); errno != 0 {
		return 0, errno, true
	}
	n, readErr, readOK := cosmoHostReadFile(fd, p)
	_, restoreErr, _ := cosmoHostSeek(fd, current, winFileBegin)
	if readErr != 0 || !readOK {
		return n, readErr, readOK
	}
	if restoreErr != 0 {
		return n, restoreErr, true
	}
	return n, 0, true
}

func cosmoHostPwriteFile(fd int, p []byte, offset int64) (int, Errno, bool) {
	if !cosmoHostWindows() || cosmoHostIsSocket(fd) || fd <= 2 {
		return 0, 0, false
	}
	if st, ok := cosmoHostFileStateFor(fd); ok && st.isNull {
		return len(p), 0, true
	}
	cosmoHostPositionedIOMu.Lock()
	defer cosmoHostPositionedIOMu.Unlock()
	current, errno, ok := cosmoHostSeek(fd, 0, winFileCurrent)
	if !ok {
		return 0, 0, false
	}
	if errno != 0 {
		return 0, errno, true
	}
	if _, errno, _ := cosmoHostSeek(fd, offset, winFileBegin); errno != 0 {
		return 0, errno, true
	}
	n, writeErr, writeOK := cosmoHostWriteFile(fd, p)
	_, restoreErr, _ := cosmoHostSeek(fd, current, winFileBegin)
	if writeErr != 0 || !writeOK {
		return n, writeErr, writeOK
	}
	if restoreErr != 0 {
		return n, restoreErr, true
	}
	return n, 0, true
}

func cosmoHostFtruncate(fd int, length int64) (Errno, bool) {
	if !cosmoHostWindows() || cosmoHostIsSocket(fd) || fd <= 2 {
		return 0, false
	}
	if st, ok := cosmoHostFileStateFor(fd); !ok {
		return 0, false
	} else if st.isNull {
		return 0, true
	}
	// POSIX ftruncate does not change the file offset. Windows' SetEndOfFile
	// truncates at the current offset, so preserve and restore it around the
	// operation.
	current, errno, ok := cosmoHostSeek(fd, 0, winFileCurrent)
	if ok && errno != 0 {
		return errno, true
	}
	if !ok {
		return 0, false
	}
	if _, errno, ok := cosmoHostSeek(fd, length, winFileBegin); ok && errno != 0 {
		return errno, true
	}
	if !cosmoHostLoadKernel32Proc(&_SetEndOfFile, &setEndOfFileName[0]) {
		return ENOSYS, true
	}
	if runtimeCosmoStdcallNoG(_SetEndOfFile, uintptr(fd)) == 0 {
		cosmoHostSeek(fd, current, winFileBegin)
		return cosmoHostLastFileErr(), true
	}
	if _, restoreErr, restoreOK := cosmoHostSeek(fd, current, winFileBegin); restoreOK && restoreErr != 0 {
		return restoreErr, true
	}
	return 0, true
}

func cosmoHostFsync(fd int) (Errno, bool) {
	if !cosmoHostWindows() || cosmoHostIsSocket(fd) || fd <= 2 {
		return 0, false
	}
	st, ok := cosmoHostFileStateFor(fd)
	if !ok {
		return 0, false
	}
	if st.isDir || st.isNull {
		return 0, true
	}
	if !cosmoHostLoadKernel32Proc(&_FlushFileBuffers, &flushFileBuffersName[0]) {
		return ENOSYS, true
	}
	if runtimeCosmoStdcallNoG(_FlushFileBuffers, uintptr(fd)) == 0 {
		return cosmoHostLastFileErr(), true
	}
	return 0, true
}

type cosmoHostOverlapped struct {
	Internal     uintptr
	InternalHigh uintptr
	Offset       uint32
	OffsetHigh   uint32
	Event        uintptr
}

// cosmoHostFlock emulates flock(2) on top of the Windows byte-range locks
// already used for fcntl(F_SETLK).  Databases such as bbolt open their file
// with LOCK_EX|LOCK_NB; without this mapping the trap falls through to the
// unsupported-syscall guard and the open fails with ENOSYS.
func cosmoHostFlock(fd int, how int) (Errno, bool) {
	if !cosmoHostWindows() || cosmoHostIsSocket(fd) || fd <= 2 {
		return 0, false
	}
	if how&^(LOCK_SH|LOCK_EX|LOCK_UN|LOCK_NB) != 0 {
		return EINVAL, true
	}
	var lk Flock_t
	switch {
	case how&LOCK_UN != 0:
		lk.Type = F_UNLCK
	case how&LOCK_EX != 0:
		lk.Type = F_WRLCK
	case how&LOCK_SH != 0:
		lk.Type = F_RDLCK
	default:
		return EINVAL, true
	}
	lk.Whence = 0
	lk.Start = 0
	lk.Len = 0 // to EOF, i.e. the whole file
	cmd := F_SETLKW
	if how&LOCK_NB != 0 {
		cmd = F_SETLK
	}
	return cosmoHostFcntlLock(fd, cmd, &lk)
}

func cosmoHostFcntlLock(fd int, cmd int, lk *Flock_t) (Errno, bool) {
	if !cosmoHostWindows() || cosmoHostIsSocket(fd) || fd <= 2 {
		return 0, false
	}
	st, ok := cosmoHostFileStateFor(fd)
	if !ok || st.isDir || st.isNull {
		return 0, false
	}
	start := lk.Start
	switch lk.Whence {
	case 0:
	case 1:
		start += st.offset
	case 2:
		var info Stat_t
		if errno, _ := cosmoHostFstat(fd, &info); errno != 0 {
			return errno, true
		}
		start += info.Size
	default:
		return EINVAL, true
	}
	if start < 0 || lk.Len < 0 {
		return EINVAL, true
	}
	length := uint64(lk.Len)
	if length == 0 {
		length = ^uint64(0) - uint64(start)
	}
	start64 := uint64(start)
	if lk.Type == F_UNLCK {
		cosmoHostLockMu.Lock()
		flushMmaps := false
		for _, held := range cosmoHostLocks[fd] {
			if held.typ == F_WRLCK && (lk.Len == 0 || cosmoHostLockRangesOverlap(start64, length, held.start, held.length)) {
				flushMmaps = true
				break
			}
		}
		cosmoHostLockMu.Unlock()
		if flushMmaps {
			if errno := cosmoHostSyncSharedMmaps(fd, true); errno != 0 {
				return errno, true
			}
		}
		if !cosmoHostLoadKernel32Proc(&_UnlockFileEx, &unlockFileExName[0]) {
			return ENOSYS, true
		}
		cosmoHostLockMu.Lock()
		locks := cosmoHostLocks[fd]
		kept := locks[:0]
		for _, held := range locks {
			if lk.Len != 0 && !cosmoHostLockRangesOverlap(start64, length, held.start, held.length) {
				kept = append(kept, held)
				continue
			}
			cosmoHostUnlockFileRange(fd, held.start, held.length)
		}
		if len(kept) == 0 {
			delete(cosmoHostLocks, fd)
		} else {
			cosmoHostLocks[fd] = kept
		}
		cosmoHostLockMu.Unlock()
		return 0, true
	}
	if lk.Type != F_RDLCK && lk.Type != F_WRLCK {
		return EINVAL, true
	}
	if !cosmoHostLoadKernel32Proc(&_LockFileEx, &lockFileExName[0]) {
		return ENOSYS, true
	}
	if !cosmoHostLoadKernel32Proc(&_UnlockFileEx, &unlockFileExName[0]) {
		return ENOSYS, true
	}
	flags := uintptr(0)
	if lk.Type == F_WRLCK {
		flags |= winLockFileExclusiveLock
	}
	if cmd != F_SETLKW {
		flags |= winLockFileFailImmediately
	}
	if cmd == F_GETLK {
		requestedType := lk.Type
		ov := cosmoHostOverlapped{Offset: uint32(start64), OffsetHigh: uint32(start64 >> 32)}
		cosmoHostLockMu.Lock()
		locked := runtimeCosmoStdcallNoG(_LockFileEx, uintptr(fd), flags, 0, uintptr(uint32(length)), uintptr(uint32(length>>32)), uintptr(unsafe.Pointer(&ov))) != 0
		if locked {
			cosmoHostUnlockFileRange(fd, start64, length)
			lk.Type = F_UNLCK
			cosmoHostLockMu.Unlock()
			return 0, true
		}
		errno := cosmoHostLastFileErr()
		if errno == EAGAIN || errno == EACCES {
			lk.Type = F_WRLCK
			if requestedType == F_WRLCK {
				sharedFlags := flags &^ winLockFileExclusiveLock
				if runtimeCosmoStdcallNoG(_LockFileEx, uintptr(fd), sharedFlags, 0, uintptr(uint32(length)), uintptr(uint32(length>>32)), uintptr(unsafe.Pointer(&ov))) != 0 {
					cosmoHostUnlockFileRange(fd, start64, length)
					lk.Type = F_RDLCK
				}
			}
			cosmoHostLockMu.Unlock()
			return 0, true
		}
		cosmoHostLockMu.Unlock()
		return errno, true
	}
	cosmoHostLockMu.Lock()
	locks := cosmoHostLocks[fd]
	refreshMmaps := true
	for _, held := range locks {
		if held.typ == F_WRLCK {
			refreshMmaps = false
			break
		}
	}
	kept := locks[:0]
	for _, held := range locks {
		if !cosmoHostLockRangesOverlap(start64, length, held.start, held.length) {
			kept = append(kept, held)
			continue
		}
		cosmoHostUnlockFileRange(fd, held.start, held.length)
	}
	cosmoHostLocks[fd] = kept
	ov := cosmoHostOverlapped{Offset: uint32(start64), OffsetHigh: uint32(start64 >> 32)}
	if runtimeCosmoStdcallNoG(_LockFileEx, uintptr(fd), flags, 0, uintptr(uint32(length)), uintptr(uint32(length>>32)), uintptr(unsafe.Pointer(&ov))) == 0 {
		errno := cosmoHostLastFileErr()
		cosmoHostLockMu.Unlock()
		return errno, true
	}
	cosmoHostLocks[fd] = append(cosmoHostLocks[fd], cosmoHostFileLock{start: start64, length: length, typ: lk.Type})
	cosmoHostLockMu.Unlock()
	if refreshMmaps {
		if errno := cosmoHostSyncSharedMmaps(fd, false); errno != 0 {
			return errno, true
		}
	}
	return 0, true
}

func cosmoHostLockRangesOverlap(aStart, aLength, bStart, bLength uint64) bool {
	aEnd := aStart + aLength
	if aEnd < aStart {
		aEnd = ^uint64(0)
	}
	bEnd := bStart + bLength
	if bEnd < bStart {
		bEnd = ^uint64(0)
	}
	return aStart < bEnd && bStart < aEnd
}

func cosmoHostUnlockFileRange(fd int, start, length uint64) {
	ov := cosmoHostOverlapped{Offset: uint32(start), OffsetHigh: uint32(start >> 32)}
	runtimeCosmoStdcallNoG(_UnlockFileEx, uintptr(fd), 0, uintptr(uint32(length)), uintptr(uint32(length>>32)), uintptr(unsafe.Pointer(&ov)))
}

func cosmoHostChdir(path string) (Errno, bool) {
	if !cosmoHostWindows() {
		return 0, false
	}
	if !cosmoHostLoadKernel32Proc(&_SetCurrentDirectoryW, &setCurrentDirectoryWName[0]) {
		return ENOSYS, true
	}
	wpath, errno := cosmoHostAPEPathToWindows(path)
	if errno != 0 {
		return errno, true
	}
	if runtimeCosmoStdcallNoG(_SetCurrentDirectoryW, uintptr(unsafe.Pointer(&wpath[0]))) == 0 {
		return cosmoHostLastFileErr(), true
	}
	return 0, true
}

func cosmoHostMmap(addr uintptr, length uintptr, prot int, flags int, fd int, offset int64) (uintptr, error) {
	if length == 0 {
		return 0, EINVAL
	}
	if !cosmoHostLoadKernel32Proc(&_VirtualAlloc, &virtualAllocName[0]) {
		return 0, ENOSYS
	}
	page, ok := cosmoHostWindowsPageProtection(prot)
	if !ok {
		return 0, EINVAL
	}
	fileBacked := flags&MAP_ANON == 0 && fd >= 0
	var fileState cosmoHostFileState
	if fileBacked {
		var ok bool
		if fileState, ok = cosmoHostFileStateFor(fd); !ok {
			return 0, EBADF
		}
	}
	if addr != 0 {
		if flags&MAP_FIXED == 0 || !cosmoHostMmapContains(addr, length) {
			return 0, EINVAL
		}
		if old, ok := cosmoHostTakeFixedMmap(addr); ok {
			if old.shared && old.write {
				if errno := cosmoHostWriteMmap(old, addr); errno != 0 {
					return 0, errno
				}
			}
			cosmoHostReleaseMappedView(old)
		}
		// Fill the region while it is writable, then apply the requested
		// protection.  mprotect(PROT_READ) would otherwise make the
		// copy/pread below fault.
		fillProt := prot
		if prot != PROT_NONE {
			if prot != PROT_READ|PROT_WRITE {
				fillProt = PROT_READ | PROT_WRITE
			}
			if err := cosmoHostMprotect(addr, length, fillProt); err != nil {
				return 0, err
			}
		}
		buf := unsafe.Slice((*byte)(unsafe.Pointer(addr)), int(length))
		if fileBacked {
			mappingHandle, mappingView, mappingDelta, errno := cosmoHostMapFileView(fd, offset, length, prot&PROT_WRITE != 0)
			if errno != 0 {
				return 0, errno
			}
			if prot != PROT_NONE {
				copy(buf, unsafe.Slice((*byte)(unsafe.Pointer(mappingView+mappingDelta)), int(length)))
			}
			cosmoHostMmapMu.Lock()
			cosmoHostFixedMmaps[addr] = cosmoHostMmapState{
				fd: fd, path: fileState.path, offset: offset, length: length, remain: length,
				shared: flags&MAP_SHARED != 0 && flags&MAP_PRIVATE == 0, write: prot&PROT_WRITE != 0,
				mappingHandle: mappingHandle, mappingView: mappingView, mappingDelta: mappingDelta,
			}
			cosmoHostMmapMu.Unlock()
			if fillProt != prot {
				if err := cosmoHostMprotect(addr, length, prot); err != nil {
					return 0, err
				}
			}
			return addr, nil
		}
		if prot != PROT_NONE {
			clear(buf)
		}
		if fillProt != prot {
			if err := cosmoHostMprotect(addr, length, prot); err != nil {
				return 0, err
			}
		}
		return addr, nil
	}
	if addr == 0 && fileBacked && flags&MAP_SHARED != 0 && flags&MAP_PRIVATE == 0 && prot&PROT_WRITE == 0 {
		// Read-only shared mappings can back the address space with the file
		// itself.  Copying the file into private memory would hide later
		// writes (bbolt writes meta pages with WriteAt and then reads them
		// through this mapping), so map the file view directly.
		mappingHandle, mappingView, mappingDelta, errno := cosmoHostMapFileView(fd, offset, length, false)
		if errno != 0 {
			return 0, errno
		}
		ptr := mappingView + mappingDelta
		cosmoHostMmapMu.Lock()
		cosmoHostMmaps[ptr] = cosmoHostMmapState{
			fd: fd, path: fileState.path, offset: offset, length: length, remain: length,
			shared: true, write: false, direct: true,
			mappingHandle: mappingHandle, mappingView: mappingView, mappingDelta: mappingDelta,
		}
		cosmoHostMmapMu.Unlock()
		return ptr, nil
	}
	allocType := uintptr(winMemCommit | winMemReserve)
	allocPage := page
	if prot == PROT_NONE {
		allocType = winMemReserve
	} else if page != winPageReadWrite {
		// The region is filled (copy/pread/clear) before it is exposed to the
		// caller, so it must be writable even for read-only mappings.
		allocPage = winPageReadWrite
	}
	ptr := runtimeCosmoStdcallNoG(_VirtualAlloc, 0, length, allocType, allocPage)
	if ptr == 0 {
		return 0, cosmoHostLastFileErr()
	}
	var mappingHandle, mappingView, mappingDelta uintptr
	buf := unsafe.Slice((*byte)(unsafe.Pointer(ptr)), int(length))
	shared := fileBacked && flags&MAP_SHARED != 0 && flags&MAP_PRIVATE == 0
	if shared {
		var errno Errno
		mappingHandle, mappingView, mappingDelta, errno = cosmoHostMapFileView(fd, offset, length, prot&PROT_WRITE != 0)
		if errno != 0 {
			cosmoHostVirtualRelease(ptr)
			return 0, errno
		}
		if prot != PROT_NONE {
			copy(buf, unsafe.Slice((*byte)(unsafe.Pointer(mappingView+mappingDelta)), int(length)))
		}
	} else if fileBacked {
		if prot != PROT_NONE {
			n, errno, ok := cosmoHostPreadFile(fd, buf, offset)
			if !ok || errno != 0 {
				cosmoHostVirtualRelease(ptr)
				if !ok {
					return 0, ENOSYS
				}
				return 0, errno
			}
			clear(buf[n:])
		}
	} else if prot != PROT_NONE {
		clear(buf)
	}
	if prot != PROT_NONE && allocPage != page {
		if !cosmoHostLoadKernel32Proc(&_VirtualProtect, &virtualProtectName[0]) {
			cosmoHostVirtualRelease(ptr)
			return 0, ENOSYS
		}
		var oldProtect uint32
		if runtimeCosmoStdcallNoG(_VirtualProtect, ptr, length, page, uintptr(unsafe.Pointer(&oldProtect))) == 0 {
			errno := cosmoHostLastFileErr()
			cosmoHostVirtualRelease(ptr)
			return 0, errno
		}
	}
	cosmoHostMmapMu.Lock()
	cosmoHostMmaps[ptr] = cosmoHostMmapState{
		fd: fd, path: fileState.path, offset: offset, length: length, remain: length,
		shared: shared, write: prot&PROT_WRITE != 0,
		mappingHandle: mappingHandle, mappingView: mappingView, mappingDelta: mappingDelta,
	}
	cosmoHostMmapMu.Unlock()
	return ptr, nil
}

func cosmoHostMmapContains(addr, length uintptr) bool {
	cosmoHostMmapMu.Lock()
	defer cosmoHostMmapMu.Unlock()
	for base, state := range cosmoHostMmaps {
		if addr >= base && addr+length >= addr && addr+length <= base+state.length {
			return true
		}
	}
	return false
}

func cosmoHostTakeFixedMmap(addr uintptr) (cosmoHostMmapState, bool) {
	cosmoHostMmapMu.Lock()
	defer cosmoHostMmapMu.Unlock()
	state, ok := cosmoHostFixedMmaps[addr]
	if ok {
		delete(cosmoHostFixedMmaps, addr)
	}
	return state, ok
}

func cosmoHostWriteMmap(state cosmoHostMmapState, addr uintptr) Errno {
	data := unsafe.Slice((*byte)(unsafe.Pointer(addr)), int(state.length))
	if state.mappingView != 0 {
		copy(unsafe.Slice((*byte)(unsafe.Pointer(state.mappingView+state.mappingDelta)), int(state.length)), data)
		return 0
	}
	for written := 0; written < len(data); {
		n, errno, ok := cosmoHostPwriteFile(state.fd, data[written:], state.offset+int64(written))
		if !ok {
			return ENOSYS
		}
		if errno != 0 {
			return errno
		}
		if n <= 0 {
			return EIO
		}
		written += n
	}
	return 0
}

func cosmoHostMapFileView(fd int, offset int64, length uintptr, write bool) (handle, view, delta uintptr, errno Errno) {
	if offset < 0 || uint64(offset)+uint64(length) < uint64(offset) {
		return 0, 0, 0, EINVAL
	}
	if !cosmoHostLoadKernel32Proc(&_CreateFileMappingW, &createFileMappingWName[0]) ||
		!cosmoHostLoadKernel32Proc(&_MapViewOfFile, &mapViewOfFileName[0]) ||
		!cosmoHostLoadKernel32Proc(&_CloseHandle, &closeHandleName[0]) {
		return 0, 0, 0, ENOSYS
	}
	// POSIX allows a mapping to extend past EOF (the tail reads as zeroes),
	// but CreateFileMapping with PAGE_READONLY fails with ERROR_ACCESS_DENIED
	// when the requested size exceeds the file.  Databases do exactly that:
	// bbolt grows its mmap window ahead of the file and maps it read-only.
	// Extend the file to cover the mapping, which is the portable behaviour.
	var info Stat_t
	if errno, _ := cosmoHostFstat(fd, &info); errno == 0 {
		if need := offset + int64(length); need > info.Size {
			// Extend the file; ignore a failure so that a read-only handle
			// still gets the real CreateFileMapping error below.
			cosmoHostFtruncate(fd, need)
		}
	}
	protect := uintptr(winPageReadOnly)
	access := uintptr(winFileMapRead)
	if write {
		protect = winPageReadWrite
		access |= winFileMapWrite
	}
	end := uint64(0)
	if write {
		end = uint64(offset) + uint64(length)
	}
	handle = runtimeCosmoStdcallNoG(_CreateFileMappingW, uintptr(fd), 0, protect, uintptr(uint32(end>>32)), uintptr(uint32(end)), 0)
	if handle == 0 {
		return 0, 0, 0, cosmoHostLastFileErr()
	}
	const allocationGranularity = uint64(64 << 10)
	aligned := uint64(offset) &^ (allocationGranularity - 1)
	delta = uintptr(uint64(offset) - aligned)
	view = runtimeCosmoStdcallNoG(_MapViewOfFile, handle, access, uintptr(uint32(aligned>>32)), uintptr(uint32(aligned)), length+delta)
	if view == 0 {
		errno = cosmoHostLastFileErr()
		runtimeCosmoStdcallNoG(_CloseHandle, handle)
		return 0, 0, 0, errno
	}
	return handle, view, delta, 0
}

func cosmoHostReleaseMappedView(state cosmoHostMmapState) {
	if state.mappingView != 0 && cosmoHostLoadKernel32Proc(&_UnmapViewOfFile, &unmapViewOfFileName[0]) {
		runtimeCosmoStdcallNoG(_UnmapViewOfFile, state.mappingView)
	}
	if state.mappingHandle != 0 && cosmoHostLoadKernel32Proc(&_CloseHandle, &closeHandleName[0]) {
		runtimeCosmoStdcallNoG(_CloseHandle, state.mappingHandle)
	}
}

func cosmoHostSyncSharedMmaps(fd int, write bool) Errno {
	cosmoHostMmapMu.Lock()
	type fixedMmap struct {
		addr  uintptr
		state cosmoHostMmapState
	}
	var maps []fixedMmap
	for addr, state := range cosmoHostFixedMmaps {
		if state.fd == fd && state.shared {
			maps = append(maps, fixedMmap{addr: addr, state: state})
		}
	}
	for addr, state := range cosmoHostMmaps {
		if state.fd == fd && state.shared {
			maps = append(maps, fixedMmap{addr: addr, state: state})
		}
	}
	cosmoHostMmapMu.Unlock()
	for _, mapped := range maps {
		if write {
			if mapped.state.write {
				if errno := cosmoHostWriteMmap(mapped.state, mapped.addr); errno != 0 {
					return errno
				}
			}
			continue
		}
		if mapped.state.mappingView == 0 {
			return EIO
		}
		copy(unsafe.Slice((*byte)(unsafe.Pointer(mapped.addr)), int(mapped.state.length)),
			unsafe.Slice((*byte)(unsafe.Pointer(mapped.state.mappingView+mapped.state.mappingDelta)), int(mapped.state.length)))
	}
	return 0
}

func cosmoHostWindowsPageProtection(prot int) (uintptr, bool) {
	switch {
	case prot == PROT_NONE:
		return winPageNoAccess, true
	case prot&PROT_EXEC != 0 && prot&PROT_WRITE != 0:
		return winPageExecuteReadWrite, true
	case prot&PROT_EXEC != 0 && prot&PROT_READ != 0:
		return winPageExecuteRead, true
	case prot&PROT_WRITE != 0:
		return winPageReadWrite, true
	case prot&PROT_READ != 0:
		return winPageReadOnly, true
	default:
		return 0, false
	}
}

func cosmoHostMprotect(addr uintptr, length uintptr, prot int) error {
	if !cosmoHostWindows() || addr == 0 || length == 0 {
		return EINVAL
	}
	page, ok := cosmoHostWindowsPageProtection(prot)
	if !ok {
		return EINVAL
	}
	cosmoHostMmapMu.Lock()
	contained := false
	for base, state := range cosmoHostMmaps {
		if addr >= base && addr+length >= addr && addr+length <= base+state.length {
			contained = true
			break
		}
	}
	cosmoHostMmapMu.Unlock()
	if !contained {
		return EINVAL
	}
	if prot != PROT_NONE {
		if !cosmoHostLoadKernel32Proc(&_VirtualAlloc, &virtualAllocName[0]) {
			return ENOSYS
		}
		if ptr := runtimeCosmoStdcallNoG(_VirtualAlloc, addr, length, winMemCommit, page); ptr != addr {
			return cosmoHostLastFileErr()
		}
	}
	if !cosmoHostLoadKernel32Proc(&_VirtualProtect, &virtualProtectName[0]) {
		return ENOSYS
	}
	var oldProtect uint32
	if runtimeCosmoStdcallNoG(
		_VirtualProtect,
		addr,
		length,
		page,
		uintptr(unsafe.Pointer(&oldProtect)),
	) == 0 {
		return cosmoHostLastFileErr()
	}
	return nil
}

func cosmoHostVirtualRelease(addr uintptr) {
	if cosmoHostLoadKernel32Proc(&_VirtualFree, &virtualFreeName[0]) {
		runtimeCosmoStdcallNoG(_VirtualFree, addr, 0, winMemRelease)
	}
}

func cosmoHostMunmap(addr uintptr, length uintptr) error {
	if !cosmoHostWindows() {
		return nil
	}
	if length == 0 || !cosmoHostLoadKernel32Proc(&_VirtualFree, &virtualFreeName[0]) {
		return EINVAL
	}
	if state, ok := cosmoHostTakeFixedMmap(addr); ok {
		if length > state.length {
			cosmoHostMmapMu.Lock()
			cosmoHostFixedMmaps[addr] = state
			cosmoHostMmapMu.Unlock()
			return EINVAL
		}
		if state.shared && state.write {
			if errno := cosmoHostWriteMmap(state, addr); errno != 0 {
				return errno
			}
		}
		cosmoHostReleaseMappedView(state)
		return nil
	}
	cosmoHostMmapMu.Lock()
	var base uintptr
	var st cosmoHostMmapState
	for candidate, state := range cosmoHostMmaps {
		if addr >= candidate && addr+length >= addr && addr+length <= candidate+state.length {
			base, st = candidate, state
			break
		}
	}
	cosmoHostMmapMu.Unlock()
	if base == 0 {
		return EINVAL
	}
	if st.direct {
		// The address space IS the file view; there is no VirtualAlloc
		// region to decommit.  Whole-mapping unmap releases the view;
		// partial unmaps adjust the bookkeeping and keep the view.
		cosmoHostMmapMu.Lock()
		st = cosmoHostMmaps[base]
		release := length >= st.remain
		if release {
			delete(cosmoHostMmaps, base)
		} else {
			st.remain -= length
			cosmoHostMmaps[base] = st
		}
		cosmoHostMmapMu.Unlock()
		if release {
			cosmoHostReleaseMappedView(st)
		}
		return nil
	}
	if st.shared && st.write {
		data := unsafe.Slice((*byte)(unsafe.Pointer(addr)), int(length))
		if st.mappingView != 0 {
			dst := unsafe.Slice((*byte)(unsafe.Pointer(st.mappingView+st.mappingDelta+(addr-base))), int(length))
			copy(dst, data)
		} else {
			written := 0
			for written < len(data) {
				n, errno, ok := cosmoHostPwriteFile(st.fd, data[written:], st.offset+int64(addr-base)+int64(written))
				if !ok {
					return ENOSYS
				}
				if errno != 0 {
					return errno
				}
				if n <= 0 {
					return EIO
				}
				written += n
			}
		}
	}
	if runtimeCosmoStdcallNoG(_VirtualFree, addr, length, winMemDecommit) == 0 {
		return cosmoHostLastFileErr()
	}
	cosmoHostMmapMu.Lock()
	st = cosmoHostMmaps[base]
	release := length >= st.remain
	if release {
		delete(cosmoHostMmaps, base)
	} else {
		st.remain -= length
		cosmoHostMmaps[base] = st
	}
	cosmoHostMmapMu.Unlock()
	if release {
		cosmoHostReleaseMappedView(st)
		cosmoHostVirtualRelease(base)
	}
	return nil
}

func cosmoHostOverlayMmaps(fd int, dst []byte, offset int64) {
	if len(dst) == 0 {
		return
	}
	start := offset
	end := offset + int64(len(dst))
	cosmoHostMmapMu.Lock()
	var maps []struct {
		addr uintptr
		len  int64
		st   cosmoHostMmapState
	}
	for addr, st := range cosmoHostMmaps {
		if st.fd != fd || !st.shared || !st.write {
			continue
		}
		maps = append(maps, struct {
			addr uintptr
			len  int64
			st   cosmoHostMmapState
		}{addr: addr, len: int64(st.length), st: st})
	}
	cosmoHostMmapMu.Unlock()
	for _, m := range maps {
		mapStart := m.st.offset
		mapEnd := m.st.offset + m.len
		if start >= mapEnd || end <= mapStart {
			continue
		}
		lo := start
		if mapStart > lo {
			lo = mapStart
		}
		hi := end
		if mapEnd < hi {
			hi = mapEnd
		}
		srcOff := int(lo - mapStart)
		dstOff := int(lo - start)
		copy(dst[dstOff:dstOff+int(hi-lo)], unsafe.Slice((*byte)(unsafe.Pointer(m.addr+uintptr(srcOff))), int(hi-lo)))
	}
}

// cosmoHostGetrandom fills buf with random bytes.
//
// buf is unsafe.Pointer, not uintptr: see the note in cosmoHostIoctlDispatch.
func cosmoHostGetrandom(buf unsafe.Pointer, size uintptr, flags uintptr) (uintptr, uintptr, Errno, bool) {
	if !cosmoHostWindows() {
		return 0, 0, 0, false
	}
	if flags&^(uintptr(0x0001)|uintptr(0x0002)) != 0 {
		return 0, 0, EINVAL, true
	}
	if size == 0 {
		return 0, 0, 0, true
	}
	if buf == nil {
		return 0, 0, EFAULT, true
	}
	if !cosmoHostLoadBcryptPrimitivesProc(&_ProcessPrng, &processPrngName[0]) {
		return 0, 0, ENOSYS, true
	}
	if runtimeCosmoStdcallNoG(_ProcessPrng, uintptr(buf), size)&0xff == 0 {
		return 0, 0, EIO, true
	}
	return size, 0, 0, true
}

func cosmoHostReadDirent(fd int, buf []byte) (int, Errno, bool) {
	if !cosmoHostWindows() {
		return 0, 0, false
	}
	st, ok := cosmoHostFileStateFor(fd)
	if !ok {
		return 0, EBADF, true
	}
	if !st.isDir {
		return 0, ENOTDIR, true
	}
	if st.direntRead {
		return 0, 0, true
	}
	if !st.direntLoaded {
		entries, errno := cosmoHostReadDirAll(st.path)
		if errno != 0 {
			return 0, errno, true
		}
		st.dirents = entries
		st.direntLoaded = true
	}
	off := 0
	index := st.direntIndex
	for int(index) < len(st.dirents) {
		e := st.dirents[index]
		n, ok := cosmoHostAppendDirent(buf[off:], index+1, e.name, e.isDir)
		if !ok {
			if off == 0 {
				return 0, EINVAL, true
			}
			break
		}
		off += n
		index++
	}
	done := int(index) >= len(st.dirents)
	cosmoHostUpdateFileState(fd, func(cur *cosmoHostFileState) {
		cur.direntIndex = index
		cur.direntLoaded = true
		cur.dirents = st.dirents
		cur.direntRead = done
	})
	return off, 0, true
}

// cosmoHostReadDirAll enumerates a whole directory through FindFirstFileW.
// The result is cached in the fd state so that a caller with a small getdents
// buffer can drain it over several calls instead of losing the tail.
func cosmoHostReadDirAll(path string) ([]cosmoHostDirentEntry, Errno) {
	if !cosmoHostLoadKernel32Proc(&_FindFirstFileW, &findFirstFileWName[0]) ||
		!cosmoHostLoadKernel32Proc(&_FindNextFileW, &findNextFileWName[0]) ||
		!cosmoHostLoadKernel32Proc(&_FindClose, &findCloseName[0]) {
		return nil, ENOSYS
	}
	search := path
	if search == "" {
		search = "."
	}
	if search[len(search)-1] != '/' && search[len(search)-1] != '\\' {
		search += "/"
	}
	search += "*"
	wpath, errno := cosmoHostAPEPathToWindows(search)
	if errno != 0 {
		return nil, errno
	}
	var data cosmoHostFindData
	h := runtimeCosmoStdcallNoG(_FindFirstFileW, uintptr(unsafe.Pointer(&wpath[0])), uintptr(unsafe.Pointer(&data)))
	if h == winInvalidSocket {
		return nil, cosmoHostLastFileErr()
	}
	defer runtimeCosmoStdcallNoG(_FindClose, h)

	var entries []cosmoHostDirentEntry
	seen := make(map[string]bool)
	emit := func(name string, isDir bool) {
		if name == "" || seen[name] {
			return
		}
		seen[name] = true
		entries = append(entries, cosmoHostDirentEntry{name: name, isDir: isDir})
	}
	for _, name := range [...]string{".", "..", "src", "testdata"} {
		var entry Stat_t
		errno, _ := cosmoHostStat(path+"/"+name, &entry)
		if errno == 0 {
			emit(name, entry.Mode&S_IFDIR != 0)
		}
	}
	for {
		emit(cosmoHostUTF16ToString(data.FileName[:]), data.FileAttributes&winFileAttributeDirectory != 0)
		if runtimeCosmoStdcallNoG(_FindNextFileW, h, uintptr(unsafe.Pointer(&data))) == 0 {
			break
		}
	}
	return entries, 0
}

func cosmoHostAppendDirent(buf []byte, ino uint64, name string, isDir bool) (int, bool) {
	const nameSize = int(unsafe.Sizeof(Dirent{}.Name))
	nameOff := int(unsafe.Offsetof(Dirent{}.Name))
	reclen := nameOff + len(name) + 1
	reclen = (reclen + 7) &^ 7
	if reclen > len(buf) || len(name) >= nameSize {
		return 0, false
	}
	var d Dirent
	d.Ino = ino
	d.Off = int64(ino)
	d.Reclen = uint16(reclen)
	if isDir {
		d.Type = DT_DIR
	} else {
		d.Type = DT_REG
	}
	for i := 0; i < len(name); i++ {
		d.Name[i] = int8(name[i])
	}
	copy(buf[:reclen], unsafe.Slice((*byte)(unsafe.Pointer(&d)), int(unsafe.Sizeof(d)))[:reclen])
	return reclen, true
}

func cosmoHostSeek(fd int, offset int64, whence int) (int64, Errno, bool) {
	if !cosmoHostWindows() || cosmoHostIsSocket(fd) || fd <= 2 {
		return 0, 0, false
	}
	st, ok := cosmoHostFileStateFor(fd)
	if !ok {
		return 0, 0, false
	}
	if st.isConsole {
		return 0, ESPIPE, true
	}
	if !cosmoHostLoadKernel32Proc(&_SetFilePointerEx, &setFilePointerExName[0]) {
		return 0, ENOSYS, true
	}
	switch whence {
	case 0:
		whence = winFileBegin
	case 1:
		whence = winFileCurrent
	case 2:
		whence = winFileEnd
	default:
		return 0, EINVAL, true
	}
	var newOffset int64
	if runtimeCosmoStdcallNoG(_SetFilePointerEx, uintptr(fd), uintptr(offset), uintptr(unsafe.Pointer(&newOffset)), uintptr(whence)) == 0 {
		return 0, cosmoHostLastFileErr(), true
	}
	cosmoHostUpdateFileState(fd, func(cur *cosmoHostFileState) {
		cur.offset = newOffset
	})
	return newOffset, 0, true
}

func cosmoHostSleepNs(ns int64) Errno {
	if !cosmoHostWindows() {
		return ENOSYS
	}
	if ns <= 0 {
		return 0
	}
	if !cosmoHostLoadKernel32Proc(&_Sleep, &sleepName[0]) {
		return ENOSYS
	}
	ms := ns / 1_000_000
	if ns%1_000_000 != 0 {
		ms++
	}
	runtime_entersyscallblock()
	runtimeCosmoStdcall5NoG(_Sleep, uintptr(ms), 0, 0, 0, 0)
	runtime_exitsyscall()
	return 0
}

func cosmoHostPipeReadable(fd int) (bool, Errno, bool) {
	if !cosmoHostWindows() || cosmoHostIsSocket(fd) {
		return false, 0, false
	}
	if st, ok := cosmoHostFileStateFor(fd); ok && st.isConsole {
		return cosmoHostConsoleReadable(st.consoleIn), 0, true
	}
	if fd <= 2 {
		// Console input redirected to fd 0 still needs a readiness source
		// for the epoll emulation (bubbletea's cancel reader polls it).
		h := cosmoHostProcFileHandle(uintptr(fd))
		if fd == 0 && h != 0 && h != winInvalidSocket && cosmoHostConsoleIsConsole(h) {
			return cosmoHostConsoleReadable(h), 0, true
		}
		return false, 0, false
	}
	if _, ok := cosmoHostFileStateFor(fd); !ok {
		return false, 0, false
	}
	if !cosmoHostLoadKernel32Proc(&_PeekNamedPipe, &peekNamedPipeName[0]) {
		return false, ENOSYS, true
	}
	var avail uint32
	if runtimeCosmoStdcallNoG(_PeekNamedPipe, uintptr(fd), 0, 0, 0, uintptr(unsafe.Pointer(&avail)), 0) == 0 {
		errno := cosmoHostLastFileErr()
		if errno == EPIPE {
			return true, 0, true
		}
		return false, errno, true
	}
	return avail != 0, 0, true
}

func cosmoHostAPEPathToWindows(path string) ([]uint16, Errno) {
	if path == "" {
		return nil, ENOENT
	}
	var s string
	switch {
	case len(path) >= 3 && path[1] == ':' && (path[2] == '\\' || path[2] == '/'):
		s = path
	case len(path) == 2 && path[0] == '/':
		c := path[1]
		if 'a' <= c && c <= 'z' {
			c -= 'a' - 'A'
		}
		s = string([]byte{c, ':'})
	case len(path) >= 3 && path[0] == '/' && path[2] == '/':
		c := path[1]
		if 'a' <= c && c <= 'z' {
			c -= 'a' - 'A'
		}
		s = string([]byte{c, ':'}) + path[2:]
	case path == "/etc/hosts":
		s = `C:\Windows\System32\drivers\etc\hosts`
	case path == "/etc/resolv.conf":
		if p := cosmoHostWindowsResolvConfPath(); p != "" {
			s = p
		} else {
			s = cosmoHostRootedWindowsPath(path)
		}
	case path == "/tmp" || len(path) > 5 && path[:5] == "/tmp/":
		s = cosmoHostWindowsTempPath(path)
	case path[0] == '/':
		s = cosmoHostRootedWindowsPath(path)
	default:
		s = path
	}
	// The path is UTF-8, so it must be decoded to UTF-16 properly: copying
	// bytes into uint16 values turns any non-ASCII name (e.g. "Impressão")
	// into mojibake, and the resulting Win32 call fails with ENOENT.
	b := []byte(s)
	for i := range b {
		if b[i] == '/' {
			b[i] = '\\'
		}
	}
	return cosmoHostUTF16FromString(string(b))
}

func cosmoHostResolveAPEPath(dirfd int, path string) (string, Errno) {
	if path == "" {
		return "", ENOENT
	}
	if dirfd == _AT_FDCWD || path[0] == '/' || cosmoHostIsWindowsAbsPath(path) {
		return path, 0
	}
	st, ok := cosmoHostFileStateFor(dirfd)
	if !ok || !st.isDir {
		return "", EBADF
	}
	if st.path == "/" {
		return "/" + path, 0
	}
	return st.path + "/" + path, 0
}

func cosmoHostIsWindowsAbsPath(path string) bool {
	return len(path) >= 3 && path[1] == ':' && (path[2] == '\\' || path[2] == '/') ||
		len(path) >= 4 && path[0] == '\\' && path[1] == '\\' && path[2] == '.' && path[3] == '\\'
}

func cosmoHostPathIsDir(wpath []uint16) bool {
	if !cosmoHostLoadKernel32Proc(&_GetFileAttributesW, &getFileAttributesWName[0]) {
		return false
	}
	attrs := runtimeCosmoStdcallNoG(_GetFileAttributesW, uintptr(unsafe.Pointer(&wpath[0])))
	return attrs != winInvalidFileAttributes && attrs&winFileAttributeDirectory != 0
}

func cosmoHostUTF16FromString(s string) ([]uint16, Errno) {
	for i := 0; i < len(s); i++ {
		if s[i] == 0 {
			return nil, EINVAL
		}
	}
	out := utf16.Encode([]rune(s))
	out = append(out, 0)
	return out, 0
}

func cosmoHostEscapeArg(s string) string {
	if len(s) == 0 {
		return `""`
	}
	needsBackslash := false
	hasSpace := false
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '"', '\\':
			needsBackslash = true
		case ' ', '\t':
			hasSpace = true
		}
	}
	if !needsBackslash && !hasSpace {
		return s
	}
	b := make([]byte, 0, len(s)+2)
	if hasSpace {
		b = append(b, '"')
	}
	slashes := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		default:
			slashes = 0
		case '\\':
			slashes++
		case '"':
			for ; slashes > 0; slashes-- {
				b = append(b, '\\')
			}
			b = append(b, '\\')
		}
		b = append(b, c)
	}
	if hasSpace {
		for ; slashes > 0; slashes-- {
			b = append(b, '\\')
		}
		b = append(b, '"')
	}
	return string(b)
}

func cosmoHostMakeCmdLine(argv []string) string {
	var b []byte
	for _, arg := range argv {
		if len(b) != 0 {
			b = append(b, ' ')
		}
		b = append(b, cosmoHostEscapeArg(arg)...)
	}
	return string(b)
}

func cosmoHostCreateEnvBlock(env []string) ([]uint16, Errno) {
	if len(env) == 0 {
		return []uint16{0, 0}, 0
	}
	var out []uint16
	for _, kv := range env {
		for i := 0; i < len(kv); i++ {
			if kv[i] == 0 {
				return nil, EINVAL
			}
		}
		out = utf16.AppendRune(out, '\x00')
		out = out[:len(out)-1]
		for _, r := range kv {
			out = utf16.AppendRune(out, r)
		}
		out = append(out, 0)
	}
	out = append(out, 0)
	return out, 0
}

func cosmoHostAppendEnv(env []string, kv string) []string {
	for i := 0; i < len(kv); i++ {
		if kv[i] == '=' {
			key := kv[:i+1]
			for j, e := range env {
				if len(e) >= len(key) && e[:len(key)] == key {
					env[j] = kv
					return env
				}
			}
			return append(env, kv)
		}
	}
	return env
}

func cosmoHostUTF16ToString(w []uint16) string {
	for i, c := range w {
		if c == 0 {
			w = w[:i]
			break
		}
	}
	return string(utf16.Decode(w))
}

func cosmoHostByteString(b []byte) string {
	n := 0
	for n < len(b) && b[n] != 0 {
		n++
	}
	return string(b[:n])
}

func cosmoHostParseIPv4String(b [16]byte) (ip [16]byte, ok bool) {
	var parts [4]byte
	part := 0
	val := 0
	digits := 0
	for i := 0; i < len(b); i++ {
		c := b[i]
		if c == 0 {
			break
		}
		if c == '.' {
			if digits == 0 || part >= 3 {
				return ip, false
			}
			parts[part] = byte(val)
			part++
			val = 0
			digits = 0
			continue
		}
		if c < '0' || c > '9' {
			return ip, false
		}
		val = val*10 + int(c-'0')
		if val > 255 {
			return ip, false
		}
		digits++
	}
	if digits == 0 || part != 3 {
		return ip, false
	}
	parts[3] = byte(val)
	ip[10] = 0xff
	ip[11] = 0xff
	copy(ip[12:16], parts[:])
	return ip, true
}

func cosmoHostIPv4MaskPrefix(b [16]byte) int {
	ip, ok := cosmoHostParseIPv4String(b)
	if !ok {
		return 32
	}
	prefix := 0
	for _, c := range ip[12:16] {
		for bit := 7; bit >= 0; bit-- {
			if c&(1<<uint(bit)) == 0 {
				return prefix
			}
			prefix++
		}
	}
	return prefix
}

func cosmoHostUTF16PtrFromString(s string) (*uint16, error) {
	for i := 0; i < len(s); i++ {
		if s[i] == 0 {
			return nil, EINVAL
		}
	}
	u := utf16.Encode([]rune(s + "\x00"))
	return &u[0], nil
}

func cosmoHostLookupFamily(family int) (int32, error) {
	switch family {
	case AF_UNSPEC:
		return AF_UNSPEC, nil
	case AF_INET:
		return winAF_INET, nil
	case AF_INET6:
		return winAF_INET6, nil
	default:
		return 0, EAFNOSUPPORT
	}
}

func CosmoHostLookupIP(name string, family int) ([]CosmoHostIPAddr, error) {
	if !cosmoHostWindows() {
		return nil, ENOSYS
	}
	if err := cosmoHostWSAInit(); err != 0 {
		return nil, err
	}
	hostFamily, err := cosmoHostLookupFamily(family)
	if err != nil {
		return nil, err
	}
	namep, err := cosmoHostUTF16PtrFromString(name)
	if err != nil {
		return nil, err
	}
	hints := cosmoHostAddrinfoW{
		Family:   hostFamily,
		Socktype: SOCK_STREAM,
		Protocol: IPPROTO_IP,
	}
	var result *cosmoHostAddrinfoW
	runtime_entersyscallblock()
	r := runtimeCosmoStdcall5NoG(_GetAddrInfoW, uintptr(unsafe.Pointer(namep)), 0, uintptr(unsafe.Pointer(&hints)), uintptr(unsafe.Pointer(&result)), 0)
	runtime_exitsyscall()
	if r != 0 {
		return nil, errnoErr(Errno(r))
	}
	defer runtimeCosmoStdcallNoG(_FreeAddrInfoW, uintptr(unsafe.Pointer(result)))
	out := make([]CosmoHostIPAddr, 0, 5)
	for ai := result; ai != nil; ai = ai.Next {
		switch ai.Family {
		case winAF_INET:
			sa := (*cosmoHostSockaddrInet4)(ai.Addr)
			var ip [16]byte
			ip[10] = 0xff
			ip[11] = 0xff
			copy(ip[12:16], sa.Addr[:])
			out = append(out, CosmoHostIPAddr{IP: ip, IPLen: 4})
		case winAF_INET6:
			sa := (*cosmoHostSockaddrInet6)(ai.Addr)
			out = append(out, CosmoHostIPAddr{IP: sa.Addr, IPLen: 16, ZoneID: sa.ScopeId})
		}
	}
	if len(out) == 0 {
		return nil, EADDRNOTAVAIL
	}
	return out, nil
}

func CosmoHostInterfaces() ([]CosmoHostNetInterface, error) {
	if !cosmoHostWindows() {
		return nil, ENOSYS
	}
	if !cosmoHostLoadIphlpapiProc(&_GetAdaptersInfo, &getAdaptersInfoName[0]) {
		return nil, ENOSYS
	}
	var size uint32
	r := runtimeCosmoStdcallNoG(_GetAdaptersInfo, 0, uintptr(unsafe.Pointer(&size)))
	if size == 0 {
		size = 16 << 10
	}
	if r != 0 && Errno(r) != winErrorBufferOverflow && Errno(r) != winErrorInsufficientBuffer {
		return nil, errnoErr(Errno(r))
	}
	buf := make([]byte, size)
	r = runtimeCosmoStdcallNoG(_GetAdaptersInfo, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)))
	if r != 0 {
		return nil, errnoErr(Errno(r))
	}
	var out []CosmoHostNetInterface
	for ai := (*cosmoHostIPAdapterInfo)(unsafe.Pointer(&buf[0])); ai != nil; ai = ai.Next {
		ifi := CosmoHostNetInterface{
			Index: int(ai.Index),
			Name:  cosmoHostByteString(ai.Description[:]),
			Flags: CosmoHostIfFlagUp | CosmoHostIfFlagMulticast,
			MTU:   1500,
		}
		if ifi.Name == "" {
			ifi.Name = cosmoHostByteString(ai.AdapterName[:])
		}
		switch ai.Type {
		case 6, 9, 71:
			ifi.Flags |= CosmoHostIfFlagBroadcast
		case 23, 131:
			ifi.Flags |= CosmoHostIfFlagPointToPoint
		case 24:
			ifi.Flags |= CosmoHostIfFlagLoopback
		default:
			if ai.AddressLength != 0 {
				ifi.Flags |= CosmoHostIfFlagBroadcast
			}
		}
		if ai.AddressLength != 0 {
			n := int(ai.AddressLength)
			if n > len(ai.Address) {
				n = len(ai.Address)
			}
			ifi.HardwareAddr = append([]byte(nil), ai.Address[:n]...)
		}
		for addr := &ai.IPAddressList; addr != nil; addr = addr.Next {
			ip, ok := cosmoHostParseIPv4String(addr.IPAddress)
			if !ok {
				continue
			}
			ifi.Addrs = append(ifi.Addrs, CosmoHostNetAddr{
				IP:     ip,
				IPLen:  4,
				Prefix: cosmoHostIPv4MaskPrefix(addr.IPMask),
			})
		}
		out = append(out, ifi)
	}
	return out, nil
}

func cosmoHostContainsPathSeparator(path string) bool {
	for i := 0; i < len(path); i++ {
		if path[i] == '/' || path[i] == '\\' || path[i] == ':' {
			return true
		}
	}
	return false
}

func cosmoHostProcFileHandle(h uintptr) uintptr {
	if h > 2 {
		return h
	}
	if !cosmoHostLoadKernel32Proc(&_GetStdHandle, &getStdHandleName[0]) {
		return h
	}
	switch h {
	case 0:
		return runtimeCosmoStdcallNoG(_GetStdHandle, winStdInputHandle)
	case 1:
		return runtimeCosmoStdcallNoG(_GetStdHandle, winStdOutputHandle)
	case 2:
		return runtimeCosmoStdcallNoG(_GetStdHandle, winStdErrorHandle)
	default:
		return h
	}
}

func cosmoHostRegisterProcess(pid int, handle uintptr, attr *ProcAttr) {
	pgid := Getpid()
	if attr != nil && attr.Sys != nil && attr.Sys.Setpgid {
		pgid = attr.Sys.Pgid
		if pgid == 0 {
			pgid = pid
		}
	}
	cosmoHostProcMu.Lock()
	cosmoHostProcGroups[pid] = pgid
	if handle != 0 {
		cosmoHostProcHandles[pid] = handle
	}
	cosmoHostProcMu.Unlock()
}

func cosmoHostGetpgid(pid int) (int, Errno, bool) {
	if !cosmoHostWindows() {
		return 0, 0, false
	}
	if pid == 0 || pid == Getpid() {
		return Getpid(), 0, true
	}
	cosmoHostProcMu.Lock()
	pgid, ok := cosmoHostProcGroups[pid]
	cosmoHostProcMu.Unlock()
	if !ok {
		return 0, ESRCH, true
	}
	return pgid, 0, true
}

func cosmoHostSetpgid(pid int, pgid int) (Errno, bool) {
	if !cosmoHostWindows() {
		return 0, false
	}
	if pid == 0 {
		pid = Getpid()
	}
	if pgid == 0 {
		pgid = pid
	}
	cosmoHostProcMu.Lock()
	cosmoHostProcGroups[pid] = pgid
	cosmoHostProcMu.Unlock()
	return 0, true
}

func cosmoHostKill(pid int, sig Signal) (Errno, bool) {
	if !cosmoHostWindows() {
		return 0, false
	}
	if pid == Getpid() {
		runtimeCosmoSignalSend(uint32(sig))
		return 0, true
	}
	if pid < 0 {
		pgid := -pid
		cosmoHostProcMu.Lock()
		found := false
		var targets []int
		for p, g := range cosmoHostProcGroups {
			if g == pgid {
				found = true
				targets = append(targets, p)
			}
		}
		cosmoHostProcMu.Unlock()
		if !found {
			return ESRCH, true
		}
		for _, target := range targets {
			if errno := cosmoHostSignalProcess(target, sig); errno != 0 {
				return errno, true
			}
		}
		return 0, true
	}
	cosmoHostProcMu.Lock()
	handle, ok := cosmoHostProcHandles[pid]
	cosmoHostProcMu.Unlock()
	if !ok {
		return ESRCH, true
	}
	if sig != SIGKILL {
		if errno := cosmoHostSignalProcess(pid, sig); errno == 0 {
			return 0, true
		}
	}
	if sig == SIGKILL || sig == SIGTERM {
		if err := CosmoHostTerminateProcess(handle, uint32(sig)); err != nil {
			if errno, ok := err.(Errno); ok {
				return errno, true
			}
			return EIO, true
		}
		cosmoHostProcMu.Lock()
		cosmoHostProcSignals[pid] = sig
		cosmoHostProcMu.Unlock()
	}
	return 0, true
}

func cosmoHostSignalName(pid int) []uint16 {
	s := "Local\\gosmopolitan-signal-" + strconv.Itoa(pid)
	w := make([]uint16, len(s)+1)
	for i := 0; i < len(s); i++ {
		w[i] = uint16(s[i])
	}
	return w
}

func cosmoHostCurrentProcessID() int {
	if !cosmoHostLoadKernel32Proc(&_GetCurrentProcessId, &getCurrentProcessIdName[0]) {
		return Getpid()
	}
	return int(runtimeCosmoStdcallNoG(_GetCurrentProcessId))
}

func cosmoHostMapSignalBits(pid int) (*uint64, uintptr) {
	name := cosmoHostSignalName(pid)
	h := runtimeCosmoStdcallNoG(_CreateFileMappingW, ^uintptr(0), 0, winPageReadWrite, 0, 8, uintptr(unsafe.Pointer(&name[0])))
	if h == 0 {
		return nil, 0
	}
	p := runtimeCosmoStdcallNoG(_MapViewOfFile, h, winFileMapRead|winFileMapWrite, 0, 0, 8)
	if p == 0 {
		return nil, h
	}
	return (*uint64)(unsafe.Pointer(p)), h
}

func cosmoHostSignalProcess(pid int, sig Signal) Errno {
	if sig == 0 {
		return 0
	}
	if sig < 0 || sig > 64 {
		return EINVAL
	}
	if !cosmoHostLoadKernel32Proc(&_OpenFileMappingW, &openFileMappingWName[0]) ||
		!cosmoHostLoadKernel32Proc(&_MapViewOfFile, &mapViewOfFileName[0]) ||
		!cosmoHostLoadKernel32Proc(&_UnmapViewOfFile, &unmapViewOfFileName[0]) ||
		!cosmoHostLoadKernel32Proc(&_CloseHandle, &closeHandleName[0]) {
		return ENOSYS
	}
	name := cosmoHostSignalName(pid)
	h := runtimeCosmoStdcallNoG(_OpenFileMappingW, winFileMapRead|winFileMapWrite, 0, uintptr(unsafe.Pointer(&name[0])))
	if h == 0 {
		return ESRCH
	}
	defer runtimeCosmoStdcallNoG(_CloseHandle, h)
	p := runtimeCosmoStdcallNoG(_MapViewOfFile, h, winFileMapRead|winFileMapWrite, 0, 0, 8)
	if p == 0 {
		return EIO
	}
	defer runtimeCosmoStdcallNoG(_UnmapViewOfFile, p)
	atomic.OrUint64((*uint64)(unsafe.Pointer(p)), uint64(1)<<(uint(sig)-1))
	return 0
}

func init() {
	if cosmoHostWindows() {
		cosmoHostSetWindowsRoot()
		cosmoHostSetWindowsTemp()
		cosmoHostStartSignalWorker()
	}
}

func cosmoHostStartSignalWorker() {
	if !cosmoHostLoadKernel32Proc(&_CreateFileMappingW, &createFileMappingWName[0]) ||
		!cosmoHostLoadKernel32Proc(&_MapViewOfFile, &mapViewOfFileName[0]) ||
		!cosmoHostLoadKernel32Proc(&_Sleep, &sleepName[0]) {
		return
	}
	bits, _ := cosmoHostMapSignalBits(cosmoHostCurrentProcessID())
	if bits == nil {
		return
	}
	if pid := Getpid(); pid != cosmoHostCurrentProcessID() {
		cosmoHostMapSignalBits(pid)
	}
	cosmoHostSignalBits = bits
	go cosmoHostSignalWorker()
}

func cosmoHostSignalWorker() {
	for {
		bits := atomic.SwapUint64(cosmoHostSignalBits, 0)
		for sig := uint32(1); sig <= 64; sig++ {
			if bits&(uint64(1)<<(sig-1)) != 0 {
				runtimeCosmoSignalSend(sig)
			}
		}
		runtimeCosmoStdcallNoG(_Sleep, 10)
	}
}

func CosmoHostWaitStatus(pid int, code uint32) WaitStatus {
	if !cosmoHostWindows() {
		return WaitStatus(code << 8)
	}
	cosmoHostProcMu.Lock()
	sig := cosmoHostProcSignals[pid]
	delete(cosmoHostProcSignals, pid)
	delete(cosmoHostProcGroups, pid)
	delete(cosmoHostProcHandles, pid)
	cosmoHostProcMu.Unlock()
	if sig != 0 {
		return WaitStatus(sig)
	}
	if code == uint32(SIGKILL) || code == uint32(SIGTERM) {
		return WaitStatus(code)
	}
	return WaitStatus(code << 8)
}

func cosmoHostWait4(pid int, options int) (int, WaitStatus, error, bool) {
	if !cosmoHostWindows() {
		return 0, 0, nil, false
	}
	if pid <= 0 {
		return 0, 0, ECHILD, true
	}
	cosmoHostProcMu.Lock()
	handle, ok := cosmoHostProcHandles[pid]
	cosmoHostProcMu.Unlock()
	if !ok {
		return 0, 0, ECHILD, true
	}
	if !cosmoHostLoadKernel32Proc(&_WaitForSingleObject, &waitForSingleObjectName[0]) ||
		!cosmoHostLoadKernel32Proc(&_GetExitCodeProcess, &getExitCodeProcessName[0]) {
		return 0, 0, ENOSYS, true
	}
	timeout := uintptr(winInfinite)
	if options&WNOHANG != 0 {
		timeout = 0
	}
	ret, _ := runtimeCosmoStdcallBlockingErr(_WaitForSingleObject, handle, timeout)
	if ret == uintptr(winWaitTimeout) {
		return 0, 0, nil, true
	}
	if ret == winWaitFailed {
		return 0, 0, errnoErr(cosmoHostLastFileErr()), true
	}
	if ret != winWaitObject0 {
		return 0, 0, EIO, true
	}
	var code uint32
	if runtimeCosmoStdcallNoG(_GetExitCodeProcess, handle, uintptr(unsafe.Pointer(&code))) == 0 {
		return 0, 0, errnoErr(cosmoHostLastFileErr()), true
	}
	return pid, CosmoHostWaitStatus(pid, code), nil, true
}

func cosmoHostStartProcess(argv0 string, argv []string, attr *ProcAttr) (int, uintptr, Errno, bool) {
	if !cosmoHostWindows() {
		return 0, 0, 0, false
	}
	if attr == nil {
		attr = &zeroProcAttr
	}
	if len(attr.Files) < 3 {
		return 0, 0, EINVAL, true
	}
	if !cosmoHostLoadKernel32Proc(&_CreateProcessW, &createProcessWName[0]) ||
		!cosmoHostLoadKernel32Proc(&_CloseHandle, &closeHandleName[0]) ||
		!cosmoHostLoadKernel32Proc(&_DuplicateHandle, &duplicateHandleName[0]) ||
		!cosmoHostLoadKernel32Proc(&_InitializeProcThreadAttributeList, &initializeProcThreadAttributeListName[0]) ||
		!cosmoHostLoadKernel32Proc(&_UpdateProcThreadAttribute, &updateProcThreadAttributeName[0]) ||
		!cosmoHostLoadKernel32Proc(&_DeleteProcThreadAttributeList, &deleteProcThreadAttributeListName[0]) {
		return 0, 0, ENOSYS, true
	}
	if !cosmoHostIsWindowsAbsPath(argv0) && !cosmoHostContainsPathSeparator(argv0) {
		argv0 = ".\\" + argv0
		if len(argv) != 0 {
			argv[0] = argv0
		}
	}
	var app []uint16
	var errno Errno
	if cosmoHostIsWindowsAbsPath(argv0) || cosmoHostContainsPathSeparator(argv0) {
		app, errno = cosmoHostAPEPathToWindows(argv0)
		if errno != 0 {
			return 0, 0, errno, true
		}
	} else {
		app, errno = cosmoHostUTF16FromString(argv0)
		if errno != 0 {
			return 0, 0, errno, true
		}
	}
	cmdline, errno := cosmoHostUTF16FromString(cosmoHostMakeCmdLine(argv))
	if errno != 0 {
		return 0, 0, errno, true
	}
	env, errno := cosmoHostCreateEnvBlock(attr.Env)
	if errno != 0 {
		return 0, 0, errno, true
	}
	var dir []uint16
	var dirp uintptr
	if attr.Dir != "" {
		wdir, errno := cosmoHostAPEPathToWindows(attr.Dir)
		if errno != 0 {
			return 0, 0, errno, true
		}
		dir = wdir
		dirp = uintptr(unsafe.Pointer(&dir[0]))
	}
	var childHandles [3]uintptr
	currentProcess := ^uintptr(0)
	for i := 0; i < 3; i++ {
		h := cosmoHostProcFileHandle(attr.Files[i])
		if h == 0 || h == ^uintptr(0) {
			continue
		}
		if runtimeCosmoStdcallNoG(
			_DuplicateHandle,
			currentProcess,
			h,
			currentProcess,
			uintptr(unsafe.Pointer(&childHandles[i])),
			0,
			1,
			winDuplicateSameAccess,
		) == 0 {
			for _, ch := range childHandles {
				if ch != 0 {
					runtimeCosmoStdcallNoG(_CloseHandle, ch)
				}
			}
			return 0, 0, cosmoHostLastFileErr(), true
		}
	}
	defer func() {
		for _, h := range childHandles {
			if h != 0 {
				runtimeCosmoStdcallNoG(_CloseHandle, h)
			}
		}
	}()
	var inheritHandles []uintptr
	for _, h := range childHandles {
		if h != 0 {
			inheritHandles = append(inheritHandles, h)
		}
	}
	var attrSize uintptr
	runtimeCosmoStdcallNoG(
		_InitializeProcThreadAttributeList,
		0,
		1,
		0,
		uintptr(unsafe.Pointer(&attrSize)),
	)
	if attrSize == 0 {
		return 0, 0, cosmoHostLastFileErr(), true
	}
	attrList := make([]uintptr, (attrSize+unsafe.Sizeof(uintptr(0))-1)/unsafe.Sizeof(uintptr(0)))
	attrListp := uintptr(unsafe.Pointer(&attrList[0]))
	if runtimeCosmoStdcallNoG(
		_InitializeProcThreadAttributeList,
		attrListp,
		1,
		0,
		uintptr(unsafe.Pointer(&attrSize)),
	) == 0 {
		return 0, 0, cosmoHostLastFileErr(), true
	}
	defer runtimeCosmoStdcallNoG(_DeleteProcThreadAttributeList, attrListp)
	if len(inheritHandles) != 0 {
		if runtimeCosmoStdcallNoG(
			_UpdateProcThreadAttribute,
			attrListp,
			0,
			winProcThreadAttributeHandleList,
			uintptr(unsafe.Pointer(&inheritHandles[0])),
			uintptr(len(inheritHandles))*unsafe.Sizeof(inheritHandles[0]),
			0,
			0,
		) == 0 {
			return 0, 0, cosmoHostLastFileErr(), true
		}
	}
	si := cosmoHostStartupInfoEx{
		StartupInfo: cosmoHostStartupInfo{
			Cb:        uint32(unsafe.Sizeof(cosmoHostStartupInfoEx{})),
			Flags:     winStartfUseStdHandles,
			StdInput:  childHandles[0],
			StdOutput: childHandles[1],
			StdErr:    childHandles[2],
		},
		ProcThreadAttributeList: attrListp,
	}
	var pi cosmoHostProcessInformation
	ret := runtimeCosmoStdcall10NoG(
		_CreateProcessW,
		uintptr(unsafe.Pointer(&app[0])),
		uintptr(unsafe.Pointer(&cmdline[0])),
		0,
		0,
		1,
		winCreateUnicodeEnvironment|winExtendedStartupinfoPresent,
		uintptr(unsafe.Pointer(&env[0])),
		dirp,
		uintptr(unsafe.Pointer(&si)),
		uintptr(unsafe.Pointer(&pi)),
	)
	if ret == 0 {
		return 0, 0, cosmoHostLastFileErr(), true
	}
	if pi.Thread != 0 {
		runtimeCosmoStdcallNoG(_CloseHandle, pi.Thread)
	}
	cosmoHostRegisterProcess(int(pi.ProcessID), pi.Process, attr)
	return int(pi.ProcessID), pi.Process, 0, true
}

func cosmoHostPipe2(p []int, flags int) (Errno, bool) {
	if !cosmoHostWindows() {
		return 0, false
	}
	if len(p) != 2 {
		return EINVAL, true
	}
	if flags&^O_CLOEXEC != 0 {
		return EINVAL, true
	}
	if !cosmoHostLoadKernel32Proc(&_CreatePipe, &createPipeName[0]) {
		return ENOSYS, true
	}
	var r, w uintptr
	if runtimeCosmoStdcallNoG(_CreatePipe, uintptr(unsafe.Pointer(&r)), uintptr(unsafe.Pointer(&w)), 0, 0) == 0 {
		return cosmoHostLastFileErr(), true
	}
	p[0], p[1] = int(r), int(w)
	cosmoHostRegisterFile(p[0], cosmoHostFileState{path: "|0", mode: 0600})
	cosmoHostRegisterFile(p[1], cosmoHostFileState{path: "|1", mode: 0600})
	_ = flags
	return 0, true
}

func CosmoHostCloseProcessHandle(handle uintptr) error {
	if !cosmoHostWindows() {
		return nil
	}
	if !cosmoHostLoadKernel32Proc(&_CloseHandle, &closeHandleName[0]) {
		return errnoErr(ENOSYS)
	}
	if runtimeCosmoStdcallNoG(_CloseHandle, handle) == 0 {
		return errnoErr(cosmoHostLastFileErr())
	}
	return nil
}

func CosmoHostWaitProcess(handle uintptr) (uint32, error) {
	if !cosmoHostWindows() {
		return 0, ENOSYS
	}
	if !cosmoHostLoadKernel32Proc(&_WaitForSingleObject, &waitForSingleObjectName[0]) ||
		!cosmoHostLoadKernel32Proc(&_GetExitCodeProcess, &getExitCodeProcessName[0]) {
		return 0, ENOSYS
	}
	ret, _ := runtimeCosmoStdcallBlockingErr(_WaitForSingleObject, handle, winInfinite)
	if ret == winWaitFailed {
		return 0, errnoErr(cosmoHostLastFileErr())
	}
	if ret != winWaitObject0 {
		return 0, EIO
	}
	var code uint32
	if runtimeCosmoStdcallNoG(_GetExitCodeProcess, handle, uintptr(unsafe.Pointer(&code))) == 0 {
		return 0, errnoErr(cosmoHostLastFileErr())
	}
	return code, nil
}

func CosmoHostTerminateProcess(handle uintptr, code uint32) error {
	if !cosmoHostWindows() {
		return ENOSYS
	}
	if !cosmoHostLoadKernel32Proc(&_TerminateProcess, &terminateProcessName[0]) ||
		!cosmoHostLoadKernel32Proc(&_DuplicateHandle, &duplicateHandleName[0]) ||
		!cosmoHostLoadKernel32Proc(&_CloseHandle, &closeHandleName[0]) ||
		!cosmoHostLoadKernel32Proc(&_GetExitCodeProcess, &getExitCodeProcessName[0]) ||
		!cosmoHostLoadKernel32Proc(&_Sleep, &sleepName[0]) {
		return ENOSYS
	}
	currentProcess := ^uintptr(0)
	var last Errno
	for i := 0; i < 50; i++ {
		var terminationHandle uintptr
		if runtimeCosmoStdcallNoG(
			_DuplicateHandle,
			currentProcess,
			handle,
			currentProcess,
			uintptr(unsafe.Pointer(&terminationHandle)),
			winProcessTerminate,
			0,
			0,
		) == 0 {
			last = cosmoHostLastFileErr()
		} else {
			if runtimeCosmoStdcallNoG(_TerminateProcess, terminationHandle, uintptr(code)) != 0 {
				runtimeCosmoStdcallNoG(_CloseHandle, terminationHandle)
				return nil
			}
			last = cosmoHostLastFileErr()
			runtimeCosmoStdcallNoG(_CloseHandle, terminationHandle)
		}
		if last != EACCES {
			break
		}
		var exitCode uint32
		if runtimeCosmoStdcallNoG(_GetExitCodeProcess, handle, uintptr(unsafe.Pointer(&exitCode))) != 0 && exitCode != winStillActive {
			return nil
		}
		runtimeCosmoStdcallNoG(_Sleep, 10)
	}
	if last != 0 {
		return errnoErr(last)
	}
	return nil
}

func cosmoHostLastFileErr() Errno {
	if !cosmoHostLoadKernel32Proc(&_GetLastError, &getLastErrorName[0]) {
		return EIO
	}
	return cosmoHostErrnoFromWin32(runtimeCosmoStdcallNoG(_GetLastError))
}

// cosmoHostErrnoFromWin32 maps a raw Win32 error code to an Errno.
func cosmoHostErrnoFromWin32(werr uintptr) Errno {
	switch werr {
	case 0:
		return 0
	case winErrorFileNotFound, winErrorPathNotFound:
		return ENOENT
	case winErrorAccessDenied:
		return EACCES
	case winErrorLockViolation:
		return EAGAIN
	case winErrorBrokenPipe, winErrorHandleEOF, winErrorNoData:
		return EPIPE
	default:
		return EIO
	}
}

func cosmoHostFillStat(stat *Stat_t, attrs uintptr, size int64, mode uint32) {
	perm := mode & 0777
	if perm == 0 {
		perm = 0644
	}
	*stat = Stat_t{
		Nlink:   1,
		Size:    size,
		Blksize: 4096,
		Blocks:  (size + 511) / 512,
		Mode:    S_IFREG | perm,
	}
	if attrs&winFileAttributeDirectory != 0 {
		stat.Mode = S_IFDIR | 0755
		stat.Size = 0
		stat.Blocks = 0
	}
}

func cosmoHostFillStatTimes(stat *Stat_t, info cosmoHostByHandleFileInformation) {
	toTimespec := func(low, high uint32) Timespec {
		ticks := uint64(low) | uint64(high)<<32
		const windowsToUnixTicks = uint64(116444736000000000)
		if ticks < windowsToUnixTicks {
			return Timespec{}
		}
		ticks -= windowsToUnixTicks
		return Timespec{Sec: int64(ticks / 10_000_000), Nsec: int64(ticks%10_000_000) * 100}
	}
	stat.Atim = toTimespec(info.LastAccessTimeLow, info.LastAccessTimeHigh)
	stat.Mtim = toTimespec(info.LastWriteTimeLow, info.LastWriteTimeHigh)
	stat.Ctim = toTimespec(info.CreationTimeLow, info.CreationTimeHigh)
}

func cosmoHostFillStatfs(stat *Statfs_t) {
	*stat = Statfs_t{
		Type:    0x534f4d47,
		Bsize:   4096,
		Blocks:  1 << 30,
		Bfree:   1 << 29,
		Bavail:  1 << 29,
		Files:   1 << 30,
		Ffree:   1 << 29,
		Namelen: 255,
		Frsize:  4096,
	}
}
