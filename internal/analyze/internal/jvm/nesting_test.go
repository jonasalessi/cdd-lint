package jvm

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInLambdaTellsALoopAcrossALambdaApart(t *testing.T) {
	assert.Equal(t, NotNested, NotNested.InLambda())
	assert.Equal(t, AcrossLambda, Nested.InLambda())
	assert.Equal(t, AcrossLambda, AcrossLambda.InLambda())
}
