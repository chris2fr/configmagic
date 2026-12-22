# Accès Fossil par projet (« portes ») pour NixOS: nginx + oauth2-proxy + `fossil server --scgi`, comptes Fossil depuis des listes d'adresses, autosync par jeton,
# limite de débit, « Mes dépôts », et en option la vérification des secrets sur les modifications web.
# Aucune valeur d'un serveur n'est écrite ici: noms, ports, chemins et fournisseur d'identité sont des options.
# Lit, s'il est actif, services.configmagic.access.{enable,hostname,portService} (lien « Demander l'accès » et « Mes dépôts »).
self: {
  config,
  pkgs,
  lib,
  ...
}: let
  projets = lib.filterAttrs (_: p: p.enable) config.services.configmagic.projects;
  racine = config.services.configmagic.repositoriesDir;
  un = nom: cfg: let
    enDossier = cfg.dossier != null; # un DOSSIER de dépôts (fossil server <dossier>) au lieu d'un seul fichier <dépôts>/<nom>.fossil
    depot = if enDossier then cfg.dossier else "${racine}/${nom}.fossil";
    etc = cfg.dossierConfig;
    # Lien « demander l'accès » sur la page 403 d'oauth2-proxy (connecté mais absent de la liste): option urlDemandeAcces, sinon la page acces.* si services.configmagic.access est actif
    urlAcces =
      if cfg.urlDemandeAcces != null
      then cfg.urlDemandeAcces
      else if config.services.configmagic.access.enable or false
      then "https://${config.services.configmagic.access.hostname}/?${if enDossier then "prefixe=${lib.removePrefix "${racine}/" cfg.dossier}/" else "projet=${nom}&fixe=1"}"
      else null;
    gabarits = pkgs.writeTextDir "error.html" ''
      {{define "error.html"}}<!DOCTYPE html>
      <html lang="fr"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
      <title>{{.StatusCode}} {{.Title}}</title>
      <style>
        body{font:1rem/1.5 system-ui,sans-serif;margin:0;padding:2rem 1rem;background:#f5f5f5;color:#222}
        main{max-width:36rem;margin:0 auto;background:#fff;border-radius:.5rem;padding:1.5rem 1.25rem;box-shadow:0 1px 4px #0002}
        h1{font-size:1.4rem;margin-top:0} a.b{display:inline-block;margin:.5rem .5rem 0 0;padding:.6rem 1rem;border-radius:.4rem;background:#1a56b0;color:#fff;text-decoration:none}
        a.b.s{background:#fff;color:#1a56b0;border:1px solid #1a56b0} p.en{color:#555;margin-top:1.25rem}
      </style></head><body><main>
      {{if eq .StatusCode 403}}
      <h1>Accès non autorisé</h1>
      <p>Vous êtes bien connecté, mais votre compte n'est pas dans la liste des personnes autorisées sur ce site.</p>
      <p><a class="b" href="${urlAcces}">Demander l'accès</a></p>
      <p class="en"><strong>Access not granted.</strong> You are signed in, but your account is not on this site's access list. <a href="${urlAcces}">Request access</a>.</p>
      {{else}}
      <h1>{{.StatusCode}} {{.Title}}</h1>
      {{if .Message}}<p>{{.Message}}</p>{{end}}
      {{if .Redirect}}<p><a class="b s" href="{{.Redirect}}">Retour / Go back</a><a class="b" href="{{.ProxyPrefix}}/sign_in?rd={{.Redirect}}">Connexion / Sign in</a></p>{{end}}
      {{end}}
      </main></body></html>{{end}}
    '';
    liste = cfg.fichierCourriels;
    admins = "${etc}/administrateurs.txt";
    logoutDossier = lib.optionalString enDossier ''
      # mode dossier: Fossil propose /<dépôt>/logout (et /<sous>/<dépôt>/logout); même sortie que /logout (proxy ET Keycloak)
      location ~ /logout$ {
        return 302 https://${cfg.hostname}/oauth2/sign_out?rd=${lib.escapeURL "${cfg.issuerUrl}/protocol/openid-connect/logout"};
      }
    '';
    # racine de l'hôte dossier: au lieu d'un 404, la page « Mes dépôts » (service de services.configmagic.access): les dépôts dont la liste contient l'adresse connectée.
    # Seulement si accesDemandes est actif et sans --repolist (qui, lui, montre tout à tout le monde). L'adresse vient d'oauth2-proxy (jamais du client).
    accueilDossier = lib.optionalString (enDossier && !cfg.repolist && (config.services.configmagic.access.enable or false)) ''
      location = / {
        auth_request /_auth;
        error_page 401 = @connexion;
        auth_request_set $utilisateur $upstream_http_x_auth_request_email;
        proxy_set_header X-Forwarded-Email $utilisateur;
        proxy_set_header X-Accueil-Hote ${cfg.hostname};
        proxy_set_header X-Accueil-Prefixe "${lib.removePrefix "${racine}/" cfg.dossier}/";
        proxy_set_header Authorization "";
        proxy_set_header Cookie "";
        proxy_pass http://127.0.0.1:${toString config.services.configmagic.access.portService}/mes-depots;
      }
      ''
    ;
    conf = pkgs.writeText "fossil-${nom}-nginx.conf" ''
      daemon off;
      pid /run/fossil-${nom}-front/nginx.pid;
      error_log stderr;
      events { worker_connections 256; }
      http {
        access_log off;
        client_body_temp_path /run/fossil-${nom}-front/body;
        proxy_temp_path /run/fossil-${nom}-front/proxy;
        fastcgi_temp_path /run/fossil-${nom}-front/fcgi;
        uwsgi_temp_path /run/fossil-${nom}-front/uwsgi;
        scgi_temp_path /run/fossil-${nom}-front/scgi;
        client_max_body_size 200m;
        ${lib.optionalString (cfg.authJetons != null) ''map "$http_x_forwarded_proto:$http_authorization" $sync_basic { default 0; "~*^https:Basic " 1; }''}
        ${lib.optionalString (cfg.authJetons != null) ''
        # Limite de débit du SEUL chemin à jeton, par adresse cliente (X-Real-IP posé par Caddy; clé vide = pas de limite, donc rien pour les navigateurs).
        # Sur la requête principale, pas sur /_auth_jeton: un refus dans la sous-requête auth_request deviendrait une erreur 500.
        # Large pour l'autosync et un clone (requêtes en série): 10/s, rafale de 60 dont les 30 premières sans attente; au-delà 429.
        map $sync_basic $cle_jeton { default ""; 1 $http_x_real_ip; }
        limit_req_zone $cle_jeton zone=jeton:10m rate=10r/s;
        limit_req_status 429;''}
        # Cookies du SSO (jeton découpé en morceaux) + cookies de Fossil: l'en-tête Cookie dépassait les 8 ko par défaut (400 « Request Header Or Cookie Too Large »)
        client_header_buffer_size 16k;
        large_client_header_buffers 4 32k;
        server {
          listen 127.0.0.1:${toString cfg.portFront};
          ${lib.optionalString (cfg.authJetons != null) "limit_req zone=jeton burst=60 delay=30;"}
          # sous-requête: oauth2-proxy répond 202 (connecté) ou 401 (non connecté), avec l'adresse dans X-Auth-Request-Email
          ${lib.optionalString (cfg.authJetons != null) ''
          # Fossil autonome (autosync): `Authorization: Basic e-mail:cmt_…` est décidé par /auth/check de serve-admin (jeton de synchronisation, liste du projet), JAMAIS par oauth2-proxy.
          # Seulement si la requête est arrivée en https (X-Forwarded-Proto posé par Caddy, qui écrase celui du client; le http:// de Caddy ne fait que rediriger): un Basic en clair n'est jamais honoré.
          location = /_auth_jeton {
            internal;
            proxy_pass ${cfg.authJetons}/auth/check;
            proxy_pass_request_body off;
            proxy_set_header Content-Length "";
            proxy_set_header Host 127.0.0.1;
            proxy_set_header Authorization $http_authorization;
            # serve-admin déduit le projet du chemin RELATIF à son dossier de dépôts: le préfixe du dossier est donc remis devant (« /<dossier>/<nom>/xfer »)
            proxy_set_header X-Original-URI "/${lib.removePrefix "${racine}/" cfg.dossier}$request_uri";
            proxy_set_header X-Forwarded-Email "";
            proxy_set_header X-Real-IP $remote_addr;
          }
          ''}location = /_auth {
            internal;
            ${lib.optionalString (cfg.authJetons != null) "if ($sync_basic) { rewrite ^ /_auth_jeton last; }
            "}proxy_pass http://127.0.0.1:${toString cfg.portSso}/oauth2/auth;
            proxy_pass_request_body off;
            proxy_set_header Content-Length "";
            proxy_set_header Host $http_host;
            proxy_set_header X-Real-IP $remote_addr;
            proxy_set_header X-Forwarded-Uri $request_uri;
          }
          # un navigateur non connecté est renvoyé vers la connexion; un client avec un en-tête Authorization (application ConfigMagic) reçoit un 401 net, sans redirection
          # /logout: sort du proxy ET de Keycloak (sinon la session Keycloak reconnecte aussitôt); remplace la page /logout de Fossil, inutile avec REMOTE_USER
          location = /logout {
            return 302 https://${cfg.hostname}/oauth2/sign_out?rd=${lib.escapeURL "${cfg.issuerUrl}/protocol/openid-connect/logout"};
          }
          ${accueilDossier}${logoutDossier}location @connexion {
            if ($http_authorization != "") { return 401; }
            return 302 https://${cfg.hostname}/oauth2/start?rd=https://${cfg.hostname}$request_uri;
          }
          location / {
            auth_request /_auth;
            error_page 401 = @connexion;
            # L'ADRESSE (X-Auth-Request-Email), pas X-Auth-Request-User: pour un jeton porteur, ce dernier contient l'identifiant Keycloak (UUID), pas l'adresse
            auth_request_set $utilisateur $upstream_http_x_auth_request_email;
            include ${pkgs.nginx}/conf/scgi_params;
            scgi_param SCRIPT_NAME "";
            scgi_param HTTPS on;
            # SEULE source de REMOTE_USER: la réponse d'oauth2-proxy (jamais un en-tête du client)
            scgi_param REMOTE_USER $utilisateur;
            scgi_pass 127.0.0.1:${toString (if cfg.garde.enable then cfg.garde.port else cfg.portFossil)};
          }
        }
      }
    '';
    # corps du service de création des comptes pour UN dépôt `d` (chemin, ou "$1" en mode dossier); texte identique à l'ancien pour un projet à dépôt unique
    scriptPour = d: lst: ''
      set -eu
      F=${pkgs.fossil}/bin/fossil
      [ -f ${d} ] && [ -r ${lst} ] || exit 0
      # Fossil ne lit REMOTE_USER que si ce réglage du dépôt est actif (idempotent)
      #, absent de la liste de `fossil settings`.)
      $F sql -R ${d} "REPLACE INTO config(name,value,mtime) VALUES('remote_user_ok','1',strftime('%s','now'))" >/dev/null
      existants=$($F user list -R ${d} | ${pkgs.gawk}/bin/awk '{print $1}')
      crees=0; ignorees=0
      # catégories de Fossil (« u » lecteur, « v » développeur): leurs droits sont sur les comptes « reader » et « developer » du dépôt. Encore à la valeur de départ
      # de Fossil (ou vides), elles sont remplies: sinon un projet privé n'y donnerait rien à lire. Une valeur choisie par quelqu'un n'est jamais touchée.
      $F sql -R ${d} "UPDATE user SET cap='ghjorzp', mtime=strftime('%s','now') WHERE login='reader' AND (ifnull(length(cap),0)=0 OR cap='kptw')" >/dev/null
      $F sql -R ${d} "UPDATE user SET cap='fghijkmnoprwc234', mtime=strftime('%s','now') WHERE login='developer' AND (ifnull(length(cap),0)=0 OR cap='ei')" >/dev/null
      while IFS= read -r l || [ -n "$l" ]; do
        l=$(printf '%s' "$l" | tr 'A-Z' 'a-z' | tr -d '[:space:]')
        case "$l" in ""|"#"*) continue;; esac
        if ! printf '%s' "$l" | ${pkgs.gnugrep}/bin/grep -Eq '^[a-z0-9][a-z0-9._+-]*@[a-z0-9.-]+\.[a-z]{2,}$'; then ignorees=$((ignorees+1)); continue; fi
        printf '%s\n' "$existants" | ${pkgs.gnugrep}/bin/grep -Fxq -- "$l" && continue
        mdp=$(head -c 24 /dev/urandom | ${pkgs.coreutils}/bin/base64)
        $F user new "$l" "" "$mdp" -R ${d} >/dev/null
        $F user capabilities "$l" ${lib.escapeShellArg cfg.droitsParDefaut} -R ${d} >/dev/null
        crees=$((crees+1))
      done < ${lst}
      echo "comptes créés: $crees; lignes ignorées (format): $ignorees"
      # administrateurs: adresses de administrateurs.txt. Compte créé s'il manque (mot de passe aléatoire), puis droit « s » (Setup, qui donne tous les droits).
      # Seule exception à « ne modifie jamais un compte existant »: la liste est tenue par root, jamais par le SSO.
      if [ -r ${admins} ]; then
        promus=0
        while IFS= read -r l || [ -n "$l" ]; do
          l=$(printf '%s' "$l" | tr 'A-Z' 'a-z' | tr -d '[:space:]')
          case "$l" in ""|"#"*) continue;; esac
          printf '%s' "$l" | ${pkgs.gnugrep}/bin/grep -Eq '^[a-z0-9][a-z0-9._+-]*@[a-z0-9.-]+\.[a-z]{2,}$' || continue
          if ! printf '%s\n' "$existants" | ${pkgs.gnugrep}/bin/grep -Fxq -- "$l"; then
            $F user new "$l" "" "$(head -c 24 /dev/urandom | ${pkgs.coreutils}/bin/base64)" -R ${d} >/dev/null
          fi
          $F user capabilities "$l" s -R ${d} >/dev/null
          promus=$((promus+1))
        done < ${admins}
        echo "administrateurs appliqués: $promus"
      fi
    '';
    creation =
      if !enDossier
      then pkgs.writeShellScript "fossil-${nom}-comptes" (scriptPour depot liste)
      else let
        un' = pkgs.writeShellScript "fossil-${nom}-comptes-un" (scriptPour ''"$1"'' ''"$2"'');
      in
        pkgs.writeShellScript "fossil-${nom}-comptes" ''
          set -eu
          # chaque dépôt du dossier (sous-dossiers compris) est traité seul. Avec repertoireCourriels: les comptes d'un dépôt viennent de SA liste
          # <repertoire>/<chemin sans .fossil, « / » écrit « ~ »>.txt (comme le site d'administration ConfigMagic); sans fichier, aucun compte ordinaire (les administrateurs, si).
          # Sans repertoireCourriels: la liste de l'hôte pour tous les dépôts (hébergement partagé).
          ${pkgs.findutils}/bin/find ${depot} -name '*.fossil' -type f | while IFS= read -r R; do
            rel=''${R#${depot}/}; rel=''${rel%.fossil}
            echo "== dépôt: $rel"
            ${if cfg.repertoireCourriels == null then "L=${liste}" else ''
              L=${cfg.repertoireCourriels}/${cfg.prefixeListes}$(printf '%s' "$rel" | ${pkgs.coreutils}/bin/tr / '~').txt
              [ -r "$L" ] || L=/dev/null
            ''}
            ${un'} "$R" "$L" || echo "échec sur ce dépôt (voir ci-dessus)"
          done
        '';
  in {
      systemd.tmpfiles.rules =
        lib.optional (liste == "${etc}/courriels.txt") "z ${liste} 0640 root fossil -"
        ++ [
        ] ++ (if enDossier then [
          "d ${depot} 2770 fossil fossil -"
          "z ${depot}/*.fossil 0660 fossil fossil -"
          "z ${depot}/*/*.fossil 0660 fossil fossil -"
          "z ${depot}/*/*/*.fossil 0660 fossil fossil -"
        ] else ["z ${depot} 0660 fossil fossil -"]) ++ [
          # dossier des fichiers hors dépôt (secret du SSO, liste d'adresses): créé ici, plus besoin de `sudo install -d`. Les fichiers eux-mêmes restent à déposer à la main;
          # `z` n'agit que s'ils existent (liste lisible par le groupe fossil: le service de création des comptes tourne sous fossil; secret réservé à root)
          "d ${etc} 0750 root fossil -"
          "z ${admins} 0640 root fossil -"
          "z ${etc}/oauth2-proxy.env 0600 root root -"
        ];

      # --- Fossil (SCGI, 127.0.0.1) -------------------------------------------------------------------------------------------------------
      systemd.services."fossil-${nom}" = {
        description = "Fossil (SCGI) pour ${cfg.hostname}";
        after = ["network.target"];
        wantedBy = ["multi-user.target"];
        unitConfig.ConditionPathExists = [depot];
        serviceConfig = {
          User = "fossil";
          Group = "fossil";
          UMask = "0002"; # fichiers créés (journal SQLite) inscriptibles par le groupe fossil: les envois par ssh:// restent possibles
          WorkingDirectory = racine;
          ExecStart = "${pkgs.fossil}/bin/fossil server ${depot} --scgi --localhost --port ${toString cfg.portFossil} --baseurl https://${cfg.hostname}${lib.optionalString cfg.repolist " --repolist"}";
          Restart = "on-failure";
          RestartSec = 3;
          NoNewPrivileges = true;
          ProtectSystem = "strict";
          ProtectHome = true;
          PrivateTmp = true;
          ReadWritePaths = [racine];
        };
      };

      # --- vérification des secrets sur les modifications web (/fileedit), entre nginx et Fossil ------------------------------------------------
      systemd.services."fossil-${nom}-garde" = lib.mkIf cfg.garde.enable {
        description = "Vérification des secrets devant Fossil (${cfg.hostname})";
        after = ["fossil-${nom}.service"];
        before = ["fossil-${nom}-front.service"];
        wantedBy = ["multi-user.target"];
        serviceConfig = {
          ExecStart = "${config.services.configmagic.package}/bin/configmagic-server guard --scgi --listen 127.0.0.1:${toString cfg.garde.port} --upstream 127.0.0.1:${toString cfg.portFossil}";
          DynamicUser = true;
          Restart = "on-failure";
          RestartSec = 3;
          NoNewPrivileges = true;
          ProtectSystem = "strict";
          ProtectHome = true;
          PrivateTmp = true;
        };
      };

      # --- nginx dédié: auth_request vers oauth2-proxy, puis SCGI vers Fossil ----------------------------------------------------------------
      systemd.services."fossil-${nom}-front" = {
        description = "nginx devant Fossil (${cfg.hostname}): connexion SSO puis SCGI";
        after = ["fossil-${nom}.service" "fossil-${nom}-sso.service"];
        wantedBy = ["multi-user.target"];
        serviceConfig = {
          ExecStartPre = "${pkgs.nginx}/bin/nginx -t -c ${conf} -e /dev/null";
          ExecStart = "${pkgs.nginx}/bin/nginx -c ${conf} -e /dev/stderr";
          RuntimeDirectory = "fossil-${nom}-front";
          DynamicUser = true;
          Restart = "on-failure";
          NoNewPrivileges = true;
          ProtectSystem = "strict";
          ProtectHome = true;
          PrivateTmp = true;
        };
      };

      # --- oauth2-proxy dédié ------------------------------------------------------------------------------
      systemd.services."fossil-${nom}-sso" = {
        description = "oauth2-proxy (connexion Keycloak) devant Fossil ${cfg.hostname}";
        after = ["network-online.target" "caddy.service"];
        wants = ["network-online.target"];
        wantedBy = ["multi-user.target"];
        unitConfig.ConditionPathExists = ["${etc}/oauth2-proxy.env" liste];
        startLimitIntervalSec = 0;
        serviceConfig = {
          DynamicUser = true;
          EnvironmentFile = "${etc}/oauth2-proxy.env"; # OAUTH2_PROXY_CLIENT_SECRET, OAUTH2_PROXY_COOKIE_SECRET
          LoadCredential = "courriels:${liste}";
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
              "--cookie-name=_oauth2_proxy_${nom}"
              "--cookie-secure=true"
              "--cookie-httponly=true"
              "--cookie-samesite=lax"
              "--cookie-expire=12h"
              "--skip-provider-button=true"
              "--whitelist-domain=${cfg.issuerHote}"
              "--whitelist-domain=${cfg.hostname}" # le rd absolu de nginx (@connexion) vers cet hôte: sinon refusé et la personne atterrit sur / (adresse demandée perdue)
              "--set-xauthrequest=true"
            ]
            ++ lib.optional (urlAcces != null) "--custom-templates-dir=${gabarits}"
            ++ lib.optionals cfg.jetonsPorteurs (["--skip-jwt-bearer-tokens=true"] ++ map (a: "--oidc-extra-audience=${a}") cfg.audiencesJetons));
          Restart = "on-failure";
          RestartSec = "15s";
          NoNewPrivileges = true;
          ProtectSystem = "strict";
          ProtectHome = true;
          PrivateTmp = true;
        };
      };

      # --- création automatique des comptes Fossil à partir de la liste d'adresses ---------------------------------------------------------------
      systemd.services."fossil-${nom}-comptes" = {
        description = "Crée les comptes Fossil manquants de ${cfg.hostname} (liste d'adresses du SSO)";
        serviceConfig = {
          Type = "oneshot";
          User = "fossil";
          Group = "fossil";
          UMask = "0002";
          ExecStart = creation;
          ProtectSystem = "strict";
          ProtectHome = true;
          PrivateTmp = true;
          NoNewPrivileges = true;
          ReadWritePaths = [racine];
        };
      };
      # oauth2-proxy lit la liste par LoadCredential, donc une COPIE prise au démarrage: sans redémarrage il ne voit pas une adresse ajoutée . Non vérifié: que le renommage d'un fichier temporaire par-dessus la liste déclenche bien PathChanged.
      systemd.services."fossil-${nom}-sso-recharge" = {
        description = "Relance l'oauth2-proxy de ${cfg.hostname} quand la liste d'adresses change";
        serviceConfig = {
          Type = "oneshot";
          ExecStart = "${pkgs.systemd}/bin/systemctl try-restart fossil-${nom}-sso.service";
        };
      };
      systemd.paths."fossil-${nom}-sso-recharge" = {
        wantedBy = ["multi-user.target"];
        pathConfig.PathChanged = liste;
      };
      systemd.paths."fossil-${nom}-comptes" = {
        wantedBy = ["multi-user.target"];
        pathConfig.PathChanged = [liste admins] ++ lib.optional (cfg.repertoireCourriels != null) cfg.repertoireCourriels;
      };
      systemd.timers."fossil-${nom}-comptes" = {
        wantedBy = ["timers.target"];
        timerConfig = {
          OnCalendar = "*:0/10";
          Persistent = true;
        };
      };

      # --- Caddy: TLS, pages d'oauth2-proxy, le reste vers nginx; rien en clair --------------------------------------------------------------
      # http:// : par défaut la connexion est coupée (rien en clair); avec redirigerHttp, une redirection permanente vers le même chemin en https (aucun contenu servi)
      services.caddy.virtualHosts."http://${cfg.hostname}".extraConfig =
        if cfg.redirigerVers != null then "redir ${cfg.redirigerVers}{uri}"
        else if cfg.redirigerHttp then "redir https://{host}{uri} permanent" else "abort";
      services.caddy.virtualHosts.${cfg.hostname}.extraConfig = if cfg.redirigerVers != null then "redir ${cfg.redirigerVers}{uri}" else ''
        encode zstd gzip
        header Strict-Transport-Security "max-age=31536000"
        request_body {
          max_size 200MB
        }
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
in {
  options.services.configmagic.repositoriesDir = lib.mkOption {
    type = lib.types.str;
    example = "/srv/fossil";
    description = "Dossier des dépôts: un projet à dépôt unique est <ce dossier>/<nom>.fossil, et un `dossier` servi en entier se trouve dedans.";
  };
  options.services.configmagic.package = lib.mkOption {
    type = lib.types.package;
    default = pkgs.callPackage ./package.nix {src = self;};
    defaultText = lib.literalExpression "configmagic-server, construit depuis le flake";
    description = "Le programme configmagic-server (utilisé par la vérification des secrets).";
  };
  options.services.configmagic.projects = lib.mkOption {
    default = {};
    description = "Projets Fossil sous des noms publics, un par entrée (SSO Keycloak + comptes Fossil créés automatiquement).";
    type = lib.types.attrsOf (lib.types.submodule ({name, config, ...}: {
      options = {
        enable = lib.mkEnableOption "ce projet Fossil";
        dossierConfig = lib.mkOption {
          type = lib.types.str;
          example = "/etc/fossil-nom";
          description = "Dossier des fichiers hors dépôt de ce projet: oauth2-proxy.env, administrateurs.txt et, par défaut, courriels.txt.";
        };
        garde = {
          enable = lib.mkEnableOption "la vérification des secrets sur les modifications web (/fileedit), entre nginx et Fossil";
          port = lib.mkOption {
            type = lib.types.nullOr lib.types.port;
            default = null;
            description = "Port local de la vérification (127.0.0.1 seulement), à fournir si elle est active.";
          };
        };
        issuerUrl = lib.mkOption {type = lib.types.str; description = "Émetteur OIDC (royaume Keycloak).";};
        issuerHote = lib.mkOption {type = lib.types.str; description = "Nom d'hôte de l'émetteur (redirection de connexion et de déconnexion).";};
        hostname = lib.mkOption {
          type = lib.types.str;
          description = "Nom public (HTTPS par Caddy; DNS à faire chez le maître de la zone).";
        };
        clientId = lib.mkOption {
          type = lib.types.str;
          description = "Client Keycloak de l'oauth2-proxy de ce projet. Son URI de redirection https://<hostname>/oauth2/callback doit y figurer, et son secret être celui de <dossierConfig>/oauth2-proxy.env. Une audience de jeton = ce client.";
        };
        fichierCourriels = lib.mkOption {
          type = lib.types.str;
          default = "${config.dossierConfig}/courriels.txt";
          defaultText = "<dossierConfig>/courriels.txt";
          example = "/etc/exemple/listes/${name}.txt";
          description = "Liste d'adresses (une par ligne): accès SSO ET comptes Fossil. Avec le site d'administration ConfigMagic, y mettre son fichier <projet>.txt (il le réécrit par fichier temporaire puis renommage). Si ce n'est pas le fichier par défaut, NixOS n'en règle pas propriétaire ni droits (tmpfiles): c'est le site d'administration qui les tient, groupe fossil en lecture.";
        };
        portFossil = lib.mkOption {
          type = lib.types.nullOr lib.types.port;
          default = null;
          description = "Port local (127.0.0.1 seulement), à fournir.";
        };
        portFront = lib.mkOption {
          type = lib.types.nullOr lib.types.port;
          default = null;
          description = "Port local (127.0.0.1 seulement), à fournir.";
        };
        portSso = lib.mkOption {
          type = lib.types.nullOr lib.types.port;
          default = null;
          description = "Port local (127.0.0.1 seulement), à fournir.";
        };
        dossier = lib.mkOption {
          type = lib.types.nullOr lib.types.str;
          default = null;
          example = "/srv/fossil/<dossier>";
          description = "Servir TOUS les dépôts .fossil d'un dossier (sous-dossiers compris) avec `fossil server <dossier>`: /<nom> pour <dossier>/<nom>.fossil, /<sous>/<nom> pour un sous-dossier. null: un seul dépôt <repositoriesDir>/<projet>.fossil. En mode dossier: dossier 2770 fossil:fossil, dépôts 0660 (jusqu'à trois niveaux, règles tmpfiles), le service de comptes parcourt chaque dépôt, et la liste d'adresses du SSO vaut pour l'hôte entier.";
        };
        repertoireCourriels = lib.mkOption {
          type = lib.types.nullOr lib.types.str;
          default = null;
          example = "/etc/exemple/listes";
          description = "Mode dossier seulement. Dossier des listes d'adresses PAR DÉPÔT (<chemin sans .fossil, « / » écrit « ~ »>.txt, comme le site d'administration): un compte n'est créé dans un dépôt que pour les personnes de sa liste (plus les administrateurs). fichierCourriels reste le fichier lu par la PORTE (oauth2-proxy), qui doit contenir l'union de toutes les listes (à tenir à jour par le site d'administration). null: la liste de l'hôte vaut pour tous les dépôts.";
        };
        prefixeListes = lib.mkOption {
          type = lib.types.str;
          default = if lib.hasPrefix "${racine}/" (toString config.dossier) then lib.replaceStrings ["/"] ["~"] (lib.removePrefix "${racine}/" (toString config.dossier)) + "~" else "";
          defaultText = "« <dossier>~ » pour <repositoriesDir>/<dossier> (dossier relatif à repositoriesDir, « / » écrit « ~ », suivi de « ~ »)";
          description = "Mode dossier avec repertoireCourriels: préfixe du nom de la liste de chaque dépôt. Avec un seul site d'administration sur repositoriesDir, les dépôts de <repositoriesDir>/<dossier> s'appellent <dossier>/<nom> et leur liste <dossier>~<nom>.txt: le préfixe suit donc le dossier.";
        };
        urlDemandeAcces = lib.mkOption {
          type = lib.types.nullOr lib.types.str;
          default = null;
          example = "https://acces.example.org/?projet=nom";
          description = "Adresse du lien « Demander l'accès » de la page 403 (connecté mais absent de la liste). null: la page acces.* de services.configmagic.access si elle est active (?projet=<nom>&fixe=1: le formulaire ne montre QUE ce projet; en mode dossier ?prefixe=<dossier>/: seuls les dépôts de l'hôte), sinon la page 403 d'oauth2-proxy reste la sienne.";
        };
        redirigerVers = lib.mkOption {
          type = lib.types.nullOr lib.types.str;
          default = null;
          example = "https://hote.example.org/projet";
          description = "Si défini, https://<hostname> ET http://<hostname> renvoient (redirection TEMPORAIRE 302, avec le même chemin) vers cette adresse, et l'hôte ne sert plus rien lui-même: ni Caddy vers le nginx dédié, ni /oauth2. Les services du projet (Fossil, nginx, SSO) restent définis mais inaccessibles de l'extérieur. Le dépôt doit exister à l'adresse visée (par ex. dans le dossier d'un hôte dossier) sinon la redirection mène à une page d'erreur. Retour arrière: remettre null.";
        };
        authJetons = lib.mkOption {
          type = lib.types.nullOr lib.types.str;
          default = null;
          example = "http://127.0.0.1:8099";
          description = "Adresse (locale) de serve-admin: les requêtes `Authorization: Basic` reçues en https sont vérifiées par son /auth/check (jetons de synchronisation `cmt_…` pour l'autosync de Fossil autonome, liste de chaque projet) au lieu d'oauth2-proxy; REMOTE_USER vient de X-Auth-Request-Email de sa réponse. Le reste passe par oauth2-proxy comme avant. null: désactivé (un Basic reçoit un 401 net). Demande aussi le site d'administration (jetons de synchronisation) (backend `token`).";
        };
        redirigerHttp = lib.mkOption {
          type = lib.types.bool;
          default = true;
          description = "http://<hostname> renvoie une redirection permanente vers https://<hostname> (même chemin; aucun contenu servi en clair). Vrai par défaut; faux: la connexion en clair est coupée (abort).";
        };
        repolist = lib.mkOption {
          type = lib.types.bool;
          default = false;
          description = "Mode dossier seulement: afficher à la racine la liste de tous les dépôts (`--repolist`). Elle publie les noms des projets à toute personne connectée (la porte SSO reste devant). Faux: la racine répond 404.";
        };
        droitsParDefaut = lib.mkOption {
          type = lib.types.str;
          default = "fghijkmnoprwc234";
          description = "Droits Fossil d'un compte créé automatiquement (même chaîne que le site d'administration ConfigMagic). Lettres (de mémoire, à contrôler avec `fossil help capabilities`): f créer des pages du wiki, g cloner, h liens, i envoyer des commits, j lire le wiki, k écrire le wiki, m ajouter au wiki, n nouveau ticket, o lire le code, p changer son propre mot de passe, r lire les tickets, w écrire les tickets, c commenter les tickets. Ni s (Setup) ni a (Admin).";
        };
        audiencesJetons = lib.mkOption {
          type = lib.types.listOf lib.types.str;
          default = [];
          example = ["mon-client-cli"];
          description = "Identifiants de client Keycloak (audience) dont les jetons porteurs sont acceptés EN PLUS de clientId. Vide: seuls les jetons dont l'audience contient clientId passent (le client de l'application ConfigMagic y ajoute clientId par un mappeur d'audience).";
        };
        jetonsPorteurs = lib.mkOption {
          type = lib.types.bool;
          default = false;
          description = "Laisser oauth2-proxy accepter un jeton porteur OIDC (Authorization: Bearer) émis par Keycloak, pour que l'application ConfigMagic (ligne de commande et bureau, flux d'appareil) traverse la couche SSO sans navigateur. Le jeton doit contenir l'adresse e-mail (portée `email`).).";
        };
      };
    }));
  };

  # La STRUCTURE de `config` ne doit pas dépendre de la liste des projets (sinon récursion infinie: le module lit config.services.configmagic.projects pour savoir ce qu'il définit): seules les VALEURS en dépendent.
  config = let
    parts = lib.mapAttrs un projets;
    de = chemin: lib.mkMerge (lib.mapAttrsToList (_: p: lib.attrByPath chemin {} p) parts);
  in
    lib.mkMerge [
      (lib.mkIf (projets != {}) {
        assertions = lib.mapAttrsToList (nom: p: {
          assertion = p.portFossil != null && p.portFront != null && p.portSso != null;
          message = "services.configmagic.projects.${nom}: fournir les trois ports (portFossil, portFront, portSso).";
        }) projets
        ++ lib.mapAttrsToList (nom: p: {
          assertion = !p.garde.enable || p.garde.port != null;
          message = "services.configmagic.projects.${nom}: fournir garde.port.";
        }) projets;
        users.groups.fossil = {};
        users.users.fossil = {
          isSystemUser = true;
          group = "fossil";
          home = racine;
          shell = "${pkgs.shadow}/bin/nologin";
        };
        environment.systemPackages = [pkgs.fossil];
      })
      {
        systemd.tmpfiles.rules = lib.optional (projets != {}) "d ${racine} 2770 fossil fossil -" ++ lib.concatMap (p: p.systemd.tmpfiles.rules) (lib.attrValues parts);
        systemd.services = de ["systemd" "services"];
        systemd.paths = de ["systemd" "paths"];
        systemd.timers = de ["systemd" "timers"];
        services.caddy.virtualHosts = de ["services" "caddy" "virtualHosts"];
      }
    ];
}
