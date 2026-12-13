package kotlin

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// keys returns the keys of the keyed occurrences of item in the unit name.
func keys(t *testing.T, src, name string, item config.ItemID) []string {
	t.Helper()
	var out []string
	for _, o := range unitNamed(t, measure(t, src), name).Occurrences {
		if o.Item == item {
			out = append(out, o.Key)
		}
	}
	return out
}

func TestDefaultImportTypesAreStdlibCoupling(t *testing.T) {
	src := "class A(val s: String, val xs: List<Int>, val t: String)\n"
	assert.Equal(t, []string{"kotlin.String", "kotlin.collections.List", "kotlin.Int"},
		keys(t, src, "A", config.ItemStdlibCoupling))
	assert.Empty(t, keys(t, src, "A", config.ItemContextualCoupling))
}

func TestImportAliasBindsTheAlias(t *testing.T) {
	src := "import org.lib.Money as Cash\n\nclass A(val m: Cash)\n"
	assert.Equal(t, []string{"org.lib.Money"}, keys(t, src, "A", config.ItemFrameworkCoupling))
}

func TestImportedFunctionCallIsNotCoupling(t *testing.T) {
	src := "import kotlinx.coroutines.launch\n\nclass A {\n    fun f() = launch()\n}\n"
	assert.Empty(t, keys(t, src, "A", config.ItemFrameworkCoupling))
}

func TestTypeParametersAndTheUnitItselfAreNotCoupling(t *testing.T) {
	src := "import org.lib.Node\n\nclass Box<T : Node>(val value: T, val next: Box<T>?)\n"
	assert.Equal(t, []string{"org.lib.Node"}, keys(t, src, "Box", config.ItemFrameworkCoupling))
}

func TestInternalImportWithoutADeclarationIsADoubt(t *testing.T) {
	res := measure(t, "import com.acme.dto.OrderDto\n\nclass A(val o: OrderDto)\n")
	assert.Len(t, res.Doubts, 1)
	assert.Equal(t, config.ConstructUnresolvedImport, res.Doubts[0].Construct)
}
