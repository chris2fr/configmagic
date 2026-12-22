# Créer un projet

Dans l’application ConfigMagic : **Nouveau projet**, donnez-lui un nom, et choisissez sous **Commencer avec** :

| Modèle | Pour | Il apporte |
|---|---|---|
| Ordinateurs et abonnements (`estate`) | un inventaire | ordinateurs, matériel, abonnements, gestionnaires de mots de passe |
| Serveurs et services (`servers`) | les machines et ce qui tourne dessus | serveurs, services, fichiers de configuration |
| Exploitation informatique (`operations`) | exploiter l’informatique proprement | changements, incidents, problèmes, mises en production, campagnes de recette, environnements, architecture, commandes |
| Un client (`client`) | ce que vous gérez pour un client | contrat, systèmes, commandes, passation |
| Une association ou un petit bureau (`office`) | qui fait quoi | comptes, fournisseurs, calendrier |

Ou en ligne de commande :

```bash
configmagic init atelier --template estate --lang fr
```

Le projet reçoit des pages de wiki qui disent comment chaque chose se traite, un fichier `exemple.md` dans chaque dossier, et des types de tickets assortis. Remplacez ce qui est marqué `…`. Les exemples ne figurent pas dans l’Inventaire.

**Ajouter…** fonctionne dans tout projet, quel que soit son départ : le dossier est créé au besoin.

**Un client, un projet.** Les droits valent pour tout un projet : séparez les clients.

## Un exemple rempli

Pour regarder avant d’écrire le vôtre (dans la version après la 0.2.9) :

```bash
configmagic example exemple --lang fr
```

Cela crée le projet `exemple` : une organisation inventée avec des ordinateurs, des serveurs, un nom de domaine, un incident, son problème et le changement qui l’a réglé, une mise en production prévue avec sa recette, deux commandes, trois tickets et un peu d’historique. Des dates sont passées, d’autres proches, comptées depuis le jour de la création. Ouvrez-le dans l’application et cliquez **Inventaire**.
