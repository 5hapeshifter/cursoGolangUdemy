package model

/*
	A heranca em golang eh feita atraves da composicao, ou seja, uma struct pode ter outra 
	struct como campo, e assim herdando os campos e metodos da struct que ela possui como campo
	nao existe a palavra chave 'extends' como em outras linguagens, mas sim a composicao de structs
*/
type Automovel struct {
	Ano int
	Placa string
	Modelo string
}

type Moto struct {
	Automovel
	Cilindradas int
}

type Carro struct {
	Automovel
	QuantidadeDePortas int
	Potencia int
	PossuiArCondicionado bool
}