package model

// Se a primeira letra do type for maiuscula, ele sera exportado e visivel fora do pacote, senao sera visivel somente no proprio pacote
type Endereco struct {
	// Os campos devem ter a primeira letra maiuscula para serem exportados, senao ficara visivel somente no proprio pacote
	Rua    string
	Numero int
	Cidade string
}
