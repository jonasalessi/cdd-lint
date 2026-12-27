package cmd

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/clierror"
)

// run executes the root command with args and returns stdout, stderr and the
// exit code.
func run(t *testing.T, args ...string) (string, string, int) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	root := newRootCmd()
	root.SetOut(&stdout)
	root.SetErr(&stdout)
	code := execute(root, args, &stderr)
	return stdout.String(), stderr.String(), code
}

func TestHelpListsSubcommands(t *testing.T) {
	out, _, code := run(t, "--help")
	assert.Equal(t, 0, code)
	assert.Contains(t, out, "check ")
	assert.Contains(t, out, "init ")
	assert.Contains(t, out, "version ")
	assert.Contains(t, out, `Run "cdd init"`)
	assert.Contains(t, out, `--config string`)
	assert.Contains(t, out, `(default "cdd.config.yaml")`)
}

func TestVersion(t *testing.T) {
	stubBuildInfo(t, nil)

	out, _, code := run(t, "version")
	assert.Equal(t, 0, code)
	assert.Equal(t, "cdd dev\n", out)

	out, _, code = run(t, "--version")
	assert.Equal(t, 0, code)
	assert.Equal(t, "cdd dev\n", out)
}

func TestUnknownCommand(t *testing.T) {
	_, stderr, code := run(t, "nope")
	assert.Equal(t, 1, code)
	assert.Contains(t, stderr, `cdd: unknown command "nope"`)
}

func TestMistypedCommandSuggestsTheClosestOne(t *testing.T) {
	_, stderr, code := run(t, "chekc")
	assert.Equal(t, 1, code)
	assert.Equal(t, "cdd: unknown command \"chekc\" for \"cdd\"\n"+
		"  | \n"+
		"  | Did you mean this?\n"+
		"  |   check\n", stderr)
}

func TestInitHelpFlagSet(t *testing.T) {
	out, _, code := run(t, "init", "--help")
	require.Equal(t, 0, code)
	for _, flag := range []string{
		"--force", "--languages strings", "--project-type string", "--legacy-mode string",
		"--limit int", "--items strings", "--points strings", "--packages strings",
		"--no-default-excludes", "--timeout duration", "--scan-timeout duration",
		"--yes", "--output string",
	} {
		assert.Contains(t, out, flag)
	}
	assert.Contains(t, out, "(default 5m0s)")
	assert.Contains(t, out, "(default 4s)")
}

func TestCheckHelpFlagSet(t *testing.T) {
	out, _, code := run(t, "check", "--help")
	require.Equal(t, 0, code)
	assert.Contains(t, out, "--all")
	assert.Contains(t, out, "--explain")
	assert.Contains(t, out, "list every counted construct with its position and ICPs")
}

func TestCheckHelpExitCodes(t *testing.T) {
	out, _, code := run(t, "check", "--help")
	require.Equal(t, 0, code)
	_, section, ok := strings.Cut(out, "Exit codes:")
	require.True(t, ok, "expected Exit codes section in check --help")
	flat := strings.Join(strings.Fields(section), " ")
	assert.Contains(t, flat, "0 no unit is above its limit")
	assert.Contains(t, flat, "1 a unit is above its limit and the enforcement blocks on it")
	assert.Contains(t, flat, "configuration could not be read or is invalid")
	assert.Contains(t, flat, "a measured file could not be read")
	assert.Contains(t, flat, "or the command was used wrongly")
	assert.Contains(t, flat, "2 the timeout elapsed")
}

func TestConfigFlag(t *testing.T) {
	_, _, code := run(t, "--config", "other.yaml", "version")
	assert.Equal(t, 0, code)
	assert.Equal(t, "other.yaml", configPath)
}

func TestExitCodeErrorPassesItsCodeThroughSilently(t *testing.T) {
	assert.Equal(t, "exit code 130", exitCodeError{code: 130}.Error())

	c := &cobra.Command{
		RunE:          func(*cobra.Command, []string) error { return exitCodeError{code: 130} },
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	c.SetOut(io.Discard)
	c.SetErr(io.Discard)
	var stderr bytes.Buffer
	assert.Equal(t, 130, execute(c, []string{}, &stderr))
	assert.Empty(t, stderr.String(), "the ctrl-c convention prints nothing")
}

func TestExecuteReadsOsArgs(t *testing.T) {
	args := os.Args
	t.Cleanup(func() { os.Args = args })
	os.Args = []string{"cdd", "version"}
	assert.Equal(t, 0, Execute())
}

func TestExecuteEscapesControlCharactersInMultilineErrors(t *testing.T) {
	c := &cobra.Command{
		RunE: func(*cobra.Command, []string) error {
			return errors.New("line 1 \x1b[31mRED\x1b[0m\nline 2\rbad")
		},
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	c.SetOut(io.Discard)
	c.SetErr(io.Discard)

	var stderr bytes.Buffer
	assert.Equal(t, 1, execute(c, []string{}, &stderr))
	assert.Equal(t, "cdd: line 1 \\x1b[31mRED\\x1b[0m\n  | line 2\\rbad\n", stderr.String())
}

func TestExecutePrintsTheHintOfACatalogedError(t *testing.T) {
	cause := clierror.NewConfigNotFound("bad\x1b[31m.yaml", os.ErrNotExist)
	c := &cobra.Command{
		RunE:          func(*cobra.Command, []string) error { return fmt.Errorf("wrapped: %w", cause) },
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	var stderr bytes.Buffer
	assert.Equal(t, 1, execute(c, []string{}, &stderr))
	assert.Equal(t, "cdd: [E1001] Configuration file not found: bad\\x1b[31m.yaml\n"+
		"\n"+
		"  Hint: Run `cdd init` to create one, or pass `--config <path>`.\n"+
		"  Reference: https://github.com/jonasalessi/cdd-lint/blob/main/docs/errors.md#e1001\n", stderr.String())
}

func TestCheckUnknownYAMLKeyEscapesControlCharacters(t *testing.T) {
	dir := t.TempDir()
	writeFixtureFile(t, dir, "cdd.config.yaml", "version: 2\n\"\\e[31mRED\\e[0m\": 1\n")

	_, stderr, code := runCdd(t, dir, "check")

	assert.Equal(t, 1, code)
	assert.NotContains(t, stderr, "\x1b")
	assert.Contains(t, stderr, `\x1b[31mRED\x1b[0m`)
	assert.Contains(t, stderr, "\n  |   line 2:")
}
