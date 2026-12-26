# The ConfigMagic programs: configmagic-server by default, or the command line (subPackage ".").
{
  lib,
  pkgs,
  src,
  pname ? "configmagic-server",
  subPackage ? "cmd/configmagic-server",
  # a release number without "v" ("0.2.4"), or anything else (a commit) shown as it is
  version ? src.shortRev or src.dirtyShortRev or "dev",
}:
pkgs.buildGoModule.override {go = pkgs.go_1_26 or pkgs.go_latest or pkgs.go;} {
  inherit pname version src;
  subPackages = [subPackage];
  # the hash of the Go dependencies: to be updated whenever go.sum changes (a build says the new one)
  vendorHash = "sha256-awsFdc2xJmWtnfxIpRMBs7M59Irxfxh2hZSZTTdgngE=";
  env.CGO_ENABLED = 0;
  ldflags = ["-s" "-w" "-X main.version=${lib.optionalString (builtins.match "[0-9]+\\..*" version != null) "v"}${version}"];
  doCheck = false; # the tests need Fossil and run in the repository's CI
  meta.mainProgram = baseNameOf (
    if subPackage == "."
    then "configmagic"
    else subPackage
  );
}
