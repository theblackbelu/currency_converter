## Currency Converter

A simple Go application for converting between different currencies using current exchange rates.

### Features
- Real-time exchange rates from Frankfurter API
- Command-line interface
- Interactive mode
- Rate caching (refreshes every hour)
- Support for 30+ currencies

### Installation

1. Ensure you have Go installed (version 1.16+)
2. Clone or download the files
3. Build the application:
   ```bash
   go build -o currency-converter .
   ```

### Usage

#### Command Line Mode
```bash
# Basic conversion
./currency-converter 100 USD EUR

# Convert different amounts and currencies
./currency-converter 50 GBP JPY
./currency-converter 1000 CAD AUD
```

#### Interactive Mode
```bash
go run main.go converter.go
```
Or using the Makefile:
```bash
make interactive
```

In interactive mode, you can:
- Enter conversions in format: `amount from_currency to_currency`
- Type `rates` to see available currencies
- Type `quit` or `exit` to leave

### Examples
```
$ ./currency-converter 100 USD EUR
Exchange rates updated (base: EUR, date: 2024-01-15)
100.00 USD = 91.50 EUR

$ ./currency-converter 50 GBP JPY
50.00 GBP = 9425.75 JPY
```

### Available Commands with Makefile
```bash
make build        # Build the binary
make run ARGS="100 USD EUR"  # Run with arguments
make interactive  # Start interactive mode
make clean        # Remove built binary
```

### Supported Currencies
The application supports all major currencies including:
USD, EUR, GBP, JPY, CAD, AUD, CHF, CNY, HKD, and many more.
Type `rates` in interactive mode to see the complete list.

### API
This application uses the Frankfurter API (https://api.frankfurter.app) which is free and doesn't require an API key.

### Error Handling
- Invalid currency codes will show an error
- Network issues will be reported
- Invalid amounts will be caught and reported