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
    in
    {
      # Static on Linux; on macOS Go links only the system library. The assets are embedded, so it needs nothing from the host.
      packages = perSystem (system: {
        koryph = nixpkgs.legacyPackages.${system}.buildGoModule {
          pname = "koryph";
          version = nixpkgs.lib.removeSuffix "\n" (builtins.readFile ./VERSION);
          src = ./.;
          subPackages = [ "cmd/koryph" ];
          vendorHash = "sha256-pbA/AlBz3cQYRTMnQ/qBPcinYOKokrBLNhkbRTq54gE=";
          env.CGO_ENABLED = "0";
          ldflags = [
            "-X main.version=${nixpkgs.lib.removeSuffix "\n" (builtins.readFile ./VERSION)}"
            "-X main.orcaMin=${nixpkgs.lib.removeSuffix "\n" (builtins.readFile ./ORCA_MIN)}"
            "-X main.commit=${self.rev or self.dirtyRev or "unknown"}"
          ];
        };
      });

      devShells = perSystem (
        system:
        let
          pkgs = nixpkgs.legacyPackages.${system};
        in
        {
          # Node and TypeScript are added by the plan that
          # introduces the first code in that language.
          default = pkgs.mkShell {
            packages =
              (import ./.koryph/nix/tools.nix pkgs) ++ (import ./assets/nix/tools.nix pkgs) ++ [ pkgs.go ];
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
