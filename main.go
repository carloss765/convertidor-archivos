package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
)

func main()	{
	inputPath := flag.String("input", "", "Ruta del archivo")
	outputPath := flag.String("output", "", "Ruta del archivo")
	flag.Parse()

	if *inputPath == "" || *outputPath == "" {
		fmt.Println("Error: Debes usar --input y --output")
		return
	}

	if strings.HasSuffix(*inputPath, ".txt") {
		convertTXT(*inputPath, *outputPath)
	} else if strings.HasSuffix(*inputPath, ".csv") {
		convertCSV(*inputPath, *outputPath)
	} else {
		fmt.Println("Error: El archivo de entrada debe ser .txt o .csv")
	}
}

func convertTXT(inputPath, outputPath string) {
	file, err := os.Open(inputPath)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var data []string

	for scanner.Scan() {
		data = append(data, scanner.Text())
	}

	jsonData, err := json.MarshalIndent(data, "", " ")
	if err != nil {
		panic(err)
	}

	err = os.WriteFile(outputPath, jsonData, 0644)
	if err != nil {
		panic(err)
	}

	fmt.Println("TXT convertido a JSON", outputPath)
}

func convertCSV(inputPath, outputPath string) {
	file, err := os.Open(inputPath)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	rows, err := reader.ReadAll()
	if err != nil {
		panic(err)
	}

	headers := rows[0]
	var result []map[string]string{}
	for i, value := range rows {
		item[headers[i]] = value
		result = append(result, item)
	}

	jsonData, err := json.MarshalIndent(result, "", " ")
	if err != nil {
		panic(err)
	}

	err = os.WriteFile(outputPath, jsonData, 0644)
	if err != nil {
		panic(err)
	}

	fmt.Println("CSV convertido a JSON", outputPath)
}
