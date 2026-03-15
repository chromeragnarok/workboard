BINARY_NAME = workboard
BUILD_DIR = bin
BINARY_PATH = $(BUILD_DIR)/$(BINARY_NAME)
HOME_BINDIR = $(HOME)/bin
LOCAL_BINDIR = /usr/local/bin
VERSION ?=

LDFLAGS =
ifneq ($(strip $(VERSION)),)
LDFLAGS += -X github.com/chromeragnarok/workboard/internal/version.Build=$(VERSION)
endif

.PHONY: build install install-home install-local uninstall-home uninstall-local

build:
	mkdir -p "$(BUILD_DIR)"
	go build $(if $(strip $(LDFLAGS)),-ldflags "$(LDFLAGS)") -o "$(BINARY_PATH)" ./cmd/workboard
	printf 'built %s/%s\n' "$$(pwd)" "$(BINARY_PATH)"

install:
	printf '%s\n' 'choose an install target: make install-home or sudo make install-local'

install-home:
	test -x "$(BINARY_PATH)" || { printf '%s\n' 'build the binary first with make build'; exit 1; }
	mkdir -p "$(HOME_BINDIR)"
	cp "$(BINARY_PATH)" "$(HOME_BINDIR)/$(BINARY_NAME)"
	chmod 755 "$(HOME_BINDIR)/$(BINARY_NAME)"
	printf 'installed %s\n' "$(HOME_BINDIR)/$(BINARY_NAME)"

install-local:
	test -x "$(BINARY_PATH)" || { printf '%s\n' 'build the binary first with make build'; exit 1; }
	mkdir -p "$(LOCAL_BINDIR)"
	cp "$(BINARY_PATH)" "$(LOCAL_BINDIR)/$(BINARY_NAME)"
	chmod 755 "$(LOCAL_BINDIR)/$(BINARY_NAME)"
	printf 'installed %s\n' "$(LOCAL_BINDIR)/$(BINARY_NAME)"

uninstall-home:
	rm -f "$(HOME_BINDIR)/$(BINARY_NAME)"
	printf 'removed %s\n' "$(HOME_BINDIR)/$(BINARY_NAME)"

uninstall-local:
	rm -f "$(LOCAL_BINDIR)/$(BINARY_NAME)"
	printf 'removed %s\n' "$(LOCAL_BINDIR)/$(BINARY_NAME)"
