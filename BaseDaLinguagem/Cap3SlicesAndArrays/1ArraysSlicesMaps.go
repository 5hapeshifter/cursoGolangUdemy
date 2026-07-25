package main

import "fmt"

func main() {

	/*
		Diferenca entre Array e Slice
		Array: tamanho fixo, precisa definir o tamanho na criacao, nao pode ser alterado
			Exemplo: var array [5]int = [5]int{1,2,3,4,5}
			Definimos o tamanho do array, ele nao pode crescer ou diminuir dinamicamente
		Slice: tamanho dinamico, pode ser alterado, podemos adicionar e remover elementos
			Exemplo: var slice []int = []int{1,2,3,4,5}
			Nao definimos o tamanho do slice, ele pode crescer e diminuir dinamicamente

		O array eh muito mais performatico, porem o slice eh mais flexivel, podemos adicionar e remover elementos dinamicamente
		Quando fazemos um append no slice, ele cria um novo array com o tamanho do slice + 1 e copia os elementos do slice para 
			o novo array, e adiciona o novo elemento no final do array, e retorna o novo slice com o novo array.
	*/
	arrayExemplo := [3]int{1,2,3}
	fmt.Println("Array: ", arrayExemplo)
	// arrayExemplo = append(arrayExemplo, 4) // nao podemos adicionar elementos a um array, vai dar erro


	lista := []int{4,9,6,7}
	lista = append(lista, 8)
	fmt.Println("Lista: ", lista)

	for i := 0; i < len(lista); i++ {
		fmt.Printf("Posicao: %d, valor: %d\n", i, lista[i])
	}

	listaDeStrings := []string {"golang", "c#", "java", "python"}

	for i := 0; i < len(listaDeStrings); i++ {
		fmt.Printf("Posicao: %d, valor: %s\n", i, listaDeStrings[i])
	}

	// Forma de criar lista vazia
	listaVazia := make([]int, 1)
	fmt.Printf("Lista Vazia: %v\n", listaVazia)

	listaVazia = append(listaVazia, 1)
	listaVazia = append(listaVazia, 2)
	listaVazia = append(listaVazia, 3)

	fmt.Printf("Lista Vazia com valores: %v\n", listaVazia)

	// Aparece o 0 porque a lista foi criada com tamanho 1 e não atribuimos valor para a variavel criada
	for i := 0; i < len(listaVazia); i++ {
		fmt.Printf("Lista Vazia - Posicao: %d, valor: %d\n", i, listaVazia[i])
	}

	// Sublistas/Slices
	listaParaSublista := []int{2,10,9,4,5,8,1,3}
	listMenorQueCinco := make([]int, 0)

	for i := 0; i < len(listaParaSublista); i++ {
		if(listaParaSublista[i] < 5) {
			listMenorQueCinco = append(listMenorQueCinco, listaParaSublista[i])
		}
	}

	fmt.Printf("Lista com valores menores que 5: %v\n", listMenorQueCinco)

	// slices a partir de uma posicao de uma lista
	slice := listaParaSublista[:3] // somente os 3 primeiros itens
	fmt.Printf("Slice com os 3 primeiros itens: %v\n", slice)

	slice2 := listaParaSublista[3:] // somente a partir do 4o item
	fmt.Printf("Slice com os itens a partir do 4o: %v\n", slice2)

	ultimoItem := listaParaSublista[len(listaParaSublista)-1] // ultimo item da lista
	fmt.Printf("Ultimo item da lista: %v\n", ultimoItem)

	// Trabalhando com Maps

	mapExemplo := map[string]int{"SP": 10000000, "RJ": 5000000, "MG": 3000000}

	fmt.Printf("Map Exemplo: %v\n", mapExemplo)

	// Adicionando um novo item no map
	mapExemplo["ES"] = 2000000
	fmt.Printf("Map Exemplo com ES: %v\n", mapExemplo)

	// atualizando uma chave
	mapExemplo["SP"] = 16000000
	fmt.Printf("Map Exemplo com SP atualizado: %v\n", mapExemplo)

	//verificando se uma chave existe no map
	// Sempre que estamos verificando se uma chave existe, recebemos dois valores, 
	// o valor da chave e um booleano que indica se a chave existe ou não
	// valor, existe := mapExemplo["SC"] // exemplo com variavel
	if valor, existe := mapExemplo["SC"]; existe { // exemplo direto no if, meio ruim de ler
		fmt.Printf("Valor: %v\n", valor)
	} else {
		fmt.Printf("Chave existe no map? %v, valor: %v\n", existe, valor)
	}

	// exemplo de for para o map, seria o Range do Java, porem o range do GoLang retorna dois valores, a chave e o valor
	for chave, valor := range mapExemplo {
		fmt.Printf("Chave: %v, Valor: %v\n", chave, valor)
	}

	// exemplo de delecao
	delete(mapExemplo, "RJ")
	fmt.Print(mapExemplo)
}