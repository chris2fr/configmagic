# Explotación

## Copias de seguridad

Copie los archivos `.fossil`, la carpeta `emails`, `admins.txt` y el registro de auditoría. Un repositorio Fossil es un archivo SQLite: detenga las escrituras o use `fossil backup` (o `sqlite3 .backup`) para tener una copia coherente.

## Tareas habituales

| Tarea | Dónde |
|---|---|
| Dejar entrar a alguien nuevo | Añada el correo en el sitio de administración; cree la cuenta allí o deje que se cree al entrar por primera vez |
| Alguien se va | Quite el correo y luego elimine o rebaje la cuenta |
| Contraseña perdida | «Nueva contraseña»; désela a la persona por un canal distinto de la conversación en que la pidió |
| Entregar un proyecto a un equipo | Haga administrador `a` a una de esas personas y compruebe la regla del último administrador |
| Hacer un proyecto privado, protegido o público | El ajuste «Quién puede ver este proyecto» de la página de administración (vea [Privado, protegido o público](site.md#private-protected-or-public)) |

## Solución de problemas

| Síntoma | Causa probable |
|---|---|
| 401 en todas las páginas | El proxy no pone la cabecera de correo, `--user-header` nombra otra, o la dirección del proxy no está en `--trusted-proxy` (de forma predeterminada solo esta máquina) |
| 403 para un administrador de proyecto | Su nombre de usuario Fossil no es exactamente su correo en minúsculas, o le falta `a`/`s` |
| Falta un proyecto en la lista | No hay `<proyecto>.fossil` en `--repos` (las subcarpetas cuentan, hasta tres niveles), el nombre tiene caracteres raros, la carpeta es un enlace, o la persona no lo administra |
| Errores «fossil: ...» | No se encuentra Fossil, o el usuario del servicio no puede escribir el archivo o su carpeta |
| «could not set the rights» (o crear, contraseña, eliminar) | Lea el registro del servicio (`journalctl -u configmagic-admin`) para ver el mensaje real de Fossil. Casi siempre la **carpeta** de repositorios no admite escritura del servicio: SQLite debe crear un archivo de diario junto al `.fossil`, así que la carpeta necesita escritura de grupo (modo `2770`, grupo del usuario del servicio), no solo el archivo (`0660`) |
| No se puede rebajar a alguien | La regla del último administrador; nombre antes otro |
| Los cambios no se ven al momento | Las lecturas se guardan unos segundos |

## Reproducir un fallo como el servicio

Ejecute la misma orden de Fossil como el usuario del servicio, con su carpeta personal, para ver el error real:

```bash
sudo -u configmagic-admin env HOME=/var/lib/configmagic-admin \
    fossil user capabilities <login> <caps> -R /var/fossil/<project>.fossil
```

El registro del servicio anota cada acción fallida con el mensaje de Fossil, con las contraseñas tachadas.

## Límites conocidos

- Las contraseñas llegan a Fossil en su línea de órdenes, visible un instante para otros usuarios de la misma máquina. Dedique el servidor a una sola función.
- Las cuentas creadas aquí tienen una contraseña aleatoria que la persona nunca conoció: entran con el inicio de sesión único, o piden una contraseña nueva.
- No hay historial de estados anteriores aparte del registro de auditoría.
