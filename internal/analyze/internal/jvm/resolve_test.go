package jvm

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// testPlatform is a JVM platform with com.acme as the project prefix.
var testPlatform = Platform{Prefixes: []string{"com.acme"}, IsStdlib: IsJDK, Defaults: JavaLangDefaults()}

// segment returns a segment of a type named name, or of code outside types
// when name is empty, holding refs.
func segment(name string, refs ...Ref) *Segment {
	s := &Segment{Type: name != "", Name: name, Kind: "class", Line: 1, Col: 1, Refs: refs}
	s.Local, s.Bound = Names{}, Names{}
	if name != "" {
		s.Local.Add(name)
	}
	return s
}

// typeRef is a reference to name written in a type position.
func typeRef(segments ...string) Ref {
	return Ref{Segments: segments, Form: FormType}
}

// resolveFile resolves f with no project table.
func resolveFile(t *testing.T, f *File, mode config.UnitMode) analyze.FileResult {
	t.Helper()
	res, err := Resolve(
		t.Context(),
		analyze.Facts{Path: "A.java", Private: f},
		analyze.ResolveContext{Mode: mode},
		testPlatform,
	)
	require.NoError(t, err)
	return res
}

// keysOf returns the keys of the occurrences of item in u.
func keysOf(u analyze.Unit, item config.ItemID) []string {
	var out []string
	for _, o := range u.Occurrences {
		if o.Item == item {
			out = append(out, o.Key)
		}
	}
	return out
}

func TestTypeModeMakesOneUnitPerTypeAndOneForCodeOutsideTypes(t *testing.T) {
	f := &File{Package: "com.acme", Segments: []*Segment{segment("A"), segment(""), segment("B"), segment("")}}
	res := resolveFile(t, f, config.UnitType)
	require.Len(t, res.Units, 3)
	assert.Equal(t, "A", res.Units[0].Name)
	assert.Equal(t, analyze.UnitKey{Scope: "com.acme", Name: "A"}, res.Units[0].Key)
	assert.Equal(t, "A.java (outside types)", res.Units[1].Name)
	assert.Equal(t, analyze.UnitKindOutsideTypes, res.Units[1].Kind)
}

func TestFileModeMakesOneUnit(t *testing.T) {
	f := &File{Segments: []*Segment{segment("A"), segment("")}}
	res := resolveFile(t, f, config.UnitFile)
	require.Len(t, res.Units, 1)
	assert.Equal(t, analyze.Unit{Name: "A.java", Kind: analyze.UnitKindFile, Line: 1, Col: 1}, res.Units[0])
}

func TestFileWithoutDeclarationsHasNoUnit(t *testing.T) {
	assert.Empty(t, resolveFile(t, &File{}, config.UnitFile).Units)
	assert.Empty(t, resolveFile(t, &File{}, config.UnitType).Units)
}

func TestFactsWithoutAFileHaveNoUnits(t *testing.T) {
	res, err := Resolve(
		t.Context(),
		analyze.Facts{Path: "A.java"},
		analyze.ResolveContext{Mode: config.UnitType},
		testPlatform,
	)
	require.NoError(t, err)
	assert.Empty(t, res.Units)
}

func TestResolveStopsOnceItsContextEnds(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	f := &File{Package: "com.acme", Segments: []*Segment{segment("A", typeRef("String"))}}

	res, err := Resolve(
		ctx,
		analyze.Facts{Path: "A.java", Private: f},
		analyze.ResolveContext{Mode: config.UnitType},
		testPlatform,
	)

	require.ErrorIs(t, err, context.Canceled)
	assert.Empty(t, res.Units, "a resolve cut short reports nothing")
}

func TestDefaultAndImportedTypesResolveOutsideTheProject(t *testing.T) {
	f := &File{
		Imports:  []Import{{Path: "java.time.Instant", Binding: "Instant"}, {Path: "org.lib.Node", Binding: "Node"}},
		Segments: []*Segment{segment("A", typeRef("String"), typeRef("Instant"), typeRef("Node"), typeRef("String"))},
	}
	u := resolveFile(t, f, config.UnitType).Units[0]
	assert.Equal(t, []string{"java.lang.String", "java.time.Instant"}, keysOf(u, config.ItemStdlibCoupling))
	assert.Equal(t, []string{"org.lib.Node"}, keysOf(u, config.ItemFrameworkCoupling))
}

func TestStaticImportBindsNoType(t *testing.T) {
	f := &File{
		Imports:  []Import{{Path: "org.lib.Rates.Rate", Binding: "Rate", Static: true}},
		Segments: []*Segment{segment("A", typeRef("Rate"))},
	}
	assert.Empty(t, resolveFile(t, f, config.UnitType).Units[0].Occurrences)
}

func TestBoundNameShadowsATypeOnlyInAnExpression(t *testing.T) {
	seg := segment("A", Ref{Segments: []string{"Node", "x"}, Form: FormExpression}, typeRef("Node"))
	seg.Bound.Add("Node")
	f := &File{Imports: []Import{{Path: "org.lib.Node", Binding: "Node"}}, Segments: []*Segment{seg}}
	occurrences := resolveFile(t, f, config.UnitType).Units[0].Occurrences
	require.Len(t, occurrences, 1, "only the type position names the type")
}

func TestUnitItselfAndItsLocalNamesAreNotCoupling(t *testing.T) {
	seg := segment("A", typeRef("A"), typeRef("T"), typeRef("com", "acme", "A"))
	seg.Local.Add("T")
	f := &File{Package: "com.acme", Segments: []*Segment{seg}}
	assert.Empty(t, resolveFile(t, f, config.UnitType).Units[0].Occurrences)
}

func TestInternalImportThatResolvesToNothingIsADoubt(t *testing.T) {
	f := &File{Imports: []Import{
		{Path: "com.acme.dto.OrderDto", Binding: "OrderDto"},
		{Path: "com.acme.util", OnDemand: true},
		{Path: "org.lib.Node", Binding: "Node"},
	}}
	doubts := resolveFile(t, f, config.UnitType).Doubts
	require.Len(t, doubts, 2)
	assert.Equal(t, config.ConstructUnresolvedImport, doubts[0].Construct)
	assert.NotEmpty(t, doubts[0].Question)
	assert.Empty(t, doubts[0].Counted, "it counts as nothing now")
	assert.Equal(t, config.ItemContextualCoupling, doubts[0].Instead, "and as coupling if it is a project type")
}

func TestCollectedDoubtsAreTheFilesDoubts(t *testing.T) {
	d := analyze.Doubt{Construct: config.ConstructNestedLoop, Line: 3, Col: 5}
	f := &File{Segments: []*Segment{segment("A")}, Doubts: []analyze.Doubt{d}}
	assert.Equal(t, []analyze.Doubt{d}, resolveFile(t, f, config.UnitType).Doubts)
}

func TestIsInternalMatchesWholeSegments(t *testing.T) {
	prefixes := []string{"com.acme", ""}
	assert.True(t, IsInternal("com.acme", prefixes))
	assert.True(t, IsInternal("com.acme.shared.Money", prefixes))
	assert.False(t, IsInternal("com.acmex.Money", prefixes))
	assert.False(t, IsInternal("org.lib", prefixes))
}
