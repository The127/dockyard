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

# Run the unit tests with the race detector, and write their coverage to coverage/unit.out.
test:
    mkdir -p coverage
    golinq test -race -coverpkg=./... -coverprofile=coverage/unit.out ./...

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

# Check the dependencies and the standard library for known vulnerabilities that the code calls.
vuln:
    govulncheck ./...

# Check every commit for secrets, like private keys.
secrets:
    gitleaks git --redact --no-banner --log-opts=HEAD

# Check that the Containerfile builds with the same Go release line as go.mod asks for.
go-version:
    #!/usr/bin/env sh
    set -eu
    required=$(sed -nE 's/^go ([0-9]+\.[0-9]+)(\.[0-9]+)?$/\1/p' go.mod)
    containerfile=$(sed -nE 's/^FROM golang:([0-9]+\.[0-9]+)(\.[0-9]+)?[ -].*/\1/p' Containerfile | head -1)
    if [ -z "$containerfile" ]; then
        echo "The Containerfile has no FROM golang:<version> line." >&2
        exit 1
    fi
    if [ "$required" != "$containerfile" ]; then
        echo "The Containerfile builds with Go $containerfile, go.mod asks for Go $required." >&2
        exit 1
    fi

# Run every check that needs no running services. The end-to-end tests are not part of it, run them with e2e::run.
ci: vet lint test go-version vuln secrets
