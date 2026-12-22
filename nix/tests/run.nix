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
  # Once its service is up, a run waits for tmp/go, so that the check can look at it first.
  run =
    name: command:
    pkgs.lib.getExe (testRun {
      inherit pkgs name;
      command = "touch tmp/ready; until [ -e tmp/go ]; do sleep 0.2; done; ${command}";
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
  ];
  text = ''
    fail() { echo "run-check: $1" >&2; exit 1; }
    # begin RUN: starts it and returns once its service is up, with what Podman says of the service in $web.
    begin() {
      rm -f tmp/ready tmp/go
      "$1" 2>tmp/log &
      run=$!
      SECONDS=0
      until [ -e tmp/ready ]; do
        { [ "$SECONDS" -lt 120 ] && kill -0 "$run"; } || fail "a run did not start: $(cat tmp/log)"
        sleep 0.2
      done
      id=$(sed -n 's/^koryph test run: \([a-z0-9-]*\)$/\1/p' tmp/log | grep .)
      web=$(podman inspect "$id-web")
      volume=$(jq -er '.[0].Mounts[0].Name' <<<"$web")
    }
    # ended WANTED: the run exits with that status and leaves no container, volume or network.
    ended() {
      status=0
      wait "$run" || status=$?
      cat tmp/log >&2
      [ "$status" = "$1" ] || fail "$id exited $status, not $1"
      containers=$(podman ps --all --quiet --filter "label=koryph.run=$id")
      [ -z "$containers" ] || fail "$id left a container"
      absent volume "$volume"
      absent network "$id"
    }
    # 1 is Podman's word for absent; any other status is a failure to look.
    absent() {
      found=0
      podman "$1" exists "$2" || found=$?
      [ "$found" = 1 ] || fail "$1 $2 is left, or Podman failed: $found"
    }
    run="" outside=""
    # The server is stopped by its own id, as it outlives Podman's command around it.
    finish() {
      set +e
      [ -z "$run" ] || kill "$run" 2>/dev/null
      [ -z "$outside" ] || kill "$(cat tmp/pid)" || kill "$outside"
      wait
      rm -rf tmp
    }
    cd nix/tests
    rm -rf tmp test-results
    mkdir tmp
    trap finish EXIT

    begin ${run "stopped" "sleep 600"}
    jq -e '.[0] | .HostConfig.ReadonlyRootfs and (.EffectiveCaps // []) == []' <<<"$web"
    image=$(jq -er '.[0].Image' <<<"$web")
    kill -TERM "$run"
    ended 143

    # What a run must not reach: a page inside the network namespace Podman keeps for its networks, which each
    # ordinary network reaches. Nothing listens on the host.
    namespace=(podman unshare --rootless-netns)
    ip=$("''${namespace[@]}" ${pkgs.lib.getExe' pkgs.iproute2 "ip"} -4 -json route get 192.0.2.1 |
      jq -er '.[0].prefsrc')
    port=$((20000 + RANDOM % 20000))
    "''${namespace[@]}" ${server} "$PWD/page" --addr "$ip" --port "$port" --pidfile "$PWD/tmp/pid" >/dev/null &
    outside=$!
    echo "http://$ip:$port/" >tmp/outside
    SECONDS=0
    until podman run --rm --pull=never --http-proxy=false --network podman --volume /nix/store:/nix/store:ro \
      --entrypoint ${pkgs.lib.getExe pkgs.curl} "$image" --max-time 5 -fsS "$(cat tmp/outside)" | grep 'It runs'; do
      [ "$SECONDS" -lt 60 ] || fail "no network reaches the page outside"
      sleep 0.2
    done

    begin ${run "passes" "OUTSIDE=$(cat tmp/outside) playwright test"}
    touch tmp/go
    ended 0

    # Last, as the files it leaves are the ones that come back.
    begin ${run "fails" "FAIL=1 playwright test"}
    touch tmp/go
    ended 1
    grep darkhttpd test-results/web.log || fail "the failed run left no log of its service"
    # For the check under Docker (specs/containers.md AC6).
    ${web.image} >test-results/web.tar
  '';
}
