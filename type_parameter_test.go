package belajar_golang_generic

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

func MultipleParameter[T1 any, T2 any](param1 T1, param2 T2){
	fmt.Println(param1)
	fmt.Println(param2)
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

func TestMultipleParameter(t *testing.T) {
	MultipleParameter[string, int]("Fajar",100)
}