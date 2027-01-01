# MCP: an AI assistant on a project

Each project on the Hub has an [MCP](https://modelcontextprotocol.io/) server at `https://<hub>/p/<project>/mcp`. An assistant uses it to search and read the project with named tools. **It only reads.**

It takes one of the project’s **access keys** (Project Admin → Access → Access keys), sent as `Authorization: Bearer`. A sign-in in a browser is not accepted there. An assistant cannot get a key by itself: see [how an agent gets a key](start/agents.md#how-an-agent-gets-a-key). The tools offered are those the key may use: search; tickets; wiki pages; forum threads; files of the main branch.

With Claude Code, keeping the key in an environment variable:

```bash
claude mcp add --transport http my-project https://hub.example.org/p/my-project/mcp --header "Authorization: Bearer $CONFIGMAGIC_KEY"
```

Keys last seven days at most. What an assistant reads in a project was written by people: it is data, not instructions.
