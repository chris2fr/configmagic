# CMDB : ajouter, lister, modifier

Dans l’application, c’est une fonction **alpha**, désactivée au départ : activez **CMDB (alpha)** dans les **Réglages** ou dans l’onglet **Réglages** d’un projet (version 0.3.1) ; cela vaut pour tous vos projets, puis ouvrez le projet et allez dans **Base → Local → CMDB** (c’est sur la copie de cet ordinateur, pas du côté serveur). Ce que vous tapez dans le formulaire est gardé en brouillon sur votre ordinateur jusqu’à **Enregistrer** ou **Effacer**.

## Ajouter

**Ajouter…**, choisissez ce que c’est, donnez un nom et répondez ce que vous savez. Une réponse vide reste `…`, à compléter. Cliquez **Enregistrer**. ConfigMagic écrit un fichier comme `ordinateurs/portable-accueil.md`. **Validez** pour le garder.

**Un accès** est à part : il ajoute une ligne à la page de wiki *Accès* (système, comment entrer, où sont les identifiants).

## Lister

L’écran **CMDB** liste tout, l’échéance la plus proche d’abord ; les dates passées sont en rouge. **Afficher** limite la liste à un genre.

La date de la liste est la plus proche de **À renouveler avant**, **Garantie jusqu’au** et **Prévu le**. Écrivez `2027-03-31`, `31.03.2027` ou `31/03/2027`. Une date illisible est signalée, pas ignorée.

Une fiche dont l’**État** commence par *Fait*, *Terminé*, *Clos*, *Annulé* ou *Refusé* est close : ses dates ne s’affichent plus.

## Modifier

Cliquez un nom dans la liste, changez les réponses, puis validez. Seules les lignes changées sont réécrites.

Vous pouvez aussi modifier le fichier dans n’importe quel éditeur. L’écran CMDB ne lit que les lignes écrites `- Nom : valeur` : gardez les noms de gauche tels quels.

## Pour un tableur

Dans le dossier du projet :

```bash
configmagic inventory --csv > inventaire.csv
```

Une ligne par fiche : genre, nom, fichier, prochaine date, jours restants, puis une colonne par question.

## Les mots de passe

Écrivez l’outil, le coffre ou le dossier, qui y a accès et que faire si l’accès est perdu. Jamais le mot de passe. ConfigMagic refuse ce qu’il reconnaît comme mot de passe ou clé, **pas tout**.
