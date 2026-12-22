# configmagic-server, the server program.
{
  lib,
  pkgs,
  src,
}:
pkgs.buildGoModule.override {go = pkgs.go_1_26 or pkgs.go_latest or pkgs.go;} {
  pname = "configmagic-server";
  version = src.shortRev or src.dirtyShortRev or "dev";
  inherit src;
  subPackages = ["cmd/configmagic-server"];
  # the hash of the Go dependencies: to be updated whenever go.sum changes (a build says the new one)
  vendorHash = "sha256-CaOb1rc4r5crdqfqh19fsCd50tVNZgNdfofiqBPHLME=";
  env.CGO_ENABLED = 0;
  doCheck = false; # the tests need Fossil and run in the repository's CI
  meta.mainProgram = "configmagic-server";
}
