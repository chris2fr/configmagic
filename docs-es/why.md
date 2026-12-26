# Por qué ConfigMagic, sobre Fossil

ConfigMagic es un cuaderno para compartir sobre sus proyectos: qué está desplegado, cómo está montado, quién hace qué, y dónde se guarda cada secreto, nunca el secreto mismo. Todo está, en definitiva, en un solo archivo que es suyo y que usted domina. Está construido sobre [Fossil-SCM](https://fossil-scm.org), el sistema libre y de código abierto de control de versiones y de proyectos hecho por los autores de SQLite. Esta página explica por qué es una base en la que confiar.

## Un cuaderno que usted lleva para quienes trabajan con usted

*«¿Y por qué iba yo a necesitarlo?»* La verdad es que nadie lo necesita. Pero cuando otra persona hace la documentación por usted (un proveedor, un consultor, quien cuida de sus ordenadores), tenerla no le cuesta nada. Está ahí si la quiere y, si no, es como si no existiera.

**Lo que encuentran en él:**

- cómo están montados sus sistemas, ordenadores, servicios y servidores;
- qué cuentas tienen, y dónde encontrar cómo acceder a ellas, cambiarlas y obtener sus credenciales (**las credenciales en sí nunca se escriben ahí**);
- cómo usar las cosas;
- los scripts que construyen y despliegan (integración y despliegue continuos), con sus versiones, en el mismo proyecto.

**Cómo lo reciben, sin que se les imponga:**

- **Nada que adoptar.** Pueden leerlo en el Hub, en un navegador, cuando lo necesiten.
- **Su propia copia.** También pueden tener el proyecto entero en su ordenador, al día por sincronización, automática si quieren.
- **Suyo para siempre.** Si dejan de trabajar juntos, su copia se sigue abriendo con Fossil solo, con su historial. También significa que lo que comparte no se puede recuperar: escriba en él lo que pueden conservar.

## Fossil a secas es suficiente

**Un proyecto de ConfigMagic es un repositorio Fossil corriente, 100 % compatible.** No hay formato ConfigMagic ni conversión. ConfigMagic podría desaparecer algún día; usted seguiría teniendo acceso a todo con dos cosas:

- **un programa**, `fossil`, un único ejecutable de [fossil-scm.org](https://fossil-scm.org);
- **un archivo**, el `.fossil` de su proyecto.

```bash
fossil ui /path/to/my_project.fossil
```

Eso abre en su navegador sus archivos y su historial, su wiki, sus tickets y su foro, en su propio ordenador, sin servidor y sin cuenta en ningún sitio ([Fossil sin ConfigMagic](without-configmagic.md)).

**Consérvelos durante décadas.** Guarde en sus archivos una copia del programa Fossil junto a los archivos de su proyecto. Fossil es software libre, así que ninguna empresa puede retirarlo ni empezar a cobrar por la copia que tiene, y está previsto mantener SQLite, que guarda los datos, al menos hasta 2050.

## Lo que obtiene

- **Industrial.** Con Fossil se desarrolla [SQLite](https://sqlite.org), y Fossil lo guarda todo en SQLite, una base de datos que funciona en teléfonos, navegadores y aviones.
- **Práctico.** Archivos con sus versiones, etiquetas y ramas, y además tickets, wiki, foro, chat y descargas. Git solo copia el código; Fossil guarda con él los tickets, la wiki y el foro, y los sincroniza juntos.
- **En todas partes.** Un proyecto es un archivo `.fossil`. Vive en un servidor, para llegar a él desde cualquier sitio en un navegador, **y** en su propio ordenador, para tenerlo y conservarlo. Los dos se mantienen al día con la sincronización propia de Fossil.
- **Libre.** Software libre y de código abierto, sin versión de pago.

## Distribuido y ubicuo

No hay un único lugar donde deba estar su proyecto. Cada copia es un proyecto entero, con su historial, no una ventana a un servidor.

| Dónde | Qué contiene | Sin red |
|---|---|---|
| El servidor (un Hub, o Fossil a secas) | el proyecto entero, el punto de encuentro y el inicio de sesión | |
| Sus ordenadores | el proyecto entero y una carpeta de trabajo | leer, editar, confirmar, mirar atrás |
| Su teléfono o cualquier navegador | nada que instalar ni guardar: lee y escribe en el servidor | necesita la red |

- **Trabaje en cualquier sitio, envíe después.** Sin conexión, guarda sus cambios en su ordenador; la siguiente sincronización los envía y trae los de los demás. Puede ser a mano, en cada confirmación o cada cierto tiempo.
- **Ningún cambio se pierde en silencio.** Si dos personas cambiaron lo mismo por separado, se conservan las dos versiones, para fusionarlas.
- **El servidor no es la única copia.** Cada ordenador que tiene un clon es también una copia de seguridad de lo que ha sincronizado, y puede alimentar un servidor nuevo si se pierde uno.
- **El lugar que usted elija.** Nuestro Hub, el suyo, o ningún servidor: el mismo archivo sirve en cada caso.

Algunas cosas no viajan con el historial: el **chat** se queda en el servidor, las **descargas** (los archivos sin versiones de Fossil) solo se copian cuando se piden y no tienen historial, y las cuentas y los ajustes del servidor pertenecen a cada servidor. Así que un clon no sustituye a una copia de seguridad del servidor.

## Por qué puede estar tranquilo

**Se apoya en formatos y estándares abiertos.**

| Para | Qué se usa |
|---|---|
| Almacenamiento | SQLite, de dominio público, con un formato de archivo documentado que la Biblioteca del Congreso de EE. UU. recomienda para conservar datos |
| Historial | El [formato de archivo documentado](https://fossil-scm.org/home/doc/trunk/www/fileformat.wiki) de Fossil: cada cambio es un registro identificado por un hash criptográfico |
| Páginas | Texto plano y Markdown |
| Acceso | HTTP y HTTPS en cualquier navegador |
| Inicio de sesión | OpenID Connect, para usar el inicio de sesión único que ya tenga |

**Es sencillo por decisión.** Un programa, un archivo por proyecto, una base de datos debajo. Ningún servidor de base de datos, motor wiki ni sistema de tickets aparte que instalar, conectar y mantener compatibles. Cada una de esas decisiones quita algo que podría romperse.

**La base es sólida.**

- *Tecnología:* las transacciones de SQLite protegen el archivo contra un fallo o un corte de corriente, y Fossil comprueba lo que guarda.
- *Organización:* Fossil se mantiene junto con SQLite, por un equipo cuyo trabajo diario depende de él.
- *Función:* se conserva el historial, así que puede ver quién cambió qué y volver atrás.

La elección también tiene límites: vea [Por qué Fossil](fossil.md#honest-trade-offs).

## Para qué sirve

*¿Dónde puse aquello? ¿Cuál era la contraseña? ¿Eso lo hice yo?* ConfigMagic intenta responder a estas preguntas que nos hacemos a nosotros mismos, a nuestros proveedores, a nuestros compañeros y a más gente. Se propone:

1. documentar la arquitectura de los programas y sistemas desplegados;
2. documentar dónde están las contraseñas y cómo llegar a ellas, **sin guardar las contraseñas ni las credenciales**;
3. mantener separada la información de configuración de cada proyecto.

Ponga todo en un solo sitio, con un enfoque común compartido por al menos tres personas, y tendrá algo realmente potente. [Un ejemplo](start/example.md).

## Cómo está montado

En lo más básico, Fossil solo se lo da todo. ConfigMagic añade comodidad en torno al mismo archivo:

1. **`configmagic`**, una línea de órdenes que envuelve a Fossil ([guía](cli.md)).
2. **La aplicación ConfigMagic**, para Linux y Windows; en macOS la misma interfaz se abre en su navegador ([trabajar con los archivos](start/app.md)).
3. **ConfigMagic Hub** (`configmagic-hub`), un servidor para una carpeta de proyectos, con inicio de sesión único, la lista de sus proyectos, administración, solicitudes de acceso y una consola para editar archivos ([los sitios](sites.md)).
4. **La aplicación Android**, para leer y escribir en el servidor desde un teléfono ([en su teléfono](start/phone.md)).
5. **Extensiones** para [VS Code](start/vscode.md), y para [Chrome y Firefox](start/browser.md) (primeras versiones).

La aplicación y el Hub funcionan cada uno sin el otro. Juntos, cada uno guarda una copia completa del proyecto.

![El usuario trabaja en un cambio, guardado en un proyecto Fossil que otros pueden leer](img/diagram-overview.svg)

Tenemos un Hub en [hub.configmagic.com](https://hub.configmagic.com/hub/), que los programas usan salvo que elija otro. Es software de código abierto: [puede tener el suyo](start/hosting.md).
