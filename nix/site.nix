# Site statique du projet: Caddy sert des fichiers construits dans `racine`; option de construction par minuterie (git pull, script de construction, copie).
# Aucune valeur d'un serveur n'est écrite ici: noms et dossier sont des options.
{
  config,
  pkgs,
  lib,
  ...
}: let
  cfg = config.services.configmagic.site;
  inherit (cfg) apex www;
  canonique = if cfg.canonique == "www" then www else apex;
  autre = if cfg.canonique == "www" then apex else www;
  inherit (cfg) racine;
in {
  options.services.configmagic.site = {
    enable = lib.mkEnableOption "site statique (Caddy sert le dossier `racine`)";
    apex = lib.mkOption {type = lib.types.str; description = "Nom nu du domaine.";};
    www = lib.mkOption {type = lib.types.str; description = "Nom en www.";};
    racine = lib.mkOption {type = lib.types.str; description = "Dossier servi (et rempli par la construction).";};
    canonique = lib.mkOption {
      type = lib.types.enum ["www" "apex"];
      default = "www";
      description = "Nom de référence: `www` (l'apex y est redirigé en 301) ou `apex` (www y est redirigé).";
    };
    build = {
      enable = lib.mkEnableOption "construction du site par une minuterie (git pull, mkdocs build, copie vers ${racine}); FAUX par défaut";
      depot = lib.mkOption {
        type = lib.types.str;
        default = "https://github.com/chris2fr/configmagic.git";
        description = "Dépôt Git du site. S'il est privé, il faudra un accès (clé de déploiement): non géré ici.";
      };
      scriptConstruction = lib.mkOption {
        type = lib.types.str;
        default = "scripts/build-site.sh";
        description = "Script du dépôt qui construit TOUT le site dans <dépôt>/site (page d'accueil par langue, /en/ et /fr/ construits chacun par MkDocs, redirections des anciennes adresses). Lancé depuis la racine du dépôt.";
      };
      minuterie = lib.mkOption {
        type = lib.types.str;
        default = "hourly";
        description = "Fréquence (OnCalendar de systemd).";
      };
    };
  };

  config = lib.mkIf cfg.enable (lib.mkMerge [
    {
      # Dossier créé s'il manque (propriétaire root); s'il existe déjà, propriétaire et droits ne sont pas modifiés.
      systemd.tmpfiles.rules = lib.optional (!cfg.build.enable) "d ${racine} - - - -";

      services.caddy.virtualHosts.${canonique}.extraConfig = ''
        root * ${racine}
        encode zstd gzip
        file_server
        # MkDocs produit un 404.html à la racine
        handle_errors {
          rewrite * /404.html
          file_server
        }
      '';
      services.caddy.virtualHosts.${autre}.extraConfig = "redir https://${canonique}{uri} permanent";
    }

    (lib.mkIf cfg.build.enable {
      users.groups.configmagic-site = {};
      users.users.configmagic-site = {
        isSystemUser = true;
        group = "configmagic-site";
        home = "/var/lib/configmagic-site";
      };
      systemd.tmpfiles.rules = [
        "d /var/lib/configmagic-site 0750 configmagic-site configmagic-site -"
        "d ${racine} 0755 configmagic-site configmagic-site -"
        # Des dossiers du site (admin/server, en/admin/server, fr/admin/server) n'appartenaient pas à configmagic-site (créés hors du service): rsync ne pouvait ni y écrire ni changer leur groupe (exit 23). `Z` rend récursivement le site à l'utilisateur du service à chaque activation.
        "Z ${racine} - configmagic-site configmagic-site -"
      ];
      systemd.services.configmagic-site-build = {
        description = "Construit le site ${canonique} (MkDocs) dans ${racine}";
        # mkdocs, pymdown-extensions (tasklist) et babel (thème français)
        path = [pkgs.git pkgs.rsync (pkgs.python3.withPackages (p: [p.mkdocs p.pymdown-extensions p.babel]))];
        serviceConfig = {
          Type = "oneshot";
          User = "configmagic-site";
          Group = "configmagic-site";
          StateDirectory = "configmagic-site";
          WorkingDirectory = "/var/lib/configmagic-site";
          ReadWritePaths = [racine "/var/lib/configmagic-site"];
          ProtectSystem = "strict";
          ProtectHome = true;
          PrivateTmp = true;
          NoNewPrivileges = true;
        };
        # Construit dans un dossier temporaire PUIS copie: un échec de mkdocs ne vide jamais le site. `--delete` ne s'applique qu'à la copie réussie.
        script = ''
          set -eu
          if [ -d src/.git ]; then git -C src pull --ff-only; else git clone --depth 1 ${lib.escapeShellArg cfg.build.depot} src; fi
          rm -rf site-nouveau
          # le script construit src/site (strict) puis écrit la page d'accueil par langue et les redirections; il supprime d'abord src/site
          (cd src && ${pkgs.bash}/bin/sh ${lib.escapeShellArg cfg.build.scriptConstruction})
          mv src/site site-nouveau
          [ -f site-nouveau/index.html ] || { echo "construction sans index.html: site non remplacé" >&2; exit 1; }
          # -rlt et pas -a: ne pas tenter de changer propriétaire, groupe ni périmètres (le service n'est pas root); les droits sont fixés ici
          rsync -rlt --chmod=D755,F644 --delete site-nouveau/ ${racine}/
        '';
      };
      systemd.timers.configmagic-site-build = {
        wantedBy = ["timers.target"];
        timerConfig = {
          OnCalendar = cfg.build.minuterie;
          Persistent = true;
        };
      };
    })
  ]);
}
