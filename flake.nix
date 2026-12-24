{
  description = "ConfigMagic: NixOS modules for the server services";

  outputs = {self}: {
    # services.configmagic.access: the "ask for access" pages and project creation
    nixosModules.acces = import ./nix/acces.nix self;
    # services.configmagic.projects: Fossil behind sign-in, one entry per host
    nixosModules.doors = import ./nix/doors.nix self;
    # services.configmagic.admin: the administration site
    nixosModules.admin = import ./nix/admin.nix self;
    # services.configmagic.hub: projects, administration and access requests at one address
    nixosModules.hub = import ./nix/hub.nix self;
    # services.configmagic.console: working copies in the browser
    nixosModules.console = import ./nix/console.nix self;
    # services.configmagic.public: read-only copies of the public repositories
    nixosModules.public = import ./nix/public.nix self;
    # services.configmagic.site: the static website
    nixosModules.site = import ./nix/site.nix;
  };
}
