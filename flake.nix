# SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
# SPDX-License-Identifier: Apache-2.0

{
  description = "koryph development shell";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs =
    { nixpkgs, ... }:
    let
      systems = [
        "aarch64-darwin"
        "aarch64-linux"
        "x86_64-linux"
      ];
      perSystem = nixpkgs.lib.genAttrs systems;
    in
    {
      devShells = perSystem (
        system:
        let
          pkgs = nixpkgs.legacyPackages.${system};
        in
        {
          # Node and TypeScript are added by the plan that
          # introduces the first code in that language.
          default = pkgs.mkShell {
            packages = import ./assets/nix/tools.nix pkgs;
            # The tracker is the koryph-beads checkout beside the primary checkout; git's common
            # directory gives the same answer from any worktree. A BEADS_DIR already set wins.
            shellHook = ''
              . ${./assets/nix/shell-hook.sh} assets/hooks
              if common=$(git rev-parse --path-format=absolute --git-common-dir 2>/dev/null); then
                export BEADS_DIR="''${BEADS_DIR:-$(dirname "$(dirname "$common")")/koryph-beads/.beads}"
              fi
            '';
          };
        }
      );
    };
}
