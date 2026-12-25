# Compilar y publicar

## Compilar desde el código

Necesita Go (la versión de `go.mod`). `just` lista las tareas; el `Makefile` hace lo mismo para las que usa la integración continua.

```bash
just build         # el programa configmagic
just test          # necesita fossil instalado
just dist          # línea de órdenes y servidor para Linux, macOS y Windows, amd64 y arm64, en dist/
just desktop       # aplicación de escritorio para esta máquina (instala la versión fijada de Wails)
just mkdocs        # construye este sitio en site/ (en/, fr/, es/, una portada) y lo copia a la raíz web
just site          # la misma construcción solo en site/
just docs-serve fr # previsualiza un idioma mientras edita (en o fr)
just check         # formato, vet y pruebas: ejecútelo antes de enviar
just check-all     # lo mismo más el módulo de escritorio y una construcción estricta del sitio
just fmt           # gofmt en los dos módulos de Go
just tidy          # go mod tidy en los dos módulos
just version       # la versión que llevaría una compilación
just clean         # borra programas compilados, dist/, site/, desktop/build/bin y cachés de Python
just clean-all     # clean, más .venv y los programas Fossil descargados
just release-check v0.1.16   # en master, limpio, al día, notas escritas, etiqueta sin usar
just release v0.1.16         # release-check, check, luego etiquetar y enviar la etiqueta
```

En Ubuntu 22.04 la aplicación de escritorio necesita `just webkit_tags= desktop`, porque solo tiene WebKitGTK 4.0.

## Compilación cruzada

| Destino | Desde Linux |
|---|---|
| Línea de órdenes, cualquier plataforma | Sí, `just dist`. Es Go puro. |
| Aplicación de escritorio para Windows | Sí (`wails build -platform windows/amd64`, compilada en el equipo Windows de la publicación; en Windows sobre Arm funciona por emulación) |
| Aplicación Android | Sí, con el SDK de Android: `cd mobile/android && gradle assembleRelease` (vea `mobile/README.md`). |
| Aplicación iOS | No. Necesita Xcode: compílela en un Mac o en el equipo macOS de la integración continua. |
| Aplicación de escritorio para macOS | No. Necesita los marcos de Apple: compílela en un Mac o en el equipo macOS de la integración continua. |

## Incluir Fossil

De forma predeterminada el programa usa el `fossil` de su `PATH`. Una compilación con `-tags bundled` incorpora Fossil, lo desempaqueta en `~/.configmagic/bin/` al primer uso y no necesita nada instalado.

1. Ponga el ejecutable oficial de Fossil de cada destino en `fossil-bin/` (no se confirma), con el nombre `fossil-<so>-<arq>` (`.exe` en Windows), por ejemplo `fossil-linux-amd64`. Un `fossil-bin/SHA256SUMS` opcional se comprueba.
2. Ejecute `just dist-bundled`. Los destinos sin archivo se compilan sin Fossil.
3. Para la aplicación de escritorio, copie el archivo a `internal/fossilbin/blobs/` y añada `bundled` a los `-tags` de Wails.

`scripts/fetch-fossil.sh VERSIÓN` hace el paso 1 para las publicaciones: descarga los archivos oficiales y los verifica con los hashes de `scripts/fossil-sha256.txt`. Una plataforma sin hash se omite. Rellene el archivo con `scripts/fetch-fossil.sh --print-hashes VERSIÓN`, compare con la [página de descargas de Fossil](https://fossil-scm.org/home/uv/download.html) y confirme.

Fossil tiene licencia BSD de 2 cláusulas, que exige que su texto viaje con los binarios: `licenses/FOSSIL-LICENSE.txt` se adjunta a cada publicación como `FOSSIL-LICENSE.txt`. La compilación de Windows arm64 incluye el archivo oficial `fossil-win-arm`; se compila, pero el autor nunca la ha ejecutado en una máquina Windows arm64.

## Publicar

1. Escriba las notas en `.github/release-notes/<etiqueta>.md`, en inglés y francés.
2. Etiquete y envíe: `git tag -a v0.1.2 -m "ConfigMagic v0.1.2"` y luego `git push origin v0.1.2`.
3. El flujo `release` prueba, compila la línea de órdenes para seis plataformas y las aplicaciones de escritorio para Windows, Linux y macOS, añade `SHA256SUMS.txt` y publica una versión en GitHub con esas notas. Ejecútelo a mano desde la pestaña Actions (con un nombre de etiqueta) para reconstruir una etiqueta existente.

Las aplicaciones de escritorio no están firmadas, y la de macOS solo lleva firma ad hoc.

## La aplicación de escritorio para macOS es opcional

Las compilaciones de etiqueta producen los programas de línea de órdenes y las aplicaciones de escritorio de Windows y Linux. Los equipos macOS de GitHub suelen escasear, así que la aplicación de macOS solo se compila bajo petición y nunca bloquea una publicación: *Actions → release → Run workflow*, indique la etiqueta existente y marque **macos**. La lista de aplicaciones de escritorio está en `.github/desktop-matrix.json`. Sin la aplicación de macOS, las notas dicen que los usuarios de macOS ejecuten `configmagic gui`.

## Traducir la aplicación

Las traducciones de la aplicación viven en un archivo por idioma, `web/i18n/fr.json`, `ru.json`, `ar.json` y `es.json`: a la izquierda el texto en inglés (es la clave), a la derecha la traducción. Para añadir un idioma, añada `<código>.json`, ponga el código en `Languages` en `web/web.go` y en `LANGS` en `web/index.html`, y añada su nombre a los menús de idioma. La página y el menú nativo del escritorio lo leen, y el inglés es el respaldo. `go test ./web` falla, nombrando el texto, cuando una etiqueta, un texto de ayuda de un campo, un mensaje `t('…')` o `toast('…')` o una entrada de menú no tiene traducción en algún idioma. Un texto que se lee igual en francés (un nombre) va en `notTranslated` en `web/i18n_test.go`. Los mensajes compuestos por trozos (`${…}`) no se comprueban: traduzca sus partes fijas.

Los mensajes de error tienen sus propios archivos, `web/i18n/errors.<idioma>.json`: la clave es la cadena de formato de Go del error y el valor la traducción, con `%s` para cada dato. `go test ./web` falla cuando un error de `internal/core` o `internal/sso` no tiene ninguno.
