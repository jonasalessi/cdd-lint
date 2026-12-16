package typescript

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// usesOrder is src/a.ts naming the type Order imported from spec.
func usesOrder(spec string) string {
	return "import { Order } from \"" + spec + "\";\nexport function f(o: Order) { return o; }\n"
}

func TestSpecifierIsNotLookedUpOnceTheContextEnds(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	r := &moduleResolver{ctx: ctx}
	assert.Equal(t, originThirdParty, r.location("src/a.ts", "lodash").origin)
	cancel()
	assert.Equal(t, location{spec: "lodash", origin: originMissing}, r.location("src/a.ts", "lodash"))
}

func TestProjectSpecifierFormsResolve(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
	}{
		{"root-anchored path", map[string]string{"src/a.ts": usesOrder("/src/models/order")}},
		{"TypeScript extension", map[string]string{"src/a.ts": usesOrder("./models/order.ts")}},
		{"baseUrl", map[string]string{
			"tsconfig.json": `{"compilerOptions": {"baseUrl": "src"}}`,
			"src/a.ts":      usesOrder("models/order"),
		}},
		{"import require", map[string]string{
			"src/a.ts": "import m = require(\"./models/order\");\nexport function f(o: m.Order) { return o; }\n",
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			u := measure(t, config.UnitType, withModels(c.files)).unit(t, outsideTypes("src/a.ts"))
			assert.Equal(t, 1, count(u, config.ItemContextualCoupling))
		})
	}
}

func TestConfiguredInternalPackageResolvesUnderSrc(t *testing.T) {
	yaml := strings.Replace(configYAML(config.UnitType), "packages: []", "packages: [\"@acme\"]", 1)
	r := measureWith(t, yaml, withModels(map[string]string{"src/a.ts": usesOrder("@acme/models/order")}))
	u := r.unit(t, outsideTypes("src/a.ts"))
	assert.Equal(t, 1, count(u, config.ItemContextualCoupling))
	assert.Equal(t, 0, count(u, config.ItemFrameworkCoupling))
}

func TestImportThatLeavesTheProjectIsADoubt(t *testing.T) {
	r := measure(t, config.UnitType, map[string]string{"a.ts": usesOrder("../shared/order")})
	doubt, ok := r.uncovered(config.ConstructUnresolvedImport)
	require.True(t, ok)
	assert.Equal(t, 1, doubt.Count)
}

func TestNamespaceBindingOfAPackageCouplesToTheMember(t *testing.T) {
	u := measureFile(t, "import * as vscode from \"vscode\";\nimport fs = require(\"node:fs\");\n"+
		"export function f(d: vscode.Disposable) { return [d, fs.readFileSync]; }\n")
	assert.Equal(t, 1, count(u, config.ItemFrameworkCoupling))
	assert.Equal(t, 1, count(u, config.ItemStdlibCoupling))
}

func TestImportOfAnEmptySpecifierBindsNothing(t *testing.T) {
	u := measureFile(t, usesOrder(""))
	assert.Equal(t, 0, count(u, config.ItemFrameworkCoupling))
	assert.Equal(t, 0, count(u, config.ItemContextualCoupling))
}
