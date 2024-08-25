package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"time"
)

type ExchangeRates struct {
	Base  string             `json:"base"`
	Rates map[string]float64 `json:"rates"`
	Date  string             `json:"date"`
}

type CurrencyConverter struct {
	rates     map[string]float64
	lastFetch time.Time
}

func main() {
	converter := NewCurrencyConverter()
	
	if len(os.Args) < 4 {
		fmt.Println("Usage: currency-converter <amount> <from_currency> <to_currency>")
		fmt.Println("Example: currency-converter 100 USD EUR")
		return
	}
	
	amount, err := strconv.ParseFloat(os.Args[1], 64)
	if err != nil {
		fmt.Printf("Error: Invalid amount '%s'\n", os.Args[1])
		return
	}
	
	fromCurrency := os.Args[2]
	toCurrency := os.Args[3]
	
	result, err := converter.Convert(amount, fromCurrency, toCurrency)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	
	fmt.Printf("%.2f %s = %.2f %s\n", amount, fromCurrency, result, toCurrency)
}

func NewCurrencyConverter() *CurrencyConverter {
	return &CurrencyConverter{
		rates: make(map[string]float64),
	}
}

func (c *CurrencyConverter) Convert(amount float64, from, to string) (float64, error) {
	// Fetch rates if not available or older than 1 hour
	if len(c.rates) == 0 || time.Since(c.lastFetch) > time.Hour {
		err := c.fetchRates()
		if err != nil {
			return 0, err
		}
	}
	
	fromRate, fromExists := c.rates[from]
	toRate, toExists := c.rates[to]
	
	if !fromExists {
		return 0, fmt.Errorf("currency '%s' not found", from)
	}
	if !toExists {
		return 0, fmt.Errorf("currency '%s' not found", to)
	}
	
	// Convert to base currency (EUR) first, then to target currency
	amountInBase := amount / fromRate
	return amountInBase * toRate, nil
}

func (c *CurrencyConverter) fetchRates() error {
	// Using Frankfurter API (free and no API key required)
	url := "https://api.frankfurter.app/latest"
	
	resp, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("failed to fetch exchange rates: %v", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("API returned status: %s", resp.Status)
	}
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %v", err)
	}
	
	var rates ExchangeRates
	err = json.Unmarshal(body, &rates)
	if err != nil {
		return fmt.Errorf("failed to parse JSON: %v", err)
	}
	
	// Add base currency (EUR) with rate 1.0
	c.rates["EUR"] = 1.0
	for currency, rate := range rates.Rates {
		c.rates[currency] = rate
	}
	
	c.lastFetch = time.Now()
	fmt.Printf("Exchange rates updated (base: %s, date: %s)\n", rates.Base, rates.Date)
	return nil
}