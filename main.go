package main

import (
	"fmt"
	"strconv"
)

const USD_TO_EUR = 0.91
const USD_TO_RUB = 82.83
const EUR_TO_RUB = 1 / USD_TO_EUR * USD_TO_RUB

func getUserInputValut(prev string, KURS *map[string]map[string]float64) string {
	var per string
	for {
		fmt.Scan(&per)
		if prev == per {
			fmt.Println("Одинаковая валюта")
			continue
		}
		if ParseValut(per, KURS) {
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
func ParseValut(Valut string, KURS *map[string]map[string]float64) bool {
	_, ok := (*KURS)[Valut]
	if !ok {
		fmt.Println("Неверная валюта")
		return false
	}
	return true
}
func calculate(count float64, stValut string, endValut string, KURS *map[string]map[string]float64) float64 {
	return (*KURS)[stValut][endValut] * count
}
func main() {
	var KURS = map[string]map[string]float64{"USD": {"EUR": 0.91, "RUB": 82.83}, "EUR": {"USD": 1 / USD_TO_EUR, "RUB": EUR_TO_RUB}, "RUB": {"EUR": 1 / EUR_TO_RUB, "USD": 1 / USD_TO_RUB}}
	var count float64
	var stValut, endValut string
	for {
		fmt.Println("Исходная валюта(USD/RUB/EUR):")
		stValut = getUserInputValut("", &KURS)
		fmt.Println("Сумма денег:")
		count = getUserInputSum()
		fmt.Println("Итоговая валюта(USD/RUB/EUR):")
		endValut = getUserInputValut(stValut, &KURS)
		fmt.Println("Итог:")
		total := calculate(count, stValut, endValut, &KURS)
		fmt.Println(total)

	}
}
