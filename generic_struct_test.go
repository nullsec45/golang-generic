package belajar_golang_generic

import (
	"testing"
	"fmt"
	"github.com/stretchr/testify/assert"
)


type Data[T any] struct {
	First T
	Second T
}

func (d *Data[T]) SayHello(name string) string{
	return "Hello "+name
}

func (d *Data[T]) ChangeFirst(first T) T {
	d.First=first
	return d.First
}


func TestData(t *testing.T) {
	data := Data[string] {
		First:"Rama",
		Second:"Fajar",
	}

	fmt.Println(data)
}

func TestGenericMethod(t *testing.T){
	data := Data[string]{
		First:"Rama",
		Second:"Fajar",
	}

	assert.Equal(t, "Rama", data.ChangeFirst("Rama"))
	assert.Equal(t, "Hello Fajar", data.SayHello("Fajar"))
}




