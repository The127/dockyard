{
  description = "Development shell for dockyard";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs =
    { nixpkgs, ... }:
    let
      systems = [
        "x86_64-linux"
        "aarch64-linux"
        "x86_64-darwin"
        "aarch64-darwin"
      ];
      forEachSystem = f: nixpkgs.lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system});
    in
    {
      devShells = forEachSystem (pkgs: {
        default = pkgs.mkShell {
          packages = [
            pkgs.actionlint
            pkgs.bats
            pkgs.curl
            pkgs.docker-compose
            pkgs.git
            pkgs.gitleaks
            pkgs.go
            pkgs.golangci-lint
            pkgs.govulncheck
            pkgs.jq
            pkgs.just
            pkgs.openssl
            pkgs.perl # shasum, which the end-to-end tests use
          ];

          env = {
            # nixpkgs can be behind the Go release that go.mod asks for, and
            # then Go downloads that release itself.
            GOTOOLCHAIN = "auto";
            # The recipes in test/e2e use this command to start the containers.
            COMPOSE = "docker-compose";
          };

          # golinq is not in nixpkgs. Install the version that go.mod names, like
          # CI and the Containerfile do, into a folder of the repository.
          shellHook = ''
            export GOBIN="$PWD/.tools/bin"
            export PATH="$GOBIN:$PATH"
            golinq_version=$(go list -m -f '{{.Version}}' github.com/The127/golinq)
            if [ "$(cat .tools/golinq-version 2>/dev/null)" != "$golinq_version" ]; then
              go install "github.com/The127/golinq/cmd/golinq@$golinq_version" \
                && echo "$golinq_version" > .tools/golinq-version
            fi
          '';
        };
      });

      formatter = forEachSystem (pkgs: pkgs.nixfmt);
    };
}
