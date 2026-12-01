# SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
# SPDX-License-Identifier: Apache-2.0
#
# bash 3.2, the version macOS ships as /bin/bash, installed as bash3. The workflow suite runs a
# script under it to check that the script stops with the dev-shell message.
{
  stdenv,
  fetchurl,
  bison,
}:
stdenv.mkDerivation {
  pname = "bash3";
  version = "3.2.57";
  src = fetchurl {
    url = "mirror://gnu/bash/bash-3.2.57.tar.gz";
    sha256 = "1906zs5qc1fblyjb2w5wnmgcgczfvn1i5r8c167hcddzbvwdma9z";
  };
  # Pre-C99 sources: current compilers reject them unless told the dialect.
  env.NIX_CFLAGS_COMPILE = "-std=gnu89 -fcommon -Wno-error -Wno-implicit-function-declaration -Wno-implicit-int -Wno-incompatible-pointer-types -Wno-int-conversion";
  hardeningDisable = [ "format" ];
  configureFlags = [
    "--without-bash-malloc"
    "--disable-nls"
  ];
  # The shipped y.tab.c predates parse.y; regenerate it.
  nativeBuildInputs = [ bison ];
  preBuild = ''makeFlagsArray+=("YACC=bison -y")'';
  installPhase = "install -Dm755 bash $out/bin/bash3";
}
