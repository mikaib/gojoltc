//go:build cgo && !jolt_double && !joltc_asan

// Single-precision native library (prebuilt per platform, see .github/workflows/native.yml).
package joltc

/*
#cgo linux,amd64 LDFLAGS: -L${SRCDIR}/../native/single/lib/linux_amd64 -ljoltc -lJolt -lstdc++ -lm -lpthread
#cgo linux,arm64 LDFLAGS: -L${SRCDIR}/../native/single/lib/linux_arm64 -ljoltc -lJolt -lstdc++ -lm -lpthread
#cgo darwin,amd64 LDFLAGS: -L${SRCDIR}/../native/single/lib/darwin_amd64 -ljoltc -lJolt -lc++ -lm
#cgo darwin,arm64 LDFLAGS: -L${SRCDIR}/../native/single/lib/darwin_arm64 -ljoltc -lJolt -lc++ -lm
#cgo windows,amd64 LDFLAGS: -L${SRCDIR}/../native/single/lib/windows_amd64 -ljoltc -lJolt -static -lstdc++ -lm -lpthread
*/
import "C"
