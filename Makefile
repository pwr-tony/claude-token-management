.PHONY: all build install install-daemon install-extension install-tools uninstall clean test

# Variables
BINARY_NAME := claude-token-daemon
UPDATE_LIMITS := claude-update-limits
EXTENSION_UUID := claude-tokens@orbita.com
EXTENSION_DIR := $(HOME)/.local/share/gnome-shell/extensions/$(EXTENSION_UUID)
INSTALL_DIR := /usr/local/bin
SYSTEMD_USER_DIR := $(HOME)/.config/systemd/user

all: build

# Build all binaries
build:
	@echo "Building daemon..."
	go build -o $(BINARY_NAME) ./cmd/daemon
	@echo "Building update-limits tool..."
	go build -o $(UPDATE_LIMITS) ./cmd/update-limits

# Install everything
install: install-daemon install-tools install-extension
	@echo "Installation complete!"
	@echo ""
	@echo "Next steps:"
	@echo "1. Start the daemon: systemctl --user start claude-token-manager"
	@echo "2. Enable on login: systemctl --user enable claude-token-manager"
	@echo "3. Restart GNOME Shell (Alt+F2 -> r) or log out/in"
	@echo "4. Enable extension via GNOME Extensions app"

# Install the daemon
install-daemon: build
	@echo "Installing daemon..."
	sudo install -Dm755 $(BINARY_NAME) $(INSTALL_DIR)/$(BINARY_NAME)
	@mkdir -p $(SYSTEMD_USER_DIR)
	@install -Dm644 systemd/claude-token-manager.service $(SYSTEMD_USER_DIR)/claude-token-manager.service
	@systemctl --user daemon-reload
	@echo "Daemon installed!"

# Install CLI tools
install-tools: build
	@echo "Installing CLI tools..."
	sudo install -Dm755 $(UPDATE_LIMITS) $(INSTALL_DIR)/$(UPDATE_LIMITS)
	@echo "CLI tools installed!"

# Install the GNOME extension
install-extension:
	@echo "Installing GNOME extension..."
	@mkdir -p $(EXTENSION_DIR)
	@cp gnome-extension/metadata.json $(EXTENSION_DIR)/
	@cp gnome-extension/extension.js $(EXTENSION_DIR)/
	@cp gnome-extension/stylesheet.css $(EXTENSION_DIR)/
	@mkdir -p $(EXTENSION_DIR)/icons
	@cp gnome-extension/icons/*.svg $(EXTENSION_DIR)/icons/
	@echo "Extension installed to $(EXTENSION_DIR)"
	@echo "Restart GNOME Shell to load the extension"

# Uninstall everything
uninstall:
	@echo "Stopping daemon..."
	-systemctl --user stop claude-token-manager
	-systemctl --user disable claude-token-manager
	@echo "Removing daemon..."
	-sudo rm -f $(INSTALL_DIR)/$(BINARY_NAME)
	-rm -f $(SYSTEMD_USER_DIR)/claude-token-manager.service
	@systemctl --user daemon-reload
	@echo "Removing extension..."
	-rm -rf $(EXTENSION_DIR)
	@echo "Uninstall complete!"

# Clean build artifacts
clean:
	@echo "Cleaning..."
	rm -f $(BINARY_NAME) $(UPDATE_LIMITS)
	rm -rf dist/

# Run tests
test:
	go test -v ./...

# Development: run daemon in foreground
run: build
	./$(BINARY_NAME)

# Development: watch for changes and rebuild
dev:
	@echo "Starting development mode..."
	@while true; do \
		$(MAKE) build; \
		./$(BINARY_NAME) & \
		PID=$$!; \
		inotifywait -r -e modify --include '\.go$$' .; \
		kill $$PID 2>/dev/null; \
	done

# Test D-Bus connection
test-dbus:
	@echo "Testing D-Bus connection..."
	dbus-send --session --dest=com.orbita.ClaudeTokens \
		--print-reply /com/orbita/ClaudeTokens \
		com.orbita.ClaudeTokens.GetStatus

# Show D-Bus properties
show-props:
	@echo "Getting D-Bus properties..."
	dbus-send --session --dest=com.orbita.ClaudeTokens \
		--print-reply /com/orbita/ClaudeTokens \
		org.freedesktop.DBus.Properties.GetAll \
		string:"com.orbita.ClaudeTokens"
