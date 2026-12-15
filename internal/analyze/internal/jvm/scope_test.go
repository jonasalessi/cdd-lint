package jvm

import (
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
