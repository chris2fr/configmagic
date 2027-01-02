# Configmagic Hub (`configmagic-hub`) : projets (/f/), pages du hub (/hub/), application (/p/), administration et demandes d'accès (/admin), console (/console), projets publics (/public) et site (/www) à une seule adresse.
# Caddy (TLS) -> configmagic-hub sur 127.0.0.1 : le hub connecte les personnes lui-même, sans relais d'authentification devant lui.
# Trois manières d'être reconnu, toutes vérifiées par le hub ; aucun en-tête d'identité n'est cru :
#   - navigateur : connexion OpenID Connect du hub (/auth/...), session dans un cookie signé ;
#   - programmes (`configmagic login`) : jeton porteur (audiencesJetons) ;
#   - Fossil (autosync, clone) : `Authorization: Basic` (jeton de synchronisation ou clé temporaire). Caddy ne sert rien en clair.
# TOUT compte du service de connexion peut se connecter (il faut pouvoir demander un accès) : ce qu'il atteint est décidé par le hub, d'après la liste de chaque projet.
# La recherche de secrets sur les modifications web (/fileedit) est faite par le hub lui-même : pas de service « garde » en plus.
# Peut tourner à côté des modules admin, acces et doors : activer celui-ci ne coupe rien. Ne pas faire créer les projets par deux services (voir l'assertion).
# Aucune valeur d'un serveur n'est écrite ici.
# Mise en route (hors dépôt) : client chez le fournisseur d'identité, adresse de retour https://<hostname>/auth/callback ;
# s'il est confidentiel (clientSecret, par défaut), son secret dans <dossierConfig>/hub-oidc-secret (root, 0600) ; le fichier des administrateurs. Le groupe `fossil` doit exister.
# État à conserver : /var/lib/configmagic-hub (jetons, clés, demandes, clé des sessions, copies de la console) et /var/log/configmagic-hub.log.
self: {
  config,
  pkgs,
  lib,
  ...
}: let
  cfg = config.services.configmagic.hub;
  etc = cfg.dossierConfig;
  etat = "/var/lib/configmagic-hub";
  partages = config.services.configmagic.jetonsPartages;
  acces = config.services.configmagic.access or {};
  admin = config.services.configmagic.admin or {};
  public = config.services.configmagic.public or {};
  portes = config.services.configmagic.projects or {};
  anciens = cfg.anciensNoms.hub ++ cfg.anciensNoms.depots ++ cfg.anciensNoms.admin ++ cfg.anciensNoms.acces ++ cfg.anciensNoms.console ++ cfg.anciensNoms.publics ++ cfg.anciensNoms.site ++ lib.attrNames cfg.anciensNoms.projets;
  console = config.services.configmagic.console or {};
  vitrine = config.services.configmagic.site or {};
  # les noms encore servis par un autre module : Caddy mêlerait les deux configurations
  occupes =
    lib.optional (admin.enable or false) admin.hostname
    ++ lib.optional (acces.enable or false) acces.hostname
    ++ lib.optional (public.enable or false) public.hostname
    ++ lib.optional (console.enable or false) console.hostname
    ++ lib.optionals (vitrine.enable or false) [vitrine.apex vitrine.www]
    ++ lib.mapAttrsToList (_: p: p.hostname) (lib.filterAttrs (_: p: p.enable or true) portes);
  # reprise, une seule fois, de l'état des services remplacés (lancé par root, avant le hub)
  reprise = pkgs.writeShellScript "configmagic-hub-reprise" (''
      set -eu
      umask 077
      jq=${pkgs.jq}/bin/jq
      cu=${pkgs.coreutils}/bin
    ''
    + lib.optionalString (cfg.reprendre.jetons != null) ''
      # jetons de synchronisation et clés temporaires : réunis avec ceux du hub, par identifiant
      if [ ! -e ${etat}/repris-jetons ] && [ -r ${lib.escapeShellArg cfg.reprendre.jetons} ]; then
        reunir() {
          [ -s "$1" ] || return 0
          if [ -s "$2" ]; then $jq -s 'map(. // []) | add | unique_by(.id)' "$1" "$2" > "$2.neuf"; else $jq '. // []' "$1" > "$2.neuf"; fi
          $cu/chown configmagic-hub:fossil "$2.neuf"; $cu/chmod 0600 "$2.neuf"; $cu/mv "$2.neuf" "$2"
        }
        reunir ${lib.escapeShellArg cfg.reprendre.jetons} ${lib.escapeShellArg cfg.fichierJetons}
        reunir ${lib.escapeShellArg "${builtins.dirOf (toString cfg.reprendre.jetons)}/access-keys.json"} ${lib.escapeShellArg "${builtins.dirOf cfg.fichierJetons}/access-keys.json"}
        $cu/touch ${etat}/repris-jetons
      fi
    ''
    + lib.optionalString (cfg.reprendre.demandes != null) ''
      # demandes d'accès et de projet en attente : copiées, sans écraser
      if [ ! -e ${etat}/repris-demandes ] && [ -d ${lib.escapeShellArg cfg.reprendre.demandes} ]; then
        copier() {
          [ -d "$1" ] || return 0
          $cu/install -d -o configmagic-hub -g fossil -m 2770 "$2"
          for f in "$1"/*; do
            [ -f "$f" ] && [ ! -L "$f" ] || continue
            d="$2/$($cu/basename "$f")"
            [ -e "$d" ] || $cu/install -o configmagic-hub -g fossil -m 0660 "$f" "$d"
          done
        }
        copier ${lib.escapeShellArg cfg.reprendre.demandes} ${lib.escapeShellArg cfg.demandes}
        copier ${lib.escapeShellArg "${builtins.dirOf (toString cfg.reprendre.demandes)}/projets"} ${lib.escapeShellArg "${builtins.dirOf cfg.demandes}/projets"}
        $cu/touch ${etat}/repris-demandes
      fi
    ''
    + lib.optionalString (cfg.reprendre.console != null) ''
      # copies de travail de l'ancienne console : le travail non validé n'existe que là
      if [ ! -e ${etat}/repris-console ] && [ -d ${lib.escapeShellArg cfg.reprendre.console}/copies ]; then
        $cu/install -d -o configmagic-hub -g fossil -m 0700 ${etat}/console
        if [ ! -e ${etat}/console/copies ]; then
          $cu/cp -a ${lib.escapeShellArg cfg.reprendre.console}/copies ${etat}/console/copies
          $cu/chown -R -h configmagic-hub:fossil ${etat}/console/copies
          $cu/touch ${etat}/repris-console
        else
          echo "console : le hub a déjà ses copies, celles de ${lib.escapeShellArg cfg.reprendre.console} ne sont pas reprises" >&2
        fi
      fi
    '');
  aReprendre = cfg.reprendre.jetons != null || cfg.reprendre.demandes != null || cfg.reprendre.console != null;
  versHub = ''
    reverse_proxy 127.0.0.1:${toString cfg.portHub} {
      header_up X-Real-IP {remote_host}
    }
  '';
  # la connexion se fait au nom du hub : ses cookies et l'adresse de retour enregistrée chez le fournisseur sont les siens
  connexion = ''
    handle /auth/* {
      redir https://${cfg.hostname}{uri} 307
    }
  '';
  # un ancien nom : ce que les programmes demandent est servi sur place (une redirection vers un autre hôte
  # leur ferait perdre leur jeton) ; les navigateurs sont envoyés à la nouvelle adresse (307 : réversible)
  ancienSite = section: ''
    encode zstd gzip
    header Strict-Transport-Security "max-age=31536000"
    ${connexion}
    handle /api/* {
      rewrite * /admin{uri}
      ${versHub}
    }
    handle /.well-known/configmagic {
      ${versHub}
    }
    handle {
      redir https://${cfg.hostname}${section}{uri} 307
    }
  '';
  # l'ancien nom des dépôts : /<projet> devient /f/<projet> sur place, sans que le programme le voie
  ancienDepots = ''
    encode zstd gzip
    header Strict-Transport-Security "max-age=31536000"
    request_body {
      max_size 200MB
    }
    ${connexion}
    @hub path / /f/* /logout /.well-known/configmagic /api/projects
    handle @hub {
      ${versHub}
    }
    handle {
      rewrite * /f{uri}
      ${versHub}
    }
  '';
  # l'ancien nom d'un seul projet (porte) : ses clones parlent à la racine, qui est le projet
  ancienProjet = projet: ''
    encode zstd gzip
    header Strict-Transport-Security "max-age=31536000"
    request_body {
      max_size 200MB
    }
    ${connexion}
    @hub path /f/* /logout /.well-known/configmagic /api/projects
    handle @hub {
      ${versHub}
    }
    handle {
      rewrite * /f/${projet}{uri}
      ${versHub}
    }
  '';
  # un ancien nom du hub lui-même (mêmes chemins) : les programmes sont servis sur place, sans redirection (elle
  # leur ferait perdre leur jeton) ; les pages demandées par un navigateur et la connexion vont à la nouvelle adresse
  ancienHub = ''
    encode zstd gzip
    header Strict-Transport-Security "max-age=31536000"
    request_body {
      max_size 200MB
    }
    ${connexion}
    @pages {
      method GET HEAD
      header Accept *text/html*
    }
    handle @pages {
      redir https://${cfg.hostname}{uri} 307
    }
    handle {
      ${versHub}
    }
  '';
  # ancien site public et site statique : servis sous leur dossier du hub, sans changer l'adresse
  sousDossier = dossier: ''
    encode zstd gzip
    header Strict-Transport-Security "max-age=31536000"
    @deja path ${dossier}/*
    handle @deja {
      ${versHub}
    }
    handle {
      rewrite * ${dossier}{uri}
      ${versHub}
    }
  '';
  hotes = noms: site: lib.listToAttrs (lib.concatMap (n: [
      (lib.nameValuePair n {extraConfig = site;})
      (lib.nameValuePair "http://${n}" {
        extraConfig =
          if cfg.redirigerHttp
          then "redir https://{host}{uri} permanent"
          else "abort";
      })
    ])
    noms);
  configmagic = pkgs.callPackage ./package.nix {
    src = cfg.source;
    inherit (cfg) version;
    pname = "configmagic-hub";
    subPackage = "cmd/configmagic-hub";
  };
  # le hub connecte les personnes lui-même (OpenID Connect) : aucun relais d'authentification devant lui
  identifiants = "/run/credentials/configmagic-hub.service";
  # seuls les réglages donnés sont écrits
  rempli = lib.filterAttrs (_: v: v != null && v != "" && v != [] && v != false);
  marque = attrs: let r = rempli attrs; in if r == {} then null else r;
  configHub = pkgs.writeText "configmagic-hub.json" (builtins.toJSON (rempli {
      repos = cfg.depots;
      emails_dir = cfg.listes;
      admins = cfg.administrateurs;
      requests_dir = cfg.demandes;
      state_dir = etat;
      audit = "/var/log/configmagic-hub.log";
      listen = "127.0.0.1:${toString cfg.portHub}";
      skin_sso_logout = "/logout";
      host_list = cfg.fichierHote;
      console_urls = cfg.adressesConsole;
      hub = rempli {
        public_url = "https://${cfg.hostname}";
        root_folder = cfg.rootFolder;
        www_dir = cfg.www;
        website_origins = cfg.websiteOrigins;
        console_state_dir =
          if cfg.console
          then "${etat}/console"
          else null;
        new_projects = cfg.nouveauxProjets;
        project_templates = cfg.projectTemplates;
        alpha_websocket = cfg.alphaWebSocket;
        new_projects_fileedit_glob = cfg.fileeditGlob;
        brand = marque cfg.marque;
        host = marque cfg.hebergeur;
        chat_hook =
          if cfg.chatHook == null
          then null
          else
            rempli {
              inherit (cfg.chatHook) url headers every from;
              per_person_hour = cfg.chatHook.perPersonHour;
              per_day = cfg.chatHook.perDay;
              token_file =
                if cfg.chatHook.tokenFile == null
                then null
                else "${identifiants}/chat-hook";
            };
      };
    }
    // {
    auth =
      [
        ({
          type = "oidc";
          issuer = cfg.issuerUrl;
          client_id = cfg.clientId;
          redirect_url = "https://${cfg.hostname}/auth/callback";
          session_key_file = "${etat}/cle-session";
          require_email_verified = true;
        }
        // lib.optionalAttrs cfg.clientSecret {client_secret_file = "${identifiants}/oidc";})
        {
          type = "token";
          tokens_file = cfg.fichierJetons;
        }
      ]
      # les jetons porteurs de `configmagic login`
      ++ map (a: {
        type = "bearer";
        issuer = cfg.issuerUrl;
        audience = a;
        require_email_verified = true;
      })
      cfg.audiencesJetons;
  }
  // lib.optionalAttrs (cfg.audiencesJetons != []) {
    discovery.client_id = lib.head cfg.audiencesJetons;
  }));
  # la clé des sessions est faite au premier démarrage ; la remplacer déconnecte tout le monde
  cleSession = pkgs.writeShellScript "configmagic-hub-cle" ''
    set -eu
    umask 077
    [ -s ${etat}/cle-session ] || ${pkgs.coreutils}/bin/head -c 48 /dev/urandom | ${pkgs.coreutils}/bin/base64 -w0 > ${etat}/cle-session
  '';
in {
  imports = [./jetons.nix];

  options.services.configmagic.hub = {
    enable = lib.mkEnableOption "Configmagic Hub (projets, administration et demandes d'accès à une seule adresse)";
    hostname = lib.mkOption {
      type = lib.types.str;
      description = "Nom public (HTTPS par Caddy ; DNS à faire chez le maître de la zone).";
    };
    issuerUrl = lib.mkOption {
      type = lib.types.str;
      description = "Émetteur OIDC (Keycloak).";
    };
    clientId = lib.mkOption {
      type = lib.types.str;
      description = "Client Keycloak du hub ; adresse de retour : https://<hostname>/auth/callback. Confidentiel par défaut, son secret dans <dossierConfig>/hub-oidc-secret (root, 0600) ; voir clientSecret.";
    };
    clientSecret = lib.mkOption {
      type = lib.types.bool;
      default = true;
      description = "Faux : clientId est un client public (PKCE, sans secret). Un seul client peut alors servir au hub et aux programmes : le mettre aussi dans audiencesJetons.";
    };
    audiencesJetons = lib.mkOption {
      type = lib.types.listOf lib.types.str;
      default = [];
      example = ["mon-client-cli"];
      description = "Client Keycloak public dont les jetons porteurs (`configmagic login`) sont acceptés, et qui est annoncé aux programmes (un seul). Vide : jetons porteurs refusés, les programmes ne peuvent pas administrer.";
    };
    source = lib.mkOption {
      type = lib.types.either lib.types.path lib.types.package;
      default = self;
      defaultText = lib.literalExpression "ce flake";
      description = "Sources Configmagic à construire.";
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
      description = "Sous-dossier de `depots` dont les projets sont servis à /f/<nom>/ ; les nouveaux projets y naissent. Les listes gardent leur nom <dossier>~<nom>.txt.";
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
      default =
        if partages
        then "/var/lib/configmagic-jetons/jetons.json"
        else "${etat}/jetons.json";
      defaultText = lib.literalExpression "selon services.configmagic.jetonsPartages";
      description = "Jetons de synchronisation du hub. Pour qu'ils valent aussi sur le site d'administration : services.configmagic.jetonsPartages.";
    };
    console = lib.mkOption {
      type = lib.types.bool;
      default = false;
      description = "Servir la console à /console/ (copies de travail sur le serveur). Elle peut écrire dans tous les dépôts, comme le hub lui-même.";
    };
    www = lib.mkOption {
      type = lib.types.nullOr lib.types.str;
      default = null;
      example = "/var/www/site";
      description = "Site statique déjà construit (scripts/build-site.sh), servi à /www/ sans connexion.";
    };
    websiteOrigins = lib.mkOption {
      type = lib.types.listOf lib.types.str;
      default = [];
      example = ["https://www.example.org"];
      description = "Sites web qui affichent la personne connectée et ses projets (même domaine enregistré que le hub).";
    };
    nouveauxProjets = lib.mkOption {
      type = lib.types.bool;
      default = false;
      description = "Demander un projet sur /admin/permissions/new et créer ceux qui sont acceptés (`--new-projects`).";
    };
    projectTemplates = lib.mkOption {
      type = lib.types.bool;
      default = false;
      description = "Proposer un modèle de départ à la demande d'un nouveau projet (`--project-templates`).";
    };
    alphaWebSocket = lib.mkOption {
      type = lib.types.bool;
      default = false;
      description = "Alpha : mises à jour en direct et chat par WebSocket (`--alpha-websocket`).";
    };
    chatHook = lib.mkOption {
      default = null;
      description = "Adresse à appeler quand quelqu'un écrit dans le chat du Hub (jamais le message lui-même).";
      type = lib.types.nullOr (lib.types.submodule {
        options = {
          url = lib.mkOption {type = lib.types.str; description = "Adresse https.";};
          tokenFile = lib.mkOption {type = lib.types.nullOr lib.types.str; default = null; description = "Fichier du jeton, hors du store Nix.";};
          headers = lib.mkOption {type = lib.types.attrsOf lib.types.str; default = {}; description = "Autres en-têtes, sans secret.";};
          every = lib.mkOption {type = lib.types.str; default = ""; example = "10m"; description = "Au plus un appel par durée.";};
          perPersonHour = lib.mkOption {type = lib.types.ints.unsigned; default = 0; example = 30; description = "Au plus tant d’appels (et de réponses) par personne et par heure ; 0 : sans limite.";};
          perDay = lib.mkOption {type = lib.types.ints.unsigned; default = 0; example = 100; description = "Au plus tant d’appels (et de messages) en 24 heures ; 0 : sans limite.";};
          from = lib.mkOption {type = lib.types.listOf lib.types.str; default = []; description = "Comptes dont les messages appellent ; vide : les administrateurs du Hub.";};
        };
      });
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
    anciensNoms = {
      hub = lib.mkOption {
        type = lib.types.listOf lib.types.str;
        default = [];
        example = ["hub.example.org"];
        description = "Anciens noms du hub lui-même : les programmes (Fossil, API) sont servis sur place, les pages d'un navigateur et la connexion renvoient à la nouvelle adresse.";
      };
      depots = lib.mkOption {
        type = lib.types.listOf lib.types.str;
        default = [];
        example = ["fossil.example.org"];
        description = "Anciens noms des dépôts : servis comme le hub, mêmes chemins, pour que les clones existants continuent sans rien changer. Un navigateur non connecté est envoyé au hub.";
      };
      admin = lib.mkOption {
        type = lib.types.listOf lib.types.str;
        default = [];
        example = ["admin.example.org"];
        description = "Anciens noms du site d'administration : /api est servi sur place, le reste renvoie à /admin.";
      };
      acces = lib.mkOption {
        type = lib.types.listOf lib.types.str;
        default = [];
        example = ["acces.example.org"];
        description = "Anciens noms de la page des demandes d'accès : /api est servi sur place, le reste renvoie à /admin/permissions.";
      };
      projets = lib.mkOption {
        type = lib.types.attrsOf (lib.types.strMatching "[a-z0-9][a-z0-9._-]*");
        default = {};
        example = {"essai.example.org" = "essai";};
        description = "Anciens noms d'un seul projet (porte) : nom d'hôte -> projet, servi ensuite comme /f/<projet>. Désactiver la porte correspondante.";
      };
      publics = lib.mkOption {
        type = lib.types.listOf lib.types.str;
        default = [];
        example = ["public.example.org"];
        description = "Anciens noms du site des dépôts publics : /<projet> est servi comme /public/<projet>.";
      };
      site = lib.mkOption {
        type = lib.types.listOf lib.types.str;
        default = [];
        example = ["www.example.org"];
        description = "Noms du site statique à servir par le hub (avec `www`) : l'adresse ne change pas dans le navigateur.";
      };
      console = lib.mkOption {
        type = lib.types.listOf lib.types.str;
        default = [];
        example = ["console.example.org"];
        description = "Anciens noms de la console : renvoient à /console.";
      };
    };
    reprendre = {
      jetons = lib.mkOption {
        type = lib.types.nullOr lib.types.str;
        default = null;
        example = "/var/lib/configmagic-admin/jetons.json";
        description = "Fichier des jetons de synchronisation de l'ancien site d'administration ; les clés temporaires (access-keys.json à côté) suivent. Repris UNE fois : à poser au moment de la bascule.";
      };
      demandes = lib.mkOption {
        type = lib.types.nullOr lib.types.str;
        default = null;
        example = "/var/lib/configmagic-acces/demandes";
        description = "Dossier « demandes » de l'ancienne page d'accès (« projets » à côté) : les demandes en attente sont copiées UNE fois.";
      };
      console = lib.mkOption {
        type = lib.types.nullOr lib.types.str;
        default = null;
        example = "/var/lib/configmagic-console";
        description = "Dossier d'état de l'ancienne console : ses copies de travail sont reprises UNE fois, si le hub n'en a pas encore.";
      };
    };
    redirigerHttp = lib.mkOption {
      type = lib.types.bool;
      default = true;
      description = "http://<hostname> renvoie vers https. Faux : la connexion en clair est coupée.";
    };
    hebergeur = {
      name = lib.mkOption {type = lib.types.str; default = ""; description = "Qui héberge le hub : « hébergé par … ».";};
      logo = lib.mkOption {type = lib.types.nullOr lib.types.path; default = null; description = "Image (.svg, .png, .jpg, .webp), 200 Ko au plus.";};
      url = lib.mkOption {type = lib.types.str; default = ""; description = "Adresse https.";};
    };
    marque = {
      name = lib.mkOption {type = lib.types.str; default = ""; description = "Marque blanche : le nom à la place de Configmagic.";};
      logo = lib.mkOption {type = lib.types.nullOr lib.types.path; default = null; description = "Image (.svg, .png, .jpg, .webp), 200 Ko au plus.";};
      url = lib.mkOption {type = lib.types.str; default = ""; description = "Adresse https.";};
      color = lib.mkOption {type = lib.types.str; default = ""; example = "#0a5c36"; description = "Couleur des barres.";};
    };
    portHub = lib.mkOption {
      type = lib.types.port;
      description = "Port local du hub (127.0.0.1), à fournir.";
    };
  };

  config = lib.mkIf cfg.enable {
    assertions = [
      {
        assertion = cfg.anciensNoms.site == [] || cfg.www != null;
        message = "services.configmagic.hub.anciensNoms.site demande services.configmagic.hub.www.";
      }
      {
        assertion = lib.intersectLists anciens (occupes ++ [cfg.hostname]) == [];
        message = "services.configmagic.hub.anciensNoms : ${toString (lib.intersectLists anciens (occupes ++ [cfg.hostname]))} est encore servi ailleurs ; désactiver ce service au moment de la bascule.";
      }
      {
        assertion = !(partages && cfg.reprendre.jetons != null);
        message = "services.configmagic : avec jetonsPartages, les jetons sont déjà repris : retirer hub.reprendre.jetons.";
      }
      {
        assertion = lib.length cfg.audiencesJetons <= 1;
        message = "services.configmagic.hub.audiencesJetons : un seul client public.";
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

    # reste là quand les anciens services sont retirés
    users.groups.fossil = {};
    users.users.configmagic-hub = {
      isSystemUser = true;
      group = "fossil"; # ce qu'il crée reste lisible et modifiable par les services Fossil existants
      home = "/var/empty";
      shell = "${pkgs.shadow}/bin/nologin";
    };

    systemd.tmpfiles.rules =
      [
        "f /var/log/configmagic-hub.log 0640 configmagic-hub fossil -"
      ]
      ++ lib.optional cfg.clientSecret "z ${etc}/hub-oidc-secret 0600 root root -"
      # le dossier des listes et celui de configuration ne sont déclarés ici que si le module admin ne le fait pas
      # dossiers à root (le hub écrit par le groupe) : sinon systemd-tmpfiles refuse les « z » sur les fichiers d'un ancien propriétaire
      ++ lib.optionals (!((admin.enable or false) && admin.dossierConfig == etc)) [
        "d ${etc} 0750 root fossil -"
        "d ${cfg.listes} 2770 root fossil -"
        "z ${cfg.administrateurs} 0640 root fossil -"
        # les listes écrites par l'ancien site d'administration reviennent au hub (son utilisateur disparaît)
        "z ${cfg.listes}/*.txt 0640 configmagic-hub fossil -"
      ]
      ++ lib.optionals (lib.hasPrefix "${etat}/" cfg.demandes) [
        "d ${etat} 0750 configmagic-hub fossil -"
        "d ${cfg.demandes} 2770 configmagic-hub fossil -"
      ]
      # droits des dépôts, quand plus aucune porte active (module doors) ne les pose
      ++ lib.optionals (lib.filterAttrs (_: p: p.enable or true) portes == {}) [
        "d ${cfg.depots} 2770 root fossil -"
        "z ${cfg.depots}/*.fossil 0660 - fossil -"
        "z ${cfg.depots}/*/*.fossil 0660 - fossil -"
        "z ${cfg.depots}/*/*/*.fossil 0660 - fossil -"
      ]
      ++ lib.optional (cfg.fichierHote != null && !(admin.enable or false)) "d ${builtins.dirOf cfg.fichierHote} 2770 configmagic-hub fossil -";

    # le même fichier, à lire et à contrôler ; il se change par les options du module
    environment.etc."configmagic/hub.json".source = configHub;

    systemd.services.configmagic-hub = {
      description = "Configmagic Hub (127.0.0.1:${toString cfg.portHub})";
      after = ["network.target"] ++ lib.optional partages "configmagic-jetons.service";
      requires = lib.optional partages "configmagic-jetons.service";
      wantedBy = ["multi-user.target"];
      environment = {
        CONFIGMAGIC_FOSSIL = "${pkgs.fossil}/bin/fossil";
        HOME = etat; # Fossil écrit sa configuration dans le dossier personnel
      };
      serviceConfig = {
        User = "configmagic-hub";
        Group = "fossil";
        SupplementaryGroups = lib.mkIf partages ["configmagic-jetons"];
        UMask = "0002";
        ExecStartPre = lib.optional aReprendre "+${reprise}" ++ ["${cleSession}"];
        LoadCredential =
          lib.optional cfg.clientSecret "oidc:${etc}/hub-oidc-secret"
          ++ lib.optional (cfg.chatHook != null && cfg.chatHook.tokenFile != null) "chat-hook:${cfg.chatHook.tokenFile}";
        ExecStart = lib.escapeShellArgs ([
            "${configmagic}/bin/configmagic-hub"
            "--config"
            "${configHub}"
          ]
          ++ lib.optionals (cfg.comptes != null) ["--accounts-every" cfg.comptes]);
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
          ++ lib.optional partages "/var/lib/configmagic-jetons"
          ++ lib.optional (cfg.fichierHote != null) (builtins.dirOf cfg.fichierHote);
      };
    };

    services.caddy.virtualHosts = lib.mkMerge [
      {
        "http://${cfg.hostname}".extraConfig =
          if cfg.redirigerHttp
          then "redir https://{host}{uri} permanent"
          else "abort";
      }
      {
        ${cfg.hostname}.extraConfig = ''
          encode zstd gzip
          header Strict-Transport-Security "max-age=31536000"
          request_body {
            max_size 200MB
          }
          ${versHub}
        '';
      }
      (hotes cfg.anciensNoms.hub ancienHub)
      (hotes cfg.anciensNoms.depots ancienDepots)
      (lib.mkMerge (lib.mapAttrsToList (nom: projet: hotes [nom] (ancienProjet projet)) cfg.anciensNoms.projets))
      (hotes cfg.anciensNoms.admin (ancienSite "/admin"))
      (hotes cfg.anciensNoms.acces (ancienSite "/admin/permissions"))
      (hotes cfg.anciensNoms.console (ancienSite "/console"))
      (hotes cfg.anciensNoms.publics (sousDossier "/public"))
      (hotes cfg.anciensNoms.site (sousDossier "/www"))
    ];
  };
}
