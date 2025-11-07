package belajar_golang_generic

import (
	"testing"
	// "fmt"
	"github.com/stretchr/testify/assert"
	"golang.org/x/exp/constraints"
	"maps"
	"slices"
)

func ExperimentalMin[T constraints.Ordered](first, second T) T {
	if first < second {
		return first
	}else {
		return second
	}
}

func TestExperimentalMin(t *testing.T) {
	assert.Equal(t,100, ExperimentalMin(100,200))
	assert.Equal(t,100.0, ExperimentalMin(100.0,200.0))
}

func TestExperimentalMaps(t *testing.T) {
	first := map[string]string{
		"Name":"Fajar",
	}

	second := map[string]string {
		"Name":"Fajar",
	}

	assert.True(t, maps.Equal(first,second))
}

func TestExperimentalSlice(t *testing.T) {
	first := []string{"Fajar"}
	second := []string{"Fajar"}
	
	assert.True(t, slices.Equal(first, second))
}

