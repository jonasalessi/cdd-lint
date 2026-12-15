package jvm_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/jonasalessi/cdd-lint/internal/analyze"
	"github.com/jonasalessi/cdd-lint/internal/config"
)

// supertypeFiles declare the project class Document and the project
// interface Payable.
var supertypeFiles = map[string]string{
	"src/com/acme/Document.java": "package com.acme;\n\npublic class Document {}\n",
	"src/com/acme/Payable.java":  "package com.acme;\n\npublic interface Payable {}\n",
}

func TestASupertypeIsInheritanceOnlyWhenItIsAProjectClass(t *testing.T) {
	cases := []struct {
		name, path, src string
		lang            analyze.Language
		inheritance     int
		sighted         config.ConstructID
	}{
		{"a Java class extending a project class", "src/com/acme/Invoice.java",
			"package com.acme;\n\nclass Invoice extends Document {}\n",
			javaLanguage, 1, config.ConstructExtendsClass},
		{"a Java class extending a framework class", "src/com/acme/Invoice.java",
			"package com.acme;\n\nimport org.lib.Base;\n\nclass Invoice extends Base {}\n",
			javaLanguage, 0, config.ConstructExtendsClass},
		{"a Kotlin class calling a project class constructor", "src/com/acme/Invoice.kt",
			"package com.acme\n\nclass Invoice : Document()\n",
			kotlinLanguage, 1, config.ConstructExtendsClass},
		{"a Kotlin class delegating to a project class through super", "src/com/acme/Invoice.kt",
			"package com.acme\n\nclass Invoice : Document {\n    constructor() : super()\n}\n",
			kotlinLanguage, 1, config.ConstructExtendsClass},
		{"a Kotlin class implementing a project interface", "src/com/acme/Invoice.kt",
			"package com.acme\n\nclass Invoice : Payable\n",
			kotlinLanguage, 0, config.ConstructImplements},
		{"a Kotlin class extending a class of its own unit", "src/com/acme/Invoice.kt",
			"package com.acme\n\nclass Invoice {\n    open class Base\n    class Child : Base {\n" +
				"        constructor() : super()\n    }\n}\n",
			kotlinLanguage, 1, config.ConstructExtendsClass},
		{"a Kotlin class implementing an interface of its own unit", "src/com/acme/Invoice.kt",
			"package com.acme\n\nclass Invoice {\n    interface Port\n    class Adapter : Port\n}\n",
			kotlinLanguage, 0, config.ConstructImplements},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			files := withFile(supertypeFiles, tc.path, tc.src)
			invoice := unitNamed(t, measureProject(t, files), "Invoice")
			assert.Equal(t, tc.inheritance, countOf(invoice, config.ItemInheritance))
			unconfigured := measureProject(t, files, withoutItem(config.ItemInheritance))
			sightings := uncovered(unconfigured, tc.lang, tc.sighted)
			assert.Equal(t, 1, sightings, "the supertype is sighted as %s", tc.sighted)
		})
	}
}
