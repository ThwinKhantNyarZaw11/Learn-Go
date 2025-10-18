package main

import (
	"fmt"
	"math"
)

func Investment() {
	const inflationRate = 2.5
	var investmentAmount float64
	var expectedReturnRate float64
	var years float64

	fmt.Println("Enter the investment amount:")
	fmt.Scan(&investmentAmount)

	fmt.Println("Enter the expected return rate:")
	fmt.Scan(&expectedReturnRate)

	fmt.Println("Enter the number of years:")
	fmt.Scan(&years)

	futureValue := investmentAmount * math.Pow((1+expectedReturnRate/100), years)
	futureRealValue := futureValue / math.Pow((1+inflationRate/100), years)

	fmt.Println("Future Value of Investment:", futureValue)
	fmt.Println("Future Real Value of Investment:", futureRealValue)
}
