.PHONY: build demo clean

# Variables
ENGINE_BIN=hotreload
TEST_DIR=./testserver
SERVER_BIN=./app

# Builds the Hot Reload Engine CLI tool
build:
	@echo ">> Building Hot Reload Engine..."
	go build -o $(ENGINE_BIN) .
	@echo ">> Build complete: ./$(ENGINE_BIN)"

# Runs the engine against your testserver
demo: build
	@echo ">> Starting Demo..."
	./$(ENGINE_BIN) --root $(TEST_DIR) --build "go build -o $(SERVER_BIN) ." --exec "$(SERVER_BIN)"

# Cleans up the compiled binaries
clean:
	@echo ">> Cleaning up binaries..."
	rm -f $(ENGINE_BIN)
	rm -f $(TEST_DIR)/app
	@echo ">> Clean complete."