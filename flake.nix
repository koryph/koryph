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
            # koryph's hooks path is .githooks, which forwards to assets/hooks.
            shellHook = ". ${./assets/nix/shell-hook.sh} .githooks";
          };
        }
      );
    };
}
