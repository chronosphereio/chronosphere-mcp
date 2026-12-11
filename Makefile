tools_bin_path            := $(abspath ./_tools/bin)
server_bin_path           := $(abspath ./bin/chronomcp)

CONFIG_FILE ?= config.http.yaml
LDFLAGS ?= -ldflags="-X github.com/chronosphereio/chronosphere-mcp/pkg/version.Version=$(shell git describe --tags --always --dirty) -X github.com/chronosphereio/chronosphere-mcp/pkg/version.BuildDate=$(shell date -u +%Y-%m-%dT%H:%M:%SZ) -X github.com/chronosphereio/chronosphere-mcp/pkg/version.GitCommit=$(shell git rev-parse HEAD)"

.PHONY: install-tools
install-tools: go-version-check
	cd tools && GOBIN=$(tools_bin_path) go install  github.com/go-swagger/go-swagger/cmd/swagger  github.com/golangci/golangci-lint/cmd/golangci-lint
	GOBIN=$(tools_bin_path) go install github.com/goreleaser/goreleaser/v2@latest

.PHONY: go-version-check
go-version-check:
	# make sure you're running the right version of Go, otherwise builds/codegen/tests
	# may have inconsistent results that are hard to debug.
	go version | grep "go1.26" || (echo "Error: you must be running go1.26.x" && exit 1)

.PHONY: swagger-gen
swagger-gen: install-tools
	rm -rf generated/configv1/configv1
	rm -rf generated/configv1/models
	$(tools_bin_path)/swagger generate client -f generated/configv1/spec.json -t generated/configv1 -c configv1
	rm -rf generated/statev1/statev1
	rm -rf generated/statev1/models
	$(tools_bin_path)/swagger generate client -f generated/statev1/spec.json -t generated/statev1 -c statev1
	rm -rf generated/datav1/datav1
	rm -rf generated/datav1/models
	$(tools_bin_path)/swagger generate client -f generated/datav1/spec.json -t generated/datav1 -c datav1

# Copies the public API specs from a monorepo checkout. These are the external
# exports chronoctl syncs from, with hidden paths already removed.
.PHONY: swagger-sync
swagger-sync:
	@test -n "$(MONOREPO)" || (echo "usage: make swagger-sync MONOREPO=<path to monorepo checkout>" && exit 1)
	cp $(MONOREPO)/src/gateway/publicapiswagger/data/v1_config_swagger.json generated/configv1/spec.json
	cp $(MONOREPO)/src/gateway/publicapiswagger/data/v1_data_swagger.json generated/datav1/spec.json
	cp $(MONOREPO)/src/gateway/publicapiswagger/data/v1_state_swagger.json generated/statev1/spec.json

.PHONY: run-server build-server chronomcp run-chronomcp
chronomcp:
	go build $(LDFLAGS) -o $(server_bin_path) ./mcp-server

run-chronomcp: chronomcp
	CONFIG_FILE=$(CONFIG_FILE) ./scripts/run-chronomcp.sh $(server_bin_path)

build-server: chronomcp # alias for backwards compatibility

run-server: run-chronomcp # alias for backwards compatibility


.PHONY: build-mcpgen
build-mcpgen:
	cd tools && go build $(LDFLAGS) -o $(tools_bin_path)/mcpgen ./cmd/mcpgen

.PHONY: tools-mcpgen
tools-gen: build-mcpgen
	$(tools_bin_path)/mcpgen -spec ./generated/configv1/spec.json -pkg configv1 -target ./mcp-server/pkg/generated/tools/configv1 -allowed-entities \
		classic-dashboards,drop-rules,dashboards,mapping-rules,monitors,recording-rules,rollup-rules,slos,notification-policies,muting-rules,notifiers

.PHONY: lint
lint: install-tools
	@echo "--- :golang: linting code"
	GOFLAGS=$(GOFLAGS) $(tools_bin_path)/golangci-lint run

.PHONY: all-gen test-all-gen tidy
tidy:
	go mod tidy

all-gen: swagger-gen tools-gen
	@echo "--- :golang: all codegen complete"

test-all-gen: tidy all-gen
	./scripts/check-branch.sh

.PHONY: release-dry-run
release-dry-run: install-tools
	@echo "--- :package: Running GoReleaser dry-run (build + package without publishing)"
	$(tools_bin_path)/goreleaser release --snapshot --skip=publish --clean

.PHONY: release-snapshot
release-snapshot: install-tools
	@echo "--- :package: Building snapshot binaries only"
	$(tools_bin_path)/goreleaser build --snapshot --clean

.PHONY: release
release: install-tools
	@echo "--- :package: Creating and publishing release"
	$(tools_bin_path)/goreleaser release --clean
