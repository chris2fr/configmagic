# Créer un nouveau projet, pas à pas

Pour l'administrateur qui crée un projet hébergé comme `sviatlana.configmagic.com`. Remplacez `<nom>` par le nom court du projet, en minuscules (lettres, chiffres, `-`). Des pointeurs, jamais de secrets : quand une étape demande un secret, elle dit où le trouver.

Les éléments marqués **(à confirmer)** ne sont pas vérifiés ; corrigez-les ici quand vous le faites.

## 0. Avant de commencer

- Vous pouvez vous connecter au site d'administration et figurez dans `/etc/configmagic/admins.txt` (administrateur général).
- Vous pouvez modifier et appliquer la configuration d'hébergement (le dépôt `flakeops` : `just test`, `just nonreg`, `just switch`) et vous avez des droits dans Keycloak et chez le fournisseur DNS.
- Vous connaissez l'adresse e-mail du premier administrateur du projet (celle avec laquelle il se connectera).

## 1. Décider

| Décision | Valeur |
|---|---|
| Nom | `<nom>` (l'hôte est `<nom>.configmagic.com`, le fichier `<nom>.fossil`) |
| Langue par défaut | `fr`, `en` ou `ar` |
| Premier administrateur du projet | une adresse e-mail, en minuscules |
| Qui peut se connecter | les e-mails qui iront dans `/etc/configmagic/emails/<nom>.txt` |

## 2. Préparer le dépôt

Nouveau projet, sur votre ordinateur :

```bash
configmagic init <nom>
configmagic skin apply <nom> --lang fr --wiki          # apparence et pages wiki de départ
```

Ou un fichier `.fossil` existant (par exemple `sviatlana.fossil`) : gardez-le tel quel ; le thème pourra être appliqué plus tard depuis le site d'administration (étape 8).

Donnez-lui un nom affiché et une description (section **Détails** de l'application) pour qu'il n'affiche pas « Unnamed Fossil Project ».

## 3. Mettre le fichier sur le serveur

Les dépôts sont dans `/var/fossil/`. Dossier en mode `2770`, groupe `fossil` ; fichier `<nom>.fossil` en mode `0660`, groupe `fossil`.

```bash
scp ~/.configmagic/repos/<nom>.fossil <serveur>:/tmp/<nom>.fossil
# sur le serveur, en root (adaptez utilisateur et groupe à la machine) :
install -o fossil -g fossil -m 0660 /tmp/<nom>.fossil /var/fossil/<nom>.fossil
rm /tmp/<nom>.fossil
```

Le site d'administration liste tous les `*.fossil` de `/var/fossil` : le projet y apparaît aussitôt.

## 4. DNS

Le DNS est chez **ClouDNS**. Ajoutez un enregistrement pour `<nom>.configmagic.com` vers le serveur qui héberge les projets (l'adresse que vous avez déjà redirigée pour les autres hôtes ; copiez cet enregistrement). Attendez qu'il se résolve : `dig +short <nom>.configmagic.com`.

## 5. Authentification unique dans Keycloak

Keycloak est sur **key.resdigita.org**. Trois clients existent déjà et sont réutilisés ; n'en créez un nouveau que si aucun ne convient :

| Client | Sert à | Pour un nouveau projet |
|---|---|---|
| `configmagic` | Connexion par navigateur aux sites des projets hébergés (via oauth2-proxy) | Ajouter `https://<nom>.configmagic.com/oauth2/callback` à ses adresses de redirection valides |
| `configmagic-cli` | L'application et la ligne de commande (client public, flux d'appareil activé) | Ajouter un mappeur *Audience* pour le projet si le proxy vérifie les audiences |
| `configmagic-admin` | Le site d'administration | Rien, il sert tous les projets |

Vérifiez que `email` est une portée par défaut, pour que l'e-mail soit dans le jeton. Les secrets des clients restent dans le coffre à secrets, jamais dans ce projet ; notez seulement où ils sont : `<chemin dans le coffre>`.

Si un projet a besoin de son propre client (par exemple une liste autorisée plus étroite), créez-le sous le nom `<nom>`, client confidentiel avec l'adresse de redirection ci-dessus, et dites-le ici.

## 6. Configuration du serveur (flakeops)

Dans le dépôt d'hébergement, ajoutez le projet au module Fossil à côté de `sviatlana` :

- le nom d'hôte et un port pris dans `vars.nix` (tous les ports y sont enregistrés) ;
- le fichier des e-mails autorisés `/etc/configmagic/emails/<nom>.txt` ;
- le fichier des premiers administrateurs (chaque adresse qu'il contient reçoit un compte Fossil avec le droit setup `s` au prochain passage du service de comptes). Actuellement `/etc/fossil-sviatlana/administrateurs.txt` pour sviatlana. **(à confirmer le nouveau chemin)** ;
- l'unité oauth2-proxy, qui lit la liste d'e-mails par une copie faite au démarrage : un redémarrage est nécessaire après chaque changement de la liste (une unité « path » s'en charge).

Puis, depuis votre copie de flakeops : `just test`, `just nonreg`, et quand les deux sont verts `just switch`.

## Où sont les fichiers de configuration

Sur le serveur, ConfigMagic garde ses fichiers sous `/etc/configmagic/` : les administrateurs généraux dans `admins.txt`, et les e-mails autorisés par projet dans `emails/<nom>.txt` (confirmé : c'est l'endroit unique ; l'option `--emails-dir` du site d'administration y pointe et oauth2-proxy redémarre quand une liste change). Pour le projet ConfigMagic lui-même, `/etc/configmagic/configmagic/` existe aussi ; **(à confirmer ce qu'il contient)**.

Lien de déconnexion : en appliquant le thème, utilisez `--sso-logout /logout` (le `/logout` de l'hôte du projet, qui déconnecte du proxy et de Keycloak). Le `/oauth2/sign_out` du proxy seul laisse la session Keycloak ouverte.

## 7. Premier administrateur et liste de l'équipe

1. Vérifiez que l'e-mail du premier administrateur est dans le fichier des premiers administrateurs ; après le `switch`, son compte Fossil existe avec le droit setup.
2. Ajoutez-vous aux administrateurs du projet sur le site d'administration si vous n'êtes pas administrateur général (les administrateurs généraux voient déjà tous les projets).
3. Mettez les e-mails de l'équipe dans `/etc/configmagic/emails/<nom>.txt`, depuis le site d'administration (**E-mails autorisés**) plutôt qu'à la main.

## 8. Le site d'administration

Ouvrez `https://hub.configmagic.com/admin/`, choisissez `<nom>` :

- **Utilisateurs** : vérifiez que le premier administrateur y figure avec le droit `s` ; créez d'autres comptes si vous les voulez avant la première connexion. Un mot de passe généré s'affiche une seule fois.
- **Apparence** : choisissez la langue par défaut et **Appliquer le thème multilingue** si vous ne l'avez pas fait à l'étape 2.

Les nouveaux comptes reçoivent les droits `ghijkmnoprwc` : cloner, lire et écrire fichiers et wiki, tickets, déposer, changer son mot de passe ; pas d'administration.

## 9. Vérifier

| Vérification | Attendu |
|---|---|
| Ouvrir `https://<nom>.configmagic.com/` dans un navigateur | Page de connexion, puis le projet dans la langue choisie |
| Se connecter avec un e-mail **non** autorisé | Refusé |
| `configmagic login ... https://<nom>.configmagic.com/` | Un code apparaît, la connexion marche |
| `configmagic clone https://<nom>.configmagic.com/ <nom>`, modifier, valider, `sync` | Fonctionne sans mot de passe Fossil |
| Le site d'administration | Le projet est listé, utilisateurs et e-mails s'affichent |

Si le dépôt refuse l'envoi, le compte n'a probablement pas `i` (déposer) : corrigez sous **Utilisateurs → Droits**.

## 10. Inviter l'équipe

Envoyez-leur la page **Je viens d'arriver** du site web et l'adresse du projet. Dites-leur de se connecter avec l'e-mail que vous avez mis dans la liste.

## En cas de problème

| Problème | À faire |
|---|---|
| Personne ne peut se connecter | Vérifier l'adresse de redirection du client Keycloak et que `email` est dans le jeton |
| Connecté mais « nobody » dans Fossil | Le proxy doit transmettre l'e-mail comme utilisateur ; vérifier que le service de comptes a tourné et que le projet a `remote_user_ok` |
| Projet absent du site d'administration | Le fichier n'est pas dans `/var/fossil` ou ne s'appelle pas `<nom>.fossil` |
| Mauvais thème ou langue | Appliquer de nouveau le thème depuis le site d'administration (il ne remplace que le thème) |
| Retirer un projet | Retirer l'hôte de la configuration d'hébergement et faire un switch ; garder le fichier `.fossil` comme sauvegarde |

## Pas encore prouvé sur un vrai passage

Le premier déroulement complet de cette procédure avec un nouveau projet (étapes 5 à 9 de bout en bout). Notez ici ce qui a différé après l'avoir fait.
