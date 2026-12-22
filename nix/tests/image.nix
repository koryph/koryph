# SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
# SPDX-License-Identifier: Apache-2.0

# What koryph.lib.image builds and refuses (specs/containers.md AC1 to AC4).
{ pkgs, image }:
let
  inherit (pkgs) lib;
  of =
    package: args:
    image (
      {
        inherit pkgs;
        name = package.pname;
        version = "1.2.3";
        source = "https://example.org/project";
        revision = "0123abc";
        entrypoint = [ (lib.getExe package) ];
        maxMiB = 100;
      }
      // args
    );
  shell = {
    config.Env = [ "SHELL=${lib.getExe pkgs.bash}" ];
  };
  hello = of pkgs.hello { volumes = [ "/data" ]; };
  second = of pkgs.which {
    name = "team/api";
    user = 1000;
  };
  asRoot = of pkgs.hello {
    user = 0;
    waive.root = "a test";
  };
  withShell = of pkgs.hello (shell // { waive.shell = "a test"; });
  # Refused while it is evaluated, and refused by the image's own build.
  throws = args: !(builtins.tryEval (of pkgs.hello args).drvPath).success;
  log = args: "${pkgs.testers.testBuildFailure (of pkgs.hello args)}/testBuildFailure.log";
in
assert lib.all throws [
  { user = 0; }
  { user = "0"; }
  { waive.root = " "; }
  { waive.shell = true; }
  { waive.size = "no such rule"; }
];
# A name's slash is no directory in what the scan writes.
assert
  second.scan.meta.mainProgram == "team-api-scan"
  && lib.hasInfix "/team-api.cdx.json" second.scan.text;
pkgs.runCommand "image" { nativeBuildInputs = [ pkgs.jq ]; } ''
  grep -E 'refused hello: [0-9]+ bytes are over its budget of 1\.50* MiB\. Next: .* \(you\)$' ${log { maxMiB = 1.5; }}
  # A shell only the environment names is in the image too, so the check covers more than the entrypoint.
  grep -E 'refused hello: it holds a shell, .*bash.*/bin/(ba)?sh\. Next: .* \(you\)$' ${log shell}
  mkdir a b c $out
  ${hello} | tee $out/hello.tar | tar -xC a
  ${second} | tar -xC b
  ${asRoot} | tar -xC c
  [ -x ${withShell} ]
  config() { cat "$1/$(jq -r '.[0].Config' "$1/manifest.json")"; }
  config a | jq -e '.config
    | .User == "65532:65532" and .Volumes == {"/data": {}}
      and .Labels["org.opencontainers.image.source"] == "https://example.org/project"
      and .Labels["org.opencontainers.image.revision"] == "0123abc"
      and .Labels["org.opencontainers.image.version"] == "1.2.3"'
  config b | jq -e '.config.User == "1000:1000"'
  jq -e '.[0].RepoTags == ["team/api:1.2.3"]' b/manifest.json
  config c | jq -e '.config.User == "0:0"'
  # Layers are named by their content: both images hold glibc in the same one.
  glibc() {
    for layer in "$1"/*/layer.tar; do
      if tar -tf "$layer" | grep -x '/\?${lib.removePrefix "/" pkgs.glibc.outPath}/lib/libc\.so\.6' >/dev/null; then
        basename "$(dirname "$layer")"
      fi
    done
  }
  shared=$(glibc a)
  [ -n "$shared" ] && [ "$shared" = "$(glibc b)" ]
''
