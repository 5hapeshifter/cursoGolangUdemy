package main // NAO PODEMOS TER NOME DE PACOTES DIFERENTES PARA O MESMO DIRETORIO

import (
	"fmt"
	"time"
	// O Model deve ter a primeira letra maiuscula para ser exportado, senao ficara visivel somente no proprio pacote
	// o 'model' eh um alias atribuido ao pacote 'model' para que possamos acessar os tipos e funcoes do pacote 'model' sem precisar digitar o caminho completo
	model "cursogolangudemy/Cap8StructEMod/model" 
)

func main() {
	fmt.Println("Iniciando o programa...")

	endereco := model.Endereco {
		Rua : "Rua X",
		Numero : 15,
		Cidade : "Campo Grande",
	}

	pessoa := model.Pessoa {
		Nome : "Suleiman",
		Endereco : endereco,
		DataDeNascimento : time.Date(1988, 9, 9, 0, 0, 0, 0, time.Local),
	}

	fmt.Println("Pessoa:", pessoa)
	fmt.Println("Pessoa - Nome:", pessoa.Nome)
	fmt.Println("Pessoa - Endereco:", pessoa.Endereco)
	fmt.Println("Pessoa - Endereco - Rua:", pessoa.Endereco.Rua)

	// Usando func
	//idade := model.CalculaIdade(pessoa)

	// usando metodo - utilizado geralemente quando queremos acessar os dados/logica do proprio objeto
	idade := pessoa.GetIdade()
	fmt.Println("Pessoa - Idade:", idade)

	pessoa.AtualizarNome("Suleiman Diverio Sallum")
	fmt.Println("Nome atualizado:", pessoa.Nome)


	// Heranca
	carro := model.Carro {
		Automovel: model.Automovel {
			Ano: 2020,
			Placa: "ABC-1234",
			Modelo: "Dodge Viper",
		},
		QuantidadeDePortas: 4,
		Potencia: 120,
		PossuiArCondicionado: true,
	}

	fmt.Println("Automovel:", carro)
	fmt.Println("Imprimindo a propriedade 'modelo' do type Automovel: ", carro.Modelo)
}