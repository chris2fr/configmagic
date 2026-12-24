# ConfigMagic Hub (`configmagic-hub`) : projets, administration (/admin) et demandes d'accès (/access) à une seule adresse.
# Caddy (TLS) -> nginx dédié -> configmagic-hub sur 127.0.0.1 ; oauth2-proxy dédié. Trois manières d'être reconnu, toutes vérifiées avant que le hub ne croie quoi que ce soit :
#   - navigateur : session oauth2-proxy ; nginx ÉCRASE X-Forwarded-Email avec l'adresse vérifiée ;
#   - programmes (`configmagic login`) : jeton porteur, vérifié par oauth2-proxy (audiencesJetons) ;
#   - Fossil (autosync, clone) : `Authorization: Basic` (jeton de synchronisation ou clé temporaire), en https SEULEMENT, transmis au hub qui le vérifie lui-même.
# TOUT compte du service de connexion peut se connecter (il faut pouvoir demander un accès) : ce qu'il atteint est décidé par le hub, d'après la liste de chaque projet.
# La recherche de secrets sur les modifications web (/fileedit) est faite par le hub lui-même : pas de service « garde » en plus.
# Peut tourner à côté des modules admin, acces et doors : activer celui-ci ne coupe rien. Ne pas faire créer les projets par deux services (voir l'assertion).
# Aucune valeur d'un serveur n'est écrite ici.
# Mise en route (hors dépôt) : client confidentiel chez le fournisseur d'identité, adresse de retour https://<hostname>/oauth2/callback ;
# <dossierConfig>/oauth2-proxy-hub.env (root, 0600 : OAUTH2_PROXY_CLIENT_SECRET, OAUTH2_PROXY_COOKIE_SECRET) ; le fichier des administrateurs. Le groupe `fossil` doit exister.
# État à conserver : /var/lib/configmagic-hub (jetons, clés, demandes) et /var/log/configmagic-hub.log.
self: {
  config,
  pkgs,
  lib,
  ...
}: let
  cfg = config.services.configmagic.hub;
  etc = cfg.dossierConfig;
  etat = "/var/lib/configmagic-hub";
  acces = config.services.configmagic.access or {};
  admin = config.services.configmagic.admin or {};
  configmagic = pkgs.callPackage ./package.nix {
    src = cfg.source;
    inherit (cfg) version;
    pname = "configmagic-hub";
    subPackage = "cmd/configmagic-hub";
  };
  configAuth = pkgs.writeText "configmagic-hub.json" (builtins.toJSON ({
    auth = [
      {
        type = "header";
        header = "X-Forwarded-Email";
        trusted_proxies = ["127.0.0.1"];
      }
      {
        type = "token";
        tokens_file = cfg.fichierJetons;
      }
    ]
    # pour l'annonce faite à `configmagic login` (/.well-known/configmagic) : les jetons porteurs, eux, sont vérifiés par oauth2-proxy et n'atteignent pas le hub
    ++ lib.optional (cfg.audiencesJetons != []) {
      type = "bearer";
      issuer = cfg.issuerUrl;
      audience = lib.head cfg.audiencesJetons;
    };
  }
  // lib.optionalAttrs (cfg.audiencesJetons != []) {
    discovery.client_id = lib.head cfg.audiencesJetons;
  }));
  amont = "http://127.0.0.1:${toString cfg.portHub}";
  # tout en-tête d'identité venu du client est effacé
  effacer = ''
    proxy_set_header X-Auth-Request-Email "";
    proxy_set_header X-Auth-Request-User "";
    proxy_set_header X-Forwarded-User "";
  '';
  conf = pkgs.writeText "configmagic-hub-nginx.conf" ''
    daemon off;
    pid /run/configmagic-hub-front/nginx.pid;
    error_log stderr;
    events { worker_connections 256; }
    http {
      access_log off;
      client_body_temp_path /run/configmagic-hub-front/body;
      proxy_temp_path /run/configmagic-hub-front/proxy;
      fastcgi_temp_path /run/configmagic-hub-front/fcgi;
      uwsgi_temp_path /run/configmagic-hub-front/uwsgi;
      scgi_temp_path /run/configmagic-hub-front/scgi;
      client_max_body_size 200m;
      # Basic n'est honoré qu'arrivé en https (X-Forwarded-Proto posé par Caddy)
      map "$http_x_forwarded_proto:$http_authorization" $sync_basic { default 0; "~*^https:Basic " 1; }
      map $sync_basic $basic_transmis { default ""; 1 $http_authorization; }
      # limite de débit du seul chemin à jeton, par adresse cliente (clé vide : pas de limite)
      map $sync_basic $cle_jeton { default ""; 1 $http_x_real_ip; }
      limit_req_zone $cle_jeton zone=jeton:10m rate=10r/s;
      limit_req_status 429;
      # Cookies du SSO (jeton découpé en morceaux) + cookies de Fossil
      client_header_buffer_size 16k;
      large_client_header_buffers 4 32k;
      server {
        listen 127.0.0.1:${toString cfg.portFront};
        limit_req zone=jeton burst=60 delay=30;
        location = /_auth {
          internal;
          # un Basic (en https) ne passe pas par oauth2-proxy : le hub le vérifie, et ne reçoit alors aucune adresse
          if ($sync_basic) { return 204; }
          proxy_pass http://127.0.0.1:${toString cfg.portSso}/oauth2/auth;
          proxy_pass_request_body off;
          proxy_set_header Content-Length "";
          proxy_set_header Host $http_host;
          proxy_set_header X-Real-IP $remote_addr;
          proxy_set_header X-Forwarded-Uri $request_uri;
        }
        location = /logout {
          return 302 https://${cfg.hostname}/oauth2/sign_out?rd=${lib.escapeURL "${cfg.issuerUrl}/protocol/openid-connect/logout"};
        }
        # ce que le serveur dit de lui aux programmes, avant toute connexion (valeurs publiques)
        location ~ ^(/admin)?/\.well-known/configmagic$ {
          proxy_set_header Host $host;
          proxy_set_header X-Forwarded-Email "";
          proxy_set_header Authorization "";
          proxy_set_header Cookie "";
          ${effacer}
          proxy_pass ${amont};
        }
        location @connexion {
          if ($http_authorization != "") { return 401; }
          return 302 https://${cfg.hostname}/oauth2/start?rd=https://${cfg.hostname}$request_uri;
        }
        location / {
          auth_request /_auth;
          error_page 401 = @connexion;
          auth_request_set $courriel $upstream_http_x_auth_request_email;
          # SEULE source de l'en-tête de confiance (vide : nginx ne l'envoie pas)
          proxy_set_header X-Forwarded-Email $courriel;
          proxy_set_header Authorization $basic_transmis;
          proxy_set_header Host $host;
          ${effacer}
          proxy_read_timeout 300s;
          proxy_pass ${amont};
        }
      }
    }
  '';
in {
  options.services.configmagic.hub = {
    enable = lib.mkEnableOption "ConfigMagic Hub (projets, administration et demandes d'accès à une seule adresse)";
    hostname = lib.mkOption {
      type = lib.types.str;
      description = "Nom public (HTTPS par Caddy ; DNS à faire chez le maître de la zone).";
    };
    issuerUrl = lib.mkOption {
      type = lib.types.str;
      description = "Émetteur OIDC (Keycloak).";
    };
    issuerHote = lib.mkOption {
      type = lib.types.str;
      description = "Nom d'hôte de l'émetteur.";
    };
    clientId = lib.mkOption {
      type = lib.types.str;
      description = "Client Keycloak propre au hub ; adresse de retour : https://<hostname>/oauth2/callback.";
    };
    audiencesJetons = lib.mkOption {
      type = lib.types.listOf lib.types.str;
      default = [];
      example = ["mon-client-cli"];
      description = "Clients Keycloak dont les jetons porteurs (`configmagic login`) sont acceptés, en plus de clientId ; le premier est celui annoncé au programme (client public). Vide : jetons porteurs refusés, les programmes ne peuvent pas administrer.";
    };
    source = lib.mkOption {
      type = lib.types.either lib.types.path lib.types.package;
      default = self;
      defaultText = lib.literalExpression "ce flake";
      description = "Sources ConfigMagic à construire.";
    };
    version = lib.mkOption {
      type = lib.types.str;
      default = self.shortRev or self.dirtyShortRev or "dev";
      defaultText = lib.literalExpression "le commit du flake";
      description = "Version affichée : un numéro sans « v » ou un commit.";
    };
    dossierConfig = lib.mkOption {
      type = lib.types.str;
      description = "Dossier de configuration (listes, admins.txt, secrets du SSO).";
    };
    depots = lib.mkOption {
      type = lib.types.str;
      description = "Dossier des <projet>.fossil (sous-dossiers compris). Le hub y écrit : groupe fossil, dossiers 2770, dépôts 0660.";
    };
    rootFolder = lib.mkOption {
      type = lib.types.str;
      default = "";
      example = "fossil";
      description = "Sous-dossier de `depots` dont les projets sont servis à /<nom>/ ; les nouveaux projets y naissent. Les listes gardent leur nom <dossier>~<nom>.txt.";
    };
    listes = lib.mkOption {
      type = lib.types.str;
      default = "${cfg.dossierConfig}/emails";
      defaultText = lib.literalExpression ''"''${dossierConfig}/emails"'';
      description = "Dossier des listes d'adresses par projet (`--emails-dir`).";
    };
    administrateurs = lib.mkOption {
      type = lib.types.str;
      default = "${cfg.dossierConfig}/admins.txt";
      defaultText = lib.literalExpression ''"''${dossierConfig}/admins.txt"'';
      description = "Fichier des administrateurs globaux, une adresse par ligne.";
    };
    fichierHote = lib.mkOption {
      type = lib.types.nullOr lib.types.str;
      default = null;
      description = "Fichier d'adresses d'une autre porte (`--host-list`), tant que les portes actuelles tournent. null : aucun.";
    };
    demandes = lib.mkOption {
      type = lib.types.str;
      default = "${etat}/demandes";
      description = "Dossier des demandes d'accès, nommé « demandes » ; les demandes de projet vont dans « projets » à côté. Peut être celui du module acces.";
    };
    fichierJetons = lib.mkOption {
      type = lib.types.str;
      default = "${etat}/jetons.json";
      description = "Jetons de synchronisation du hub. Ceux du site d'administration actuel ne sont pas repris d'office (fichier à lui, 0600).";
    };
    nouveauxProjets = lib.mkOption {
      type = lib.types.bool;
      default = false;
      description = "Demander un projet sur /access/new et créer ceux qui sont acceptés (`--new-projects`).";
    };
    fileeditGlob = lib.mkOption {
      type = lib.types.str;
      default = "";
      example = "*.md,*.wiki,*.txt";
      description = "Fichiers des nouveaux projets modifiables dans le navigateur ; vide : aucun.";
    };
    comptes = lib.mkOption {
      type = lib.types.nullOr lib.types.str;
      default = null;
      example = "5m";
      description = "Créer à cette période les comptes Fossil des personnes des listes (`--accounts-every`). null : les portes actuelles (module doors) le font déjà.";
    };
    adressesConsole = lib.mkOption {
      type = lib.types.listOf lib.types.str;
      default = [];
      example = ["*=https://console.example.org/*"];
      description = "Page de chaque projet dans la console (`--console-url`).";
    };
    redirigerHttp = lib.mkOption {
      type = lib.types.bool;
      default = true;
      description = "http://<hostname> renvoie vers https. Faux : la connexion en clair est coupée.";
    };
    portHub = lib.mkOption {
      type = lib.types.port;
      description = "Port local du hub (127.0.0.1), à fournir.";
    };
    portFront = lib.mkOption {
      type = lib.types.port;
      description = "Port local de l'nginx dédié, à fournir.";
    };
    portSso = lib.mkOption {
      type = lib.types.port;
      description = "Port local de l'oauth2-proxy dédié, à fournir.";
    };
  };

  config = lib.mkIf cfg.enable {
    assertions = [
      {
        assertion = config.users.groups ? fossil;
        message = "services.configmagic.hub a besoin du groupe fossil (users.groups.fossil).";
      }
      {
        assertion = baseNameOf cfg.demandes == "demandes";
        message = "services.configmagic.hub.demandes doit être un dossier nommé « demandes ».";
      }
      {
        assertion = !(cfg.nouveauxProjets && (acces.enable or false) && (acces.nouveauxProjets or null) != null && cfg.demandes == "/var/lib/configmagic-acces/demandes");
        message = "Deux services créeraient les mêmes projets : retirer services.configmagic.access.nouveauxProjets, ou donner au hub un autre dossier de demandes.";
      }
    ];

    users.users.configmagic-hub = {
      isSystemUser = true;
      group = "fossil"; # ce qu'il crée reste lisible et modifiable par les services Fossil existants
      home = "/var/empty";
      shell = "${pkgs.shadow}/bin/nologin";
    };

    systemd.tmpfiles.rules =
      [
        "f /var/log/configmagic-hub.log 0640 configmagic-hub fossil -"
        "z ${etc}/oauth2-proxy-hub.env 0600 root root -"
      ]
      # le dossier des listes et celui de configuration ne sont déclarés ici que si le module admin ne le fait pas
      ++ lib.optionals (!((admin.enable or false) && admin.dossierConfig == etc)) [
        "d ${etc} 0750 root fossil -"
        "d ${cfg.listes} 2770 configmagic-hub fossil -"
        "z ${cfg.administrateurs} 0640 root fossil -"
      ]
      ++ lib.optionals (lib.hasPrefix "${etat}/" cfg.demandes) [
        "d ${etat} 0750 configmagic-hub fossil -"
        "d ${cfg.demandes} 2770 configmagic-hub fossil -"
      ]
      ++ lib.optional (cfg.fichierHote != null && !(admin.enable or false)) "d ${builtins.dirOf cfg.fichierHote} 2770 configmagic-hub fossil -";

    systemd.services.configmagic-hub = {
      description = "ConfigMagic Hub (127.0.0.1:${toString cfg.portHub})";
      after = ["network.target"];
      wantedBy = ["multi-user.target"];
      environment = {
        CONFIGMAGIC_FOSSIL = "${pkgs.fossil}/bin/fossil";
        HOME = etat; # Fossil écrit sa configuration dans le dossier personnel
      };
      serviceConfig = {
        User = "configmagic-hub";
        Group = "fossil";
        UMask = "0002";
        ExecStart = lib.escapeShellArgs ([
            "${configmagic}/bin/configmagic-hub"
            "--config"
            "${configAuth}"
            "--repos"
            cfg.depots
            "--emails-dir"
            cfg.listes
            "--admins"
            cfg.administrateurs
            "--requests-dir"
            cfg.demandes
            "--state-dir"
            etat
            "--audit"
            "/var/log/configmagic-hub.log"
            "--listen"
            "127.0.0.1:${toString cfg.portHub}"
            "--public-url"
            "https://${cfg.hostname}"
            "--skin-sso-logout"
            "/logout"
          ]
          ++ lib.optionals (cfg.rootFolder != "") ["--root-folder" cfg.rootFolder]
          ++ lib.optional cfg.nouveauxProjets "--new-projects"
          ++ lib.optionals (cfg.fileeditGlob != "") ["--new-projects-fileedit-glob" cfg.fileeditGlob]
          ++ lib.optionals (cfg.comptes != null) ["--accounts-every" cfg.comptes]
          ++ lib.optionals (cfg.fichierHote != null) ["--host-list" cfg.fichierHote]
          ++ lib.concatMap (r: ["--console-url" r]) cfg.adressesConsole);
        StateDirectory = "configmagic-hub";
        StateDirectoryMode = "0750";
        Restart = "on-failure";
        RestartSec = 3;
        NoNewPrivileges = true;
        ProtectSystem = "strict";
        ProtectHome = true;
        PrivateTmp = true;
        ReadWritePaths =
          [cfg.depots cfg.listes "/var/log/configmagic-hub.log" (builtins.dirOf cfg.demandes)]
          ++ lib.optional (cfg.fichierHote != null) (builtins.dirOf cfg.fichierHote);
      };
    };

    systemd.services.configmagic-hub-front = {
      description = "nginx devant ConfigMagic Hub (${cfg.hostname})";
      after = ["configmagic-hub.service" "configmagic-hub-sso.service"];
      wantedBy = ["multi-user.target"];
      serviceConfig = {
        ExecStartPre = "${pkgs.nginx}/bin/nginx -t -c ${conf} -e /dev/null";
        ExecStart = "${pkgs.nginx}/bin/nginx -c ${conf} -e /dev/stderr";
        RuntimeDirectory = "configmagic-hub-front";
        DynamicUser = true;
        Restart = "on-failure";
        NoNewPrivileges = true;
        ProtectSystem = "strict";
        ProtectHome = true;
        PrivateTmp = true;
      };
    };

    systemd.services.configmagic-hub-sso = {
      description = "oauth2-proxy (connexion Keycloak) devant ConfigMagic Hub ${cfg.hostname}";
      after = ["network-online.target" "caddy.service"];
      wants = ["network-online.target"];
      wantedBy = ["multi-user.target"];
      unitConfig.ConditionPathExists = ["${etc}/oauth2-proxy-hub.env"];
      startLimitIntervalSec = 0;
      serviceConfig = {
        DynamicUser = true;
        EnvironmentFile = "${etc}/oauth2-proxy-hub.env";
        ExecStart = lib.concatStringsSep " " ([
            "${pkgs.oauth2-proxy}/bin/oauth2-proxy"
            "--provider=keycloak-oidc"
            "--oidc-issuer-url=${cfg.issuerUrl}"
            "--client-id=${cfg.clientId}"
            "--redirect-url=https://${cfg.hostname}/oauth2/callback"
            "--http-address=127.0.0.1:${toString cfg.portSso}"
            "--upstream=static://202"
            "--reverse-proxy=true"
            "--email-domain=*" # tout compte : les droits sont décidés par le hub
            "--user-id-claim=email"
            "--code-challenge-method=S256"
            "--cookie-name=_oauth2_proxy_hub"
            "--cookie-secure=true"
            "--cookie-httponly=true"
            "--cookie-samesite=lax"
            "--cookie-expire=8h"
            "--skip-provider-button=true"
            "--whitelist-domain=${cfg.issuerHote}"
            "--whitelist-domain=${cfg.hostname}"
            "--set-xauthrequest=true"
          ]
          ++ lib.optionals (cfg.audiencesJetons != []) (["--skip-jwt-bearer-tokens=true"] ++ map (a: "--oidc-extra-audience=${a}") cfg.audiencesJetons));
        Restart = "on-failure";
        RestartSec = "15s";
        NoNewPrivileges = true;
        ProtectSystem = "strict";
        ProtectHome = true;
        PrivateTmp = true;
      };
    };

    services.caddy.virtualHosts."http://${cfg.hostname}".extraConfig =
      if cfg.redirigerHttp
      then "redir https://{host}{uri} permanent"
      else "abort";
    services.caddy.virtualHosts.${cfg.hostname}.extraConfig = ''
      encode zstd gzip
      header Strict-Transport-Security "max-age=31536000"
      handle /oauth2/* {
        reverse_proxy 127.0.0.1:${toString cfg.portSso} {
          header_up X-Real-IP {remote_host}
          header_up X-Forwarded-Uri {uri}
        }
      }
      handle {
        reverse_proxy 127.0.0.1:${toString cfg.portFront} {
          header_up X-Real-IP {remote_host}
        }
      }
    '';
  };
}
