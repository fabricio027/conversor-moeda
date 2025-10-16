package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func getParams() (string, float64, error) {
	if len(os.Args[1:]) < 2 {
		return "", 0, errors.New("Quantidade de parâmetros inválida")
	}

	valor := os.Args[1]
	valorFloat, err := strconv.ParseFloat(valor, 64)
	if err != nil {
		return "", 0, err
	}
	moeda := strings.ToUpper(os.Args[2])

	return moeda, valorFloat, nil
}

func main() {

	moeda, valorFloat, err := getParams()
	if err != nil {
		panic(err)
	}

	f, err := os.ReadFile("rates.json")
	if err != nil {
		panic(err)
	}

	rates := make(map[string]float64)

	json.Unmarshal(f, &rates)

	if resp, ok := rates[moeda]; ok {
		fmt.Printf("%.2f\n", valorFloat*resp)
	} else {
		fmt.Printf("Moeda: %s não cadastrada no arquivo %q\n", moeda, "rates.json")
	}
}
