{
  description = "ConfigMagic: NixOS modules for the server services";

  outputs = {self}: {
    # services.configmagic.access: the "ask for access" pages and project creation
    nixosModules.acces = import ./nix/acces.nix self;
  };
}
