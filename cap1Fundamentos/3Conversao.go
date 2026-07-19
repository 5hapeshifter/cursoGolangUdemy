package main

import "fmt"
import "strconv"

func main() {

	var numero int = 127
	var numeroInt8 int8 = int8(numero)                // aqui fizemos o cast para converter o int para int8
	var int8ParaFloat32 float32 = float32(numeroInt8) // aqui fizemos o cast para converter o int8 para float32
	var numeroFloat32 float32 = 10.50
	var pontoFlutuanteParaInteiro int = int(numeroFloat32) // aqui fizemos o cast para converter o float32 para int

	fmt.Println("Numero:", numero)
	fmt.Println("NumeroInt8:", numeroInt8)
	fmt.Println("Int8ParaFloat32:", int8ParaFloat32)
	fmt.Println("NumeroFloat32:", numeroFloat32)
	fmt.Println("PontoFlutuanteParaInteiro:", pontoFlutuanteParaInteiro)

	numeroString1 := "123"
	numeroString2 := "4.56"
	booleanString3 := "true"

	// utilizando o _ para ignorar o erro retornado pelas funções de conversão
	numeroConvertido1, _ := strconv.Atoi(numeroString1)
	numeroConvertido2, _ := strconv.ParseFloat(numeroString2, 64)
	booleanConvertido3, _ := strconv.ParseBool(booleanString3)
	// captando o erro retornado pela função de conversão
	booleanErrado, err := strconv.ParseBool("naoEhBoolean")

	fmt.Println("NumeroConvertido1:", numeroConvertido1)
	fmt.Println("NumeroConvertido2:", numeroConvertido2)
	fmt.Println("BooleanConvertido3:", booleanConvertido3)
	fmt.Println("BooleanErrado:", booleanErrado)
	if err != nil {
		fmt.Println("Erro ao converter booleano:", err)
	}

	// para descobrir o tipo de uma variavel, podemos utilizar o %T no Printf
	fmt.Printf("NumeroConvertido1: %T\n", numeroConvertido1)
	fmt.Printf("NumeroConvertido2: %T\n", numeroConvertido2)
	fmt.Printf("BooleanConvertido3: %T\n", booleanConvertido3)
	fmt.Printf("BooleanErrado: %T\n", booleanErrado)
}
