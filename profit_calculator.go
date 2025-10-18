package main

import (
	"fmt"
)

func main() {
	var revenue float64
	var expenses float64
	var taxRate float64

	fmt.Print("Enter the total revenue:")
	fmt.Scan(&revenue)

	fmt.Print("Enter the total expenses:")
	fmt.Scan(&expenses)

	fmt.Print("Enter the tax rate (in percentage):")
	fmt.Scan(&taxRate)

	earningsBeforeTax := revenue - expenses
	earningsAfterTax := earningsBeforeTax * (1 - taxRate/100)
	ratio := earningsBeforeTax / earningsAfterTax

	fmt.Println("Earnings Before Tax:", earningsBeforeTax)
	fmt.Println("Earnings After Tax:", earningsAfterTax)
	fmt.Println("Profitability Ratio (EBT/EAT):", ratio)
}