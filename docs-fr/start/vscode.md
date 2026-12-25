# Visual Studio Code

L'extension ConfigMagic montre un projet dans la vue **Contrôle de code source** de VS Code : ce qui a changé, les différences, valider et synchroniser. Elle est fournie avec ConfigMagic à partir de v0.2.6.

## Installer

1. Installez la [ligne de commande `configmagic`](../download.md). L'extension fait tout par elle.
2. Téléchargez [`ConfigMagic-vscode.vsix`](https://github.com/chris2fr/configmagic/releases/latest/download/ConfigMagic-vscode.vsix).
3. Dans VS Code : **Extensions**, **⋯**, **Installer à partir d'un VSIX…**, puis choisissez le fichier.

Si elle dit que le programme est introuvable, indiquez son emplacement dans le réglage **configmagic.path**.

## Tous les jours

Ouvrez le dossier d'un projet. Dans **Contrôle de code source** :

- Cliquez sur un fichier pour le comparer à la dernière version validée.
- Écrivez ce qui a changé et pourquoi, puis **Ctrl+Entrée**. Cela valide **tout** ce qui est listé, fichiers nouveaux et supprimés compris. Un fichier qui semble contenir un mot de passe ou une clé est refusé : écrivez plutôt où le secret est rangé.
- **Synchroniser** échange les validations avec le serveur. S'il faut se connecter, utilisez l'application ou lancez une fois `configmagic login`. À partir de la v0.4.4 il propose ensuite de modifier la synchronisation automatique : un avis si elle est active, une question si elle est désactivée.
- À partir de v0.3.1, le menu **⋯** a aussi **Envoyer** (seulement envoyer), **Recevoir** (seulement recevoir) et **Synchronisation automatique…** : à chaque validation, désactivée, ou vérifier qu’elle peut fonctionner. Il faut le programme `configmagic` de la même version ou d’une plus récente.
- À partir de v0.3.1, **Ouvrir l’interface ConfigMagic** (l’icône de fenêtre dans le titre du Contrôle de code source, ou **⋯**) montre toute l’interface dans un onglet de VS Code. Les liens s’ouvrent dans votre navigateur.
- Le menu **⋯** contient les branches, la mise à jour, l'adresse du serveur, un nouveau projet et le clonage.

L'extension est récente : comparer, valider, la vérification des mots de passe et l'abandon ont été essayés dans une version navigateur de VS Code, pas encore sous Windows ni macOS.
