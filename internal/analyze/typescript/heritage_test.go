package typescript

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/jonasalessi/cdd-lint/internal/config"
)

// heritage is a module that extends and implements project and framework
// types.
var heritage = map[string]string{
	"src/base.ts": "export class Base {}\nexport interface Shape {}\n",
	"src/a.ts": `import { Base, Shape } from "./base";
import { EventEmitter } from "events";
export class Child extends Base {}
export class Impl implements Shape {}
export interface Wide extends Shape {}
export class Emitter extends EventEmitter {}
class Local {}
export class Sibling extends Local {}
`,
}

func TestExtendsOfAProjectClassIsInheritanceAndCoupling(t *testing.T) {
	child := measure(t, config.UnitType, heritage).unit(t, "Child")
	assert.Equal(t, 1, count(child, config.ItemInheritance))
	assert.Equal(t, 1, count(child, config.ItemContextualCoupling))
}

func TestImplementsAndInterfaceExtendsAreNotInheritance(t *testing.T) {
	r := measure(t, config.UnitType, heritage)
	for _, name := range []string{"Impl", "Wide"} {
		assert.Equal(t, 0, count(r.unit(t, name), config.ItemInheritance), name)
		assert.Equal(t, 1, count(r.unit(t, name), config.ItemContextualCoupling), name)
	}
}

func TestExtendsOfABuiltinClassIsNotInheritance(t *testing.T) {
	assert.Equal(t, 0, count(measure(t, config.UnitType, heritage).unit(t, "Emitter"), config.ItemInheritance))
}

func TestExtendsOfASameFileClassIsInheritance(t *testing.T) {
	r := measure(t, config.UnitFile, heritage)
	u := r.unit(t, "src/a.ts")
	assert.Equal(t, 2, count(u, config.ItemInheritance), "Base and Local")
	assert.Equal(t, 2, count(u, config.ItemContextualCoupling), "Base and Shape; Local is part of the unit")
}

func TestExtendsThroughANamespaceImportIsInheritance(t *testing.T) {
	r := measure(t, config.UnitType, map[string]string{
		"src/base.ts": heritage["src/base.ts"],
		"src/a.ts":    "import * as base from \"./base\";\nexport class Child extends base.Base {}\n",
	})
	child := r.unit(t, "Child")
	assert.Equal(t, 1, count(child, config.ItemInheritance))
	assert.Equal(t, 1, count(child, config.ItemContextualCoupling))
}

func TestExtendsOfALocalClassIsInheritanceAndOfAParameterIsNot(t *testing.T) {
	u := measureFile(t, "export function make(Base: new () => object) {\n"+
		"  class A {}\n  class B extends A {}\n  return [B, class extends Base {}];\n}\n")
	assert.Equal(t, 1, count(u, config.ItemInheritance), "A, and not the parameter Base")
}

func TestCommentInImplementsClauseIsNotSighted(t *testing.T) {
	res := resolveFile(t, "src/a.ts", "interface I {}\nexport class Impl implements /* c */ I {}\n")
	sighted := 0
	for _, s := range res.Sightings {
		if s.Construct == config.ConstructImplements {
			sighted++
		}
	}
	assert.Equal(t, 1, sighted)
}
