.PHONY: test cover gen-mocks check-arch check-windows

test:
	go test ./...

cover:
	go test -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out

gen-mocks:
	go generate ./...

check-arch:
	node scripts/check-arch.mjs
	node scripts/check-comments.mjs
	node scripts/check-file-size.mjs
	go run ./scripts/commentscan -strict
	go vet ./...
	go test ./internal/platform/archtest/...

check-windows:
	GOOS=windows CGO_ENABLED=0 go vet ./...
