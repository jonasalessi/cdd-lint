package kotlin

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestGrammarResolvesEveryKind makes sure every node kind the analyzer looks
// for exists in the grammar, so a grammar bump that renames one fails here
// rather than silently counting nothing.
func TestGrammarResolvesEveryKind(t *testing.T) {
	g := sharedGrammar()
	for k := kindOther + 1; k < kindCount; k++ {
		id := g.lang.IdForNodeKind(kindNames[k], true)
		require.NotZero(t, id, "node kind %q is unknown to the grammar", kindNames[k])
		require.Equal(t, k, g.byID[id])
	}
}

// TestFieldsResolve pins the fields the analyzer navigates by.
func TestFieldsResolve(t *testing.T) {
	g := sharedGrammar()
	for _, name := range []string{fieldCondition, fieldName, fieldType, fieldOperator} {
		require.NotZero(t, g.lang.FieldIdForName(name), "unknown field %q", name)
	}
	for _, token := range []string{
		tokenStar, tokenVal, tokenVar, tokenInterface, tokenEnum, tokenAssign, tokenSafeCall, tokenMemberRef, tokenRBrace,
	} {
		require.NotZero(t, g.lang.IdForNodeKind(token, false), "unknown token %q", token)
	}
	require.Equal(t, newFields(g.lang), g.fields)
}
