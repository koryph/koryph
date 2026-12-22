# SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
# SPDX-License-Identifier: Apache-2.0

{
  description = "koryph development shell";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
  # The dev shell runs koryph's last release, with the nixpkgs it was released with.
  inputs.release.url = "github:koryph/koryph/v1.1.0";
  # Only that release's own dev shell uses its release input: without it the lock holds one release, not all of them.
  inputs.release.inputs.release.follows = "";

  outputs =
    { self, nixpkgs, ... }:
    let
      systems = [
        "aarch64-darwin"
        "aarch64-linux"
        "x86_64-linux"
      ];
      perSystem = nixpkgs.lib.genAttrs systems;
      src = nixpkgs.lib.sources.sourceByRegex ./. [
        "go\\.(mod|sum)"
        "(cmd|internal|assets)(/.*)?"
      ];
      source = builtins.substring 11 12 "${src}";
      d = self.lastModifiedDate;
      date =
        "${builtins.substring 0 4 d}-${builtins.substring 4 2 d}-${builtins.substring 6 2 d}"
        + "T${builtins.substring 8 2 d}:${builtins.substring 10 2 d}:${builtins.substring 12 2 d}Z";
      # The tools the package's commands run; the dev shell lists them too, for the tests.
      tools = pkgs: [
        pkgs.git
        pkgs.gitleaks
        pkgs.openssh
        pkgs.sqlite
        pkgs.delta
        pkgs.shfmt
        pkgs.nixfmt
        (pkgs.python3.withPackages (p: [
          p.mdformat
          p.mdformat-gfm
          p.mdformat-frontmatter
        ]))
      ];
      koryph =
        pkgs: flags:
        pkgs.buildGoModule {
          pname = "koryph";
          version = nixpkgs.lib.removeSuffix "\n" (builtins.readFile ./VERSION);
          inherit src;
          subPackages = [ "cmd/koryph" ];
          proxyVendor = true;
          vendorHash = "sha256-kJozKjX8ZWJ3cp26abc0yt940kKZNxCqkR8Gc5mG+JY=";
          env.CGO_ENABLED = "0";
          ldflags = [
            "-X main.version=${nixpkgs.lib.removeSuffix "\n" (builtins.readFile ./VERSION)}"
            "-X main.source=${source}"
            "-X main.tools=${nixpkgs.lib.makeBinPath (tools pkgs)}"
            "-X main.repository=https://github.com/koryph/koryph"
          ]
          ++ flags;
        };
    in
    {
      packages = perSystem (system: {
        koryph = koryph nixpkgs.legacyPackages.${system} [
          "-X main.commit=${self.rev or self.dirtyRev or ""}"
          "-X main.date=${date}"
          "-X main.nixpkgs=${nixpkgs.rev}"
        ];
      });

      # What a project calls with its own pkgs: assets/docs/containers.md and test-tiers.md.
      lib.image = import ./nix/image.nix;
      lib.testRun = import ./nix/run.nix;

      checks = nixpkgs.lib.genAttrs [ "aarch64-linux" "x86_64-linux" ] (system: {
        image = import ./nix/tests/image.nix {
          pkgs = nixpkgs.legacyPackages.${system};
          inherit (self.lib) image;
        };
        run = import ./nix/tests/run.nix {
          pkgs = nixpkgs.legacyPackages.${system};
          inherit (self.lib) image testRun;
        };
      });

      devShells = perSystem (
        system:
        let
          pkgs = nixpkgs.legacyPackages.${system};
        in
        {
          default = pkgs.mkShell {
            packages = tools pkgs ++ [
              pkgs.go
              pkgs.golines
              pkgs.go-tools
              pkgs.gnumake
              # The suite runs koryph's completion in bash and zsh on every host; bash's
              # completion builtins come only with the interactive build.
              pkgs.bashInteractive
              pkgs.zsh
              self.inputs.release.packages.${system}.koryph
            ];
            # go reads modules from the package's module copy, so it never reaches the network.
            GOPROXY = "file://${self.packages.${system}.koryph.goModules}";
            # The tracker is the koryph-beads checkout beside the primary checkout; git's common
            # directory gives the same answer from any worktree. A BEADS_DIR already set wins.
            shellHook = ''
              koryph enter
              if common=$(git rev-parse --path-format=absolute --git-common-dir 2>/dev/null); then
                export BEADS_DIR="''${BEADS_DIR:-$(dirname "$(dirname "$common")")/koryph-beads/.beads}"
              fi
            '';
          };
        }
      );
    };
}
