.PHONY: build

build:
	sam build

build-AuthorizerFunction:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o bootstrap ./cmd/authorizer/main.go
	cp ./bootstrap $(ARTIFACTS_DIR)/.

local-invoke:
	sam local invoke AuthorizerFunction --event events/event.json --env-vars env.json

deploy:
	sam deploy --guided
