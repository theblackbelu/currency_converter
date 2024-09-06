.PHONY: build run clean interactive

build:
	go build -o currency-converter .

run: build
	./currency-converter $(ARGS)

interactive:
	go run main.go converter.go

clean:
	rm -f currency-converter