BIN := go-be-productive

.PHONY: build run clean install

build:
	go build -o $(BIN) .

run: build
	./$(BIN)

install:
	go install .

clean:
	rm -f $(BIN)
