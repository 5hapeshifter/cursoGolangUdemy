package main

import "fmt"

func main () {

	salario := 5000.00

	var salarioMaisObonus float64

	salarioMaisObonus = salario
	tipo := "CLT"


	if salario <= 1000 && tipo == "CLT" {
		salarioMaisObonus = salario + 100
	} else if salario <= 1500 && tipo == "PJ" {
		salarioMaisObonus = salario + 50
	} else if salario <= 3000 || tipo == "CLT" {
		salarioMaisObonus = salario - 300
	}else {
		salarioMaisObonus = salario - 100
	}
	

	fmt.Println("Salario: ", salarioMaisObonus)
}