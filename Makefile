build:
	go build ./...

docs:
	go generate ./main.go

install: build
	go install ./...

testacc:
	TF_ACC=1 go test ./... -v -timeout 120m

VERSION ?= 0.0.0
BINARY = terraform-provider-borgbase_v$(VERSION)
PACKAGE = terraform-provider-borgbase_$(VERSION)_linux_amd64.zip

package:
	mkdir -p dist
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -mod=readonly -trimpath -ldflags "-s -w -X main.version=$(VERSION)" -o dist/$(BINARY) .
	cd dist && zip -X $(PACKAGE) $(BINARY)
	cd dist && sha256sum $(PACKAGE) > $(PACKAGE).sha256

.PHONY: build docs install testacc package
