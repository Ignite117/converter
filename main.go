package main

import (
	"fmt"
	"strconv"
)

const USD_TO_EUR = 0.91
const USD_TO_RUB = 82.83
const EUR_TO_RUB = 1 / USD_TO_EUR * USD_TO_RUB

func getUserInputValut(prev string) string {
	var per string
	for {
		fmt.Scan(&per)
		if prev == per {
			fmt.Println("Одинаковая валюта")
			continue
		}
		if ParseValut(per) {
			break
		}
	}
	return per
}
func getUserInputSum() float64 {
	var sum string
	var sumf float64
	var err error
	for {
		fmt.Scan(&sum)
		sumf, err = strconv.ParseFloat(sum, 64)
		if err == nil && sumf > 0 {
			break
		} else {
			fmt.Println("Невалидная сумма")
		}
	}
	return sumf
}
func ParseValut(Valut string) bool {
	if Valut != "USD" && Valut != "RUB" && Valut != "EUR" {
		fmt.Println("Неверная валюта")
		return false
	}
	return true
}
func calculate(count float64, stValut string, endValut string) float64 {
	USD := map[string]float64{"EUR": 0.91, "RUB": 82.83}
	EUR := map[string]float64{"USD": 1 / USD["EUR"], "RUB": 1 / USD["EUR"] * USD["RUB"]}
	RUB := map[string]float64{"EUR": 1 / EUR["RUB"], "USD": 1 / USD["RUB"]}
	switch {
	case stValut == "USD" && endValut == "EUR":
		return USD["EUR"] * count
	case stValut == "EUR" && endValut == "USD":
		return EUR["USD"] * count
	case stValut == "USD" && endValut == "RUB":
		return USD["RUB"] * count
	case stValut == "RUB" && endValut == "USD":
		return RUB["USD"] * count
	case stValut == "EUR" && endValut == "RUB":
		return EUR["RUB"] * count
	case stValut == "RUB" && endValut == "EUR":
		return RUB["EUR"] * count
	}
	return 0.0
}
func main() {
	var count float64
	var stValut, endValut string
	for {
		fmt.Println("Исходная валюта(USD/RUB/EUR):")
		stValut = getUserInputValut("")
		fmt.Println("Сумма денег:")
		count = getUserInputSum()
		fmt.Println("Итоговая валюта(USD/RUB/EUR):")
		endValut = getUserInputValut(stValut)
		fmt.Println("Итог:")
		total := calculate(count, stValut, endValut)
		fmt.Println(total)

	}
}
