package model

import "time"

type Pessoa struct {
	Nome             string
	Endereco         Endereco
	DataDeNascimento time.Time
}

// Metodo em golang eh uma funcao que tem um receptor, ou seja, ela esta associada a um tipo especifico, nesse caso o tipo Pessoa
// O metodo tem a palavra reservada 'func' seguida dos parametros que o metodo recebe, depois do nome do metodo, e por fim o tipo que o metodo retorna, nesse caso um int
func (pessoa Pessoa) GetIdade() int {
	anoDeNascimento := pessoa.DataDeNascimento.Year()
	anoAtual := time.Now().Year()
	return anoAtual - anoDeNascimento
}

// A fucnao deve ter a primeira letra maiuscula para ser exportada e visivel fora do pacote, senao ficara visivel somente no proprio pacote
func CalculaIdade(pessoa Pessoa) int {
	anoDeNascimento := pessoa.DataDeNascimento.Year()
	anoAtual := time.Now().Year()
	return anoAtual - anoDeNascimento
}

/*
	Toda vez que utilizar metodo para atualizar uma informacao dentro de uma struct, temos que uritlizar
	o ponteiro da struct, senao a informacao nao sera atualizada, pois o metodo estara trabalhando com 
	uma copia (sempre iniciada quando o metodo recebe algo por parametro) da struct e nao com
	a struct original
*/
func (pessoa *Pessoa) AtualizarNome(novoNome string) {
	pessoa.Nome = novoNome
}
