package type_parameter

import (
	"github.com/stretchr/testify/assert"
	"testing"
	"fmt"
)

func Length[T interface{}]() {

}


func LengthAny[T any](param T) T {
	fmt.Println(param)
	return param
}


func TestSample(t *testing.T) {
	assert.True(t, true)
}

func TestLength(t *testing.T) {
	var result string=LengthAny[string]("Fajar")
	fmt.Println(result)

	var resultNumber int=LengthAny[int](100)
	fmt.Print(resultNumber)
}