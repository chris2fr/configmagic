# Site d'administration ConfigMagic (`configmagic serve-admin`): Caddy (TLS) -> nginx dédié (auth_request) -> serve-admin; oauth2-proxy dédié avec liste d'accès au site.
# serve-admin ne fait confiance qu'à X-Forwarded-Email, que nginx écrase TOUJOURS avec l'adresse vérifiée par oauth2-proxy; il n'écoute que sur 127.0.0.1.
# Aucune valeur d'un serveur n'est écrite ici: noms, ports, dossiers et fournisseur d'identité sont des options.
# Mise en route (hors dépôt): client confidentiel chez le fournisseur d'identité (retour https://<hostname>/oauth2/callback); <dossierConfig>/oauth2-proxy-admin.env
# (OAUTH2_PROXY_CLIENT_SECRET, OAUTH2_PROXY_COOKIE_SECRET); <dossierConfig>/admins.txt et acces.txt. Le groupe `fossil` doit exister (module des accès Fossil).
# État à conserver: /var/lib/configmagic-admin (jetons de synchronisation) et /var/log/configmagic-admin.log. Vérification après bascule: services/verifier-admin.sh.
self: {
  config,
  pkgs,
  lib,
  ...
}: let
  partages = config.services.configmagic.jetonsPartages;
  cfg = config.services.configmagic.admin;
  etc = cfg.dossierConfig;
  acces = "${etc}/acces.txt";
  configmagic = pkgs.callPackage ./package.nix {
    src = cfg.source;
    inherit (cfg) version;
    pname = "configmagic";
    subPackage = ".";
  };
  # Sources de l'identité de serve-admin (v0.1.17): l'en-tête posé par notre nginx (adresse vérifiée par oauth2-proxy) ET, pour l'autosync, les jetons de synchronisation.
  # Avec un fichier de configuration, --user-header ne doit PAS être donné en plus (le serveur refuse); le reste vient des options en ligne de commande.
  configAuth = pkgs.writeText "configmagic-admin.json" (builtins.toJSON {
    auth = [
      {type = "header"; header = "X-Forwarded-Email"; trusted_proxies = ["127.0.0.1"];}
      {type = "token"; tokens_file = "/var/lib/configmagic-${if config.services.configmagic.jetonsPartages then "jetons" else "admin"}/jetons.json";}
    ];
  });
  conf = pkgs.writeText "configmagic-admin-nginx.conf" ''
    daemon off;
    pid /run/configmagic-admin-front/nginx.pid;
    error_log stderr;
    events { worker_connections 128; }
    http {
      access_log off;
      client_body_temp_path /run/configmagic-admin-front/body;
      proxy_temp_path /run/configmagic-admin-front/proxy;
      fastcgi_temp_path /run/configmagic-admin-front/fcgi;
      uwsgi_temp_path /run/configmagic-admin-front/uwsgi;
      scgi_temp_path /run/configmagic-admin-front/scgi;
      client_max_body_size 28m; # a download added to a project: 20 MB, in base64
      # Cookies du SSO (jeton découpé en morceaux) + cookies de Fossil: l'en-tête Cookie dépassait les 8 ko par défaut (400 « Request Header Or Cookie Too Large »)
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
        # /logout: sort du proxy ET de Keycloak (sinon la session Keycloak reconnecte aussitôt); remplace la page /logout de Fossil, inutile avec REMOTE_USER
        location = /logout {
          return 302 https://${cfg.hostname}/oauth2/sign_out?rd=${lib.escapeURL "${cfg.issuerUrl}/protocol/openid-connect/logout"};
        }
        location @connexion {
          # un client (application ConfigMagic, jeton porteur refusé) reçoit un 401 net, pas une redirection vers la page de connexion
          if ($http_authorization != "") { return 401; }
          return 302 https://${cfg.hostname}/oauth2/start?rd=https://${cfg.hostname}$request_uri;
        }
        location / {
          auth_request /_auth;
          error_page 401 = @connexion;
          auth_request_set $courriel $upstream_http_x_auth_request_email;
          # SEULE source de l'en-tête de confiance: l'adresse vérifiée par oauth2-proxy. proxy_set_header ÉCRASE toute valeur envoyée par le client.
          proxy_set_header X-Forwarded-Email $courriel;
          proxy_set_header Authorization "";
          proxy_pass http://127.0.0.1:${toString cfg.portAdmin};
        }
      }
    }
  '';
in {
  imports = [./jetons.nix];

  options.services.configmagic.admin = {
    enable = lib.mkEnableOption "site d'administration ConfigMagic (configmagic serve-admin)";
    adressesProjets = lib.mkOption {
      type = lib.types.listOf lib.types.str;
      default = [];
      example = ["fossil/*=https://fossil.example.org/*"];
      description = "Adresses publiques des projets (règles --project-url, la première qui correspond l'emporte): sans elles la page d'un projet n'a pas de lien « Open Fossil UI ». Le motif porte sur le nom vu par serve-admin (dossier compris).";
    };
    adressesConsole = lib.mkOption {
      type = lib.types.listOf lib.types.str;
      default = [];
      example = ["*=https://console.example.org/*"];
      description = "Page de chaque projet dans la console (règles --console-url, comme adressesProjets); montrée à qui peut y écrire. Demande la v0.2.7.";
    };
    issuerUrl = lib.mkOption {type = lib.types.str; description = "Émetteur OIDC (Keycloak).";};
    issuerHote = lib.mkOption {type = lib.types.str; description = "Nom d'hôte de l'émetteur.";};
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
      description = "Version affichée par le site: un numéro sans « v » (« 0.2.4 ») ou un commit.";
    };
    dossierConfig = lib.mkOption {type = lib.types.str; description = "Dossier de configuration (listes, admins.txt, acces.txt, secrets du SSO).";};
    redirigerHttp = lib.mkOption {
      type = lib.types.bool;
      default = true;
      description = "http://<hostname> renvoie une redirection permanente vers https (même chemin). Faux: la connexion en clair est coupée (abort).";
    };
    hostname = lib.mkOption {
      type = lib.types.str;
      description = "Nom public (HTTPS par Caddy; DNS à faire chez le maître de la zone).";
    };
    jetonsSync = lib.mkOption {
      type = lib.types.bool;
      default = false;
      description = "Jetons de synchronisation (autosync de Fossil autonome, ConfigMagic v0.1.17): serve-admin lit un fichier de configuration avec les sources `header` (comme avant) et `token` (fichier /var/lib/configmagic-admin/jetons.json, créé par le serveur en 0600), et expose /api/tokens/* et /auth/check. À combiner avec authJetons du module des accès Fossil.";
    };
    audiencesJetons = lib.mkOption {
      type = lib.types.listOf lib.types.str;
      default = [];
      example = ["mon-client-cli"];
      description = "Clients Keycloak (audience) dont les jetons porteurs, obtenus par `configmagic login`, sont acceptés sur ce site EN PLUS de clientId (nécessaire pour /api/tokens/new depuis l'application). Vide: jetons porteurs refusés. Active --skip-jwt-bearer-tokens sur l'oauth2-proxy de ce site.";
    };
    clientId = lib.mkOption {
      type = lib.types.str;
      description = "Client Keycloak PROPRE à ce site, distinct de celui des projets.";
    };
    portAdmin = lib.mkOption {
      type = lib.types.port;
      description = "Port local de serve-admin (127.0.0.1 seulement), à fournir.";
    };
    portFront = lib.mkOption {
      type = lib.types.port;
      description = "Port local de l'nginx dédié (127.0.0.1 seulement), à fournir.";
    };
    portSso = lib.mkOption {
      type = lib.types.port;
      description = "Port local de l'oauth2-proxy dédié (127.0.0.1 seulement), à fournir.";
    };
    demandes = lib.mkOption {
      type = lib.types.nullOr lib.types.str;
      default = null;
      example = "/var/lib/configmagic-acces/demandes";
      description = "Dossier des demandes d'accès écrites par la page de demande d'accès (module acces): `serve-admin --requests-dir`. Les administrateurs de projet les acceptent (adresse ajoutée à la liste du projet) ou les refusent depuis le site. null: la section « Demandes d'accès » dit que ce n'est pas configuré. Le dossier doit être inscriptible par le groupe fossil (2770).";
    };
    fichierHote = lib.mkOption {
      type = lib.types.nullOr lib.types.str;
      default = null;
      example = "/etc/exemple/hotes.txt";
      description = "Fichier d'adresses de la PORTE de l'hôte des dépôts (mode dossier): `serve-admin --host-list`. Union des administrateurs et des listes des projets en sous-dossiers, une adresse par ligne, réécrit par renommage. Le dossier qui le contient doit être inscriptible par configmagic-admin (créé en 2770 par tmpfiles). null: pas de fichier d'hôte.";
    };
    depots = lib.mkOption {
      type = lib.types.str;
      description = "Dossier des <projet>.fossil (tous les projets qui s'y trouvent sont gérables). Le service y écrit (journal SQLite): groupe fossil, dossier 2770.";
    };
  };

  config = lib.mkIf cfg.enable {
    assertions = [
      {
        assertion = config.users.groups ? fossil;
        message = "services.configmagic.admin a besoin du groupe fossil (users.groups.fossil).";
      }
    ];

    users.users.configmagic-admin = {
      isSystemUser = true;
      group = "fossil"; # groupe principal: les fichiers qu'il crée (listes, 0640) restent lisibles par le service de comptes (utilisateur fossil)
      extraGroups = [];
      home = "/var/empty";
      shell = "${pkgs.shadow}/bin/nologin";
    };

    systemd.tmpfiles.rules = [
      "d ${etc} 0750 root fossil -"
      "d ${etc}/emails 2770 configmagic-admin fossil -"
    ] ++ lib.optional (cfg.fichierHote != null) "d ${builtins.dirOf cfg.fichierHote} 2770 configmagic-admin fossil -" ++ [
      "f /var/log/configmagic-admin.log 0640 configmagic-admin fossil -"
      "z ${etc}/admins.txt 0640 root fossil -"
      "z ${acces} 0640 root fossil -"
      "z ${etc}/oauth2-proxy-admin.env 0600 root root -"
    ];

    systemd.services.configmagic-admin = {
      description = "Site d'administration ConfigMagic (127.0.0.1:${toString cfg.portAdmin})";
      after = ["network.target"] ++ lib.optional partages "configmagic-jetons.service";
      requires = lib.optional partages "configmagic-jetons.service";
      wantedBy = ["multi-user.target"];
      environment.CONFIGMAGIC_FOSSIL = "${pkgs.fossil}/bin/fossil";
      # Fossil écrit sa configuration globale (~/.fossil) dans le dossier personnel: l'utilisateur du service a /var/empty (en lecture seule) -> « home directory "/var/empty" must be writeable ».
      environment.HOME = "/var/lib/configmagic-admin";
      serviceConfig = {
        User = "configmagic-admin";
        Group = "fossil";
        SupplementaryGroups = lib.mkIf partages ["configmagic-jetons"];
        UMask = "0002"; # journal SQLite inscriptible par le groupe fossil: le service Fossil de chaque projet continue d'écrire
        ExecStart = lib.concatStringsSep " " ([
          "${configmagic}/bin/configmagic serve-admin"
          "--repos ${cfg.depots}"
          "--emails-dir ${etc}/emails"
          "--admins ${etc}/admins.txt"
          "--audit /var/log/configmagic-admin.log"
          "--listen 127.0.0.1:${toString cfg.portAdmin}"
        ] ++ (if cfg.jetonsSync then ["--config ${configAuth}"] else ["--user-header X-Forwarded-Email"]) ++ [
          "--skin-sso-logout /logout" # les thèmes appliqués depuis le site pointent leur lien de déconnexion sur /logout du projet (proxy puis Keycloak)
        ] ++ lib.optionals (cfg.demandes != null) [
          "--requests-dir ${cfg.demandes}"
        ] ++ lib.optionals (cfg.fichierHote != null) [
          "--host-list ${cfg.fichierHote}"
        ] ++ map (r: "--project-url ${r}") cfg.adressesProjets
          ++ map (r: "--console-url ${r}") cfg.adressesConsole);
        StateDirectory = "configmagic-admin"; # /var/lib/configmagic-admin, inscriptible malgré ProtectSystem=strict
        Restart = "on-failure";
        RestartSec = 3;
        NoNewPrivileges = true;
        ProtectSystem = "strict";
        ProtectHome = true;
        PrivateTmp = true;
        ReadWritePaths = [cfg.depots "${etc}/emails" "/var/log/configmagic-admin.log"] ++ lib.optional partages "/var/lib/configmagic-jetons" ++ lib.optionals (cfg.demandes != null) [cfg.demandes "-${builtins.dirOf cfg.demandes}/projets"] ++ lib.optional (cfg.fichierHote != null) (builtins.dirOf cfg.fichierHote);
      };
    };

    systemd.services.configmagic-admin-front = {
      description = "nginx devant le site d'administration ConfigMagic (${cfg.hostname}): connexion SSO puis proxy";
      after = ["configmagic-admin.service" "configmagic-admin-sso.service"];
      wantedBy = ["multi-user.target"];
      serviceConfig = {
        ExecStartPre = "${pkgs.nginx}/bin/nginx -t -c ${conf} -e /dev/null";
        ExecStart = "${pkgs.nginx}/bin/nginx -c ${conf} -e /dev/stderr";
        RuntimeDirectory = "configmagic-admin-front";
        DynamicUser = true;
        Restart = "on-failure";
        NoNewPrivileges = true;
        ProtectSystem = "strict";
        ProtectHome = true;
        PrivateTmp = true;
      };
    };

    systemd.services.configmagic-admin-sso = {
      description = "oauth2-proxy (connexion Keycloak) devant le site d'administration ConfigMagic ${cfg.hostname}";
      after = ["network-online.target" "caddy.service"];
      wants = ["network-online.target"];
      wantedBy = ["multi-user.target"];
      unitConfig.ConditionPathExists = ["${etc}/oauth2-proxy-admin.env" acces];
      startLimitIntervalSec = 0;
      serviceConfig = {
        DynamicUser = true;
        EnvironmentFile = "${etc}/oauth2-proxy-admin.env";
        LoadCredential = "courriels:${acces}";
        ExecStart = lib.concatStringsSep " " ([
          "${pkgs.oauth2-proxy}/bin/oauth2-proxy"
          "--provider=keycloak-oidc"
          "--oidc-issuer-url=${cfg.issuerUrl}"
          "--client-id=${cfg.clientId}"
          "--redirect-url=https://${cfg.hostname}/oauth2/callback"
          "--http-address=127.0.0.1:${toString cfg.portSso}"
          "--upstream=static://202"
          "--reverse-proxy=true"
          "--authenticated-emails-file=%d/courriels"
          "--user-id-claim=email"
          "--code-challenge-method=S256"
          "--cookie-name=_oauth2_proxy_admin"
          "--cookie-secure=true"
          "--cookie-httponly=true"
          "--cookie-samesite=lax"
          "--cookie-expire=8h"
          "--skip-provider-button=true"
        ] ++ lib.optionals (cfg.audiencesJetons != []) (["--skip-jwt-bearer-tokens=true"] ++ map (a: "--oidc-extra-audience=${a}") cfg.audiencesJetons) ++ [
          "--whitelist-domain=${cfg.issuerHote}"
          "--whitelist-domain=${cfg.hostname}" # le rd absolu de nginx (@connexion) vers cet hôte: sinon refusé et la personne atterrit sur / (adresse demandée perdue)
          "--set-xauthrequest=true"
        ]);
        Restart = "on-failure";
        RestartSec = "15s";
        NoNewPrivileges = true;
        ProtectSystem = "strict";
        ProtectHome = true;
        PrivateTmp = true;
      };
    };
    # la liste d'accès est lue par LoadCredential (copie prise au démarrage): redémarrer quand elle change
    systemd.services.configmagic-admin-sso-recharge = {
      description = "Relance l'oauth2-proxy du site d'administration quand acces.txt change";
      serviceConfig = {
        Type = "oneshot";
        ExecStart = "${pkgs.systemd}/bin/systemctl try-restart configmagic-admin-sso.service";
      };
    };
    systemd.paths.configmagic-admin-sso-recharge = {
      wantedBy = ["multi-user.target"];
      pathConfig.PathChanged = acces;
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
