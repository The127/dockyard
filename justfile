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

# Run the unit tests.
test:
    golinq test ./...

# Lint the Go code, as .golangci.yml says.
lint:
    golangci-lint run ./...

# Format the Go code in place.
fmt:
    golangci-lint fmt ./...

# Run every check that needs no running services. The end-to-end tests are not part of it, run them with e2e::run.
ci: vet lint test
