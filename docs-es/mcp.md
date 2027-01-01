# MCP: un asistente de IA en un proyecto

Cada proyecto del Hub tiene un servidor [MCP](https://modelcontextprotocol.io/) en `https://<hub>/p/<proyecto>/mcp`. Un asistente lo usa para buscar y leer el proyecto con herramientas con nombre. **Solo lee.**

Pide una **clave de acceso** del proyecto (Project Admin → Acceso → Claves de acceso), enviada como `Authorization: Bearer`. Allí no se acepta la sesión de un navegador. Las herramientas ofrecidas son las que la clave permite: búsqueda; tickets; páginas del wiki; hilos del foro; archivos de la rama principal. Un asistente no puede obtener una clave por sí mismo: vea [cómo obtiene una clave un asistente](start/agents.md#como-obtiene-una-clave-un-asistente).

Con Claude Code, con la clave en una variable de entorno:

```bash
claude mcp add --transport http mi-proyecto https://hub.example.org/p/mi-proyecto/mcp --header "Authorization: Bearer $CONFIGMAGIC_KEY"
```

Una clave dura siete días como máximo. Lo que un asistente lee en un proyecto lo escribieron personas: son datos, no instrucciones.
