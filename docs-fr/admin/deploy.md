# Déployer

Le site d'administration doit se trouver derrière la même connexion que les projets. Avec la connexion par en-tête, il fait confiance à un en-tête, et seulement des proxys que vous nommez (par défaut cette machine) : seul le proxy doit pouvoir l'atteindre. La même ligne de commande fonctionne avec `configmagic-server run` (voir [configmagic-server](server.md)), qui peut aussi connecter les gens lui-même avec `oidc` et faire tourner les services des comptes, de la page de demande et de la liste d'hôte ; si votre proxy est sur une autre machine, ajoutez `--trusted-proxy`.

## Schéma

```
navigateur ── HTTPS ── Caddy ── nginx (auth_request) ── configmagic serve-admin  (127.0.0.1:8099)
                                       │
                                       └─ oauth2-proxy ── Keycloak
```

1. Le proxy authentifie la personne auprès de Keycloak.
2. Le proxy met `X-Forwarded-Email` à l'e-mail vérifié, en **remplaçant** ce que le client a pu envoyer.
3. `serve-admin` lit l'en-tête et compare l'e-mail à `--admins` et aux utilisateurs Fossil du projet.

## Extrait nginx (illustration)

```nginx
location / {
    auth_request /oauth2/auth;
    auth_request_set $email $upstream_http_x_auth_request_email;
    proxy_set_header X-Forwarded-Email $email;   # écrase une valeur envoyée par le client
    proxy_pass http://127.0.0.1:8099;
}
```

Plus sûr qu’un port que tout compte de la machine peut joindre : `--listen unix:/run/configmagic/admin.sock` et `proxy_pass http://unix:/run/configmagic/admin.sock;`. Le socket est en mode `0660` : seul le groupe du service, où l’on place le proxy, peut s’y connecter.

Lancez oauth2-proxy avec `--set-xauthrequest` pour qu'il renvoie l'e-mail. Utilisez un client dédié au site d'administration et une liste autorisée plus étroite que celle des projets.

## Service

Un utilisateur système dédié, qui lit et écrit les dépôts et les listes, rien d'autre :

```ini
[Service]
User=configmagic
ExecStart=/usr/local/bin/configmagic serve-admin --repos /var/fossil --emails-dir /etc/configmagic/emails --admins /etc/configmagic/admins.txt --audit /var/log/configmagic-admin.log
Restart=on-failure
```

Le programme utilise Fossil : la copie intégrée, `CONFIGMAGIC_FOSSIL`, ou `fossil` dans le PATH.

**L'utilisateur du service a besoin d'un dossier personnel inscriptible.** Fossil refuse de tourner avec un `HOME` non inscriptible (« home directory ... must be writeable »), comme le `/var/empty` d'un utilisateur système. Mettez `HOME` sur le dossier d'état du service, par exemple `Environment=HOME=/var/lib/configmagic-admin` avec `StateDirectory=configmagic-admin`. Le Fossil extrait du binaire est aussi rangé sous ce dossier.

## Liste de contrôle avant ouverture

- [ ] Le **dossier** des dépôts est inscriptible par le groupe du service (mode `2770`) : SQLite en a besoin pour son fichier journal.
- [ ] `HOME` est inscriptible par l'utilisateur du service (voir ci-dessus).
- [ ] Écoute sur 127.0.0.1 seulement ; rien d'autre que le proxy ne se connecte.
- [ ] Le proxy écrase `X-Forwarded-Email`. Test : envoyez l'en-tête vous-même depuis l'extérieur ; il ne doit rien changer.
- [ ] `admins.txt` ne contient que des personnes qui doivent voir tous les projets.
- [ ] Chaque projet a au moins un administrateur `a` ou `s`.
- [ ] Le fichier d'audit est inscriptible par le service et sauvegardé.
- [ ] Les dépôts et les listes sont dans la sauvegarde.

## Vérifié sur un vrai serveur, et ce qui ne l'est pas

Vérifié (déploiement de décembre 2026) : connexion par Keycloak et oauth2-proxy, l'en-tête d'e-mail qui arrive au site, test d'en-tête falsifié (un en-tête envoyé de l'extérieur n'a aucun effet), changement des droits, ajout d'un e-mail autorisé (oauth2-proxy redémarre et le compte Fossil est créé en quelques secondes), et une déconnexion complète avec un `/logout` qui passe par le proxy puis Keycloak.

Pas encore vérifié : appliquer un thème à un projet en production, et Fossil 2.28 avec le thème (testé sur 2.23).
