package analyze

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// sharedTable is the table name the synthetic languages share.
const sharedTable = "shared"

// moneyDeclarer is an alpha language whose money.alpha declares p.Money.
func moneyDeclarer(table string) *fakeLanguage {
	alpha := &fakeLanguage{id: langAlpha, ext: ".alpha", facts: map[string]Facts{
		"money.alpha": {Declarations: []Declaration{{Scope: "p", Name: "Money", Kind: DeclType}}},
	}}
	alpha.spec.SharedTable = table
	return alpha
}

// betaReader is a beta language that reads the table named table.
func betaReader(table string) *fakeLanguage {
	beta := &fakeLanguage{id: langBeta, ext: ".beta"}
	beta.spec.SharedTable = table
	return beta
}

func TestRunGivesLanguagesThatShareATableEachOthersDeclarations(t *testing.T) {
	root := writeTree(t, map[string]string{"money.alpha": "a", "order.beta": "b"})
	alpha, beta := moneyDeclarer(sharedTable), betaReader(sharedTable)

	_, err := run(t, root, testConfig(langAlpha, langBeta), alpha, beta)

	require.NoError(t, err)
	require.Len(t, beta.contexts, 1)
	money := beta.contexts[0].Table.Lookup("p", "Money")
	require.Len(t, money, 1, "a beta file sees the alpha declaration")
	assert.Equal(t, "money.alpha", money[0].File)
}

func TestRunKeepsTheTablesOfLanguagesThatShareNothingApart(t *testing.T) {
	root := writeTree(t, map[string]string{"money.alpha": "a", "order.beta": "b"})
	alpha, beta := moneyDeclarer(""), betaReader("")

	_, err := run(t, root, testConfig(langAlpha, langBeta), alpha, beta)

	require.NoError(t, err)
	table := beta.contexts[0].Table
	assert.Empty(t, table.Lookup("p", "Money"))
	assert.Empty(t, table.InScope("p"))
	assert.False(t, table.HasScope("p"))
}

func TestRunNarrowedToOneLanguageReadsTheDeclarationsOfTheLanguagesItShares(t *testing.T) {
	root := writeTree(t, map[string]string{"money.alpha": "a", "order.beta": "b"})
	alpha, beta := moneyDeclarer(sharedTable), betaReader(sharedTable)

	_, err := runPaths(t, root, testConfig(langAlpha, langBeta), []string{"order.beta"}, alpha, beta)

	require.NoError(t, err)
	assert.Equal(t, []string{"money.alpha"}, alpha.paths(), "collected for its declarations")
	assert.Empty(t, alpha.fullPaths())
	assert.Len(t, beta.contexts[0].Table.Lookup("p", "Money"), 1, "the same table as a full run")
}
