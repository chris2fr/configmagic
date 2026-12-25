# Administración técnica

Para quienes administran servidores de ConfigMagic. Nada de esto hace falta para *usar* un proyecto; para eso vea [Empiece aquí](../start/index.md).

## Las piezas

| Pieza | Qué es | Página |
|---|---|---|
| Repositorio Fossil | Un archivo `<proyecto>.fossil` por proyecto. Los usuarios y permisos están dentro. | [Alojar un proyecto](../start/hosting.md) |
| Inicio de sesión único | Keycloak y oauth2-proxy delante de Fossil. | [Inicio de sesión único](../sso.md) |
| Sitio de administración | `configmagic serve-admin`: una página web para todos los proyectos de un servidor. | [Sitio de administración](site.md) |
| Programa servidor | `configmagic-server`: el sitio de administración más las cuentas de las listas, la página de solicitudes, la lista de servidores y el inicio de sesión (`header`, `bearer`, `oidc`) en un solo programa con un archivo de configuración. | [configmagic-server](server.md) |
| Temas | El aspecto de las páginas de los proyectos alojados, en tres idiomas. | [Temas](skins.md) |
| Despliegue | Ejecutarlo tras el proxy, con un gestor de servicios. | [Desplegar](deploy.md) |
| Explotación | Copias de seguridad, registro de auditoría, solución de problemas. | [Explotación](operations.md) |

## Quién puede administrar qué

| Función | Definida por | Puede |
|---|---|---|
| **Administrador global** | Un correo en el archivo `--admins` | Ver y editar todos los proyectos; conceder el permiso de configuración (`s`) |
| **Administrador de proyecto** | Un usuario Fossil de ese proyecto, con su correo como nombre, y el permiso `a` o `s` | Ver y editar solo ese proyecto |
| **Los demás** | | Nada en este sitio (403) |

Un sitio sirve todos los proyectos de un servidor. Cada proyecto conserva sus administradores, así que se puede entregar un proyecto a su equipo sin dar acceso a los demás.

## Principios

- **Referencias, nunca secretos.** Ni contraseñas, ni tokens, ni claves en la documentación, las listas de admitidos o el registro de auditoría. Una contraseña generada se muestra una vez, al administrador que la pidió, y en ningún otro sitio.
- **La lista de admitidos es la lista de acceso.** Cuando las cuentas se crean al entrar por primera vez, la lista de correos decide quién entra. Manténgala corta y revísela.
- **El proxy es la frontera de confianza.** Con el inicio de sesión `header`, el sitio de administración cree la cabecera de correo que recibe, pero solo de los proxies que usted nombre (de forma predeterminada, esta máquina), así que solo debe alcanzarse a través del proxy. `bearer` y `oidc` no necesitan proxy; vea [configmagic-server](server.md).
