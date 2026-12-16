//go:build unix

package jvm

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/jonasalessi/cdd-lint/internal/testenv"
)

func TestDeclaredPackageOfANamedPipe(t *testing.T) {
	path := filepath.Join(t.TempDir(), "A.java")
	testenv.Fifo(t, path)

	assert.Empty(t, declaredPackage(path))
}
