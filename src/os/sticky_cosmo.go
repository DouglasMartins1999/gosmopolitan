// Copyright 2014 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build cosmo

package os

// On cosmo, the host may or may not handle sticky bit in mkdir(2).
// Conservative: always set sticky bit post-creation.
const supportsCreateWithStickyBit = false
