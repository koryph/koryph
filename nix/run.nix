# SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
# SPDX-License-Identifier: Apache-2.0

# koryph.lib.testRun: a command that runs a project's tests beside its services, in rootless Podman, on a network
# with nothing else on it (assets/docs/test-tiers.md).
{
  pkgs,
  name,
  command,
  # By its host name: image, a Nix image; ready, a shell program that succeeds once it serves; env; and trusted, true
  # for an image that must write its own file system or change user, such as a database's.
  services ? { },
  packages ? [ ],
  browsers ? false,
}:
let
  inherit (pkgs) lib;
  path =
    packages
    ++ [
      pkgs.bash
      pkgs.coreutils
    ]
    ++ lib.optional browsers pkgs.playwright-test;
  # Chromium draws no text without a font, and WebKit does not start without an EGL driver.
  drawing = lib.optionalAttrs browsers {
    FONTCONFIG_FILE = pkgs.makeFontsConf { fontDirectories = [ pkgs.dejavu_fonts ]; };
    __EGL_VENDOR_LIBRARY_FILENAMES = "${pkgs.mesa}/share/glvnd/egl_vendor.d/50_mesa.json";
    LIBGL_DRIVERS_PATH = "${pkgs.mesa}/lib/dri";
    LIBGL_ALWAYS_SOFTWARE = "1";
  };
  variables =
    env: lib.escapeShellArgs (lib.mapAttrsToList (key: value: "--env=${key}=${toString value}") env);
  each = f: lib.concatStrings (lib.mapAttrsToList f services);
  confined = "--read-only --read-only-tmpfs=false --cap-drop=all --security-opt=no-new-privileges";
  # The store is mounted into it, so it holds only /bin/sh and the user list.
  runner = pkgs.dockerTools.streamLayeredImage {
    name = "koryph-test-runner";
    contents = [
      pkgs.dockerTools.binSh
      pkgs.dockerTools.fakeNss
    ];
    includeStorePaths = false;
  };
  tests = pkgs.writeShellScript "${name}-tests" ''
    ${each (
      service: s: ''
        timeout --signal=KILL 60 bash -c \
          'until ${pkgs.writeShellScript service s.ready} >/dev/null 2>&1; do sleep 0.2; done' || {
          echo "koryph test run: refused ${name}: ${service} is not ready after 60 seconds." \
            "Next: read test-results/${service}.log (you)" >&2
          exit 1
        }
      ''
    )}
    exec ${pkgs.writeShellScript "${name}-command" command}
  '';
in
assert lib.assertMsg
  (lib.all (n: builtins.match "[a-z0-9]([a-z0-9-]*[a-z0-9])?" n != null) (
    [ name ] ++ lib.attrNames services
  ))
  "koryph test run: refused ${name}: its name and its services' are host names. Next: use a to z, 0 to 9 and - (you)";
pkgs.writeShellApplication {
  inherit name;
  runtimeInputs = [
    pkgs.podman
    pkgs.gnused
    pkgs.gnutar
  ];
  text = ''
    id=${name}-$$-$RANDOM
    echo "koryph test run: $id" >&2
    archive=$(mktemp)
    clean() {
      status=$?
      trap "" HUP INT TERM PIPE
      set +e
      rm -f "$archive"
      if [ "$status" != 0 ]; then
        mkdir -p test-results
        ${each (
          service: _: ''
            podman logs "$id-${service}" >test-results/${service}.log 2>&1
          ''
        )}
      fi
      left=0
      podman rm --force --volumes --time 0 --filter "label=koryph.run=$id" >/dev/null || left=1
      podman network rm --ignore "$id" >/dev/null || left=1
      if [ "$left" = 1 ]; then
        echo "koryph test run: refused ${name}: Podman could not remove all of $id." \
          "Next: podman ps --all --filter label=koryph.run=$id (you)" >&2
        [ "$status" != 0 ] || status=1
      fi
      exit "$status"
    }
    trap clean EXIT
    trap "exit 129" HUP
    trap "exit 130" INT
    trap "exit 141" PIPE
    trap "exit 143" TERM
    # The image's own id, as another run may move its tag. An image is a script that streams it, or its archive.
    load() {
      if [ -x "$1" ]; then "$1" 2>/dev/null; else cat "$1"; fi >"$archive" &&
        podman load --quiet --input "$archive" >/dev/null &&
        tar -xOf "$archive" manifest.json | sed -nE 's/.*"Config": *"([0-9a-f]{64})\.json".*/\1/p'
    }
    with=(--pull=never --http-proxy=false --label "koryph.run=$id" --network "$id")
    podman network create --internal "$id" >/dev/null
    ${each (
      service: s: ''
        image=$(load ${s.image})
        podman run --detach --name "$id-${service}" --network-alias ${service} "''${with[@]}" \
          ${variables (s.env or { })} \
          ${lib.optionalString (!(s.trusted or false)) confined} \
          "$image" >/dev/null
      ''
    )}
    image=$(load ${runner})
    podman create --name "$id" --init --shm-size=1g "''${with[@]}" --tmpfs /tmp --env HOME=/tmp \
      --env PATH=${lib.makeBinPath path} ${variables drawing} \
      --volume /nix/store:/nix/store:ro --volume "$PWD:/work" --workdir /work "$image" ${tests} >/dev/null
    # In the background, so a signal is taken at once.
    podman start --attach "$id" &
    wait $!
  '';
}
