package jvm

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEnclosedTellsALoopAcrossALambdaApart(t *testing.T) {
	assert.Equal(t, Nested, Enclosed(false))
	assert.Equal(t, AcrossLambda, Enclosed(true))
}
