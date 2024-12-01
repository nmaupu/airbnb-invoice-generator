package main

import (
	"github.com/nmaupu/airbnb-invoice-generator/cli"
)

func main() {
	// if err := generator.OutputFile("output.pdf"); err != nil {
	// 	panic(err)
	// }
	cli.Execute()
}
