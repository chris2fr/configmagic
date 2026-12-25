# Exploitation

## Sauvegardes

Sauvegardez les fichiers `.fossil`, le dossier `emails`, `admins.txt` et le journal d'audit. Un dépôt Fossil est un fichier SQLite : arrêtez les écritures ou utilisez `fossil backup` (ou `sqlite3 .backup`) pour une copie cohérente.

## Tâches courantes

| Tâche | Où |
|---|---|
| Faire entrer quelqu'un | Ajouter l'e-mail sur le site d'administration ; créer le compte là ou le laisser se créer à la première connexion |
| Quelqu'un part | Retirer l'e-mail, puis supprimer ou rétrograder le compte |
| Mot de passe perdu | « Nouveau mot de passe » ; le transmettre par un autre canal que la demande |
| Confier un projet à une équipe | Nommer l'un d'eux administrateur `a`, puis vérifier la règle du dernier administrateur |
| Rendre un projet privé, de groupe ou public | Le réglage « Qui peut voir ce projet » de la page d’administration (voir [Privé, Groupe ou public](site.md#prive-protege-ou-public)) |

## Dépannage

| Symptôme | Cause probable |
|---|---|
| 401 partout | Le proxy ne met aucun en-tête d'e-mail, ou `--user-header` en nomme un autre, ou l'adresse du proxy n'est pas dans `--trusted-proxy` (par défaut : cette machine seulement) |
| 403 pour un administrateur de projet | Son identifiant Fossil n'est pas exactement son e-mail en minuscules, ou il n'a pas `a`/`s` |
| Projet absent de la liste | Pas de `<projet>.fossil` dans `--repos` (les sous-dossiers comptent, jusqu'à trois niveaux), nom à caractères inhabituels, dossier qui est un lien, ou la personne ne l'administre pas |
| Erreurs « fossil: ... » | Fossil introuvable, ou l'utilisateur du service ne peut pas écrire le fichier ou son dossier |
| « could not set the rights » (ou création, mot de passe, suppression) | Lisez le journal du service (`journalctl -u configmagic-admin`) pour le vrai message de Fossil. Le plus souvent, le **dossier** des dépôts n'est pas inscriptible par le service : SQLite doit créer un fichier journal à côté du fichier `.fossil`, donc le dossier doit avoir l'écriture pour le groupe (mode `2770`, groupe de l'utilisateur du service), pas seulement le fichier (`0660`) |
| Impossible de rétrograder | Règle du dernier administrateur ; en nommer un autre d'abord |
| Changements non visibles aussitôt | Les lectures sont mises en cache quelques secondes |

## Reproduire une panne en tant que service

Lancez la même commande Fossil avec l'utilisateur du service et son dossier personnel pour voir la vraie erreur :

```bash
sudo -u configmagic-admin env HOME=/var/lib/configmagic-admin \
    fossil user capabilities <identifiant> <droits> -R /var/fossil/<projet>.fossil
```

Le journal du service enregistre chaque action échouée avec le message de Fossil, mots de passe masqués.

## Limites connues

- Les mots de passe passent à Fossil en ligne de commande, brièvement visibles des autres utilisateurs de la machine. Gardez un serveur à usage unique.
- Les comptes créés ici ont un mot de passe aléatoire que la personne ne connaît pas : elle se connecte par l'authentification unique, ou demande un nouveau mot de passe.
- Pas d'historique des états passés au-delà du journal d'audit.
