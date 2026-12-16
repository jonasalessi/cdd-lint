package typescript

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// twoExtendsOfSize returns the configuration of a project whose
// tsconfig.json extends one.json, then two.json, each size bytes long and
// mapping an alias of its own.
func twoExtendsOfSize(t *testing.T, size int) tsconfig {
	t.Helper()
	dir := t.TempDir()
	writePadded(t, dir, "one.json", `{"compilerOptions": {"paths": {"@one/*": ["one/*"]}}}`, size)
	writePadded(t, dir, "two.json", `{"compilerOptions": {"paths": {"@two/*": ["two/*"]}}}`, size)
	write(t, dir, tsconfigName, `{"extends": ["./one.json", "./two.json"]}`)
	cfg, err := readTSConfig(dir)
	require.NoError(t, err)
	return cfg
}

func TestTSConfigReadsFilesThatFitTheByteBudgetTogether(t *testing.T) {
	cfg := twoExtendsOfSize(t, maxChainBytes/2-4096)
	assert.Equal(t, []string{"@two/"}, cfg.aliasPrefixes())
}

func TestTSConfigFilePastTheByteBudgetAddsNothing(t *testing.T) {
	cfg := twoExtendsOfSize(t, maxChainBytes/2)
	assert.Equal(t, []string{"@one/"}, cfg.aliasPrefixes(), "two.json does not fit what one.json left")
}

// spentChain returns a project whose extends chain reads maxDocuments
// files. c200.json maps @mid/*, which the chain hands to tsconfig.json, and
// the last file maps @far/*.
func spentChain() map[string]string {
	files := extendsChain(maxDocuments)
	files["c200.json"] = `{"extends": "./c201.json", "compilerOptions": {"paths": {"@mid/*": ["mid/*"]}}}`
	return files
}

func TestTSConfigHandlesNoExtendsOnceTheDocumentCapIsSpent(t *testing.T) {
	files := spentChain()
	gone := make([]string, 50_000)
	for i := range gone {
		gone[i] = fmt.Sprintf(`"./gone-%d.json"`, i)
	}
	files[tsconfigName] = `{"extends": ["./c1.json", ` + strings.Join(gone, ", ") + `, "./c255.json"]}`
	assert.Equal(t, []string{"@mid/"}, configOf(t, files).aliasPrefixes(),
		"c255.json, read before, adds nothing once the cap is spent")
}

func TestTSConfigHandlesNoReferencesOnceTheDocumentCapIsSpent(t *testing.T) {
	files := spentChain()
	files[tsconfigName] = `{"extends": "./c1.json", "references": [{"path": "./c255.json"}]}`
	assert.Equal(t, []string{"@mid/"}, configOf(t, files).aliasPrefixes())
}

// pathsOf returns a paths object of n entries @p<i>/*.
func pathsOf(n int) string {
	entries := make([]string, n)
	for i := range entries {
		entries[i] = fmt.Sprintf(`"@p%d/*": ["p%d/*"]`, i, i)
	}
	return "{" + strings.Join(entries, ", ") + "}"
}

// ownAliasOver returns the configuration of a project whose tsconfig.json
// maps @own/* and extends a file of inherited paths entries.
func ownAliasOver(t *testing.T, inherited int) tsconfig {
	t.Helper()
	return configOf(t, map[string]string{
		"base.json":  `{"compilerOptions": {"paths": ` + pathsOf(inherited) + `}}`,
		tsconfigName: `{"extends": "./base.json", "compilerOptions": {"paths": {"@own/*": ["own/*"]}}}`,
	})
}

func TestTSConfigKeepsPathsWithinTheEntryCap(t *testing.T) {
	assert.Equal(t, []string{"@own/"}, ownAliasOver(t, maxPathsEntries-1).aliasPrefixes())
}

func TestTSConfigPathsPastTheEntryCapAddNothing(t *testing.T) {
	prefixes := ownAliasOver(t, maxPathsEntries).aliasPrefixes()
	assert.Len(t, prefixes, maxPathsEntries, "the inherited paths stay")
	assert.NotContains(t, prefixes, "@own/")
}
