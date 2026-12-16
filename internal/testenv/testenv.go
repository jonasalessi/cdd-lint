// Package testenv tells tests what the operating system they run on supports,
// so a test checks behavior that the platform has and skips what it lacks,
// and makes the fixtures that only some systems have.
package testenv

import (
	"runtime"
	"testing"
)

// HasUnixPermissions reports whether files keep Unix permission bits.
// Windows keeps only a read-only flag, so every file reads back as 0666 or
// 0444 and a read-only directory still accepts new files.
const HasUnixPermissions = runtime.GOOS != "windows"

// SkipOnWindows skips t on Windows and states why.
func SkipOnWindows(t testing.TB, reason string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("not on Windows: " + reason)
	}
}
