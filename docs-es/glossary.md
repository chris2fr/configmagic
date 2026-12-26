# Glosario

Las palabras de ConfigMagic para un proyecto.

| Término | También escrito | Qué es |
|---|---|---|
| **ID del proyecto** (Project ID) | `project-id` | El nombre corto que se lee y se escribe, de 3 a 32 caracteres (minúsculas, cifras, `-` `_` `.`). Forma parte de las direcciones del proyecto, como `/f/<project-id>`: se elige una vez. |
| **Hash del proyecto** (Project Hash) | el *project code* de Fossil | El identificador que Fossil-SCM da al repositorio. Dos copias con el mismo hash son el mismo proyecto. Técnico: rara vez o nunca se muestra. |
| **Nombre del proyecto** (Project Name) | `project-name` en Fossil | El título largo del proyecto, para las personas. Se guarda en Fossil y lo muestra el Hub. |
| **Descripción del proyecto** (Project Description) | `project-description` en Fossil | De qué trata. Se guarda en Fossil y la muestra el Hub. Obligatoria al pedir un proyecto. |

## Quién administra qué

| Nombre | Qué abarca | Dónde |
|---|---|---|
| **Fossil Setup** | Los usuarios, permisos y ajustes del propio repositorio | Las páginas de Fossil en `/f/<project-id>/setup/` |
| **Project Admin** | Las cuentas, listas de acceso y visibilidad de un proyecto | `/app/<project-id>/admin/` |
| **Hub Admin** | ConfigMagic en su conjunto: quién administra, los proyectos nuevos | `/hub-admin/` |

Hoy una persona es Project Admin de un proyecto cuando tiene en él el permiso Admin o Setup de Fossil, o cuando es Hub Admin. La máquina donde corre el Hub y las cuentas del inicio de sesión único se gestionan fuera de ConfigMagic.

Project Admin tiene una vista por parte, `users/`, `access/`, `downloads/` y `general/` tras su dirección; Hub Admin tiene `requests/`, `access/` y `settings/`.
