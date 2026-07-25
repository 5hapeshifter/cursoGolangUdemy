package main

import "fmt"

func main() {

	/*
		Integers & Characters
		int8 / uint8 / byte: 1 byte (8 bits)
		int16 / uint16: 2 bytes (16 bits)
		int32 / uint32 / rune: 4 bytes (32 bits)
		int64 / uint64: 8 bytes (64 bits)
		Floating-Point & Complex Numbers
		float32: 4 bytes (32 bits)
		float64: 8 bytes (64 bits)
		complex64: 8 bytes (Contains two float32 values)
		complex128: 16 bytes (Contains two float64 values)
		Miscellaneous 
		Basic Typesbool: 1 byte
	*/

	var verdadeOuFalso bool = true
	//verdadeOuFalso = null // nao podemos atribuir null para uma variavel do tipo bool

	var peso int = 10
	// nao podemos atribuir uma String para uma variavel do tipo int
	var mensagem string = "agora pode"

	// Criando variavei com atribuição de valor e definindo o tipo por inferencia
	mensagemTipoDefinidoPorInferencia := "agora pode"
	numeroDefinidoPorInferencia := 10
	numeroDefinidoPorInferencia2 := 10.3

	// nao podemos alterar a tipagem de uma variavel, mas podemos atribuir um novo valor
	//peso = "errado"
	//peso = 91.3 tambem nao pode atribuir float para uma variavel do tipo int

	fmt.Println(verdadeOuFalso)
	fmt.Println(mensagemTipoDefinidoPorInferencia)
	fmt.Println(numeroDefinidoPorInferencia)
	fmt.Println(numeroDefinidoPorInferencia2)
	fmt.Println(peso)
	fmt.Println(mensagem)

	// exemplo de variaveis criadas sem inicializacao de valor
	var variavelSemValorInicializado string
	var intExemplo int
	var floatExemplo float64
	var boolExemplo bool

	fmt.Println(variavelSemValorInicializado) // vai imprimir uma string vazia
	fmt.Println(intExemplo)
	fmt.Println(floatExemplo)
	fmt.Println(boolExemplo)

	// variavel constaante, equivale ao final em java, nao podemos alterar o valor, uma vez que foi atribuido
	const constanteExemplo string = "constante"
	//constanteExemplo = "constante2" // nao da

	// nao permitido criar uma constante com inferencia de tipo, precisa definir o tipo
	// const constanteExemplo2 := "constante2"

	fmt.Println(constanteExemplo)

}
