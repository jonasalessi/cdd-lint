package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestItems(t *testing.T) {
	want := []ItemID{
		"conditional_branch", "switch_case", "conditional_expression", "loop", "nested_loop",
		"logical_operator", "optional_chaining", "exception_handling", "error_check",
		"contextual_coupling", "function_argument", "inheritance", "framework_coupling",
		"stdlib_coupling", "local_variable",
	}
	assert.Equal(t, want, Items())
	for _, id := range want {
		assert.True(t, IsItem(id), id)
	}
	assert.False(t, IsItem("code_branch"), "the old metric ids are gone")
}

func TestSides(t *testing.T) {
	assert.Equal(t, []Side{"production", "test", "both"}, Sides())
	assert.True(t, IsSide(SideTest))
	assert.False(t, IsSide("all"))
}

func TestUnitModes(t *testing.T) {
	assert.Equal(t, []UnitMode{"type", "file"}, UnitModes())
	assert.True(t, IsUnitMode(UnitFile))
	assert.False(t, IsUnitMode("function"))
}

func TestProjectTypes(t *testing.T) {
	assert.Equal(t, []string{"greenfield", "legacy"}, ProjectTypes())
	assert.True(t, IsProjectType("greenfield"))
	assert.True(t, IsProjectType("legacy"))
	assert.False(t, IsProjectType("brownfield"))
}

func TestLimits(t *testing.T) {
	assert.Equal(t, 7, DefaultLimit("greenfield"))
	assert.Equal(t, 25, DefaultLimit("legacy"))
	assert.Equal(t, 7, DefaultLimit("unknown"), "unknown types fall back to greenfield")

	lo, hi := LimitBand("greenfield")
	assert.Equal(t, [2]int{7, 14}, [2]int{lo, hi})
	lo, hi = LimitBand("legacy")
	assert.Equal(t, [2]int{20, 40}, [2]int{lo, hi})
}

func TestLegacyModes(t *testing.T) {
	want := []string{"strict_all", "strict_on_new_only", "boy_scout", "measure_only"}
	assert.Equal(t, want, LegacyModes())
	for _, m := range want {
		assert.True(t, IsLegacyMode(m), m)
	}
	assert.False(t, IsLegacyMode("lenient"))
}

func TestReporterFormats(t *testing.T) {
	want := []string{"console", "json", "xml", "markdown"}
	assert.Equal(t, want, ReporterFormats())
	for _, f := range want {
		assert.True(t, IsReporterFormat(f), f)
	}
	assert.False(t, IsReporterFormat("html"))
}

func TestTimeouts(t *testing.T) {
	assert.Equal(t, 5*time.Minute, DefaultTimeout())
	assert.Equal(t, 4*time.Second, DefaultScanTimeout())
}

func TestConstants(t *testing.T) {
	assert.Equal(t, 2, SchemaVersion)
	assert.Equal(t, "cdd.config.yaml", NestedConfigName)
	assert.Equal(t, ".*", PatternAll)
	assert.Equal(t, "regex:", RegexPrefix)
	assert.Equal(t, "glob:", GlobPrefix)
}
