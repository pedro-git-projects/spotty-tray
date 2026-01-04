.PHONY: all build install clean release test lint

BINARY_NAME := spotty-tray
INSTALL_PATH := /usr/local/bin
MAIN_PATH := ./src

all: build

build:
	go build -o $(BINARY_NAME) $(MAIN_PATH)

release:
	go build -ldflags="-s -w" -o $(BINARY_NAME) $(MAIN_PATH)

install: release
	sudo install -Dm755 $(BINARY_NAME) $(INSTALL_PATH)/$(BINARY_NAME)

uninstall:
	sudo rm -f $(INSTALL_PATH)/$(BINARY_NAME)
	rm -f ~/.config/autostart/spotify-tray.desktop

clean:
	rm -f $(BINARY_NAME)
	go clean

test:
	go test ./...

lint:
	go vet ./...
	@which golangci-lint > /dev/null && golangci-lint run || echo "golangci-lint not installed, skipping"

# Development helpers
run: build
	./$(BINARY_NAME)

run-no-launch: build
	./$(BINARY_NAME) -n
