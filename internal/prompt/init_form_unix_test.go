//go:build unix

package prompt

import (
	"io"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/config"
	"github.com/jonasalessi/cdd-lint/internal/detect"
	"github.com/jonasalessi/cdd-lint/internal/initcmd"
)

func TestHasDarkBackgroundOnNonTTYUnixPipe(t *testing.T) {
	r, w, err := os.Pipe()
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = r.Close()
		_ = w.Close()
	})

	assert.True(t, hasDarkBackground(r, w))
}

func TestRunAndConfirmOverwriteUseProcessStdio(t *testing.T) {
	t.Setenv("TERM", "xterm-256color")

	withProcessStdio := func(t *testing.T, input string) {
		t.Helper()
		inR, inW, err := os.Pipe()
		require.NoError(t, err)
		outR, outW, err := os.Pipe()
		require.NoError(t, err)
		errR, errW, err := os.Pipe()
		require.NoError(t, err)

		outDone := make(chan struct{})
		go func() {
			_, _ = io.Copy(io.Discard, outR)
			close(outDone)
		}()
		errDone := make(chan struct{})
		go func() {
			_, _ = io.Copy(io.Discard, errR)
			close(errDone)
		}()

		origIn, origOut, origErr := os.Stdin, os.Stdout, os.Stderr
		os.Stdin, os.Stdout, os.Stderr = inR, outW, errW
		t.Cleanup(func() {
			os.Stdin, os.Stdout, os.Stderr = origIn, origOut, origErr
			_ = inR.Close()
			_ = inW.Close()
			_ = outW.Close()
			_ = errW.Close()
			<-outDone
			<-errDone
			_ = outR.Close()
			_ = errR.Close()
		})

		_, err = inW.WriteString(input)
		require.NoError(t, err)
		require.NoError(t, inW.Close())
	}

	t.Run("Run", func(t *testing.T) {
		withProcessStdio(t, strings.Repeat("\r", 20))
		defaults := initcmd.Answers{
			Languages:       []config.Language{langAlpha},
			Items:           []config.ItemID{config.ItemLoop},
			DefaultExcludes: true,
		}
		a, err := Run(defaults, detect.Detected{}, testSpecs())
		require.NoError(t, err)
		assert.Equal(t, []config.Language{langAlpha}, a.Languages)
	})

	t.Run("ConfirmOverwrite", func(t *testing.T) {
		withProcessStdio(t, "\r")
		ok, err := ConfirmOverwrite("cdd.config.yaml")
		require.NoError(t, err)
		assert.False(t, ok)
	})
}
