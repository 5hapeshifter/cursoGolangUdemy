package main

import (
	"fmt"
	"sync"
	// "sync"
	"time"
)

func main () {
	// var wg sync.WaitGroup

	/* Com esse objeto, podemos fazer um lock em determinado ponto do codigo, para que somente uma
		go routine utilize o trecho do codigo marcado para nao termos problema de concorrencia
	*/
	var m sync.Mutex
	i := 0

	for x := 0 ; x < 10000 ; x++ {
		go func () { // func anonima
			m.Lock() // se comentarmos isso, o valor de i começa a variar
			i ++
			m.Unlock() 
		} ()
	}

	time.Sleep(time.Second * 2)
	fmt.Println(i)
}

func ChangeNumber(i *int, newNumber int) {

	*i = newNumber
}