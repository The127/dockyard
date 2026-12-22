# Dockyard

Dockyard is an OCI (Open Container Initiative) compliant container registry implementation written in Go. It provides a lightweight, multi-tenant Docker registry server with support for projects and repositories.

## Features

- **OCI Compliant**: Implements the OCI Distribution Specification for container image storage
- **Multi-tenant Support**: Built-in tenant isolation with project and repository organization
- **Flexible Storage**: Configurable database and cache backends
  - In-memory database (default)
  - In-memory cache (default)
  - Redis cache support
- **REST API**: Administrative API for tenant management and health checks
- **Lightweight**: Minimal dependencies and simple configuration

## Prerequisites

- Go 1.27.5 or higher
- (Optional) Redis for cache backend

## Installation

### From Source

1. Clone the repository:
```bash
git clone https://github.com/The127/dockyard.git
cd dockyard
```

2. Install `golinq`. It translates the database queries to SQL before the build, so you use it in place of `go` for `build`, `test`, `run` and `vet`:
```bash
go install github.com/The127/golinq/cmd/golinq@latest
```

3. Build the application:
```bash
golinq build -o dockyard ./cmd/dockyard
```

4. Run the server:
```bash
./dockyard
```

## Configuration

Dockyard can be configured using a `config.yml` file or environment variables.

### Configuration File

Create a `config.yml` file in the project root:

```yaml
server:
  port: 8082
  host: 0.0.0.0
  allowedOrigins:
    - "*"

database:
  mode: memory  # or "postgres", "mysql", etc.

cache:
  mode: memory  # or "redis"
  # redis:
  #   host: localhost
  #   port: 6379
```

### Environment Variables

Configuration can also be provided via environment variables with the prefix matching the YAML structure.

## Usage

### Starting the Server

```bash
./dockyard
```

The server will start on port 8082 by default.

### API Endpoints

#### Health Check
```bash
curl http://localhost:8082/admin/api/v1/health
```

#### OCI Registry Endpoint
```bash
curl http://localhost:8082/v2/
```

### Docker Client Usage

Configure your Docker client to use Dockyard as a registry:

```bash
# Push an image
docker tag myimage:latest localhost:8082/tenant/project/myimage:latest
docker push localhost:8082/tenant/project/myimage:latest

# Pull an image
docker pull localhost:8082/tenant/project/myimage:latest
```

## Project Structure

```
.
├── cmd/
│   └── dockyard/          # Main application entry point
├── internal/
│   ├── config/            # Configuration management
│   ├── database/          # Database abstractions
│   ├── handlers/          # HTTP request handlers
│   │   ├── adminhandlers/ # Admin API handlers
│   │   └── ocihandlers/   # OCI API handlers
│   ├── middlewares/       # HTTP middlewares
│   ├── repositories/      # Data repositories
│   ├── server/            # HTTP server setup
│   └── services/          # Business logic services
├── config.yml             # Configuration file
└── go.mod                 # Go module dependencies
```

## Development

### Nix shell

If you use [Nix](https://nixos.org) or [Lix](https://lix.systems) with flakes, the repository has a shell with every tool you need: Go, golinq, just, bats, golangci-lint, jq, curl and docker-compose. With [direnv](https://direnv.net), run `direnv allow` once. Without it, run `nix develop`.

The shell installs golinq in `.tools/bin`, at the version in `go.mod`. It uses the Go from nixpkgs and lets Go download the release that `go.mod` asks for, if nixpkgs is behind.

### Running Tests

```bash
golinq test ./...
```

### Recipes

The `justfile` lists the common tasks. Run `just` to see them. For example, `just ci` runs the build, the vet, the linter, the unit tests with the race detector, a check that the Containerfile and `go.mod` use the same Go release, a scan of the dependencies for known vulnerabilities (`govulncheck`) and a scan of every commit for secrets (`gitleaks`).

### Coverage

`just test` writes the coverage of the unit tests to `coverage/unit.out`. After `just e2e::run`, `just e2e::coverage` writes the coverage of the end-to-end tests to `coverage/e2e.out`. The server for those tests is built with coverage measuring. `just coverage` prints the total of each file in `coverage/`. To see which lines a file covers, run `go tool cover -html=coverage/e2e.out`.

CI uploads both files to [Codecov](https://about.codecov.io), as the flags `unit` and `e2e`. Its checks only inform. They never fail a pull request.

### End-to-end tests

The end-to-end tests start the server against PostgreSQL and a login service in containers. Then they push and pull images through the registry API. You need [just](https://just.systems), [bats](https://bats-core.readthedocs.io), Docker with compose, curl and jq. The tests use two submodules, so clone with `--recurse-submodules`, or run `git submodule update --init`.

```bash
just e2e::run
```

The stack uses its own ports (15432, 18081 and 18082), so it doesn't clash with the one in `compose.yml`. It stays up after the run, so the next run is quick. Stop it and delete its data with `just e2e::down`. If you use another compose command, like `docker-compose`, set it in `COMPOSE`.

### Database migrations

The tables follow the types in `internal/repositories`, and `ConfigureModel` in `internal/repositories/model.go` lists them. If you change one, write the migration with golinq and commit the two files it makes:

```bash
golinq migrations add --dir internal/database/golinq/schema add_something
```

The server applies new migrations when it starts. The in-memory database is SQLite, and it uses the same migrations as PostgreSQL.

### Building

```bash
golinq build -o dockyard ./cmd/dockyard
```

## License

This project is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0). See the [LICENSE](LICENSE) file for details.

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## Support

For issues, questions, or contributions, please use the GitHub issue tracker.
