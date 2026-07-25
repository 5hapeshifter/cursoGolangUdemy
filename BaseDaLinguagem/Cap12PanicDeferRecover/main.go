package main

import (
	// "fmt"
	"fmt"
	"os"
)

func main () {
	/*
		Panic: utilizado para indicar que ocorreu um erro grave no programa, geralmente resultando 
		na interrupção da execução, voltado mais para a parte de infraestrutura (Ex: conexao com o 
		banco no start da aplicacao).
	*/
	// _, err := os.Open("arquivo.txt")
	
	// if err != nil {
	// 	panic("Error")
	// }

	/*
		Defer: utilizado para adiar a execução de uma função até que a função que a contém retorne. 
		Isso é útil para garantir que certas ações sejam realizadas, mesmo que ocorra um erro ou um panic.
		O defer sera a ultima funcao a ser executada, mesmo que ocorra um panic, garantindo que o defer seja 
		executado por ultimo.
	*/
	fmt.Println("Iniciando a aplicacao")
	file, err := os.Create("./Cap12PanicDeferRecover/arquivo.txt")
	fmt.Println("Arquivo criado com sucesso")

	defer file.Close(); 
	defer garantindoQueODeferEhExecutadoPorUltimo()
	file.Stat()

	if err != nil {
		panic("Error")
	}
	file.Write([]byte("teste"))
	file.Close()


	/*
		Recover: utilizado para recuperar de um panic e continuar a execução do programa.
		Para isso precisamos criar uma funcao anonima dentro do defer, para que o recover seja 
		chamado antes do defer ser executado.
	*/
	// ReadFile() // se executarmos antes do defer, o recover nao sera chamado, pois o panic sera chamado antes do defer ser executado.
	// defer func() { // 
	// 	if r := recover(); r != nil {
	// 		fmt.Println("Recuperado do panic:", r)
	// 	}
	// }()
	ReadFile()

	fmt.Println("Finalizando a aplicacao")
}

func garantindoQueODeferEhExecutadoPorUltimo() {
	fmt.Println("Executando o defer")
}
// MANIPULACAO DE ERRO GLOBAL NAO EXISTE EM GOLANG, OU SEJA, TEMOS QUE TRATAR O ERRO NA HORA
// com o defer na propria funcao
func ReadFile() {
	defer func() {
	if r := recover(); r != nil {
		fmt.Println("Recuperado do panic:", r)
		}
	}()
	_, err := os.Open("arquivo.txt")
	if err != nil {
		panic("File not found")
	}
}