package main

import (
	"fmt"
)

/*
	Generics são um recurso do Go que permite escrever funções, tipos e métodos que podem operar 
	em diferentes tipos de dados, sem a necessidade de duplicar código para cada tipo específico.
	Eles foram introduzidos no Go 1.18 e permitem que você defina funções e tipos parametrizados 
	por tipos, tornando o código mais flexível e reutilizável.
*/

func main () {

	slice := []int{1, 2, 3, 4, 5}
	slice2 := []string{"a", "b", "c", "d", "e"}
	fmt.Println("Slice original:", slice)

	newInts := reverse(slice)
	fmt.Println(newInts)

	newString := reverseString(slice2)
	fmt.Println(newString)

	newInts2 := reverseGenerics(slice)
	fmt.Println("Utilizando o reversal generics: ", newInts2)

	newString2 := reverseGenerics(slice2)
	fmt.Println("Utilizando o reversal generics: ", newString2)
}

func reverse(slice []int) []int {
	newInts := make([]int, len(slice))
	newIntsLen := len(slice) - 1
	for i := 0; i < len(slice); i++ {
		newInts[newIntsLen] = slice[i]
		newIntsLen--
	}
	return newInts
}

func reverseString(slice []string) []string {
	newInts := make([]string, len(slice))
	newIntsLen := len(slice) - 1
	for i := 0; i < len(slice); i++ {
		newInts[newIntsLen] = slice[i]
		newIntsLen--
	}
	return newInts
}

type constraintCustom interface {
	int | string
}

// Essa eh uma das formas de utilizar o generics
//func reverseGenerics[T int | string](slice []T) []T {
// Essa eh outra formar utilizando o generics, criando um constraint customizado
func reverseGenerics[T constraintCustom](slice []T) []T {
	newSlice := make([]T, len(slice))
	newSliceLen := len(slice) - 1
	for i := 0; i < len(slice); i++ {
		newSlice[newSliceLen] = slice[i]
		newSliceLen--
	}
	return newSlice
}