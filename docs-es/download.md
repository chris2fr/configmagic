# Descarga e instalación

<p class="cm-get-note">Linux, en una línea: <code>wget -qO- https://www.configmagic.com/install.sh | sh</code> <button type="button" class="cm-copy"></button> (<a href="#linux">detalles</a>).</p>

<div class="cm-get" markdown="0">
<a class="cm-dl" href="https://github.com/chris2fr/configmagic/releases/latest/download/ConfigMagic-windows-amd64-setup.exe"><strong>⬇ Instalador de Windows</strong><span>ConfigMagic-windows-amd64-setup.exe (desde la v0.2.0)</span></a>
<a class="cm-dl" href="https://github.com/chris2fr/configmagic/releases/latest/download/ConfigMagic-linux-amd64.tar.gz"><strong>⬇ Instalador de Linux</strong><span>ConfigMagic-linux-amd64.tar.gz: descomprima y ejecute ./install.sh</span></a>
<a class="cm-dl" href="https://github.com/chris2fr/configmagic/releases/latest/download/ConfigMagic-android.apk"><strong>⬇ Aplicación Android</strong><span>ConfigMagic-android.apk: wiki, tickets, foro, chat, archivos para leer y administración; se actualiza sola</span></a>
<a class="cm-dl" href="https://github.com/chris2fr/configmagic/releases/latest/download/ConfigMagic-vscode.vsix"><strong>⬇ Extensión de VS Code</strong><span>ConfigMagic-vscode.vsix: los cambios de su proyecto, confirmar y sincronizar dentro de VS Code</span></a>
<a class="cm-dl" href="https://github.com/chris2fr/configmagic/releases/latest/download/ConfigMagic-chrome.zip"><strong>⬇ Extensión de Chrome</strong><span>ConfigMagic-chrome.zip (desde la v0.3.3): de la página de un proyecto a sus tickets, wiki, archivos, o a la aplicación</span></a>
<a class="cm-dl" href="https://github.com/chris2fr/configmagic/releases/latest/download/ConfigMagic-firefox.zip"><strong>⬇ Extensión de Firefox</strong><span>ConfigMagic-firefox.zip (desde la v0.3.3): lo mismo, para Firefox</span></a>
</div>

**¿En Android?** Siga las [instrucciones paso a paso](#android): su teléfono le avisará.

Las descargas **aún no están firmadas**: vea [cómo instalarlas](#signatures). Incluyen [Fossil](https://fossil-scm.org), así que no hay que instalar nada más. La línea de órdenes, el servidor y las sumas de comprobación están en la [página de versiones](https://github.com/chris2fr/configmagic/releases). Extensiones: [navegador](start/browser.md), [VS Code](start/vscode.md); [teléfono](start/phone.md). ¿Ya lo tiene instalado? [Conecte la aplicación con configmagic.com](configmagic://configmagic.com).

## Instalar las aplicaciones sin firmar { #signatures }

Una firma digital indica a su ordenador quién hizo un programa. No todas las descargas de ConfigMagic están firmadas todavía, así que su sistema avisa o se niega. **Descargue solo desde la [página de versiones](https://github.com/chris2fr/configmagic/releases)**, [compruebe el archivo](#check-your-download) y después:

### Instalador o zip de Windows

1. Si el navegador retiene la descarga, abra su lista de descargas, luego **…** → **Conservar** (en Edge, después **Mostrar más** → **Conservar de todos modos**).
2. Ejecute `ConfigMagic-windows-amd64-setup.exe`.
3. En **Windows protegió su PC**, elija **Más información** y luego **Ejecutar de todas formas**.
4. Para el zip: antes de descomprimirlo, clic derecho → **Propiedades** → marque **Desbloquear** → **Aceptar**.

Si no hay botón **Ejecutar de todas formas**, está activado el [Control inteligente de aplicaciones](#smart-app-control).

### macOS

1. Abra el programa una vez; macOS se niega.
2. Abra **Ajustes del Sistema → Privacidad y seguridad**, baje y elija **Abrir igualmente** (macOS 14 y anteriores: clic derecho en el programa → **Abrir**).

Para la línea de órdenes, esto hace lo mismo: `xattr -d com.apple.quarantine ~/.local/bin/configmagic`.

### Android { #android }

ConfigMagic aún no está en una tienda de aplicaciones: instala usted el archivo y el teléfono le avisa dos veces. **Use solo el archivo de la [página de versiones](https://github.com/chris2fr/configmagic/releases/latest)** (o el botón de arriba).

1. En el navegador del teléfono, toque el botón de la **aplicación Android** de arriba. Cuando termine la descarga, toque **Abrir** (o busque `ConfigMagic-android.apk` en **Descargas**).
2. Si Android dice que su navegador no puede instalar aplicaciones, toque **Ajustes**, active **Permitir desde esta fuente** y vuelva atrás.
3. Toque **Instalar**.
4. **Google Play Protect** puede bloquearla como **aplicación dañina**. **No** pulse **Aceptar**, que cancela: toque **Más detalles** y luego **Instalar de todos modos**.
5. Algunos teléfonos añaden su propio control. En Xiaomi (**Mi Protect**, aplicación de riesgo), toque **Analizar**; cuando no encuentre riesgos, toque **Abrir**.
6. En ConfigMagic, toque el botón para conectarse al Hub, o abra simplemente un proyecto público.

**¿Por qué los avisos?** El teléfono no conoce al desarrollador, porque la aplicación no viene de Play Store. Está firmada con la clave propia de ConfigMagic.

**Actualizaciones:** la propia aplicación ofrece las versiones nuevas; Android le pide confirmar y puede avisar otra vez. Si dice que no puede instalarse sobre la que tiene, desinstale ConfigMagic, instálela de nuevo y vuelva a conectarse.

### Linux

No hay nada que permitir: use la línea del principio de esta página, que comprueba la descarga por usted.

### Extensiones de navegador y de VS Code

- **Chrome, Edge, Chromium:** descomprima y después `chrome://extensions` → **Modo de desarrollador** → **Cargar descomprimida**.
- **Firefox:** `about:debugging#/runtime/this-firefox` → **Cargar complemento temporal…**; se quita al cerrar Firefox, salvo que la versión tenga un `.xpi` firmado por Mozilla.
- **VS Code:** Extensiones → **⋯** → **Instalar desde VSIX…**.

Detalles: [En su navegador](start/browser.md), [VS Code](start/vscode.md).

`SHA256SUMS.txt` demuestra que un archivo llegó tal como se publicó. No dice quién lo hizo, que es lo que añade una firma.

## Linux { #linux }

**En una línea.** Con `wget` (presente en Ubuntu y Debian) o con `curl`:

```bash
wget -qO- https://www.configmagic.com/install.sh | sh
```

```bash
curl -fsSL https://www.configmagic.com/install.sh | sh
```

Descarga la última versión, la comprueba con `SHA256SUMS.txt` y luego pregunta si instalarla **solo para usted** (en `~/.local`, sin contraseña) o **para todos los usuarios** del ordenador (en `/usr/local`, con su contraseña de administrador). En arm64 instala solo el programa de línea de órdenes. Para responder de antemano, termine la línea con `| sh -s -- --me` o `| sh -s -- --all-users` en lugar de `| sh`. Para leerlo antes de ejecutarlo:

```bash
wget https://www.configmagic.com/install.sh
less install.sh
sh install.sh
```

**La aplicación de escritorio, con entrada de menú e icono.** El script es `install.sh` y está dentro del archivo `ConfigMagic-linux-amd64.tar.gz` de la [versión](https://github.com/chris2fr/configmagic/releases), no es una descarga aparte:

```bash
mkdir -p ~/ConfigMagic-install && tar -xzf ConfigMagic-linux-amd64.tar.gz -C ~/ConfigMagic-install
cd ~/ConfigMagic-install && ./install.sh
```

Coloca el programa (`~/.local/bin/ConfigMagic`, con mayúsculas, que es el nombre por el que Wayland reconoce la ventana), la orden `configmagic` (`~/.local/bin/configmagic`, en minúsculas), el icono del gato (SVG y PNG) y la entrada de menú en `~/.local`, refresca la caché de iconos y abre en la aplicación los enlaces `configmagic://`. El script pregunta si instalar solo para usted o para todos los usuarios (`./install.sh --me` o `./install.sh --all-users` para decirlo de antemano; para todos los usuarios los archivos van a `/usr/local`). Busque ConfigMagic en el menú de aplicaciones; si tras una actualización aún se ve un icono antiguo, cierre la sesión y vuelva a entrar. En Manjaro/Arch instale antes `webkit2gtk-4.1` (`sudo pacman -S webkit2gtk-4.1`). **¿KDE Plasma o GNOME en Wayland muestran un icono genérico?** El icono de la ventana viene de la entrada de menú que coincide con el identificador de aplicación que anuncia el programa. El script instala la entrada como `ConfigMagic.desktop`, con el nombre de ese identificador, quita la antigua en minúsculas y reconstruye la caché de menús de KDE. Si sigue mostrando un icono genérico, ejecute de nuevo el instalador, inicie ConfigMagic y abra la *consola de depuración de KWin* de KDE (`qdbus6 org.kde.KWin /KWin org.kde.KWin.showDebugConsole`): en *Windows*, pulse la ventana de ConfigMagic e indíquenos el `Desktop file name` que muestra. Para quitarlo, ejecute la orden `rm` que el script imprime al final.

**Solo la línea de órdenes.** Descargue `configmagic-linux-amd64` (o `-arm64`) y póngalo en su `PATH` con el nombre `configmagic`:

```bash
install -Dm755 configmagic-linux-amd64 ~/.local/bin/configmagic
configmagic version
```

Si `configmagic version` dice que la orden no se encuentra, compruebe que `~/.local/bin` está en su `PATH` y que el nombre del archivo es exactamente `configmagic`. El programa servidor, `configmagic-server-linux-amd64`, es para servidores, no para su ordenador (vea [configmagic-server](admin/server.md)).

La aplicación de Linux necesita WebKitGTK 4.1 (Ubuntu 24.04 o posterior, Fedora, Arch). Para compilarla usted, vea [Compilar y publicar](build.md).

## Windows

**Instalador** (desde la v0.2.0): ejecute `ConfigMagic-windows-amd64-setup.exe`. Instala solo para su cuenta (sin permisos de administrador), añade ConfigMagic al menú Inicio (y al escritorio si deja marcada la casilla), abre en la aplicación los enlaces `configmagic://` y se puede quitar desde *Configuración → Aplicaciones*; sus proyectos y ajustes se conservan. También instala el programa de línea de órdenes y, si deja marcada la casilla, lo añade a su `PATH`: abra un terminal nuevo y escriba `configmagic`.

**Sin instalar:** descomprima `ConfigMagic-windows-amd64.zip` y ejecute `ConfigMagic.exe`.

### Control inteligente de aplicaciones { #smart-app-control }

Si Windows 11 dice que el **Control inteligente de aplicaciones bloqueó una aplicación que puede no ser segura**, no hay *Ejecutar de todas formas*: rechaza todo programa sin firmar. La firma se está preparando. Mientras tanto, el zip, `winget` (ConfigMagic no está publicado allí) y compilar desde el código **no** ayudan, porque el programa sigue sin firmar. Lo que puede hacer:

- **Usar ConfigMagic en Linux en el mismo ordenador** ([WSL](https://learn.microsoft.com/windows/wsl/install)): en el terminal de Linux, instale con la línea de [Linux](#linux), luego ejecute `configmagic gui` y abra en su navegador de Windows la dirección que muestra. No lo hemos probado en un ordenador con el Control inteligente de aplicaciones activado.
- **Usar su teléfono** ([aplicación Android](start/phone.md)) o las páginas del proyecto en el servidor, en cualquier navegador.
- **Desactivar el Control inteligente de aplicaciones** (*Seguridad de Windows → Control de aplicaciones y navegador → Control inteligente de aplicaciones*). Esto reduce la protección del ordenador para todos los programas y, en algunas versiones de Windows, no se puede volver a activar sin reinstalar: no lo recomendamos.

Para la línea de órdenes sola, descargue `configmagic-windows-amd64.exe`, cámbiele el nombre a `configmagic.exe` y póngalo en una carpeta de su `PATH`.

## macOS

Descargue `configmagic-darwin-arm64` (Apple silicon) o `configmagic-darwin-amd64` (Intel) y después:

```bash
chmod +x configmagic-darwin-arm64
mkdir -p ~/.local/bin && mv configmagic-darwin-arm64 ~/.local/bin/configmagic
configmagic gui
```

La primera vez, macOS puede rechazar un programa sin firmar: permítalo como se describe [arriba](#signatures), o ejecute `xattr -d com.apple.quarantine ~/.local/bin/configmagic`.

## Nix { #nix }

Con los flakes activados, esto ejecuta la línea de órdenes, que abre su ventana, con Fossil incluido:

```bash
nix run github:chris2fr/configmagic
```

Para probar un Hub en su máquina:

```bash
nix run github:chris2fr/configmagic#configmagic-hub -- --localhost
```

La aplicación de escritorio no está empaquetada para Nix. Módulos de NixOS: [administración](admin/server.md).

## Comprobar su descarga { #check-your-download }

Descargue `SHA256SUMS.txt` junto al archivo y ejecute, en la misma carpeta:

```bash
sha256sum -c --ignore-missing SHA256SUMS.txt
```

(en macOS: `shasum -a 256 -c SHA256SUMS.txt`, sin hacer caso de las líneas de archivos que no descargó).

## Actualizar

Desde la v0.4.7, la aplicación de escritorio lo hace sola: pulse el aviso de versión nueva, o **Ajustes → Buscar actualizaciones ahora**. `configmagic gui` hace lo mismo.

Descargue la versión más reciente e instálela de la misma manera; sus proyectos se quedan donde están (vea [Dónde se guardan las cosas](cli.md#where-things-are-stored)). `configmagic version` le dice cuál ejecuta.

**Que le avisen.** La aplicación indica cuándo ha salido una versión más reciente (pregunta a GitHub como máximo una vez al día y no envía nada sobre usted; desactívelo en *Ajustes*).

## Y ahora

[Empiece aquí](start/index.md) tiene una guía corta para cada tipo de usuario, y la [guía de la línea de órdenes](cli.md) enumera todas las órdenes.
