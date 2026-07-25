package main

import "fmt"

func main () {

	salario := 2000.00

	var salarioMaisObonus float64

	salarioMaisObonus = salario

	if salario <= 1000 {
		salarioMaisObonus = salario + 100
	} else if salario <= 1500 {
		salarioMaisObonus = salario + 50
	} else {
		salarioMaisObonus = salario - 100
	}
	

	fmt.Println("Salario: ", salarioMaisObonus)

	//***************************************

	ehcarro := true
	valorDoCarro := 10000.00

	if ehcarro {
		valorDoCarro += (valorDoCarro * 0.10)
	} else {
		valorDoCarro -= (valorDoCarro * 0.10)
	}

	fmt.Println("Valor do carro: ", valorDoCarro)

}