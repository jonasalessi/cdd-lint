package clierror_test

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/clierror"
)

func TestTextHasTheHintAndTheReference(t *testing.T) {
	err := clierror.NewConfigNotFound("cdd.config.yaml", fs.ErrNotExist)

	assert.Equal(t, "[E1001] Configuration file not found: cdd.config.yaml", err.Error())
	assert.Equal(t, "[E1001] Configuration file not found: cdd.config.yaml\n"+
		"\n"+
		"  Hint: Run `cdd init` to create one, or pass `--config <path>`.\n"+
		"  Reference: https://github.com/jonasalessi/cdd-lint/blob/main/docs/errors.md#e1001", clierror.Text(err))
}

func TestTextMarksTheFurtherLinesOfAMessage(t *testing.T) {
	message := "p: 2 problems\n  line 1: a\n  line 2: b"
	marked := "p: 2 problems\n  |   line 1: a\n  |   line 2: b"

	assert.Equal(t, marked, clierror.Text(errors.New(message+"\n")))
	assert.Contains(t, clierror.Text(clierror.NewConfigInvalid(message, nil)), marked+"\n\n  Hint: ")
}

func TestTextIndentsWithSpacesInsteadOfTabs(t *testing.T) {
	assert.Equal(t, "a\tb:\n  |   c\td", clierror.Text(errors.New("a\tb:\n\tc\td")))
}

func TestErrorUnwraps(t *testing.T) {
	wrapped := fmt.Errorf("check: %w", clierror.NewConfigNotFound("cdd.config.yaml", fs.ErrNotExist))

	require.ErrorIs(t, wrapped, fs.ErrNotExist)
	found, ok := errors.AsType[*clierror.Error](wrapped)
	require.True(t, ok)
	assert.Equal(t, clierror.ConfigNotFound, found.Def)
	assert.NoError(t, clierror.NewNoLanguage().Unwrap())
}

func TestPermissionDeniedDoesNotRepeatTheTitle(t *testing.T) {
	cause := &fs.PathError{Op: "open", Path: "src/a.ts", Err: fs.ErrPermission}
	assert.Equal(t, "[E2001] Permission denied: open src/a.ts", clierror.NewPermissionDenied(cause).Error())

	other := errors.New("rename a b: operation not permitted")
	assert.Equal(t, other.Error(), clierror.NewPermissionDenied(other).Message)
}

func TestEveryConstructorIsActionable(t *testing.T) {
	cause := errors.New("cause")
	occurrences := []*clierror.Error{
		clierror.NewConfigNotFound("p", cause),
		clierror.NewConfigInvalid("p: bad", cause),
		clierror.NewConfigOutdated("p: old", "advice", cause),
		clierror.NewInvalidUsage(cause, "hint"),
		clierror.NewConfigExists("p", cause),
		clierror.NewNoLanguage(),
		clierror.NewPermissionDenied(cause),
		clierror.NewAnalysisTimeout(cause),
		clierror.NewNotRepository(cause),
	}
	used := map[clierror.Def]bool{}
	for _, err := range occurrences {
		used[err.Def] = true
		assert.NotEmpty(t, err.Message, err.Def.Code)
		assert.NotEmpty(t, err.Hint, err.Def.Code)
	}
	for _, def := range clierror.Catalog() {
		assert.True(t, used[def], "%s has no constructor", def.Code)
	}
}

// TestReferenceMatchesTheCatalog keeps the links alive: every code has its
// heading, in order, followed by its title, and no heading is left over.
func TestReferenceMatchesTheCatalog(t *testing.T) {
	page, err := os.ReadFile(filepath.Join("..", "..", "docs", "errors.md"))
	require.NoError(t, err)

	var documented []clierror.Def
	for _, m := range regexp.MustCompile(`(?m)^### (E\d+)\r?\n\r?\n\*\*(.+)\*\*`).FindAllSubmatch(page, -1) {
		documented = append(documented, clierror.Def{Code: string(m[1]), Title: string(m[2])})
	}
	assert.Equal(t, clierror.Catalog(), documented)
	assert.Len(t, regexp.MustCompile(`(?m)^### `).FindAll(page, -1), len(documented), "a heading is not a code")
}
