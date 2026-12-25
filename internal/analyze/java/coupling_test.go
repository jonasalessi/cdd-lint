package java

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// keys returns the distinct keys of the keyed occurrences of item in res's
// unit name.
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

func TestJDKTypesAreStdlibCouplingByQualifiedName(t *testing.T) {
	src := "import java.time.Instant;\nclass A { Instant at; Instant to; String s; }\n"
	assert.Equal(t, []string{"java.time.Instant", "java.lang.String"}, keys(t, src, "A", config.ItemStdlibCoupling))
	assert.Empty(t, keys(t, src, "A", config.ItemContextualCoupling))
}

func TestThirdPartyTypeIsFrameworkCoupling(t *testing.T) {
	src := "import org.springframework.stereotype.Service;\n@Service class A { }\n"
	assert.Equal(t, []string{"org.springframework.stereotype.Service"}, keys(t, src, "A", config.ItemFrameworkCoupling))
}

func TestStaticImportOfAMemberIsNotCoupling(t *testing.T) {
	src := "import static org.acme.Rates.rate;\nclass A { int f() { return rate(); } }\n"
	assert.Empty(t, keys(t, src, "A", config.ItemFrameworkCoupling))
}

func TestTypeParametersAndTheUnitItselfAreNotCoupling(t *testing.T) {
	src := "import org.lib.Node;\nclass Box<T extends Node> { T value; Box<T> next; var x = 1; }\n"
	assert.Equal(t, []string{"org.lib.Node"}, keys(t, src, "Box", config.ItemFrameworkCoupling))
}

func TestAVariableShadowsATypeInAnExpression(t *testing.T) {
	src := "import org.lib.Plan;\nclass A { int f(Object Plan) { return Plan.hashCode(); } }\n"
	assert.Empty(t, keys(t, src, "A", config.ItemFrameworkCoupling))
}

func TestInternalImportWithoutADeclarationIsADoubt(t *testing.T) {
	res := measure(t, "import com.acme.dto.OrderDto;\nclass A { OrderDto o; }\n")
	assert.Len(t, res.Doubts, 1)
	assert.Equal(t, config.ConstructUnresolvedImport, res.Doubts[0].Construct)
	assert.Equal(t, 1, res.Doubts[0].Line)
	assert.Zero(t, count(unitNamed(t, res, "A"), config.ItemContextualCoupling), "a doubt never counts")
}

func TestUntypedLambdaParametersShadowATypeInAnExpression(t *testing.T) {
	src := "import org.lib.Plan;\nclass A { Object f() { return use((Plan, x) -> Plan.hashCode()); } }\n"
	assert.Empty(t, keys(t, src, "A", config.ItemFrameworkCoupling))
}

func TestADottedConstantCouplesOnceOverItsWholeName(t *testing.T) {
	src := "import org.lib.Plan;\nclass A { Object f() { return Plan.GOLD.label; } }\n"
	var coupled []analyze.Occurrence
	for _, o := range unitNamed(t, measure(t, src), "A").Occurrences {
		if o.Item == config.ItemFrameworkCoupling {
			coupled = append(coupled, o)
		}
	}
	require.Len(t, coupled, 1)
	assert.Equal(t, "org.lib.Plan", coupled[0].Key)
	at := []int{coupled[0].Line, coupled[0].Col, coupled[0].EndLine, coupled[0].EndCol}
	assert.Equal(t, []int{2, 31, 2, 46}, at, "from Plan to label")
}

func TestATypeAnnotationInsideAQualifiedNameIsNoSegment(t *testing.T) {
	src := "class A { java.util.@Deprecated List xs; }\n"
	want := []string{"java.util.List", "java.lang.Deprecated"}
	assert.ElementsMatch(t, want, keys(t, src, "A", config.ItemStdlibCoupling))
}

func TestASingleNameImportBindsThatName(t *testing.T) {
	src := "import Money;\nclass A { Money m; }\n"
	assert.Equal(t, []string{"Money"}, keys(t, src, "A", config.ItemFrameworkCoupling))
}

func TestCommentBeforeStaticImportIsNotCoupling(t *testing.T) {
	src := "import /* c */ static org.acme.Rates.Rate;\nclass A { Rate r; }\n"
	assert.Empty(t, keys(t, src, "A", config.ItemFrameworkCoupling))
}
