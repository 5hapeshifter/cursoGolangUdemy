package main // NAO PODEMOS TER NOME DE PACOTES DIFERENTES PARA O MESMO DIRETORIO

import (
	"fmt"
	// O Model deve ter a primeira letra maiuscula para ser exportado, senao ficara visivel somente no proprio pacote
	"cursogolangudemy/Cap8StructEMod/model"
)

func main() {
	fmt.Println("Iniciando o programa...")

	endereco := model.Endereco {
		Rua : "Rua X",
		Numero : 15,
		Cidade : "Campo Grande",
	}

	fmt.Println("Endereco:", endereco)
	fmt.Println("Endereco - Rua:", endereco.Rua)
	fmt.Println("Endereco - Numero:", endereco.Numero)
	fmt.Println("Endereco - Cidade:", endereco.Cidade)
}