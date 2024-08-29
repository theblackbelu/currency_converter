package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func RunInteractiveMode(converter *CurrencyConverter) {
	scanner := bufio.NewScanner(os.Stdin)
	
	fmt.Println("=== Currency Converter ===")
	fmt.Println("Enter conversions in format: amount from_currency to_currency")
	fmt.Println("Example: 100 USD EUR")
	fmt.Println("Type 'quit' or 'exit' to leave")
	fmt.Println("Type 'rates' to see available currencies")
	fmt.Println("==========================")
	
	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			break
		}
		
		input := strings.TrimSpace(scanner.Text())
		if input == "quit" || input == "exit" {
			break
		}
		
		if input == "rates" {
			converter.showAvailableCurrencies()
			continue
		}
		
		parts := strings.Fields(input)
		if len(parts) != 3 {
			fmt.Println("Invalid format. Use: amount from_currency to_currency")
			continue
		}
		
		amount, err := strconv.ParseFloat(parts[0], 64)
		if err != nil {
			fmt.Printf("Error: Invalid amount '%s'\n", parts[0])
			continue
		}
		
		fromCurrency := strings.ToUpper(parts[1])
		toCurrency := strings.ToUpper(parts[2])
		
		result, err := converter.Convert(amount, fromCurrency, toCurrency)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			continue
		}
		
		fmt.Printf("%.2f %s = %.2f %s\n", amount, fromCurrency, result, toCurrency)
	}
	
	fmt.Println("Goodbye!")
}

func (c *CurrencyConverter) showAvailableCurrencies() {
	if len(c.rates) == 0 {
		c.fetchRates()
	}
	
	fmt.Println("Available currencies:")
	currencies := make([]string, 0, len(c.rates))
	for currency := range c.rates {
		currencies = append(currencies, currency)
	}
	
	// Display in columns for better readability
	for i, currency := range currencies {
		if i > 0 && i%8 == 0 {
			fmt.Println()
		}
		fmt.Printf("%-6s", currency)
	}
	fmt.Println()
}