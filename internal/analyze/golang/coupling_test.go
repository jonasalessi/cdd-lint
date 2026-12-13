package golang

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

func TestSamePackageTypeNamedTwiceIsOneCoupling(t *testing.T) {
	res := runGo(t, map[string]string{
		"app/money.go": pkg("type Money struct{}\n"),
		"app/order.go": pkg("type Order struct {\n\tprice Money\n\ttax   Money\n}\n"),
	})

	u := unitNamed(t, res, "Order")
	requireCounts(t, u, map[config.ItemID]int{config.ItemContextualCoupling: 1})
	require.Len(t, couplingKeys(u), 1)
	assert.Equal(t, testModule+"/app.Money", couplingKeys(u)[0])
}

func TestQualifiedTypeOfAnotherModulePackageCounts(t *testing.T) {
	res := runGo(t, map[string]string{
		"shared/money.go": "package shared\n\ntype Money struct{}\n\nfunc Zero() Money { return Money{} }\n",
		"app/order.go": pkg("import \"" + testModule + "/shared\"\n\n" +
			"type Order struct{ price shared.Money }\n\nfunc (o Order) Reset() { o.price = shared.Zero() }\n"),
	})

	requireCounts(t, unitNamed(t, res, "Order"), map[config.ItemID]int{
		config.ItemContextualCoupling: 1,
		config.ItemStdlibCoupling:     0,
	})
}

func TestEmbeddingIsCoupling(t *testing.T) {
	res := runGo(t, map[string]string{
		"app/a.go": pkg("type Base struct{}\n\ntype Reader interface{ Read() }\n\n" +
			"type T struct {\n\tBase\n\tReader\n}\n"),
	})

	requireCounts(t, unitNamed(t, res, "T"), map[config.ItemID]int{config.ItemContextualCoupling: 2})
}

func TestOwnReceiverTypeIsNotCoupling(t *testing.T) {
	res := runGo(t, map[string]string{"app/a.go": pkg("type T struct{}\n\nfunc (t *T) Clone() *T { return &T{} }\n")})

	requireCounts(t, unitNamed(t, res, "T"), map[config.ItemID]int{config.ItemContextualCoupling: 0})
}

func TestPredeclaredStdlibAndThirdPartyTypesAreNotContextualCoupling(t *testing.T) {
	res := runGo(t, map[string]string{"app/a.go": pkg(`import (
	"time"

	"github.com/google/uuid"
)

type T struct {
	at  time.Time
	id  uuid.UUID
	err error
}
`)})

	requireCounts(t, unitNamed(t, res, "T"), map[config.ItemID]int{
		config.ItemContextualCoupling: 0,
		config.ItemStdlibCoupling:     1,
		config.ItemFrameworkCoupling:  1,
	})
}

func TestProjectFunctionsAndFieldsNamedLikeATypeAreNotCoupling(t *testing.T) {
	res := runGo(t, map[string]string{
		"app/money.go": pkg("type Money struct{ Money int }\n\nfunc NewMoney() int { return 0 }\n"),
		"app/order.go": pkg("type Order struct{ total int }\n\n" +
			"func (o Order) Sum(m *Wallet) int { return m.Money + NewMoney() }\n\ntype Wallet = struct{ Money int }\n"),
	})

	requireCounts(t, unitNamed(t, res, "Order"), map[config.ItemID]int{config.ItemContextualCoupling: 1})
}

func TestLocalNamedLikeATypeIsNotCoupling(t *testing.T) {
	res := runGo(t, map[string]string{
		"app/money.go": pkg("type Money struct{}\n"),
		"app/a.go":     pkg("func f() int {\n\tMoney := 1\n\treturn Money\n}\n"),
	})

	requireCounts(t, unitNamed(t, res, outsideTypes("app/a.go")), map[config.ItemID]int{
		config.ItemContextualCoupling: 0,
	})
}

func TestProjectFunctionIsSightedAndNotCovered(t *testing.T) {
	res := runGo(t, map[string]string{
		"app/helper.go": pkg("func helper() {}\n"),
		"app/a.go":      pkg("func f() { helper() }\n"),
	}, withoutItem(config.ItemContextualCoupling))

	entry, ok := uncovered(res, config.ConstructProjectFunction)
	require.True(t, ok)
	assert.Equal(t, 1, entry.Count)
}

func TestUnresolvedInternalImportIsADoubt(t *testing.T) {
	res := runGo(t, map[string]string{
		"app/a.go": pkg("import \"" + testModule + "/missing\"\n\nfunc f() { missing.Do() }\n"),
	})

	entry, ok := uncovered(res, config.ConstructUnresolvedImport)
	require.True(t, ok)
	assert.Contains(t, entry.Question, testModule+"/missing")
}

func TestUnresolvedInternalImportIsNoDoubtWithoutContextualCoupling(t *testing.T) {
	res := runGo(t, map[string]string{
		"app/a.go": pkg("import \"" + testModule + "/missing\"\n\nfunc f() { missing.Do() }\n"),
	}, withoutItem(config.ItemContextualCoupling))

	_, ok := uncovered(res, config.ConstructUnresolvedImport)
	assert.False(t, ok, "the answer would only change contextual_coupling")
}

func TestBlankInternalImportIsNoDoubt(t *testing.T) {
	res := runGo(t, map[string]string{
		"app/a.go": pkg("import _ \"" + testModule + "/missing\"\n\nfunc f() {}\n"),
	})

	_, ok := uncovered(res, config.ConstructUnresolvedImport)
	assert.False(t, ok)
}

func TestNameThroughAnUnresolvedInternalImportCountsNothing(t *testing.T) {
	res := runGo(t, map[string]string{
		"app/a.go": pkg("import \"" + testModule + "/missing\"\n\nfunc f() { missing.Do() }\n"),
	})

	requireCounts(t, unitNamed(t, res, outsideTypes("app/a.go")), map[config.ItemID]int{
		config.ItemContextualCoupling: 0,
		config.ItemFrameworkCoupling:  0,
		config.ItemStdlibCoupling:     0,
	})
}

// couplingKeys returns the keys of the contextual coupling occurrences of u.
func couplingKeys(u analyze.UnitReport) []string {
	var out []string
	for _, o := range u.Occurrences {
		if o.Item == config.ItemContextualCoupling {
			out = append(out, o.Key)
		}
	}
	return out
}

func TestDotImportedAndAliasedProjectTypesCount(t *testing.T) {
	res := runGo(t, map[string]string{
		"shared/money.go": "package shared\n\ntype Money struct{}\n\ntype Rate struct{}\n",
		"app/a.go": pkg("import (\n\t. \"" + testModule + "/shared\"\n\tsh \"" + testModule + "/shared\"\n)\n\n" +
			"type T struct {\n\tm Money\n\tr sh.Rate\n}\n"),
	})

	requireCounts(t, unitNamed(t, res, "T"), map[config.ItemID]int{config.ItemContextualCoupling: 2})
}
