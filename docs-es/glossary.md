# Glosario

Las palabras de ConfigMagic para un proyecto.

| Término | También escrito | Qué es |
|---|---|---|
| **ID del proyecto** (Project ID) | `project-id` | El nombre corto que se lee y se escribe, de 3 a 32 caracteres (minúsculas, cifras, `-` `_` `.`). Forma parte de las direcciones del proyecto, como `/f/<project-id>`: se elige una vez. |
| **Hash del proyecto** (Project Hash) | el *project code* de Fossil | El identificador que Fossil-SCM da al repositorio. Dos copias con el mismo hash son el mismo proyecto. Técnico: rara vez o nunca se muestra. |
| **Nombre del proyecto** (Project Name) | `project-name` en Fossil | El título largo del proyecto, para las personas. Se guarda en Fossil y lo muestra el Hub. |
| **Descripción del proyecto** (Project Description) | `project-description` en Fossil | De qué trata. Se guarda en Fossil y la muestra el Hub. Obligatoria al pedir un proyecto. |
