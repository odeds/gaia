.PHONY: run shots

run:
	@echo "Running game..."
	@go run cmd/main.go

# Screenshots along both levels, for checking layout without playing.
shots:
	@go run ./cmd/shots -out shots
