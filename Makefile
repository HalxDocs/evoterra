.PHONY: build test vet fmt demo run web-install web-build clean

build:
	mkdir -p bin
	CGO_ENABLED=0 go build -o bin/evoterra ./cmd/evoterra

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -w cmd internal

demo:
	go run ./cmd/evoterra demo --seed 481029 --ticks 500 --preset balanced-meadow

run: build
	./bin/evoterra serve

web-install:
	cd web && npm install

web-build:
	cd web && npm install --silent && npm run build

clean:
	rm -rf bin web/dist web/node_modules
