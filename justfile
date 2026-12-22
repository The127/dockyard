mod dev
mod e2e 'test/e2e'

# List the recipes.
default:
    @{{just_executable()}} --list --list-submodules

# Build the server into build/dockyard.
build:
    golinq build -o build/dockyard ./cmd/dockyard

# Build and vet all Go code.
vet:
    golinq build ./...
    golinq vet ./...

# Run the unit tests, and write their coverage to coverage/unit.out.
test:
    mkdir -p coverage
    golinq test -coverpkg=./... -coverprofile=coverage/unit.out ./...

# Print the total coverage of every file in coverage/.
coverage:
    #!/usr/bin/env sh
    set -eu
    for file in coverage/*.out; do
        printf '%s: ' "$file"
        go tool cover -func="$file" | tail -1 | awk '{ print $NF }'
    done

# Lint the Go code, as .golangci.yml says.
lint:
    golangci-lint run ./...

# Format the Go code in place.
fmt:
    golangci-lint fmt ./...

# Run every check that needs no running services. The end-to-end tests are not part of it, run them with e2e::run.
ci: vet lint test
