{
  description = "ConfigMagic: the command line, the Hub and the server, and their NixOS modules";

  # A flake that uses this one may make it follow its own nixpkgs:
  #   inputs.configmagic.inputs.nixpkgs.follows = "nixpkgs";
  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs = {
    self,
    nixpkgs,
  }: let
    # the release number, as the programs themselves state it
    version = builtins.head (builtins.match ".*Number = \"([0-9.]+)\".*" (builtins.replaceStrings ["\n"] [" "] (builtins.readFile ./internal/release/version.go)));
    forSystems = f: nixpkgs.lib.genAttrs ["x86_64-linux" "aarch64-linux" "x86_64-darwin" "aarch64-darwin"] (s: f nixpkgs.legacyPackages.${s});
    build = pkgs: pname: subPackage:
      pkgs.callPackage ./nix/package.nix {
        src = self;
        inherit pname subPackage version;
        wrapFossil = true;
      };
  in {
    # nix run github:chris2fr/configmagic            (the command line and its window)
    # nix run github:chris2fr/configmagic#configmagic-hub -- --localhost
    packages = forSystems (pkgs: rec {
      configmagic = build pkgs "configmagic" ".";
      configmagic-hub = build pkgs "configmagic-hub" "cmd/configmagic-hub";
      configmagic-server = build pkgs "configmagic-server" "cmd/configmagic-server";
      default = configmagic;
    });

    nixosModules = {
      # services.configmagic.hub: projects, administration and access requests at one address
      hub = import ./nix/hub.nix self;
      default = self.nixosModules.hub;
      # services.configmagic.access: the "ask for access" pages and project creation
      acces = import ./nix/acces.nix self;
      # services.configmagic.projects: Fossil behind sign-in, one entry per host
      doors = import ./nix/doors.nix self;
      # services.configmagic.admin: the administration site
      admin = import ./nix/admin.nix self;
      # services.configmagic.console: working copies in the browser
      console = import ./nix/console.nix self;
      # services.configmagic.public: read-only copies of the public repositories
      public = import ./nix/public.nix self;
      # services.configmagic.site: the static website
      site = import ./nix/site.nix;
    };
  };
}
