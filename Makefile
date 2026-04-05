.PHONY: build run setup-db test clean

build:
	go build -o go-batch cmd/server/main.go

run: build
	./go-batch

setup-db:
	go run scripts/create_db.go

test:
	go test ./... -v

clean:
	rm -f go-batch
