# okf-go checks its own docs with the tool it builds. The layers order the graph's colors.
LAYERS := intent,spec,product

.PHONY: build test vet docs-viz verify-docs verify

build:
	go build -o bin/okf-go ./cmd/okf-go

test:
	go test ./...

vet:
	go vet ./...

docs-viz: build
	bin/okf-go viz -layers $(LAYERS) docs

verify-docs: build
	bin/okf-go check -strict docs
	bin/okf-go viz -check -layers $(LAYERS) docs

verify: vet test verify-docs
