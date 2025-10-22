package belajar_golang_generic

import (
	"github.com/stretchr/testify/assert"
	"testing"
	// "fmt"
)

func IsSame[T comparable](value1, value2 T) bool {
	if value1 == value2 {
		return true
	} else {
		return false
	}
}

func TestIsSame(t *testing.T) {
	assert.True(t, IsSame[string]("Fajar","Fajar"))
	assert.True(t, IsSame[int](100,100))
	assert.False(t, IsSame[bool](true,false))
}