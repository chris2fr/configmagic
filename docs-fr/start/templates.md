# Pages prêtes à remplir

Copiez l'une de ces pages dans le wiki ou dans un fichier, et remplacez ce qui est entre `<` et `>`. Elles sont courtes exprès : cinq lignes vraies aident plus qu'un formulaire parfait resté vide.

Dans chacune, deux lignes comptent le plus : **à qui demander**, et **où le secret est rangé** (jamais le secret).

## La page d'accueil d'un projet

```markdown
# <Nom du projet>

<Une phrase : ce que c'est et qui s'en sert.>

- Responsable : <nom>, <comment la joindre>
- En son absence : <nom>
- En cas d'urgence : voir [Quelque chose est en panne](Incident)

## Où chercher

- [Accès](Accès) : comment entrer, et où sont rangés les identifiants
- [Serveurs](Serveurs) : ce qui tourne, et où
- [Procédures](Procédures) : les tâches régulières, pas à pas
- [Contacts](Contacts) : fournisseurs et assistance
```

## Un serveur ou un service

Un fichier par élément, par exemple `serveurs/web1.md`. Toujours les mêmes noms à gauche : c'est ce qui permettra d'en faire une liste.

```markdown
# <web1>

- Type : <serveur web>
- Ce qui en dépend : <le site public, la boutique>
- Où : <fournisseur, ville ou centre de données>
- Responsable : <nom>
- Comment entrer : <SSH avec votre propre clé ; demander à NOM d'être ajouté>
- Où sont les identifiants : <coffre de l'équipe, dossier Production, élément web1>
- Sauvegardes : <chaque nuit, vers LIEU ; dernière restauration le DATE>
- À renouveler avant : <date du certificat, du domaine ou du contrat>
- Vérifié le : <date>, par <nom>
```

## Accès

```markdown
| Système | Comment entrer | Où sont les identifiants | Qui peut donner l'accès |
|---|---|---|---|
| <Noms de domaine> | <site du fournisseur> | <coffre de l'équipe, élément Domaines> | <nom> |
| <Messagerie> | <adresse du panneau> | <coffre de l'équipe, élément Messagerie> | <nom> |
```

## Une procédure

```markdown
# <Renouveler le certificat du site public>

- Quand : <chaque année, en mars>, ou quand <le navigateur affiche un avertissement>
- Durée : <15 minutes>. Peut-on casser quelque chose ? <Le site est absent une minute>
- Il faut : <l'accès à web1>

1. <Faire ceci.>
2. <Faire cela.>

**C'est réussi si** <le site s'ouvre et montre la nouvelle date>.
**Pour revenir en arrière :** <reprendre l'ancien fichier dans l'historique>.

Fait pour la dernière fois le <date>, par <nom>.
```

## Quelque chose est en panne

Un **ticket**, pour avoir une date, un état et une fin.

```markdown
Ce que l'on voit : <la boutique affiche une erreur>
Depuis : <heure>
Qui s'en occupe : <nom>

Ce qui a été essayé :
- <heure> : <quoi, et ce qui s'est passé>

Cause : <une fois connue>
Pour que cela ne se reproduise pas : <ce qu'il faut changer, et qui le fait>
```

## Un fournisseur ou un contrat

```markdown
# <Nom du fournisseur>

- Ce qu'il fait pour nous : <hébergement du site public>
- Numéro de client : <numéro>
- Assistance : <téléphone, horaires>
- Qui peut l'appeler : <noms>
- Où est rangé le compte : <coffre de l'équipe, élément FOURNISSEUR>
- Se termine ou se renouvelle le : <date> ; pour résilier : <comment, combien de temps avant>
```

## Une personne arrive

```markdown
- [ ] Ajoutée aux projets : <lesquels>
- [ ] A lu : la page d'accueil, Accès, Procédures
- [ ] Comptes personnels créés sur : <systèmes>
- [ ] A fait une procédure sous le regard de quelqu'un : <laquelle>
```

## Une personne part

```markdown
- [ ] Retirée des projets : <lesquels>
- [ ] Comptes personnels fermés sur : <systèmes>
- [ ] Mots de passe partagés qu'elle connaissait, changés : <lesquels ; voir Accès>
- [ ] Les pages où elle est « Responsable » nomment quelqu'un d'autre
- [ ] Ce qu'elle seule savait est écrit
```
