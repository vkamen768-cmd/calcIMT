package calc

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

func CalculateImt(height, kg float64) (float64, error) {
	if height < 0 || kg < 0 {
		return 0, errors.New("не указан вес или рост")
	}
	const IMTPower = 2
	IMT := kg / math.Pow(height/100, IMTPower)
	return IMT, nil
}

func OutputResult(imt float64) {
	switch {
	case imt < 16:
		fmt.Printf("%.2f ==> сильный дифицит массы тела\n", imt)
	case imt < 18.5:
		fmt.Printf("%.2f ==> дифицит массы тела\n", imt)
	case imt < 25:
		fmt.Printf("%.2f ==> норма\n", imt)
	case imt < 30:
		fmt.Printf("%.2f ==> избыточная масса\n", imt)
	default:
		fmt.Println("Степень ожирения")
	}
}

func ChekRepeatCalculator() bool {
	var check string
	fmt.Print("Хотите сделать еще расчет: ")
	fmt.Scan(&check)
	if strings.ToLower(check) == "y" {
		return true
	}
	return false
}
