# Console ConfigMagic (`configmagic-server console`): des copies de travail sur le serveur, dans le navigateur (design/console.md).
# Caddy (TLS) -> nginx dédié (auth_request) -> socket Unix de la console; oauth2-proxy dédié avec sa liste d'accès.
# La console peut écrire dans TOUS les dépôts: ses propres contrôles sont la seule barrière entre deux projets. D'où: aucun réseau (PrivateNetwork), un utilisateur à elle,
# et un socket que seul l'nginx dédié peut ouvrir. L'identité vient UNIQUEMENT de X-Forwarded-Email, que cet nginx écrase avec l'adresse vérifiée par oauth2-proxy.
# Désactivé par défaut. Aucune valeur d'un serveur n'est écrite ici: noms, ports, dossiers et fournisseur d'identité sont des options.
# Mise en route (hors dépôt): client confidentiel PROPRE à ce site (retour https://<hostname>/oauth2/callback); <dossierConfig>/oauth2-proxy-console.env
# (OAUTH2_PROXY_CLIENT_SECRET, OAUTH2_PROXY_COOKIE_SECRET). Le groupe `fossil` doit exister (module des accès Fossil).
# État: /var/lib/configmagic-console. Le travail non validé n'existe QUE là: à sauvegarder, ou à dire. Journal des actions (sans contenus): /var/log/configmagic-console.log.
self: {
  config,
  pkgs,
  lib,
  ...
}: let
  cfg = config.services.configmagic.console;
  env = "${cfg.dossierConfig}/oauth2-proxy-console.env";
  socket = "/run/configmagic-console/console.sock";
  programme = pkgs.callPackage ./package.nix {
    src = cfg.source;
    inherit (cfg) version;
  };
  conf = pkgs.writeText "configmagic-console-nginx.conf" ''
    daemon off;
    pid /run/configmagic-console-front/nginx.pid;
    error_log stderr;
    events { worker_connections 128; }
    http {
      access_log off;
      client_body_temp_path /run/configmagic-console-front/body;
      proxy_temp_path /run/configmagic-console-front/proxy;
      fastcgi_temp_path /run/configmagic-console-front/fcgi;
      uwsgi_temp_path /run/configmagic-console-front/uwsgi;
      scgi_temp_path /run/configmagic-console-front/scgi;
      client_max_body_size ${toString (cfg.maxFichierMo + 1)}m;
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
        # une page déjà ouverte dont la session a expiré: un 401 net, pas la page de connexion à la place d'une réponse
        location /api/ {
          auth_request /_auth;
          auth_request_set $courriel $upstream_http_x_auth_request_email;
          proxy_set_header X-Forwarded-Email $courriel;
          proxy_set_header Authorization "";
          proxy_set_header Cookie "";
          proxy_read_timeout 120s;
          proxy_pass http://unix:${socket}:;
        }
        location / {
          auth_request /_auth;
          error_page 401 = @connexion;
          auth_request_set $courriel $upstream_http_x_auth_request_email;
          # SEULE source de l'en-tête de confiance. proxy_set_header ÉCRASE toute valeur envoyée par le client.
          proxy_set_header X-Forwarded-Email $courriel;
          proxy_set_header Authorization "";
          proxy_set_header Cookie "";
          proxy_pass http://unix:${socket}:;
        }
      }
    }
  '';
  durci = {
    NoNewPrivileges = true;
    ProtectSystem = "strict";
    ProtectHome = true;
    PrivateTmp = true;
    PrivateDevices = true;
    ProtectKernelTunables = true;
    ProtectKernelModules = true;
    ProtectKernelLogs = true;
    ProtectControlGroups = true;
    ProtectClock = true;
    ProtectHostname = true;
    RestrictNamespaces = true;
    RestrictSUIDSGID = true;
    LockPersonality = true;
    CapabilityBoundingSet = "";
  };
in {
  options.services.configmagic.console = {
    enable = lib.mkEnableOption "console ConfigMagic: modifier les fichiers d'un projet dans le navigateur, sur une copie de travail partagée";
    hostname = lib.mkOption {type = lib.types.str; description = "Nom public (HTTPS par Caddy; DNS à faire chez le maître de la zone).";};
    issuerUrl = lib.mkOption {type = lib.types.str; description = "Émetteur OIDC (Keycloak).";};
    issuerHote = lib.mkOption {type = lib.types.str; description = "Nom d'hôte de l'émetteur.";};
    clientId = lib.mkOption {type = lib.types.str; description = "Client Keycloak PROPRE à la console, distinct de ceux des autres sites.";};
    source = lib.mkOption {
      type = lib.types.either lib.types.path lib.types.package;
      default = self;
      defaultText = lib.literalExpression "ce flake";
      description = "Sources ConfigMagic à construire (v0.2.6 ou plus récent).";
    };
    version = lib.mkOption {
      type = lib.types.str;
      default = self.shortRev or self.dirtyShortRev or "dev";
      defaultText = lib.literalExpression "le commit du flake";
      description = "Version affichée: un numéro sans « v » (« 0.2.6 ») ou un commit.";
    };
    dossierConfig = lib.mkOption {type = lib.types.str; description = "Dossier de configuration (listes emails/, admins.txt, secret du SSO), celui du site d'administration.";};
    fichierAcces = lib.mkOption {
      type = lib.types.str;
      description = "Adresses admises à la porte de la console, une par ligne. Les droits sur chaque projet sont vérifiés ensuite par la console. Le fichier d'hôte tenu par le site d'administration (option fichierHote du module admin) convient.";
    };
    depots = lib.mkOption {type = lib.types.str; description = "Dossier des <projet>.fossil. La console y écrit (validations): groupe fossil, dossiers 2770.";};
    adressesFossil = lib.mkOption {
      type = lib.types.listOf lib.types.str;
      default = [];
      example = ["fossil/*=https://fossil.example.org/*"];
      description = "Pages Fossil de chaque projet (règles MOTIF=ADRESSE, la première qui correspond l'emporte; mêmes règles que adressesProjets du module admin). Donne aussi le lien vers l'application. Vide: pas de lien.";
    };
    adressesAcces = lib.mkOption {
      type = lib.types.listOf lib.types.str;
      default = [];
      example = ["*=https://acces.example.org/?fixe=1&projet=*"];
      description = "Demande d'accès limitée à un projet (mêmes règles).";
    };
    adressesAdmin = lib.mkOption {
      type = lib.types.listOf lib.types.str;
      default = [];
      example = ["*=https://admin.example.org/*"];
      description = "Page de chaque projet sur le site d'administration (mêmes règles); montrée à ses seuls administrateurs.";
    };
    portFront = lib.mkOption {type = lib.types.port; description = "Port local de l'nginx dédié (127.0.0.1 seulement), à fournir.";};
    portSso = lib.mkOption {type = lib.types.port; description = "Port local de l'oauth2-proxy dédié (127.0.0.1 seulement), à fournir.";};
    maxFichierMo = lib.mkOption {type = lib.types.ints.positive; default = 5; description = "Plus grand fichier écrit, en Mo.";};
    maxCopieMo = lib.mkOption {type = lib.types.ints.positive; default = 200; description = "Plus grande copie de travail, en Mo.";};
    maxTotalMo = lib.mkOption {type = lib.types.ints.positive; default = 1024; description = "Toutes les copies ensemble, en Mo.";};
    reserveMo = lib.mkOption {type = lib.types.ints.positive; default = 500; description = "Espace disque toujours laissé libre, en Mo.";};
  };

  config = lib.mkIf cfg.enable {
    assertions = [
      {
        assertion = config.users.groups ? fossil;
        message = "services.configmagic.console a besoin du groupe fossil (users.groups.fossil).";
      }
    ];

    # Deux utilisateurs, un groupe à eux: seul l'nginx dédié peut ouvrir le socket de la console, donc poser l'en-tête d'identité. Surtout pas le groupe fossil, que d'autres services ont.
    users.groups.configmagic-console = {};
    users.users.configmagic-console = {
      isSystemUser = true;
      group = "configmagic-console";
      extraGroups = ["fossil"]; # dépôts et listes
      home = "/var/empty";
      shell = "${pkgs.shadow}/bin/nologin";
    };
    users.users.configmagic-console-front = {
      isSystemUser = true;
      group = "configmagic-console";
      home = "/var/empty";
      shell = "${pkgs.shadow}/bin/nologin";
    };

    systemd.tmpfiles.rules = [
      "f /var/log/configmagic-console.log 0640 configmagic-console configmagic-console -"
      "z ${env} 0600 root root -"
    ];

    systemd.services.configmagic-console = {
      description = "Console ConfigMagic (socket ${socket}, sans réseau)";
      wantedBy = ["multi-user.target"];
      environment.CONFIGMAGIC_FOSSIL = "${pkgs.fossil}/bin/fossil";
      serviceConfig =
        durci
        // {
          User = "configmagic-console";
          Group = "configmagic-console";
          UMask = "0007"; # journal SQLite dans un dossier 2770: groupe fossil hérité, inscriptible par le service Fossil
          ExecStart = lib.concatStringsSep " " [
            "${programme}/bin/configmagic-server console"
            "--repos ${cfg.depots}"
            "--emails-dir ${cfg.dossierConfig}/emails"
            "--admins ${cfg.dossierConfig}/admins.txt"
            "--state-dir /var/lib/configmagic-console"
            "--listen unix:${socket}"
            "--user-header X-Forwarded-Email"
            "--audit /var/log/configmagic-console.log"
            "--max-file-mb ${toString cfg.maxFichierMo}"
            "--max-copy-mb ${toString cfg.maxCopieMo}"
            "--max-total-mb ${toString cfg.maxTotalMo}"
            "--reserve-mb ${toString cfg.reserveMo}"
          ] + lib.concatMapStrings (r: " --project-url ${r}") cfg.adressesFossil
            + lib.concatMapStrings (r: " --access-url ${r}") cfg.adressesAcces
            + lib.concatMapStrings (r: " --admin-url ${r}") cfg.adressesAdmin;
          StateDirectory = "configmagic-console";
          StateDirectoryMode = "0700";
          RuntimeDirectory = "configmagic-console";
          RuntimeDirectoryMode = "0750";
          ReadWritePaths = [cfg.depots "/var/log/configmagic-console.log"];
          PrivateNetwork = true;
          RestrictAddressFamilies = ["AF_UNIX"];
          SystemCallFilter = ["@system-service" "~@privileged"];
          SystemCallArchitectures = "native";
          SystemCallErrorNumber = "EPERM";
          MemoryMax = "512M";
          TasksMax = 128;
          CPUQuota = "100%";
          Restart = "on-failure";
          RestartSec = 3;
        };
    };

    systemd.services.configmagic-console-front = {
      description = "nginx devant la console ConfigMagic (${cfg.hostname}): connexion SSO puis socket";
      after = ["configmagic-console.service" "configmagic-console-sso.service"];
      wantedBy = ["multi-user.target"];
      serviceConfig =
        durci
        // {
          User = "configmagic-console-front";
          Group = "configmagic-console";
          ExecStartPre = "${pkgs.nginx}/bin/nginx -t -c ${conf} -e /dev/null";
          ExecStart = "${pkgs.nginx}/bin/nginx -c ${conf} -e /dev/stderr";
          RuntimeDirectory = "configmagic-console-front";
          RuntimeDirectoryMode = "0700";
          Restart = "on-failure";
        };
    };

    systemd.services.configmagic-console-sso = {
      description = "oauth2-proxy (connexion Keycloak) devant la console ConfigMagic ${cfg.hostname}";
      after = ["network-online.target" "caddy.service"];
      wants = ["network-online.target"];
      wantedBy = ["multi-user.target"];
      unitConfig.ConditionPathExists = [env cfg.fichierAcces];
      startLimitIntervalSec = 0;
      serviceConfig = {
        DynamicUser = true;
        EnvironmentFile = env;
        LoadCredential = "courriels:${cfg.fichierAcces}";
        ExecStart = lib.concatStringsSep " " [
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
          "--cookie-name=_oauth2_proxy_console"
          "--cookie-secure=true"
          "--cookie-httponly=true"
          "--cookie-samesite=lax"
          "--cookie-expire=8h"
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
    # la liste d'accès est lue par LoadCredential (copie prise au démarrage): redémarrer quand elle change
    systemd.services.configmagic-console-sso-recharge = {
      description = "Relance l'oauth2-proxy de la console quand sa liste change";
      serviceConfig = {
        Type = "oneshot";
        ExecStart = "${pkgs.systemd}/bin/systemctl try-restart configmagic-console-sso.service";
      };
    };
    systemd.paths.configmagic-console-sso-recharge = {
      wantedBy = ["multi-user.target"];
      pathConfig.PathChanged = cfg.fichierAcces;
    };

    services.caddy.virtualHosts."http://${cfg.hostname}".extraConfig = "redir https://{host}{uri} permanent"; # redirection permanente (rien servi en clair)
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
