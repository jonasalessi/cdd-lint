package typescript

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

func TestTryCatchFinallyIsThree(t *testing.T) {
	u := measureFile(t, `export function f() {
  try { return 1; } catch (e) { throw e; } finally { void 0; }
}
`)
	assert.Equal(t, 3, count(u, config.ItemExceptionHandling), "throw does not count")
}

func TestPromiseCatchIsAFunctionArgumentOnly(t *testing.T) {
	u := measureFile(t, "export function p() { return Promise.resolve(1).catch(() => 0); }\n")
	assert.Equal(t, 0, count(u, config.ItemExceptionHandling))
	assert.Equal(t, 1, count(u, config.ItemFunctionArgument))
}
