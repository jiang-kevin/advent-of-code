YEAR ?= 2026
DAY  ?= 01
DIR  := $(YEAR)/day$(shell printf '%02d' $$((10#$(DAY))))

.PHONY: new run test fmt vet

new:
	./scripts/new.sh $(DAY) $(YEAR)

run:
	cd $(DIR) && go run .

test:
	go test -v ./$(DIR)/...

fmt:
	gofmt -l -w .

vet:
	go vet ./...
