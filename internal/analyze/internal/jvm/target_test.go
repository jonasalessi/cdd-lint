package jvm

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// rates is the target of the project class a.Rates.
var rates = target{kind: targetProjectType, key: "a.Rates", decl: TypeDecl("a", "Rates", KindClass)}

func TestBelowNothingIsTheTypeItself(t *testing.T) {
	got := rates.below(nil, nil)
	assert.True(t, got.isClass())
	assert.False(t, got.isNested())
}

func TestBelowANameTheTableDoesNotRecordIsAMember(t *testing.T) {
	got := rates.below(nil, []string{"rate"})
	assert.True(t, got.member)
	assert.False(t, got.isType())
	assert.Equal(t, "a.Rates", got.key, "a member still belongs to its top-level type")
}
