build-IndexerFunction:
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o bootstrap ./cmd/indexer/main.go
	cp ./bootstrap $(ARTIFACTS_DIR)/.

build-SearchFunction:
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o bootstrap ./cmd/search/main.go
	cp ./bootstrap $(ARTIFACTS_DIR)/.

run-simulator:
	go run cmd/simulator/main.go
