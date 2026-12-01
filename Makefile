HOSTNAME  ?= registry.terraform.io
NAMESPACE ?= teameyesoft
NAME      ?= ionosdev
# Local builds: version of the last tag (releases are built by goreleaser, see .github/workflows/release.yml)
VERSION   ?= $(patsubst v%,%,$(shell git describe --tags --abbrev=0 2>/dev/null || echo v0.0.0))
OS_ARCH   ?= $(shell go env GOOS)_$(shell go env GOARCH)

# Implied local mirror, checked by Terraform before the registry (no CLI configuration needed)
PLUGINS_DIR ?= $(HOME)/.terraform.d/plugins
PLATFORMS   ?= linux_amd64 linux_arm64 darwin_amd64 darwin_arm64 windows_amd64

GOBUILD = CGO_ENABLED=0 GOOS=$(word 1,$(subst _, ,$(OS_ARCH))) GOARCH=$(word 2,$(subst _, ,$(OS_ARCH))) \
	go build -trimpath -ldflags "-s -w -X main.version=$(VERSION)"

default: build

build:
	go build -o terraform-provider-$(NAME) .

# Installs the provider in the local mirror (current platform, or OS_ARCH=linux_amd64), e.g. to test before a release
install:
	$(GOBUILD) -o $(PLUGINS_DIR)/$(HOSTNAME)/$(NAMESPACE)/$(NAME)/$(VERSION)/$(OS_ARCH)/terraform-provider-$(NAME)_v$(VERSION) .

# Migration from ionos-developer/ionosdeveloper without state commands (see docs/guides/migration.md): installs this
# provider under the legacy address, for every platform of PLATFORMS, in dist/legacy-plugins
legacy-mirror:
	rm -rf dist/legacy-plugins
	$(foreach p,$(PLATFORMS),$(MAKE) --no-print-directory install-legacy PLUGINS_DIR=$(CURDIR)/dist/legacy-plugins OS_ARCH=$(p) &&) true

install-legacy:
	$(GOBUILD) -o $(PLUGINS_DIR)/$(HOSTNAME)/ionos-developer/ionosdeveloper/0.0.1/$(OS_ARCH)/terraform-provider-ionosdeveloper_v0.0.1 .

# Runs Terraform (from the PATH) against an in-memory fake of the IONOS API: no credentials needed
test:
	TF_ACC=1 go test ./... -count=1 -v

# Enables the git hooks of .githooks (gitleaks secrets scan before each commit, needs gitleaks: brew install gitleaks)
hooks:
	git config core.hooksPath .githooks

fmt:
	gofmt -w .

vet:
	go vet ./...

.PHONY: default build install legacy-mirror install-legacy test hooks fmt vet
