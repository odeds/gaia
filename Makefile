.PHONY: run shots web

run:
	@echo "Running game..."
	@go run cmd/main.go

# Screenshots along both levels, for checking layout without playing.
shots:
	@go run ./cmd/shots -out shots

# Build the browser game and its static PWA shell into dist/.
web:
	@mkdir -p dist
	@cp -R web/. dist/
	@mkdir -p dist/fonts
	@cp assets/fonts/Fredoka.ttf assets/fonts/OFL.txt dist/fonts/
	@cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" dist/wasm_exec.js
	@GOOS=js GOARCH=wasm go build -o dist/gaia.wasm ./cmd
