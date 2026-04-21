package main

import (
	"calcIMT/calc"
	"fmt"
)

func main() {
	for {
		height := getUserInput("Рост")
		kg := getUserInput("Вес")

		res, err := calc.CalculateImt(height, kg)
		if err != nil {
			fmt.Println(err)
			return
		}
		calc.OutputResult(res)
		if !calc.ChekRepeatCalculator() {
			fmt.Print("Exit")
			break
		}
	}
}

func getUserInput(prompt string) float64 {
	var input float64
	fmt.Print(prompt + ": ")
	fmt.Scanln(&input)
	return input
}
