package typescript

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// projectRoot is the root of the configurations built in memory.
var projectRoot = filepath.FromSlash("/project")

// pathsConfig is a configuration whose root file sets paths, and whose
// referenced files set the paths that follow, all in the project root.
func pathsConfig(own map[string][]string, referenced ...map[string][]string) tsconfig {
	refs := make([]pathSettings, len(referenced))
	for i, paths := range referenced {
		refs[i] = pathSettings{paths: paths, pathsDir: projectRoot}
	}
	return newTSConfig(projectRoot, pathSettings{paths: own, pathsDir: projectRoot}, refs)
}

// lookup is where cfg maps spec, nil when no paths entry matches.
func lookup(cfg tsconfig, spec string) []string {
	got, ok := cfg.aliasCandidates(spec)
	if !ok {
		return nil
	}
	return got
}

func TestAliasMapsTheStarIntoEveryTarget(t *testing.T) {
	cfg := pathsConfig(map[string][]string{"@app/*": {"src/*", "lib/*/index"}})
	assert.Equal(t, []string{"src/x/y", "lib/x/y/index"}, lookup(cfg, "@app/x/y"))
	assert.Equal(t, []string{"src", "lib/index"}, lookup(cfg, "@app/"), "the star may stand for nothing")
	assert.Nil(t, lookup(cfg, "@app"))
	assert.Nil(t, lookup(cfg, "lodash"))
}

func TestAliasWithTheLongestPrefixWins(t *testing.T) {
	cfg := pathsConfig(map[string][]string{
		"*": {"types/*"}, "@app/*": {"app/*"}, "@app/models/*": {"models/*"}, "@a*": {"a/*"},
	})
	assert.Equal(t, []string{"models/order"}, lookup(cfg, "@app/models/order"))
	assert.Equal(t, []string{"app/order"}, lookup(cfg, "@app/order"))
	assert.Equal(t, []string{"a/pi"}, lookup(cfg, "@api"))
	assert.Equal(t, []string{"types/lodash"}, lookup(cfg, "lodash"), "a lone star matches any specifier")
}

func TestExactAliasWinsOverAStar(t *testing.T) {
	cfg := pathsConfig(map[string][]string{"config": {"exact"}, "config*": {"star/*"}, "con*": {"con/*"}})
	assert.Equal(t, []string{"exact"}, lookup(cfg, "config"))
	assert.Equal(t, []string{"star/s"}, lookup(cfg, "configs"))
	assert.Equal(t, []string{"con/d"}, lookup(cfg, "cond"))
}

func TestAliasOfOnePrefixWithTheFirstSuffixInOrderWins(t *testing.T) {
	cfg := pathsConfig(map[string][]string{"@app/*": {"any/*"}, "@app/*.js": {"js/*"}, "@app/*s": {"s/*"}})
	assert.Equal(t, []string{"any/x.js"}, lookup(cfg, "@app/x.js"), `"@app/*" sorts before "@app/*.js"`)
	only := pathsConfig(map[string][]string{"@app/*.js": {"js/*"}, "@app/*s": {"s/*"}})
	assert.Equal(t, []string{"js/a"}, lookup(only, "@app/a.js"), `"*.js" sorts before "*s"`)
	assert.Equal(t, []string{"s/a"}, lookup(only, "@app/as"))
}

func TestAliasSuffixMustFollowThePrefix(t *testing.T) {
	cfg := pathsConfig(map[string][]string{"@a/*/index": {"a/*"}})
	assert.Equal(t, []string{"a/x"}, lookup(cfg, "@a/x/index"))
	assert.Nil(t, lookup(cfg, "@a/index"), "prefix and suffix may not overlap")
}

func TestAliasWithTwoStarsKeepsTheSecondLiteral(t *testing.T) {
	cfg := pathsConfig(map[string][]string{"a*b*c": {"t/*"}})
	assert.Equal(t, []string{"t/x"}, lookup(cfg, "axb*c"))
	assert.Nil(t, lookup(cfg, "axbyc"))
}

func TestAliasOfTheRootFileWinsOverAReferencedOneOfTheSamePattern(t *testing.T) {
	cfg := pathsConfig(map[string][]string{"@app/*": {"root/*"}},
		map[string][]string{"@app/*": {"first/*"}, "@lib/*": {"first-lib/*"}},
		map[string][]string{"@lib/*": {"second-lib/*"}})
	assert.Equal(t, []string{"root/x"}, lookup(cfg, "@app/x"))
	assert.Equal(t, []string{"first-lib/x"}, lookup(cfg, "@lib/x"))
	assert.Equal(t, []string{"@app/", "@lib/"}, cfg.aliasPrefixes())
}

func TestAliasPrefixesStripOnlyATrailingStar(t *testing.T) {
	cfg := pathsConfig(map[string][]string{"@app/*": nil, "config": nil, "a*b": nil, "*": nil})
	assert.Equal(t, []string{"@app/", "a*b", "config"}, cfg.aliasPrefixes())
}

func TestInternalPrefixMatchesWholeSegments(t *testing.T) {
	prefixes := []string{"/", "@app/", "@lib"}
	got, ok := newInternalPrefixes(prefixes).candidates("@app/models/order")
	assert.True(t, ok)
	assert.Equal(t, []string{"models/order", "src/models/order"}, got)
	got, _ = newInternalPrefixes(prefixes).candidates("@lib")
	assert.Equal(t, []string{".", "src"}, got)
	_, ok = newInternalPrefixes(prefixes).candidates("@appx/y")
	assert.False(t, ok)
	_, ok = newInternalPrefixes(prefixes).candidates("lodash")
	assert.False(t, ok, `"/" is no prefix`)
	_, ok = newInternalPrefixes(prefixes).candidates("@a")
	assert.False(t, ok, "every prefix is longer than the specifier")
}

func TestShortestInternalPrefixWins(t *testing.T) {
	got, _ := newInternalPrefixes([]string{"@app/", "@app/models/"}).candidates("@app/models/order")
	assert.Equal(t, []string{"models/order", "src/models/order"}, got)
}

func TestManyAliasesMatchManySpecifiersQuickly(t *testing.T) {
	paths := make(map[string][]string, 200_000)
	for i := range 200_000 {
		paths[fmt.Sprintf("@p%d/*", i)] = []string{fmt.Sprintf("p%d/*", i)}
	}
	cfg := pathsConfig(paths)
	done := make(chan int, 1)
	go func() {
		matched := 0
		for i := range 20_000 {
			if _, ok := cfg.aliasCandidates(fmt.Sprintf("@p%d/x", i*i)); ok {
				matched++
			}
		}
		done <- matched
	}()
	select {
	case matched := <-done:
		assert.Equal(t, 448, matched, "the squares below 200,000")
	case <-time.After(5 * time.Second):
		t.Fatal("matching 20,000 specifiers against 200,000 paths entries did not end")
	}
}

func TestAliasesCollectedKeepOnlyTheFirstEntryOfEachPattern(t *testing.T) {
	base := map[string][]string{"@shared/*": {"shared/*"}, "@lib/*": {"lib/*"}}
	refs := make([]pathSettings, 1000)
	for i := range refs {
		refs[i] = pathSettings{paths: base, pathsDir: projectRoot}
	}
	got := collectAliases(projectRoot, pathSettings{paths: base, pathsDir: projectRoot}, refs)
	assert.Len(t, got, 2)
}
