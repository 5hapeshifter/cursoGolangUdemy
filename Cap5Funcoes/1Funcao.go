package main

import "fmt"

// Funcao init() eh uma funcao especial em Go que eh executada antes da funcao main(), e pode ser usada para inicializar variaveis, configurar o ambiente, etc.
func init () {
	fmt.Println("Funcao init() executada antes da funcao main()")
}


var status = "Package Level" // Outer variable

// Toda aplicacao go precisa ter a funcao main, que eh o ponto de entrada da aplicacao, assim como java
func main () {

	ImprimeMensagem("Hello, Go!")

	Soma(10, 20)

	soma, subtracao, multiplicacao, divisao := Operacao(10, 5)
	fmt.Printf("RESULTADOS: Soma: %d, Subtracao: %d, Multiplicacao: %d, Divisao: %d\n", soma, subtracao, multiplicacao, divisao)

	numero, texto, booleano := RetornaValoresDeTiposDiferentes()
	fmt.Printf("Valores de tipos diferentes: int: %d, string: %s, bool: %t\n", numero, texto, booleano)

	soma2, subtracao2, multiplicacao2, divisao2 := OperacaoComRetornoNomeado(10, 5)
	fmt.Printf("RESULTADOS Retorno Nomeado: Soma: %d, Subtracao: %d, Multiplicacao: %d, Divisao: %d\n", soma2, subtracao2, multiplicacao2, divisao2)


	/*
		O escope de uma variavel em Go eh semelhante ao Java, ou seja, uma variavel declarada
		dentro de uma funcao, so pode ser acessada dentro dessa funcao, e nao pode ser acessada fora dela.
		Exemplo:
		func main() {
			var variavel1 int = 10 // variavel1 so pode ser acessada dentro da funcao main
		}
	*/

	// Shadowing happens here via the short declaration operator (:=)
    status := "Function Level" 
    
    fmt.Println(status) // Prints: "Function Level"
    printGlobalStatus()

	 // Outer block scope
    outerVar := "I am outside"

    if true {
        // Inner block scope
        innerVar := "I am inside"
        
        fmt.Println(outerVar) // Works: Inner blocks can read outer variables
        fmt.Println(innerVar) // Works: Local to this block
    }

    fmt.Println(outerVar) // Works
    // fmt.Println(innerVar) // Compilation Error: "undefined: innerVar"
}

func printGlobalStatus() {
    fmt.Println(status) // Prints: "Package Level" (unaffected)
}

func ImprimeMensagem(mensagem string) {
	fmt.Println("Mensagem em uma funcao que imprime uma mensagem: ", mensagem)
}

func Soma(a int, b int) int {
	result := a + b
	fmt.Printf("Soma de %d + %d = %d\n", a, b, result)
	return result
}

/*
	Em Go podemos retornar mais de um valor de uma funcao, diferente de outras linguagens como Java
	Exemplo de funcao que retorna 4 valores, soma, subtracao, multiplicacao e divisao
*/
func Operacao(numero1 int, numero2 int) (int, int, int, int) {
	soma := numero1 + numero2
	subtracao := numero1 - numero2
	multiplicacao := numero1 * numero2
	divisao := numero1 / numero2	

	return soma, subtracao, multiplicacao, divisao
}

// Exemplo de funcao que retorna 4 valores, soma, subtracao, multiplicacao e divisao com retorno nomeado
func OperacaoComRetornoNomeado(numero1 int, numero2 int) (soma int,subtracao int,multiplicacao int,divisao int) { // Retorno nomeado
	soma = numero1 + numero2
	subtracao = numero1 - numero2
	multiplicacao = numero1 * numero2
	divisao = numero1 / numero2	

	return
}

// Tambem podemos retornar valores de tipos diferentes, como int, string e bool em uma mesma funcao
func RetornaValoresDeTiposDiferentes() (int, string, bool) {
	return 10, "Hello, Go!", true
}