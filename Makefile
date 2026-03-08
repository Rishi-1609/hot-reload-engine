.PHONY: build demo clean install uninstall test

# Variables
ENGINE_BIN=hotreload
TEST_DIR=./testserver
SERVER_BIN=./app

# Builds the Hot Reload Engine CLI tool
build:
	@echo ">> Building Hot Reload Engine..."
	go build -ldflags="-w -s" -o $(ENGINE_BIN) .
	@echo ">> Build complete: ./$(ENGINE_BIN)"

# Runs the engine against testserver
demo: build
	@echo ">> Starting Demo..."
	./$(ENGINE_BIN) --root $(TEST_DIR) --build "go build -o $(SERVER_BIN) ." --exec "$(SERVER_BIN)"

# Installs the binary globally 
install: build
	@echo ">> Installing $(ENGINE_BIN) globally..."
	sudo cp $(ENGINE_BIN) /usr/local/bin/
	@echo ">> Install complete! You can now use 'hotreload' anywhere."

# Removes the global binary
uninstall:
	@echo ">> Uninstalling $(ENGINE_BIN)..."
	sudo rm -f /usr/local/bin/$(ENGINE_BIN)
	@echo ">> Uninstall complete."

# Runs table-driven tests
test:
	@echo ">> Running tests..."
	go test ./... -v

# Cleans up the compiled binaries in the local project
clean:
	@echo ">> Cleaning up binaries..."
	rm -f $(ENGINE_BIN)
	rm -f $(TEST_DIR)/app
	@echo ">> Clean complete."