package main

import (
	"fmt"
	"sync"
	"time"
)

/*
	Tudo em golang eh uma go routine, ou seja, uma thread
	So de colocar a palavra reservada "go" antes da chamada da funcao, a funcao sera executada
	em uma go routine, ou seja, em uma thread separada, nao esperamos essa thread terminar
	para continuar a execucao do programa, o que pode gerar resultados inesperados, como por
	exemplo, a funcao main terminar antes das go routines terminarem, e assim nao imprimindo
	nada na tela.
*/
func main() {

	/*
		se colocarmos um numero pequeno nesse for, como 10, por exemplo, a funcao main vai terminar 
		antes das go routines terminarem, e assim nao imprimindo nada na tela, mas se colocarmos 
		um numero maior como 1000, veremos alguns numeros sendo exibidos fora de ordem, tendo em 
		vista que as go routines estao sendo executadas em threads separadas, e assim nao temos 
		controle de qual thread vai terminar primeiro.
	*/
	// for i := 0; i < 5; i++ {
	// 	go showMessage(strconv.Itoa(i))
	// }

	// mais testes de estudos
	// Esse wg sync.WaitGroup e wg.Add(3) serve para esperar as go routines terminarem antes de 
	// terminar a funcao main
	var wg sync.WaitGroup
	wg.Add(3)

	// Aqui passamos a referencia para que todos usem o mesmo wg, senao teremos um deadlock
	go callDataBase(&wg)
	go callApi(&wg)
	go processInternal(&wg)

	wg.Wait() // espera ate todas as tarefas serem executadas para finalizar o wg
}

func showMessage(message string) {
	fmt.Println(message)
} 

func callDataBase (wg *sync.WaitGroup) {
	time.Sleep(1 * time.Second)
	fmt.Println("Finalizado callDatabase")
	wg.Done() // precisamos avisar o grupo que a task foi finalizada
	// time.Sleep(1 * time.Second) // Nao funciona, pq ele nao sabe quando outro processo terminou
}

func callApi (wg *sync.WaitGroup) {
	time.Sleep(2 * time.Second)
	fmt.Println("Finalizado callApi")
	wg.Done()
	// time.Sleep(1 * time.Second)
}

func processInternal (wg *sync.WaitGroup) {
	time.Sleep(1 * time.Second)
	fmt.Println("Finalizado processInternal")
	wg.Done()
	// time.Sleep(1 * time.Second)
}