package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	args := os.Args

	if len(args) != 3 {
		fmt.Println("Uso correto: ./convert [valor_em_brl] [moeda_destino]")
		os.Exit(1)
	}

	valor, err := strconv.ParseFloat(args[1], 64)
	if err != nil {
		fmt.Println("Valor inválido. Certifique-se de inserir um número válido para o valor em BRL.")
		os.Exit(1)
	}

	moedaDestino := strings.ToUpper(args[2])

	taxas := map[string]float64{
		"USD": 0.151, "EUR": 0.137, "JPY": 16.29,
		"GBP": 0.13, "CHF": 0.1402, "AUD": 0.2712,
		"CAD": 0.2374, "CNY": 1.251, "HKD": 1.326,
		"NZD": 0.2922, "SEK": 1.655, "NOK": 1.806,
		"DKK": 1.122, "SGD": 0.2249, "KRW": 242.97,
		"ZAR": 3.239, "MXN": 3.454, "INR": 14.71,
		"ILS": 0.63, "THB": 5.74, "IDR": 2875.0,
		"MYR": 0.754, "PHP": 9.74, "PLN": 0.644,
		"CZK": 3.77, "HUF": 61.59, "TRY": 6.49,
		"BGN": 0.293, "RON": 0.746,
	}

	taxa, ok := taxas[moedaDestino]
	if !ok {
		fmt.Printf("Moeda destino '%s' não suportada.\n", moedaDestino)
		os.Exit(1)
	}

	valorConvertido := valor * taxa

	fmt.Printf("%.2f\n", valorConvertido)
}
