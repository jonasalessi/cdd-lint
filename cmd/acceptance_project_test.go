package cmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// goBuildTagTwins is a Go type T declared once per platform behind build
// tags, with one more method in an untagged file.
var goBuildTagTwins = map[string]string{
	"pkg/t_linux.go": "//go:build linux\n\npackage pkg\n\ntype T struct{ n int }\n\n" +
		"func (t T) L() int {\n\tif t.n > 0 {\n\t\treturn 1\n\t}\n\treturn 0\n}\n",
	"pkg/t_darwin.go": "//go:build darwin\n\npackage pkg\n\ntype T struct{ n int }\n\n" +
		"func (t T) D() int {\n\tif t.n > 1 {\n\t\treturn 1\n\t}\n\treturn 0\n}\n",
	"pkg/t.go": "package pkg\n\nfunc (t T) M() int {\n\tfor i := 0; i < t.n; i++ {\n\t}\n\treturn 0\n}\n",
}

func TestAcceptanceBuildTagTwinsAreOneUnit(t *testing.T) {
	dir := acceptanceProject(t, acceptanceConfig{lang: acceptanceGo}, goBuildTagTwins)

	for _, args := range [][]string{nil, {"pkg/t_linux.go"}} {
		run := checkJSON(t, dir, args...)
		require.Len(t, run.report.units(), 1, "args %v", args)
		unit := run.unit(t, "T")
		assert.Equal(t, []string{"pkg/t_darwin.go", "pkg/t_linux.go", "pkg/t.go"}, unit.Files,
			"the first declaration file owns T (args %v)", args)
		assert.Equal(t, 2, unit.count("conditional_branch"), "one per twin (args %v)", args)
		assert.Equal(t, 1, unit.count("loop"), "the untagged method joins both twins (args %v)", args)
	}
}

// javaExcludedDto is a service in src/main/java that names a DTO the Java
// default excludes leave out.
var javaExcludedDto = map[string]string{
	"src/main/java/com/acme/dto/OrderDto.java": "package com.acme.dto;\n\npublic class OrderDto {\n  public int total;\n}\n",
	"src/main/java/com/acme/app/Service.java": "package com.acme.app;\n\nimport com.acme.dto.OrderDto;\n\n" +
		"public class Service {\n  int total(OrderDto o) {\n    return o.total;\n  }\n}\n",
}

func TestAcceptanceAnExcludedFileIsStillPartOfTheProject(t *testing.T) {
	cfg := acceptanceConfig{lang: acceptanceJava, exclude: []string{"**/src/main/java/**/dto/**"}}
	dir := acceptanceProject(t, cfg, javaExcludedDto)

	for _, args := range [][]string{nil, {"src/main/java/com/acme/app/Service.java"}} {
		run := checkJSON(t, dir, args...)
		assert.Equal(
			t,
			1,
			run.unit(t, "Service").count("contextual_coupling"),
			"OrderDto is a project type (args %v)",
			args,
		)
		assert.False(t, run.hasUnit("OrderDto"), "an excluded file is never measured (args %v)", args)
		_, doubt := run.report.uncovered("unresolved_import")
		assert.False(t, doubt, "the import resolves (args %v)", args)
	}
}

func TestAcceptanceAnExcludedTypeScriptFileFeedsCoupling(t *testing.T) {
	cfg := acceptanceConfig{lang: acceptanceTS, unit: "file", exclude: []string{"**/generated/**"}}
	run := measure(t, cfg, map[string]string{
		"src/generated/order.ts": "export interface Order {\n  id: string;\n}\n",
		"src/a.ts": "import { Order } from \"./generated/order\";\n\n" +
			"export function pick(a: Order, b: Order): Order {\n  return a.id ? a : b;\n}\n",
	})

	assert.Equal(t, 1, run.unit(t, "src/a.ts").count("contextual_coupling"))
	assert.False(t, run.hasUnit("src/generated/order.ts"))
}

func TestAcceptanceAnExcludedFileWithASyntaxErrorIsSilent(t *testing.T) {
	cfg := acceptanceConfig{lang: acceptanceGo, exclude: []string{"**/*_gen.go"}}
	run := measure(t, cfg, map[string]string{
		"pkg/a.go":     "package pkg\n\ntype A struct{}\n",
		"pkg/b_gen.go": "package pkg\n\nfunc broken( {\n",
	})

	assert.Equal(t, 0, run.code, run.stderr)
	require.Len(t, run.report.Files, 1, "no warning for the excluded file")
	assert.Equal(t, "pkg/a.go", run.report.Files[0].Path)
}

func TestAcceptanceAGoPackageNamedBuildIsMeasured(t *testing.T) {
	run := measure(t, acceptanceConfig{lang: acceptanceGo}, map[string]string{
		"internal/build/plan.go": "package build\n\ntype Plan struct{}\n",
		"vendor/dep/dep.go":      "package dep\n\ntype Dep struct{}\n",
	})

	assert.True(t, run.hasUnit("Plan"), "internal/build is a package, not build output")
	assert.False(t, run.hasUnit("Dep"), "vendor is never entered")
}

func TestAcceptanceAJavaPackageNamedBuildIsMeasured(t *testing.T) {
	run := measure(t, acceptanceConfig{lang: acceptanceJava}, map[string]string{
		"pom.xml":                                     "<project/>\n",
		"src/main/java/com/acme/build/Tool.java":      "package com.acme.build;\n\npublic class Tool {}\n",
		"target/generated-sources/com/acme/Stub.java": "package com.acme;\n\npublic class Stub {}\n",
		"build/classes/com/acme/Copy.java":            "package com.acme;\n\npublic class Copy {}\n",
	})

	assert.True(t, run.hasUnit("Tool"), "com/acme/build is a package, not build output")
	assert.False(t, run.hasUnit("Stub"), "target beside pom.xml is build output")
	assert.False(t, run.hasUnit("Copy"), "build beside pom.xml is build output")
}
