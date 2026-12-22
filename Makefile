.PHONY: build test vet fmt cover bench check demo run web-install web-build web-test py-test clean

build:
	mkdir -p bin
	CGO_ENABLED=0 go build -o bin/evoterra ./cmd/evoterra

test:
	go test ./...

vet:
	go vet ./...

cover:
	go test ./... -coverpkg=./... -coverprofile=coverage.out
	go tool cover -func=coverage.out | tail -n 1

bench:
	go test ./internal/simulation/ ./internal/api/ -run '^$$' -bench . -benchtime 200x

check:
	./scripts/check.sh

web-test:
	cd web && npm test

py-test:
	python3 -m unittest discover -s tools/analysis -v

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
