package jvm

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParentDropsTheLastSegment(t *testing.T) {
	cases := map[string]string{
		"com.acme.Money": "com.acme",
		"Money":          "",
	}
	for path, want := range cases {
		assert.Equal(t, want, parent(path), path)
	}
}

func TestFileScopeLooksNothingUpOnceTheRunEnds(t *testing.T) {
	ended, cancel := context.WithCancel(t.Context())
	cancel()

	assert.Equal(t, scopeLookups{indexed: 2, doubted: 1, resolved: true}, lookupsIn(t.Context()))
	assert.Equal(t, scopeLookups{}, lookupsIn(ended))
}

// scopeLookups is what a file scope found among its imports and names.
type scopeLookups struct {
	indexed, doubted int
	resolved         bool
}

// lookupsIn indexes and audits two imports, one of them internal and
// missing, and resolves String, in the run of ctx.
func lookupsIn(ctx context.Context) scopeLookups {
	f := &File{
		Imports: []Import{{Path: "org.lib.Node", Binding: "Node"}, {Path: "com.acme.Missing", Binding: "Missing"}},
	}
	fs := newFileScope(ctx, f, nil, testPlatform)
	u := unitScope{fileScope: fs, local: Names{}, classes: Names{}, bound: Names{}}
	doubts, _ := importAudit{fs}.facts(f, "A.java")
	return scopeLookups{
		indexed:  len(fs.imports.single),
		doubted:  len(doubts),
		resolved: u.resolve(typeRef("String")).found(),
	}
}
