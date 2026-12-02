# SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
# SPDX-License-Identifier: Apache-2.0
#
# Every tool the workflow scripts run, so a script never meets the host's own versions, which
# differ between macOS and Linux. A project's flake.nix adds these to its dev shell.
pkgs: [
  pkgs.bash
  pkgs.coreutils
  pkgs.gnused
  pkgs.gnugrep
  pkgs.gawk
  pkgs.findutils
  pkgs.diffutils
  pkgs.git
  pkgs.openssh
  pkgs.flock
  pkgs.gnumake
  pkgs.gitleaks
  pkgs.jq
  pkgs.yq-go
  pkgs.delta
  pkgs.shellcheck
  pkgs.shfmt
  pkgs.nixfmt
  (pkgs.python3.withPackages (p: [
    p.mdformat
    p.mdformat-gfm
    p.mdformat-frontmatter
  ]))
]
