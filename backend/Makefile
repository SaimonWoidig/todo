.PHONY: build clean openapi

build:
	go build -o dist/server .

clean:
	rm -rf dist/

openapi:
	go tool oapi-codegen -config oapi-codegen-config.yaml ../openapi.yaml
