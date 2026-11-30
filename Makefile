.PHONY: unit e2e test

unit:
	go test ./output/... ./input/... ./internal/...

e2e:
	cd e2e && go test -v -timeout 15m ./...

test: unit e2e
