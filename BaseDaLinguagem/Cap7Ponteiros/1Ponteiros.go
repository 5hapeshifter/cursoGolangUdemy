package main

import "fmt"

func main() {

	/*
		Mesmo que vc atribua o valor de uma variavel a outra, elas nao estao ligadas, 
		ou seja, se vc alterar o valor de uma delas, a outra nao sera alterada, pois 
		possuem enderecos de memoria diferentes, ou seja, sao variaveis diferentes.
	*/
	x := 5
	y := x
	fmt.Println("x =", x, ", y =", y)
	fmt.Println("Endereco de memoria x =", &x, ", y =", &y)

	y = 10

	fmt.Println("x =", x, ", y =", y)
	fmt.Println("Endereco de memoria x =", &x, ", y =", &y)
	ImprimirValores(x, y)

	fmt.Println("Endereco de memoria DA FUNCAO MAIN x =", &x, ", y =", &y)


/*
	Quando quisermos utilizar o mesmo endereco de memoria, precisamos utilizar ponteiros, 
	ou seja, ao inves de passar o valor da variavel, passamos o endereco de memoria da variavel, 
	e assim, podemos alterar o valor da variavel original.
*/

	a := 5
	b := &a // b recebe o endereco de memoria de a
	fmt.Println("\nEndereco de memoria DA FUNCAO MAIN a =", &a, ", b =", &b)
	fmt.Println("Valores: a =", a, ", b =", b)

	// Para alterar o valor de b, precisamos utilizar o operador * (desreferenciação), que nos
	//  permite acessar o valor do endereco de memoria de b, ou seja, o valor de a
	*b = 10 // altera o valor de a, pois b possui o endereco de memoria de a
	fmt.Println("Endereco de memoria DA FUNCAO MAIN a =", &a, ", b =", &b)
	fmt.Println("Valores: a =", a, ", b =", b)
}

/*
	As variaveis passadas como parametro para uma funcao sao passadas por valor, ou seja, 
	sao copias das variaveis originais, e nao as variaveis originais, ou seja, possuem enderecos 
	de memoria diferentes.
*/
func ImprimirValores(x int, y int) {
	fmt.Println("x =", x, ", y =", y)
	fmt.Println("VARIAVEIS DA FUNCAO IMPRIMIR VALORES - Endereco de memoria x =", &x, ", y =", &y)
}