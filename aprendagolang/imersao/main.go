package main

import "fmt"

type Pessoa struct {
	Nome      string
	Idade     uint8
	Documento string
	Endereco  string
	CEP       string
}

var nome string = "Tonho"

func main() {
	nome = "Tonhcao"
	fmt.Println(nome)
	fmt.Println("========")
	show()
}

func show() {
	fmt.Println(nome)
}
