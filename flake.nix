# SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
# SPDX-License-Identifier: Apache-2.0

{
  description = "koryph development shell";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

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
      date = "${builtins.substring 0 4 d}-${builtins.substring 4 2 d}-${builtins.substring 6 2 d}T${builtins.substring 8 2 d}:${builtins.substring 10 2 d}:${builtins.substring 12 2 d}Z";
      koryph =
        pkgs: flags:
        pkgs.buildGoModule {
          pname = "koryph";
          version = nixpkgs.lib.removeSuffix "\n" (builtins.readFile ./VERSION);
          inherit src;
          subPackages = [ "cmd/koryph" ];
          vendorHash = "sha256-ZYiN+gx4ZgvsJL670HfNGBj2Mm0KeF6rSK5ZNkFHNDU=";
          env.CGO_ENABLED = "0";
          ldflags = [
            "-X main.version=${nixpkgs.lib.removeSuffix "\n" (builtins.readFile ./VERSION)}"
            "-X main.orcaMin=${nixpkgs.lib.removeSuffix "\n" (builtins.readFile ./ORCA_MIN)}"
            "-X main.source=${source}"
            "-X main.nixpkgs=${nixpkgs.rev}"
          ]
          ++ flags;
          nativeBuildInputs = [ pkgs.makeWrapper ];
          postFixup = "wrapProgram $out/bin/koryph --prefix PATH : ${
            nixpkgs.lib.makeBinPath [
              pkgs.git
              pkgs.gitleaks
              pkgs.openssh
              pkgs.delta
              pkgs.shfmt
              pkgs.nixfmt
              (pkgs.python3.withPackages (p: [
                p.mdformat
                p.mdformat-gfm
                p.mdformat-frontmatter
              ]))
            ]
          }";
        };
    in
    {
      packages = perSystem (system: {
        koryph = koryph nixpkgs.legacyPackages.${system} [
          "-X main.commit=${self.rev or self.dirtyRev or "unknown"}"
          "-X main.date=${date}"
        ];
      });

      devShells = perSystem (
        system:
        let
          pkgs = nixpkgs.legacyPackages.${system};
          # Linked without the commit and its date, which would rebuild it on every commit. Its stamp,
          # which `koryph enter` compares with .koryph/VERSION, is the version and the source hash.
          dev = koryph pkgs [ ];
        in
        {
          # Node and TypeScript are added by the plan that
          # introduces the first code in that language.
          default = pkgs.mkShell {
            packages =
              (import ./.koryph/nix/tools.nix pkgs)
              ++ (import ./assets/nix/tools.nix pkgs)
              ++ [
                pkgs.go
                dev
              ];
            # The tracker is the koryph-beads checkout beside the primary checkout; git's common
            # directory gives the same answer from any worktree. A BEADS_DIR already set wins.
            shellHook = ''
              . ${./.koryph/nix/shell-hook.sh} .koryph/hooks
              if common=$(git rev-parse --path-format=absolute --git-common-dir 2>/dev/null); then
                export BEADS_DIR="''${BEADS_DIR:-$(dirname "$(dirname "$common")")/koryph-beads/.beads}"
              fi
            '';
          };
        }
      );
    };
}
