# Dépôts Fossil PUBLICS en lecture seule et sans connexion: Caddy (TLS) -> nginx dédié -> `fossil server --scgi` sur des COPIES.
# Principe de sécurité: l'instance publique ne voit JAMAIS les vrais dépôts. Un service (minuteur) copie, par l'API de sauvegarde de SQLite, les seuls dépôts publics
# (`nobody` a exactement « gjhorz », `anonymous` rien), sans compte utilisable dans la copie, et écrit la page d'accueil statique (services/fossil-public.py).
# Un dépôt qui cesse d'être public disparaît au passage suivant.
# Aucune valeur d'un serveur n'est écrite ici: nom, ports, dossier source et adresse d'écriture sont des options. Le groupe `fossil` doit exister.
self: {
  config,
  pkgs,
  lib,
  ...
}: let
  configmagicSrc = cfg.sources; # sources ConfigMagic (services/)
  cfg = config.services.configmagic.public;
  etat = "/var/lib/fossil-public";
  depots = "${etat}/depots";
  www = "${etat}/www";
  maison = "${etat}/home"; # FOSSIL_HOME inscriptible (Fossil refuse de démarrer sans)
  conf = pkgs.writeText "fossil-public-nginx.conf" ''
    daemon off;
    pid /run/fossil-public-front/nginx.pid;
    error_log stderr;
    events { worker_connections 256; }
    http {
      access_log off;
      client_body_temp_path /run/fossil-public-front/body;
      proxy_temp_path /run/fossil-public-front/proxy;
      fastcgi_temp_path /run/fossil-public-front/fcgi;
      uwsgi_temp_path /run/fossil-public-front/uwsgi;
      scgi_temp_path /run/fossil-public-front/scgi;
      client_max_body_size 1m; # une lecture/un clone anonyme n'envoie que de petites requêtes
      limit_req_zone $http_x_real_ip zone=public:10m rate=10r/s; # adresse posée par Caddy (nginx n'écoute que sur 127.0.0.1)
      server {
        listen 127.0.0.1:${toString cfg.portFront};
        limit_req zone=public burst=40 nodelay;
        add_header X-Content-Type-Options nosniff always;
        if ($request_method !~ ^(GET|HEAD|POST)$) { return 405; }
        # page d'accueil statique écrite par le service de sélection
        location = / {
          root ${www};
          try_files /index.html =404;
        }
        # connexion, comptes, réglages et sorties d'essai: jamais ici (aucun compte n'est utilisable dans les copies, ceci est une seconde barrière)
        location ~ "/(login|logout|register|forgot|resetpw|reqpwreset|ckout|setup[a-z_]*|admin_[a-z_]*|user_[a-z_]*|sqlr?|test[a-z_-]*)$" {
          return 403;
        }
        location / {
          include ${pkgs.nginx}/conf/scgi_params;
          scgi_param SCRIPT_NAME "";
          scgi_param HTTPS on;
          scgi_param REMOTE_USER ""; # jamais d'identité venue d'ailleurs
          scgi_read_timeout 60s;
          scgi_pass 127.0.0.1:${toString cfg.portFossil};
        }
      }
    }
  '';
  python = "${pkgs.python3}/bin/python3 -I";
in {
  options.services.configmagic.public = {
    sources = lib.mkOption {
      type = lib.types.either lib.types.path lib.types.package;
      default = self;
      defaultText = lib.literalExpression "ce flake";
      description = "Sources ConfigMagic (contient services/).";
    };
    enable = lib.mkEnableOption "dépôts Fossil publics en lecture seule, sans connexion (copies)";
    hostname = lib.mkOption {
      type = lib.types.str;
      description = "Nom public (HTTPS par Caddy; DNS déjà couvert par le joker du domaine).";
    };
    source = lib.mkOption {
      type = lib.types.path;
      description = "Dossier des vrais dépôts (celui de l'hôte d'écriture), lu en lecture seule par le service de sélection.";
    };
    urlEcriture = lib.mkOption {
      type = lib.types.str;
      description = "Site où l'on écrit (avec connexion): lien « Source (écrire) » de chaque dépôt sur la page d'accueil.";
    };
    intervalle = lib.mkOption {
      type = lib.types.str;
      default = "*:0/5";
      description = "Fréquence (OnCalendar) de la sélection et des copies: retard maximum entre un changement de droits ou de contenu et sa publication.";
    };
    portFossil = lib.mkOption {
      type = lib.types.port;
      description = "Port local de Fossil (SCGI), à fournir.";
    };
    portFront = lib.mkOption {
      type = lib.types.port;
      description = "Port local du nginx dédié, à fournir.";
    };
  };

  config = lib.mkIf cfg.enable {
    assertions = [
      {
        assertion = config.users.groups ? fossil;
        message = "services.configmagic.public: le groupe « fossil » doit exister: le service de sélection lit les dépôts par ce groupe.";
      }
    ];

    users.users.fossil-public = {
      isSystemUser = true;
      group = "fossil-public";
      extraGroups = ["fossil"]; # lecture des vrais dépôts (0660 fossil:fossil)
      description = "Fossil public (copies en lecture seule)";
    };
    users.groups.fossil-public = {};

    # droits des dossiers par tmpfiles (jamais à la main): l'état appartient à fossil-public; la page d'accueil est lisible par le nginx dédié
    systemd.tmpfiles.rules = [
      "d ${etat} 0755 fossil-public fossil-public -"
      "d ${depots} 0750 fossil-public fossil-public -"
      "d ${www} 0755 fossil-public fossil-public -"
      "d ${maison} 0700 fossil-public fossil-public -"
      "z ${www}/index.html 0644 fossil-public fossil-public -"
    ];

    # --- sélection et copies (minuteur) ----------------------------------------------------------------------------------------------------
    systemd.services.fossil-public-selection = {
      description = "Copie les dépôts Fossil publics pour ${cfg.hostname} et écrit sa page d'accueil";
      environment = {
        PUBLIC_SRC = toString cfg.source;
        PUBLIC_DEST = depots;
        PUBLIC_WWW = www;
        PUBLIC_ECRITURE = cfg.urlEcriture;
      };
      serviceConfig = {
        Type = "oneshot";
        User = "fossil-public";
        Group = "fossil-public";
        ExecStart = "${python} ${configmagicSrc}/services/fossil-public.py";
        ProtectSystem = "strict";
        ProtectHome = true;
        PrivateTmp = true;
        NoNewPrivileges = true;
        ReadWritePaths = [depots www];
        ReadOnlyPaths = [(toString cfg.source)];
      };
    };
    systemd.timers.fossil-public-selection = {
      wantedBy = ["timers.target"];
      timerConfig = {
        OnCalendar = cfg.intervalle;
        OnBootSec = "1min";
        Persistent = true;
      };
    };

    # --- Fossil (SCGI, 127.0.0.1) sur les copies, en lecture seule ----------------------------------------------------------------------------
    systemd.services.fossil-public = {
      description = "Fossil (SCGI, lecture seule) pour ${cfg.hostname}";
      after = ["network.target" "fossil-public-selection.service"];
      wantedBy = ["multi-user.target"];
      environment.FOSSIL_HOME = maison;
      serviceConfig = {
        User = "fossil-public";
        Group = "fossil-public";
        WorkingDirectory = depots;
        ExecStart = "${pkgs.fossil}/bin/fossil server ${depots} --scgi --localhost --port ${toString cfg.portFossil} --baseurl https://${cfg.hostname}";
        Restart = "on-failure";
        RestartSec = 3;
        NoNewPrivileges = true;
        ProtectSystem = "strict";
        ProtectHome = true;
        PrivateTmp = true;
        ReadOnlyPaths = [depots];
        ReadWritePaths = [maison];
      };
    };

    # --- nginx dédié: aucune connexion, SCGI vers Fossil -----------------------------------------------------------------------------------
    systemd.services.fossil-public-front = {
      description = "nginx devant Fossil public (${cfg.hostname}): sans connexion";
      after = ["fossil-public.service"];
      wantedBy = ["multi-user.target"];
      serviceConfig = {
        ExecStartPre = "${pkgs.nginx}/bin/nginx -t -c ${conf} -e /dev/null";
        ExecStart = "${pkgs.nginx}/bin/nginx -c ${conf} -e /dev/stderr";
        RuntimeDirectory = "fossil-public-front";
        DynamicUser = true;
        Restart = "on-failure";
        NoNewPrivileges = true;
        ProtectSystem = "strict";
        ProtectHome = true;
        PrivateTmp = true;
        ReadOnlyPaths = [www];
      };
    };

    # --- Caddy: TLS, rien en clair (http:// redirige vers https) ----------------------------------------------------------------------------
    services.caddy.virtualHosts."http://${cfg.hostname}".extraConfig = "redir https://{host}{uri} permanent";
    services.caddy.virtualHosts.${cfg.hostname}.extraConfig = ''
      encode zstd gzip
      header Strict-Transport-Security "max-age=31536000"
      request_body {
        max_size 1MB
      }
      reverse_proxy 127.0.0.1:${toString cfg.portFront} {
        header_up X-Real-IP {remote_host}
      }
    '';
  };
}
