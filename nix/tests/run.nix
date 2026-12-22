# SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
# SPDX-License-Identifier: Apache-2.0

# Runs koryph.lib.testRun beside a page served from an image of koryph.lib.image (specs/test-tiers.md AC1 to AC5).
# It needs a Linux host with rootless Podman: make run-check.
{
  pkgs,
  image,
  testRun,
}:
let
  server = pkgs.lib.getExe pkgs.darkhttpd;
  web = {
    image = image {
      inherit pkgs;
      name = "web";
      version = "1";
      source = "https://example.org/project";
      revision = "0123abc";
      entrypoint = [
        server
        "${./page}"
        "--port"
        "8080"
      ];
      volumes = [ "/data" ];
      maxMiB = 100;
    };
    ready = "curl -fsS http://web:8080/";
  };
  run =
    name: command:
    pkgs.lib.getExe (testRun {
      inherit pkgs name command;
      services = { inherit web; };
      packages = [ pkgs.curl ];
      browsers = true;
    });
in
pkgs.writeShellApplication {
  name = "run-check";
  runtimeInputs = [
    pkgs.podman
    pkgs.jq
    pkgs.gnused
    pkgs.gnugrep
    pkgs.findutils
  ];
  text = ''
    fail() { echo "run-check: $1" >&2; exit 1; }
    # ended STATUS WANTED: how the run that wrote tmp/log ended. It left no container and no network.
    ended() {
      cat tmp/log >&2
      [ "$1" = "$2" ] || fail "a run exited $1, not $2"
      id=$(started)
      containers=$(podman ps --all --quiet --filter "label=koryph.run=$id")
      [ -z "$containers" ] || fail "$id left a container"
      absent network "$id"
    }
    # 1 is Podman's word for absent; any other status is a failure to look.
    absent() {
      found=0
      podman "$1" exists "$2" || found=$?
      [ "$found" = 1 ] || fail "$1 $2 is left, or Podman failed: $found"
    }
    started() { sed -n 's/^koryph test run: \([a-z0-9-]*\)$/\1/p' tmp/log | grep .; }
    cd nix/tests
    rm -rf tmp
    mkdir tmp

    # What a run must not reach: a page inside the network namespace Podman keeps for its networks, which each
    # ordinary network reaches. Nothing listens on the host.
    namespace=(podman unshare --rootless-netns)
    ip=$("''${namespace[@]}" ${pkgs.lib.getExe' pkgs.iproute2 "ip"} -4 -json route get 192.0.2.1 |
      jq -er '.[0].prefsrc')
    port=$((20000 + RANDOM % 20000))
    trap 'set +e; xargs -r kill <tmp/pid; jobs -p | xargs -r kill; rm -rf tmp' EXIT
    "''${namespace[@]}" ${server} "$PWD/page" --addr "$ip" --port "$port" --pidfile "$PWD/tmp/pid" >/dev/null &
    echo "http://$ip:$port/" >tmp/outside

    status=0
    ${run "passes" "OUTSIDE=$(cat tmp/outside) playwright test"} 2>tmp/log || status=$?
    ended "$status" 0
    podman run --rm --pull=never --network podman --volume /nix/store:/nix/store:ro \
      --entrypoint ${pkgs.lib.getExe pkgs.curl} web:1 -fsS "$(cat tmp/outside)" |
      grep 'It runs' || fail "no network reaches the page outside"

    status=0
    ${run "fails" "FAIL=1 playwright test"} 2>tmp/log || status=$?
    ended "$status" 1

    ${run "stopped" "touch tmp/ready; sleep 600"} 2>tmp/log &
    stopped=$!
    SECONDS=0
    until [ -e tmp/ready ]; do
      { [ "$SECONDS" -lt 120 ] && kill -0 "$stopped"; } || fail "the run to stop did not start: $(cat tmp/log)"
      sleep 0.2
    done
    web=$(podman inspect "$(started)-web")
    jq -e '.[0] | .HostConfig.ReadonlyRootfs and (.EffectiveCaps // []) == []' <<<"$web"
    volume=$(jq -er '.[0].Mounts[0].Name' <<<"$web")
    kill -TERM "$stopped"
    status=0
    wait "$stopped" || status=$?
    ended "$status" 143
    absent volume "$volume"
    # For the check under Docker (specs/containers.md AC6).
    ${web.image} >test-results/web.tar
  '';
}
