package main

import "fmt"

func main() {
	course := map[string]float64{
		"USD": 1.0,
		"EUR": 0.92,
		"RUB": 92.0,
		"JPY": 149.0,
	}

	fmt.Println("Конвертер валют")

	var sum float64
	var firstValue, secondValue string

	fmt.Print("Введите сумму: ")
	fmt.Scanln(&sum)

	fmt.Print("Введите исходную валюту (USD, EUR, RUB, JPY): ")
	fmt.Scanln(&firstValue)

	fmt.Print("Введите целевую валюту (USD, EUR, RUB, JPY): ")
	fmt.Scanln(&secondValue)

	couseFirstValue, haveFirst := course[firstValue]
	courseSecondValue, haveSecond := course[secondValue]

	if !haveFirst || !haveSecond {
		fmt.Println("Неизвестная валюта!")
		return
	}

	DollarSum := sum / couseFirstValue
	result := DollarSum * courseSecondValue

	fmt.Printf("\nРезультат: %.2f %s = %.2f %s\n",
		sum, firstValue, result, secondValue)
	fmt.Printf("Курс: 1 %s = %.4f %s\n",
		firstValue, courseSecondValue/couseFirstValue, secondValue)
}
