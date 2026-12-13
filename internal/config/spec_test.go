package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSpecSupports(t *testing.T) {
	assert.True(t, gammaSpec().Supports(ItemErrorCheck))
	assert.False(t, gammaSpec().Supports(ItemExceptionHandling))
	assert.False(t, deltaSpec().Supports(ItemErrorCheck))
	assert.False(t, alphaSpec().Supports("nesting"), "an unknown item is never supported")
}

func TestSpecDescription(t *testing.T) {
	assert.Equal(t, "gamma error_check", gammaSpec().Description(ItemErrorCheck))
	assert.Empty(t, LanguageSpec{}.Description(ItemLoop))
}

func TestSpecCoveredIsTheUnionOfTheConfiguredItems(t *testing.T) {
	covered := gammaSpec().Covered([]ItemID{ItemConditionalBranch, ItemErrorCheck, ItemLoop})
	assert.Equal(t, map[ConstructID]bool{ConstructIf: true, ConstructElse: true, ConstructErrorCheck: true}, covered)
	assert.Empty(t, gammaSpec().Covered(nil))
}

func TestFindSpec(t *testing.T) {
	spec, ok := FindSpec(testSpecs(), langBeta)
	assert.True(t, ok)
	assert.Equal(t, "Beta", spec.DisplayName)

	_, ok = FindSpec(testSpecs(), "rust")
	assert.False(t, ok)
	_, ok = FindSpec(nil, langBeta)
	assert.False(t, ok)
}

func TestLanguageIDs(t *testing.T) {
	assert.Equal(t, []Language{langAlpha, langBeta, langGamma, langDelta}, LanguageIDs(testSpecs()))
	assert.Empty(t, LanguageIDs(nil))
}
