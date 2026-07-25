package main

import "fmt"

/*
 Structs são tipos de dados compostos que permitem agrupar variáveis de diferentes tipos sob um mesmo nome.
 Com isso tentamos representar um objeto do mundo real, como por exemplo, um endereço, que possui rua, número e cidade.
*/
type endereco struct {
	rua string
	numero int
	cidade string
}

func main() {
	fmt.Println("Iniciando o programa...")

	endereco := endereco {
		rua : "Rua X",
		numero : 15,
		cidade : "Campo Grande",
	}

	fmt.Println("Endereco:", endereco)
	fmt.Println("Endereco - Rua:", endereco.rua)
	fmt.Println("Endereco - Numero:", endereco.numero)
	fmt.Println("Endereco - Cidade:", endereco.cidade)
}