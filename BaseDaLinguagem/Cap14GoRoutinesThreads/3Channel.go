package main

import (
	"fmt"
	"time"
)

/*
	Em golang temos uma funcionalidade que se chama channel, entao passaremos umm dado por um canal
	para um receptor do outro lado
*/
func main () {

	/* criando um channel
		Toda vez que tenho uma escrita em um canal, eu travo esse canal, entao nao temos problema de
		concorrencia e os dados serao escritos em sequencia, pq so uma go routine pode escrever no canal
		as outras go routines esperam
	*/
	// channel nao buferizado, envia um dado e ja recebe o dado do outro lado
	// channel := make(chan int)

	// channel buferizado, envia tudo primeiro e depois recebe tudo
	channel := make(chan int,100) 
	go setList(channel)

	// valor := <- channel // aqui estamos recebendo o valor canal 'channel'
	for v := range channel {
		fmt.Println("Recebendo: ", v)
		time.Sleep(time.Second)
	}
}

/* podemos definir se o metodo eh recebe ou envia por um canal
	se utilizarmos a seta apontando para a variavel, esse metodo recebe mensagens pelo canal, 
	no entanto, se a seta estiver apontando para a variavel, esse metodo escreve no canal

	recebe do canal: (channel <- chan int )
	envia para o canal: (channel chan <- int )
*/
func setList (channel chan <- int ) {
	for i := 0; i < 100; i++ {
		channel <- i // aqui a instrucao eh que estamos atribuindo o i no canal 'channel'
		fmt.Println("Enviando: ", i)
	}

	close(channel)
}