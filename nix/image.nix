# SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
# SPDX-License-Identifier: Apache-2.0

# koryph.lib.image: nixpkgs' layered image, refused when it breaks a rule of assets/docs/containers.md.
{
  pkgs,
  name,
  version,
  source,
  revision,
  entrypoint,
  # The most the store paths it holds may take, as Nix measures them (NAR size).
  maxMiB,
  user ? 65532,
  # Paths the service writes; the rest of its file system is read-only.
  volumes ? [ ],
  config ? { },
  # The rules this image does not keep, each with its reason: { shell = "the entrypoint is a script"; }
  waive ? { },
}:
let
  inherit (pkgs) lib;
  reasoned =
    rule:
    lib.elem rule [
      "root"
      "shell"
    ]
    && builtins.isString waive.${rule}
    && lib.trim waive.${rule} != "";
  refused = why: next: "koryph image: refused ${name}: ${why}. Next: ${next} (you)";
  full = config // {
    Entrypoint = map toString entrypoint;
    User = "${toString user}:${toString user}";
    Volumes = lib.genAttrs volumes (_: { });
    Labels = (config.Labels or { }) // {
      "org.opencontainers.image.source" = source;
      "org.opencontainers.image.revision" = revision;
      "org.opencontainers.image.version" = version;
    };
  };
  # Every store path the configuration names is in the image, so this file's closure is the image's.
  root = pkgs.writeText "${name}-config.json" (builtins.toJSON full);
  closure = pkgs.closureInfo { rootPaths = [ root ]; };
  shells = lib.optionalString (!waive ? shell) "sh bash dash ash zsh ksh fish busybox";
  hasShell = refused "it holds a shell, $path/bin/$shell" "drop what brings it in, or waive shell with the reason";
  tooBig = refused "$size bytes are over its budget of ${toString maxMiB} MiB" "make it smaller, or raise maxMiB";
  # Runs in the image's own build, so there is no image that has not passed it.
  check = ''
    refuse() { echo "$1" >&2; exit 1; }
    while read -r path; do
      for shell in ${shells}; do
        [ ! -e "$path/bin/$shell" ] || refuse "${hasShell}"
      done
    done <${closure}/store-paths
    size=$(cat ${closure}/total-nar-size)
    if [ "$size" -gt ${toString (builtins.floor (maxMiB * 1048576))} ]; then
      refuse "${tooBig}"
    fi
  '';
  scan = pkgs.writeShellApplication {
    name = "${name}-scan";
    runtimeInputs = [
      pkgs.sbomnix
      pkgs.grype
    ];
    text = ''
      out=''${1:-sbom}
      mkdir -p "$out"
      sbomnix ${root} --cdx "$out/${name}.cdx.json" --spdx "$out/${name}.spdx.json" --csv /dev/null
      grype "sbom:$out/${name}.cdx.json" --fail-on high
    '';
  };
in
assert lib.assertMsg pkgs.stdenv.hostPlatform.isLinux (
  refused "it is for ${pkgs.stdenv.hostPlatform.system}" "pass the pkgs of a Linux system"
);
assert lib.assertMsg (lib.all reasoned (lib.attrNames waive)) (
  refused "waive takes root and shell, each with a reason" "correct waive"
);
assert lib.assertMsg (builtins.isInt user && (user > 0 || user == 0 && waive ? root)) (
  refused "its user is not a number above 0" "set user, or for 0 waive root with the reason"
);
(pkgs.dockerTools.streamLayeredImage {
  inherit name;
  tag = version;
  config = full;
}).overrideAttrs
  (old: {
    buildCommand = check + old.buildCommand;
    passthru = (old.passthru or { }) // {
      inherit scan;
    };
  })
