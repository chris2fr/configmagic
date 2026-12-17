# Je viens d'arriver

[English](../../start/joined.md) · **Français**

Il n'y a rien à installer pour lire et améliorer un projet. Il suffit d'un navigateur et de l'adresse du projet, que vous donne la personne qui le gère (par exemple `https://sviatlana.configmagic.com/`).

![Quatre étapes avec un navigateur : se connecter, lire, modifier le wiki, ouvrir un ticket](../../img/diagram-join.fr.svg)

## 1. Se connecter

Ouvrez l'adresse. Vous êtes envoyé vers la page de connexion de l'équipe (authentification unique). Connectez-vous avec votre compte habituel. La première fois, un compte est créé automatiquement pour vous sur le projet : il n'y a pas de mot de passe supplémentaire à choisir.

Si on vous dit que vous n'avez pas accès, demandez à la personne qui gère le serveur de vous ajouter aux personnes autorisées.

## 2. Lire

La page d'accueil du projet renvoie vers son **wiki** (notes, organisation des choses) et sa **chronologie** (ce qui a changé, et qui l'a changé).

## 3. Modifier le wiki

1. Ouvrez une page du wiki et choisissez **Edit** (modifier).
2. Changez le texte. Des phrases courtes et simples sont les meilleures.
3. Ajoutez un court *commentaire de modification* qui dit pourquoi, puis **Save** (enregistrer).

Chaque version est conservée : une erreur peut toujours être annulée par un administrateur ou en rétablissant la version précédente.

## 4. Ouvrir un ticket

Utilisez **Tickets → New ticket** pour quelque chose à corriger ou à décider (« renouveler le certificat de… », « qui est responsable de ce serveur ? »). Donnez un titre clair et dites ce que vous attendez.

## Ce qu'il faut écrire, et ce qu'il faut laisser de côté

- À écrire : ce qui existe, où ça tourne, à qui ça appartient, qui contacter, **où** est rangé un mot de passe (« dans le coffre de l'équipe, dossier *Production* »).
- Jamais : un mot de passe, une clé, un jeton, un code de récupération. Si vous en voyez un dans une page, prévenez un administrateur pour le retirer **et le changer**.

Voir [Quoi écrire](writing.md) pour une organisation conseillée.

## Si quelque chose ne marche pas

| Ce que vous voyez | Que faire |
|---|---|
| Pas d'accès, ou une boucle de connexion | Demandez à la personne qui gère le serveur. |
| Vous pouvez lire mais pas modifier | Votre compte n'a peut-être pas encore les droits de modification. Demandez au responsable du projet. |
| Vous voulez les vrais fichiers, pas seulement le wiki | Voir [Travailler avec les fichiers : l'application](app.md). |

## Scénarios

**« Où est rangé le mot de passe de ce serveur ? »** Ouvrez le wiki du projet et cherchez le nom du serveur. Une bonne page dit *où* se trouve le secret (« vault: kv/prod/db ») et *comment y accéder*, jamais le secret lui-même. Si la page ne le dit pas, c'est un trou à combler : modifiez-la quand vous savez, pour que la personne suivante n'ait pas à demander.

**« J'ai vu une erreur dans le wiki. »** Ouvrez la page, **Modifier**, corrigez, écrivez dans le commentaire *pourquoi* (« l'hôte a déménagé dans la nouvelle baie »), **Enregistrer**. Pas besoin de permission pour améliorer une page, et chaque version précédente est gardée.

**« J'ai fait une erreur. »** Ouvrez l'**Historique** de la page, trouvez la version d'avant votre changement, recopiez son texte dans l'éditeur et enregistrez avec le commentaire « annule mon dernier changement ». Rien n'est perdu. Si tout un ensemble de changements est faux, demandez à un administrateur.

**« Il y a quelque chose à décider ou à corriger, et ce n'est pas une retouche rapide. »** Ouvrez un ticket : un titre clair (« renouveler le certificat de l'intranet »), ce que vous attendez, qui est concerné. Les tickets gardent ensemble la conversation et le résultat, et la réponse reste retrouvable dans un an.

**« On m'a dit que je n'ai pas accès. »** Vous êtes connecté mais pas sur la liste autorisée du projet. Demandez à la personne qui gère le serveur ; un administrateur ajoute votre e-mail et vous pouvez réessayer aussitôt ([comment cela marche](../../admin/site.md#scenarios)).

**« Je n'ai que mon téléphone. »** Tout ce qui est sur cette page marche dans le navigateur d'un téléphone, et il existe une [appli pour téléphone](phone.md).

**La page « non autorisé » de Fossil.** Dans le navigateur, Fossil affiche sa propre page, qui ne montre que le nom sous lequel vous êtes connecté (dans l'en-tête de la page). Envoyez ce nom, avec l'adresse du projet, à la personne qui gère le serveur. L'application et la ligne de commande expliquent cela plus en détail au clonage et à la synchronisation.
