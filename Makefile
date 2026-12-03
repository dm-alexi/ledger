.PHONY: check

check:
	go test ./... -race
	go vet ./...
	staticcheck ./...
	@files="$$(gofmt -l .)"; \
	if [ -n "$$files" ]; then \
		echo "gofmt errors:"; \
		echo "$$files"; \
		exit 1; \
	fi
