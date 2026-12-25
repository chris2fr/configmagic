# Usar Fossil sin ConfigMagic

ConfigMagic es una capa de comodidad. Todo lo que guarda es Fossil corriente, un formato abierto y documentado, así que nunca queda atrapado. Si ConfigMagic desapareciera mañana, su historial, su wiki y sus tickets seguirían siendo suyos, legibles con herramientas libres.

## Lo que ConfigMagic guarda en realidad

| Qué | Dónde | Formato |
|---|---|---|
| El repositorio de un proyecto: historial, ramas, wiki, tickets, usuarios | `~/.configmagic/repos/<proyecto>.fossil` | Un archivo [SQLite](https://www.sqlite.org/fileformat2.html) con la [estructura documentada](https://fossil-scm.org/home/doc/trunk/www/fileformat.wiki) de Fossil |
| Su carpeta de trabajo | `~/ConfigMagic/<proyecto>/` (o donde eligiera) | Una extracción Fossil corriente, marcada por un archivo `.fslckout` |
| Preferencias, la lista de proyectos | `~/.configmagic/` | Pequeños archivos de texto |

ConfigMagic no añade nada propietario al repositorio. Fija ajustes corrientes de Fossil (por ejemplo `autosync`, el nombre y la descripción del proyecto), y su comprobación de secretos se ejecuta antes de pedir a Fossil que confirme, así que no se escribe nada especial en su historial.

## Usar el mismo proyecto con Fossil a secas

Instale Fossil (un solo programa, [descarga](https://fossil-scm.org/home/uv/download.html)) y después:

```bash
cd ~/ConfigMagic/<project>        # su carpeta de trabajo
fossil status                     # qué cambió
fossil diff                       # ver los cambios
fossil commit -m "por qué"        # guardar una versión (aquí no hay comprobación de secretos)
fossil sync                       # intercambiar cambios con el servidor
fossil timeline                   # historial
fossil ui                         # la interfaz web completa: cronología, wiki, tickets, archivos
```

ConfigMagic y Fossil pueden usarse a la vez sobre el mismo proyecto; ven los mismos archivos e historial.

Si solo tiene el archivo `.fossil` (una copia de seguridad, una copia de un servidor):

```bash
mkdir work && cd work
fossil open /path/to/project.fossil     # crea una carpeta de trabajo
fossil ui /path/to/project.fossil       # o simplemente navéguelo
```

O desde un proyecto alojado: `fossil clone https://servidor/ project.fossil` y luego `fossil open project.fossil`.

## Llevarse sus datos

Nada de esto necesita ConfigMagic, y nada necesita permiso del servidor más allá del acceso que ya tiene.

```bash
cp project.fossil backup.fossil                         # una copia completa: un archivo
fossil tarball trunk project.tar.gz -R project.fossil   # los últimos archivos en un archivo comprimido
fossil zip trunk project.zip -R project.fossil          # lo mismo, en zip
fossil sql -R project.fossil "SELECT name FROM config"  # es una base de datos SQLite
```

Para pasar a Git, Fossil puede exportar todo el historial (necesita `git` instalado):

```bash
fossil git export /path/to/new-git-repo -R project.fossil
```

Las páginas wiki y los tickets también se pueden exportar: `fossil wiki export PÁGINA archivo.md` para una página wiki, y los tickets están en la base de datos para cualquier herramienta SQLite. El manual de Fossil detalla cada orden.

## A lo que renuncia sin ConfigMagic

- **La comprobación de secretos.** `configmagic commit` rechaza un texto que parece una contraseña o una clave (para un falso positivo, escriba `configmagic:allow` en esa línea); `fossil commit` a secas no. Mantenga la costumbre de escribir dónde se guarda un secreto, nunca el secreto.
- **El inicio de sesión único.** Los servidores detrás de un proxy de sesión (Keycloak y otros) no se alcanzan con `fossil sync` a secas por HTTPS; ConfigMagic se encarga de la sesión. Sin él, pida al administrador del servidor otra vía, como una copia del archivo `.fossil` o una cuenta SSH.
- **La interfaz amable**, las pantallas en francés e inglés y la lista de proyectos. La interfaz web propia de Fossil (`fossil ui`) sigue plenamente utilizable.

## Por qué importa

La configuración dura más que las herramientas. Guardarla en un formato abierto (un solo archivo SQLite, elementos en texto plano identificados por hash) permite a un equipo dejar ConfigMagic, o adoptar otra herramienta, sin perder una sola versión. Vea también [Por qué Fossil](fossil.md).
