# « Demander l'accès » et création de projets (services/acces-*.py), pour NixOS:
# Caddy (TLS) -> nginx dédié (auth_request, en-tête de confiance X-Forwarded-Email) -> service; oauth2-proxy dédié sans liste d'adresses (tout compte du fournisseur d'identité);
# c'est la validation par un administrateur qui donne l'accès. Aucun courriel n'est envoyé.
# Aucune valeur d'un serveur n'est écrite ici: noms, ports, chemins et fournisseur d'identité sont des options.
self: {
  config,
  pkgs,
  lib,
  ...
}: let
  configmagicSrc = cfg.source; # sources ConfigMagic (services/)
  cfg = config.services.configmagic.access;
  etc = cfg.dossierConfig;
  donnees = "/var/lib/configmagic-acces";
  # seulement pour les contenus de départ des nouveaux projets (option modeles)
  programme = pkgs.callPackage ./package.nix {src = cfg.source;};
  conf = pkgs.writeText "configmagic-acces-nginx.conf" ''
    daemon off;
    pid /run/configmagic-acces-front/nginx.pid;
    error_log stderr;
    events { worker_connections 128; }
    http {
      access_log off;
      client_body_temp_path /run/configmagic-acces-front/body;
      proxy_temp_path /run/configmagic-acces-front/proxy;
      fastcgi_temp_path /run/configmagic-acces-front/fcgi;
      uwsgi_temp_path /run/configmagic-acces-front/uwsgi;
      scgi_temp_path /run/configmagic-acces-front/scgi;
      client_max_body_size 16k;
      client_header_buffer_size 16k;
      large_client_header_buffers 4 32k;
      server {
        listen 127.0.0.1:${toString cfg.portFront};
        location = /_auth {
          internal;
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
        location @connexion {
          return 302 https://${cfg.hostname}/oauth2/start?rd=https://${cfg.hostname}$request_uri;
        }
        location / {
          auth_request /_auth;
          error_page 401 = @connexion;
          auth_request_set $courriel $upstream_http_x_auth_request_email;
          # SEULE source de l'en-tête de confiance: l'adresse vérifiée par oauth2-proxy (proxy_set_header ÉCRASE toute valeur envoyée par le client)
          proxy_set_header X-Forwarded-Email $courriel;
          proxy_set_header Authorization "";
          proxy_set_header Cookie "";
          proxy_pass http://127.0.0.1:${toString cfg.portService};
        }
      }
    }
  '';
in {
  options.services.configmagic.access = {
    modeles = lib.mkOption {
      type = lib.types.bool;
      default = false;
      description = "Proposer un contenu de départ (serveurs et services, un client, une association) à la création d'un projet: pages, fichiers et types de tickets, écrits une fois par `configmagic-server template`.";
    };
    enable = lib.mkEnableOption "page « demander l'accès » sous <hostname> (connexion Keycloak, demandes dans un dossier, validation par le site d'administration)";
    issuerUrl = lib.mkOption {type = lib.types.str; description = "Émetteur OIDC (royaume Keycloak).";};
    issuerHote = lib.mkOption {type = lib.types.str; description = "Nom d'hôte de l'émetteur (redirection de déconnexion).";};
    source = lib.mkOption {
      type = lib.types.path;
      default = self;
      defaultText = lib.literalExpression "le flake configmagic";
      description = "Sources ConfigMagic (contient services/).";
    };
    dossierConfig = lib.mkOption {type = lib.types.str; description = "Dossier de configuration (fichier oauth2-proxy-acces.env).";};
    redirigerHttp = lib.mkOption {
      type = lib.types.bool;
      default = true;
      description = "http://<hostname> renvoie une redirection permanente vers https (même chemin). Faux: la connexion en clair est coupée (abort).";
    };
    hostname = lib.mkOption {
      type = lib.types.str;
      description = "Nom public (HTTPS par Caddy; DNS déjà couvert par le joker du domaine).";
    };
    clientId = lib.mkOption {
      type = lib.types.str;
      description = "Client Keycloak . Son URI de redirection https://<hostname>/oauth2/callback doit y figurer, et son secret être celui de <dossierConfig>/oauth2-proxy-acces.env.";
    };
    depots = lib.mkOption {
      type = lib.types.str;
      description = "Dossier des dépôts: la liste des projets proposés (fichiers .fossil, trois niveaux au plus, liens symboliques ignorés). Lecture seule.";
    };
    listes = lib.mkOption {
      type = lib.types.str;
      description = "Dossier des listes d'adresses par projet (le site d'administration: <projet, « / » écrit « ~ »>.txt). Lecture seule: sert à la page d'accueil filtrée de l'hôte dossier (« Mes dépôts »).";
    };
    administrateurs = lib.mkOption {
      type = lib.types.listOf lib.types.str;
      description = "Fichiers d'adresses des administrateurs globaux: la page « Mes dépôts » leur montre TOUS les dépôts de l'hôte.";
    };
    nouveauxProjets = lib.mkOption {
      type = lib.types.nullOr lib.types.str;
      default = null;
      example = "/srv/fossil";
      description = "Dossier où naissent les nouveaux dépôts <nom>.fossil (celui que sert votre serveur Fossil). Active, sur la page d'accès, « Créer ou demander un projet » (/nouveau): un administrateur global crée directement, les autres demandent et un administrateur accepte sur /projets; un service crée ensuite le dépôt, la liste du demandeur et son entrée dans le fichier de la porte. null: fonction désactivée.";
    };
    prefixeListe = lib.mkOption {
      type = lib.types.str;
      default = "";
      example = "fossil~";
      description = "Préfixe du fichier de liste d'un nouveau projet dans `listes` (<préfixe><nom>.txt, comme le site d'administration les nomme).";
    };
    fichierHote = lib.mkOption {
      type = lib.types.nullOr lib.types.str;
      default = null;
      example = "/etc/exemple/hotes.txt";
      description = "Fichier d'adresses de la porte de l'hôte (le --host-list de configmagic-server): l'adresse du demandeur y est ajoutée à la création du projet (le site d'administration le recalcule ensuite depuis les listes). null: pas de fichier de porte.";
    };
    fileeditGlob = lib.mkOption {
      type = lib.types.str;
      default = "";
      example = "*.md,*.wiki,*.txt";
      description = "Fichiers modifiables dans le navigateur (/fileedit) sur les nouveaux projets; vide: aucun. À ne renseigner que si les requêtes passent par la vérification des secrets (configmagic-server guard).";
    };
    portService = lib.mkOption {
      type = lib.types.port;
      description = "Port local du service (127.0.0.1 seulement), à fournir.";
    };
    portFront = lib.mkOption {
      type = lib.types.port;
      description = "Port local de l'nginx dédié (127.0.0.1 seulement), à fournir.";
    };
    portSso = lib.mkOption {
      type = lib.types.port;
      description = "Port local de l'oauth2-proxy dédié (127.0.0.1 seulement), à fournir.";
    };
  };

  config = lib.mkIf cfg.enable {
    assertions = [
      {
        assertion = config.users.groups ? fossil;
        message = "services.configmagic.access a besoin du groupe fossil (users.groups.fossil): le site d'administration lit et met à jour les demandes par ce groupe.";
      }
    ];

    users.users.configmagic-acces = {
      isSystemUser = true;
      group = "fossil"; # les demandes (0660) restent lisibles et modifiables par le site d'administration (groupe fossil)
      home = "/var/empty";
      shell = "${pkgs.shadow}/bin/nologin";
    };

    systemd.tmpfiles.rules = [
      "d ${etc} 0750 root fossil -"
      "d ${donnees} 2770 configmagic-acces fossil -"
      "d ${donnees}/demandes 2770 configmagic-acces fossil -"
    ] ++ lib.optionals (cfg.nouveauxProjets != null) [
      "d ${donnees}/projets 2770 configmagic-acces fossil -"
      "d ${donnees}/fossil-home 0700 configmagic-acces fossil -"
    ] ++ [
      "z ${etc}/oauth2-proxy-acces.env 0600 root root -"
    ];

    systemd.services.configmagic-acces = {
      description = "Page « demander l'accès » (127.0.0.1:${toString cfg.portService})";
      after = ["network.target"];
      wantedBy = ["multi-user.target"];
      environment = {
        ACCES_DEPOTS = cfg.depots;
        ACCES_MODELES = lib.optionalString cfg.modeles "1";
        ACCES_DATA = donnees;
        ACCES_PUBLIC = "https://${cfg.hostname}";
        ACCES_PORT = toString cfg.portService;
        ACCES_EMAILS = cfg.listes;
        ACCES_ADMINS = lib.concatStringsSep ":" cfg.administrateurs;
      } // lib.optionalAttrs (cfg.nouveauxProjets != null) {
        ACCES_NOUVEAUX = cfg.nouveauxProjets;
        ACCES_PREFIXE_LISTE = cfg.prefixeListe;
      };
      serviceConfig = {
        User = "configmagic-acces";
        Group = "fossil";
        UMask = "0007";
        ExecStart = "${pkgs.python3}/bin/python3 -I ${configmagicSrc}/services/acces-demandes.py";
        Restart = "on-failure";
        RestartSec = 3;
        NoNewPrivileges = true;
        ProtectSystem = "strict";
        ProtectHome = true;
        PrivateTmp = true;
        ReadWritePaths = [donnees];
        ReadOnlyPaths = [cfg.depots cfg.listes] ++ cfg.administrateurs;
        MemoryMax = "128M";
      };
    };

    systemd.services.configmagic-acces-front = {
      description = "nginx devant la page de demande d'accès (${cfg.hostname}): connexion SSO puis proxy";
      after = ["configmagic-acces.service" "configmagic-acces-sso.service"];
      wantedBy = ["multi-user.target"];
      serviceConfig = {
        ExecStartPre = "${pkgs.nginx}/bin/nginx -t -c ${conf} -e /dev/null";
        ExecStart = "${pkgs.nginx}/bin/nginx -c ${conf} -e /dev/stderr";
        RuntimeDirectory = "configmagic-acces-front";
        DynamicUser = true;
        Restart = "on-failure";
        NoNewPrivileges = true;
        ProtectSystem = "strict";
        ProtectHome = true;
        PrivateTmp = true;
      };
    };

    systemd.services.configmagic-acces-sso = {
      description = "oauth2-proxy (connexion Keycloak, tout compte) devant ${cfg.hostname}";
      after = ["network-online.target" "caddy.service"];
      wants = ["network-online.target"];
      wantedBy = ["multi-user.target"];
      unitConfig.ConditionPathExists = ["${etc}/oauth2-proxy-acces.env"];
      startLimitIntervalSec = 0;
      serviceConfig = {
        DynamicUser = true;
        EnvironmentFile = "${etc}/oauth2-proxy-acces.env";
        ExecStart = lib.concatStringsSep " " [
          "${pkgs.oauth2-proxy}/bin/oauth2-proxy"
          "--provider=keycloak-oidc"
          "--oidc-issuer-url=${cfg.issuerUrl}"
          "--client-id=${cfg.clientId}"
          "--redirect-url=https://${cfg.hostname}/oauth2/callback"
          "--http-address=127.0.0.1:${toString cfg.portSso}"
          "--upstream=static://202"
          "--reverse-proxy=true"
          "--email-domain=*" # pas de liste: n'importe quel compte Keycloak (adresse vérifiée par Keycloak); c'est la validation par un administrateur qui donne l'accès
          "--user-id-claim=email"
          "--code-challenge-method=S256"
          "--cookie-name=_oauth2_proxy_acces"
          "--cookie-secure=true"
          "--cookie-httponly=true"
          "--cookie-samesite=lax"
          "--cookie-expire=2h"
          "--skip-provider-button=true"
          "--whitelist-domain=${cfg.issuerHote}"
          "--whitelist-domain=${cfg.hostname}" # le rd absolu de nginx (@connexion) vers cet hôte: sinon refusé et la personne atterrit sur / (adresse demandée perdue)
          "--set-xauthrequest=true"
        ];
        Restart = "on-failure";
        RestartSec = "15s";
        NoNewPrivileges = true;
        ProtectSystem = "strict";
        ProtectHome = true;
        PrivateTmp = true;
      };
    };

    # Création des projets acceptés: dépôt Fossil + liste + porte. Lancée à chaque changement de /projets et toutes les 10 minutes (reprise après échec temporaire; une demande en erreur n'est pas rejouée).
    systemd.services.configmagic-acces-projets = lib.mkIf (cfg.nouveauxProjets != null) {
      description = "Crée les projets Fossil acceptés sur la page d'accès";
      environment = {
        ACCES_DATA = donnees;
        ACCES_NOUVEAUX = cfg.nouveauxProjets;
        ACCES_EMAILS = cfg.listes;
        ACCES_PREFIXE_LISTE = cfg.prefixeListe;
        ACCES_FOSSIL = "${pkgs.fossil}/bin/fossil";
        ACCES_CONFIGMAGIC = lib.optionalString cfg.modeles "${programme}/bin/configmagic-server";
        # `fossil new` exige un dossier personnel INSCRIPTIBLE (« home directory must be writeable », code 1, reproduit): FOSSIL_HOME, sous le dossier de données (tmpfiles)
        HOME = "/var/empty";
        FOSSIL_HOME = "${donnees}/fossil-home";
      } // lib.optionalAttrs (cfg.fichierHote != null) {ACCES_HOTES = cfg.fichierHote;}
        // lib.optionalAttrs (cfg.fileeditGlob != "") {ACCES_FILEEDIT_GLOB = cfg.fileeditGlob;};
      serviceConfig = {
        Type = "oneshot";
        User = "configmagic-acces";
        Group = "fossil";
        UMask = "0007";
        ExecStart = "${pkgs.python3}/bin/python3 -I ${configmagicSrc}/services/acces-projets-creer.py";
        NoNewPrivileges = true;
        ProtectSystem = "strict";
        ProtectHome = true;
        PrivateTmp = true;
        ReadWritePaths = [donnees cfg.nouveauxProjets cfg.listes] ++ lib.optional (cfg.fichierHote != null) (builtins.dirOf cfg.fichierHote);
        MemoryMax = "256M";
      };
    };
    systemd.paths.configmagic-acces-projets = lib.mkIf (cfg.nouveauxProjets != null) {
      wantedBy = ["multi-user.target"];
      pathConfig.PathChanged = "${donnees}/projets";
    };
    systemd.timers.configmagic-acces-projets = lib.mkIf (cfg.nouveauxProjets != null) {
      wantedBy = ["timers.target"];
      timerConfig = {
        OnCalendar = "*:0/10";
        Persistent = true;
      };
    };

    services.caddy.virtualHosts."http://${cfg.hostname}".extraConfig = if cfg.redirigerHttp then "redir https://{host}{uri} permanent" else "abort"; # redirection permanente (rien servi en clair)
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
