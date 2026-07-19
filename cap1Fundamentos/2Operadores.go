package main

import "fmt"

func main() {
	numero1 := 2
	numero2 := 3
	numero3 := 4.1

	soma := numero1 + numero2
	//soma2 := numero1 + numero3 // nao podemos somar um int com um float64, precisamos converter o int para float64
	soma2 := numero1 + int(numero3) // aqui fizemos o cast para converter o float64 para int, mas perdemos a parte decimal do numero3
	soma3 := float64(numero1) + numero3
	subtracao := numero1 - numero2
	multiplicacao := numero1 * numero2
	divisao := numero1 / numero2
	restoDaDivisao := numero1 % numero2

	fmt.Println("Soma:", soma)
	fmt.Println("Soma2:", soma2)
	fmt.Println("Soma3:", soma3)
	fmt.Println("Subtração:", subtracao)
	fmt.Println("Multiplicação:", multiplicacao)
	fmt.Println("Divisão:", divisao)
	fmt.Println("Resto da Divisão:", restoDaDivisao)
}