package main

import "github.com/nmaupu/airbnb-invoice-generator/generator"

func main() {
	if err := generator.OutputFile("output.pdf"); err != nil {
		panic(err)
	}
}
