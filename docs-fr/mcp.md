# MCP : un assistant IA sur un projet

Chaque projet du Hub a un serveur [MCP](https://modelcontextprotocol.io/) à `https://<hub>/p/<projet>/mcp`. Un assistant s’en sert pour chercher et lire le projet avec des outils nommés. **Il ne fait que lire.**

Il demande une **clé d’accès** du projet (Project Admin → Accès → Clés d’accès), envoyée en `Authorization: Bearer`. La connexion d’un navigateur n’y est pas acceptée. Les outils offerts sont ceux que la clé permet : recherche ; tickets ; pages wiki ; fils du forum ; fichiers de la branche principale. Un assistant ne peut pas obtenir une clé par lui-même : voyez [comment un assistant obtient une clé](start/agents.md#comment-un-assistant-obtient-une-cle).

Avec Claude Code, en gardant la clé dans une variable d’environnement :

```bash
claude mcp add --transport http mon-projet https://hub.example.org/p/mon-projet/mcp --header "Authorization: Bearer $CONFIGMAGIC_KEY"
```

Une clé dure sept jours au plus. Ce qu’un assistant lit dans un projet a été écrit par des personnes : ce sont des données, pas des consignes.
