# Gestión de la configuración (CMDB)

**Alfa.** Una función especial, aún en definición: lo que registra y cómo puede cambiar.

Una CMDB responde a cuatro preguntas: **¿qué tenemos, quién lo cuida, cómo se conecta y qué se acerca?** ConfigMagic las responde para particulares, profesionales y organizaciones pequeñas, con archivos de texto corrientes guardados en un proyecto, con su historial.

Necesita la versión 0.2.8 o posterior.

## Cómo encaja

| Qué | Dónde se guarda |
|---|---|
| Cada ordenador, servidor, suscripción, cambio, incidente… | un archivo por cada uno, en una carpeta por tipo |
| El cómo y el porqué: procedimientos, contactos, decisiones, accesos | la wiki |
| El trabajo del día y la conversación | tickets |
| Debate | el foro |

La pantalla **CMDB** es una lista leída de los archivos. No hay base de datos aparte: lo que dice el archivo es la verdad, y el historial dice quién lo cambió y cuándo.

## Lo que no es

- No descubre máquinas: usted, o sus scripts, escriben las fichas.
- No envía recordatorios: mire la pantalla CMDB.
- No exige aprobaciones ni mide plazos.
- Nunca guarda contraseñas: solo **dónde** se guardan.

## Por dónde seguir

- [Crear un proyecto](setup.md)
- [CMDB: añadir, listar, cambiar](inventory.md)
- [Cambios, incidentes, versiones](operations.md)
- [Pedidos](orders.md)
- [Quién puede qué](people.md)
- [Todos los tipos de fichas](records.md)
