package cmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// goBuildTagTwins is a Go type T declared once per platform behind build
// tags, with one more method in an untagged file.
var goBuildTagTwins = map[string]string{
	"pkg/t_linux.go": "//go:build linux\n\npackage pkg\n\ntype T struct{ n int }\n\n" +
		"func (t T) L() int {\n\tif t.n > 0 {\n\t\treturn 1\n\t}\n\treturn 0\n}\n",
	"pkg/t_darwin.go": "//go:build darwin\n\npackage pkg\n\ntype T struct{ n int }\n\n" +
		"func (t T) D() int {\n\tif t.n > 1 {\n\t\treturn 1\n\t}\n\treturn 0\n}\n",
	"pkg/t.go": "package pkg\n\nfunc (t T) M() int {\n\tfor i := 0; i < t.n; i++ {\n\t}\n\treturn 0\n}\n",
}

func TestAcceptanceBuildTagTwinsAreOneUnit(t *testing.T) {
	dir := acceptanceProject(t, acceptanceConfig{lang: acceptanceGo}, goBuildTagTwins)

	for _, args := range [][]string{nil, {"pkg/t_linux.go"}} {
		run := checkJSON(t, dir, args...)
		require.Len(t, run.report.units(), 1, "args %v", args)
		unit := run.unit(t, "T")
		assert.Equal(t, []string{"pkg/t_darwin.go", "pkg/t_linux.go", "pkg/t.go"}, unit.Files,
			"the first declaration file owns T (args %v)", args)
		assert.Equal(t, 2, unit.count("conditional_branch"), "one per twin (args %v)", args)
		assert.Equal(t, 1, unit.count("loop"), "the untagged method joins both twins (args %v)", args)
	}
}
