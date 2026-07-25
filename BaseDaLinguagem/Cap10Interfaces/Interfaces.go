package main

import "fmt"

/*
	Em golang, para implementar uma interface, basta que o tipo (struct) implemente todos os
	métodos da interface. Não é necessário declarar explicitamente que um tipo implementa uma
	interface, como em outras linguagens de programação. Se um tipo possui todos os métodos da
	interface, ele é considerado como implementando a interface.
	Ou seja, o contrato eh implementado implicitamente
*/

func main() {
	fmt.Println("Iniciando o programa...")

	carro := Carro{
		Modelo: "Fusca",
	}

	moto := Moto{
		Modelo: "Harley 883",
	}

	fmt.Println("Carro:", carro)
	imprimirAceleracao(carro)
	fmt.Println("Moto:", moto)
	imprimirAceleracao(moto)

	/* 
		--------- INTERFACE VAZIA ---------
		Interface vazia é uma interface que não possui nenhum método. Ela é representada pelo 
		tipo `interface{}` e pode ser usada para armazenar valores de qualquer tipo, pois todos 
		os tipos implementam a interface vazia.
		Isso é útil quando você deseja criar funções ou estruturas de dados que podem trabalhar 
		com diferentes tipos de valores, sem se preocupar com o tipo específico.
		No entanto, ao usar uma interface vazia, você perde a capacidade de acessar métodos
		específicos do tipo armazenado, e precisará fazer uma asserção de tipo ou usar reflexão 
		para recuperar o valor original.
	*/

	interfaceVazia := InterfaceVazia("Olá, mundo!")
	fmt.Println("Interface vazia:", interfaceVazia)	
	interfaceVazia = 42
	fmt.Println("Interface vazia:", interfaceVazia)
	interfaceVazia = 3.14
	fmt.Println("Interface vazia:", interfaceVazia)	
	interfaceVazia = true
	fmt.Println("Interface vazia:", interfaceVazia)

	// Podemos criar tambem uma lista de interface vazia e armazenar qualquer tipo de valor nela
	lista := []InterfaceVazia{"Olá", 99, 999.33, true}
	fmt.Println("Lista de interface vazia:", lista)
}

func imprimirAceleracao(automovel Automovel) {
	fmt.Println(automovel.aceleracao())
}

type Automovel interface {
	aceleracao() string
}

type Carro struct {
	Modelo string
}

func (c Carro) aceleracao() string {
	return "Carro acelerando..."
}

type Moto struct {
	Modelo string
}

func (m Moto) aceleracao() string {
	return "moto acelerando..."
}

type InterfaceVazia interface{}