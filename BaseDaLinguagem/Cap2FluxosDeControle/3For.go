package main

import "fmt"

func main () {

	/*
		Nao existe while em GoLang, temos que criar e controlar o laço usando o for
		Break/Continue igual ao Java
	*/

	texto := "palavra"
	fmt.Println("Quantidade de caracter: ", len(texto))
	for i := 0; i < len(texto); i++ {
		fmt.Println("Valor de i: ", string(texto[i]))
		if string(texto[i]) == "v"{
			//break;
			continue;
		}
	}

	for numBase := 1; numBase <= 10; numBase++ {
		for numMultiplicador := 1; numMultiplicador <= 10; numMultiplicador++ {
			fmt.Println(numBase, " x ", numMultiplicador, " = ", numBase*numMultiplicador)
		}
	}
}