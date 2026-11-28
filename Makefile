.PHONY: build test check run arena tune clean
build:
	mkdir -p bin
	go build -buildvcs=false -trimpath -o bin/snake ./cmd/snake
	go build -buildvcs=false -trimpath -o bin/arena ./cmd/arena
	go build -buildvcs=false -trimpath -o bin/tune ./cmd/tune
test:
	go test ./...
check:
	go vet ./...
	go test -race ./...
run:
	WEIGHTS_FILE=configs/champion.json go run -buildvcs=false ./cmd/snake
arena:
	go run -buildvcs=false ./cmd/arena -games 100 -out results/local-standard.json
tune:
	go run -buildvcs=false ./cmd/tune -iterations 20 -games 40
clean:
	rm -rf bin
