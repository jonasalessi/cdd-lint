package cmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The Java rules that need the project table, at the CLI seam. The rules a
// single file shows are pinned in internal/analyze/java.

// javaFile is a Java source of package com.acme.app under javaDir.
func javaFile(name, body string) (string, string) {
	return javaDir + name + ".java", "package com.acme.app;\n\n" + body
}

// javaProject measures the Java sources, each given as name and body.
func javaProject(t *testing.T, sources ...[2]string) acceptanceRun {
	t.Helper()
	files := map[string]string{}
	for _, s := range sources {
		path, src := javaFile(s[0], s[1])
		files[path] = src
	}
	return measure(t, acceptanceConfig{lang: acceptanceJava}, files)
}

func TestCheckJavaSamePackageTypeIsOneCouplingKey(t *testing.T) {
	run := javaProject(t,
		[2]string{"Money", "public class Money {}\n"},
		[2]string{"Order", "public class Order {\n  Money total;\n  Money tax;\n}\n"},
	)
	order := run.unit(t, "Order")
	assert.Equal(t, 1, order.count("contextual_coupling"))
	refs := order.occurrencesOf("contextual_coupling")
	require.Len(t, refs, 1)
	assert.Equal(t, 4, refs[0].Line, "the first reference to Money")
}

func TestCheckJavaInlineQualifiedProjectTypeIsCoupling(t *testing.T) {
	run := measure(t, acceptanceConfig{lang: acceptanceJava}, map[string]string{
		"src/main/java/com/acme/money/Money.java": "package com.acme.money;\n\npublic class Money {}\n",
		javaDir + "Order.java": "package com.acme.app;\n\npublic class Order {\n" +
			"  int f() { return new com.acme.money.Money().hashCode(); }\n}\n",
	})
	assert.Equal(t, 1, run.unit(t, "Order").count("contextual_coupling"))
}

func TestCheckJavaEnumConstantNamesItsType(t *testing.T) {
	run := javaProject(t,
		[2]string{"Plan", "public enum Plan { GOLD }\n"},
		[2]string{"Order", "public class Order {\n  int f() { return Plan.GOLD.ordinal(); }\n}\n"},
	)
	assert.Equal(t, 1, run.unit(t, "Order").count("contextual_coupling"))
}

func TestCheckJavaStaticImportOfAMemberIsNotCoupling(t *testing.T) {
	run := measure(t, acceptanceConfig{lang: acceptanceJava}, map[string]string{
		"src/main/java/com/acme/rates/Rates.java": "package com.acme.rates;\n\npublic class Rates {\n  public static int rate() { return 1; }\n}\n",
		javaDir + "Order.java": "package com.acme.app;\n\nimport static com.acme.rates.Rates.rate;\n\n" +
			"public class Order {\n  int f() { return rate(); }\n}\n",
	})
	assert.Equal(t, 0, run.unit(t, "Order").count("contextual_coupling"))
}

func TestCheckJavaNestedTypeImportCouplesToItsTopLevelType(t *testing.T) {
	run := measure(t, acceptanceConfig{lang: acceptanceJava}, map[string]string{
		"src/main/java/com/acme/shared/Outer.java": "package com.acme.shared;\n\npublic class Outer {\n  public static class Inner {}\n}\n",
		javaDir + "Order.java": "package com.acme.app;\n\nimport com.acme.shared.Outer.Inner;\n\n" +
			"public class Order {\n  Inner a;\n  com.acme.shared.Outer b;\n}\n",
	})
	assert.Equal(t, 1, run.unit(t, "Order").count("contextual_coupling"))
}

func TestCheckJavaExtendsOfAProjectClassIsInheritanceAndCoupling(t *testing.T) {
	run := javaProject(t,
		[2]string{"Base", "public abstract class Base {}\n"},
		[2]string{"Shape", "public interface Shape {}\n"},
		[2]string{"Child", "public class Child extends Base implements Shape {}\n"},
		[2]string{"Worker", "public class Worker extends Thread {}\n"},
	)
	child := run.unit(t, "Child")
	assert.Equal(t, 1, child.count("inheritance"))
	assert.Equal(t, 2, child.count("contextual_coupling"), "Base and Shape")
	assert.Equal(t, 0, run.unit(t, "Worker").count("inheritance"), "a JDK class")
}

func TestCheckJavaUnresolvedInternalImportIsADoubt(t *testing.T) {
	run := measure(t, acceptanceConfig{lang: acceptanceJava, exclude: []string{"**/dto/**"}}, map[string]string{
		"src/main/java/com/acme/app/dto/OrderDto.java": "package com.acme.app.dto;\n\npublic class OrderDto {}\n",
		javaDir + "Order.java": "package com.acme.app;\n\nimport com.acme.app.dto.OrderDto;\n\n" +
			"public class Order {\n  OrderDto dto;\n}\n",
	})
	assert.Equal(t, 0, run.unit(t, "Order").count("contextual_coupling"))
	doubt, ok := run.report.uncovered("unresolved_import")
	require.True(t, ok, "uncovered: %+v", run.report.Uncovered)
	assert.Equal(t, "doubt", doubt.Reason)
}

func TestCheckJavaFileModeKeepsSameFileTypesInTheUnit(t *testing.T) {
	path, src := javaFile("Order", "class Money {}\n\npublic class Order {\n  Money total;\n}\n")
	run := measure(t, acceptanceConfig{lang: acceptanceJava, unit: "file"}, map[string]string{path: src})
	assert.Equal(t, 0, run.unit(t, path).count("contextual_coupling"))
}

func TestCheckJavaSyntaxErrorIsAWarning(t *testing.T) {
	run := javaProject(t,
		[2]string{"Greeter", "public class Greeter {}\n"},
		[2]string{"Broken", "class Oops { void f( { }\n"},
	)
	assert.Contains(t, run.stdout, "syntax error")
	assert.True(t, run.hasUnit("Greeter"))
	assert.False(t, run.hasUnit("Oops"))
}
