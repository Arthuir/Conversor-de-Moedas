package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

var rates = map[string]float64{
	"USD": 0.151,
	"EUR": 0.137,
	"JPY": 16.29,
	"GBP": 0.13,
	"CHF": 0.1402,
	"AUD": 0.2712,
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "Uso: ./convert [valor_em_brl] [moeda_destino]")
		fmt.Fprintln(os.Stderr, "Exemplo: ./convert 10 USD")
		os.Exit(1)
	}

	valueBRL, err := strconv.ParseFloat(os.Args[1], 64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erro: '%s' não é um número válido.\n", os.Args[1])
		os.Exit(1)
	}

	if valueBRL < 0 {
		fmt.Fprintln(os.Stderr, "Erro: o valor em BRL não pode ser negativo.")
		os.Exit(1)
	}

	currency := strings.ToUpper(os.Args[2])

	rate, ok := rates[currency]
	if !ok {
		fmt.Fprintf(os.Stderr, "Erro: moeda '%s' não suportada.\n", os.Args[2])
		fmt.Fprint(os.Stderr, "Moedas disponíveis: ")
		for code := range rates {
			fmt.Fprintf(os.Stderr, "%s ", code)
		}
		fmt.Fprintln(os.Stderr)
		os.Exit(1)
	}

	fmt.Printf("%.2f\n", valueBRL*rate)
}
