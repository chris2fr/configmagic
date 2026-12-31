# Logotipos y lenguaje visual

Qué significa cada dibujo de Configmagic y cómo se combinan.

## El logotipo: el gato

![El gato de Configmagic con su sombrero a rayas y su bastón](img/logo.svg){ width="140" } ![La cabeza del gato](img/icon.svg){ width="72" }

El gato es Configmagic: el guía, con un sombrero alto a rayas, sobre una tarjeta plateada con un filete verde pálido. El **logotipo completo** (gato y bastón) es para el sitio web, el README y la ventana Acerca de; la **cabeza** es el icono de la aplicación, de la extensión del navegador, de la extensión de VS Code y de la pestaña del navegador. A 16 píxeles la cabeza no lleva tarjeta.

Los originales están en `branding/`; `scripts/make-logo.py` escribe las copias (véase `branding/README.md`).

## Los cuatro animales

| | Animal | Su tema |
|---|---|---|
| ![Mariquita](img/ladybug.svg){ width="56" } | Mariquita | los primeros pasos; en los dibujos, un cambio que encontrar |
| ![Gato](img/cat.svg){ width="56" } | Gato | un proyecto |
| ![Ratón](img/mouse.svg){ width="56" } | Ratón | pedir: un acceso, un proyecto |
| ![Perro](img/dog.svg){ width="56" } | Perro | la administración; en los dibujos, usted trabajando |

Cada vista muestra su animal, y cada animal abre una breve página de ayuda (**F1** o **?**).

## Marcas de proyecto: dónde está un proyecto

La marca de un proyecto se lee por capas: su **forma** dice dónde está, su **color** y su **letra o logotipo** dicen qué proyecto es, y el **signo de al lado** dice quién puede leerlo.

| Marca | Dónde está el proyecto |
|---|---|
| ![Una carpeta: solo en este equipo](img/mark-here.svg){ width="44" } | Una carpeta: solo en este equipo |
| ![Un cilindro: solo en el Hub](img/mark-hub.svg){ width="44" } | Un cilindro: solo en el Hub |
| ![Una carpeta en pie dentro de un cilindro: en ambos, sincronizado](img/mark-synchronised.svg){ width="44" } | Una carpeta en pie dentro de un cilindro: en ambos, sincronizado |

El color es el que eligió el proyecto; si no, su nombre da uno, el mismo en todas partes. El logotipo propio de un proyecto sustituye a la letra. Los contornos son oscuros en tema claro y claros en tema oscuro; la cara superior del cilindro es algo más clara, salvo detrás de la pestaña de la carpeta.

## Quién puede leerlo

Un signo y un color cada uno. En las listas el signo va relleno; junto al nombre de un proyecto abierto va en líneas.

| Signo | Significado |
|---|---|
| ![Local (gris, pantalla blanca): solo en este equipo, sin servidor](img/sign-local.svg){ width="28" } | Local (gris, pantalla blanca): solo en este equipo, sin servidor |
| ![Público (globo verde): cualquiera puede leer](img/sign-public.svg){ width="28" } | Público (globo verde): cualquiera puede leer |
| ![Protegido (grupo amarillo): cualquiera con sesión iniciada](img/sign-protected.svg){ width="28" } | Protegido (grupo amarillo): cualquiera con sesión iniciada |
| ![Privado (candado rojo): solo las personas de su lista](img/sign-private.svg){ width="28" } | Privado (candado rojo): solo las personas de su lista |

## Los lugares de la pestaña Bienvenida

Las mismas formas y colores: una carpeta para este equipo, un cilindro para el Hub, verde, amarillo y rojo para público, protegido y privado.

| | Lugar |
|---|---|
| ![Mis proyectos: un cilindro a rayas de los cuatro colores](img/place-mine.svg){ width="28" } | Mis proyectos: un cilindro a rayas de los cuatro colores |
| ![Local: una carpeta blanca](img/place-local.svg){ width="28" } | Local: una carpeta blanca |
| ![Públicos: un cilindro verde](img/place-public.svg){ width="28" } | Públicos: un cilindro verde |
| ![Protegidos: un cilindro amarillo](img/place-protected.svg){ width="28" } | Protegidos: un cilindro amarillo |
| ![Privados: un cilindro rojo](img/place-private.svg){ width="28" } | Privados: un cilindro rojo |

## Cómo sigue una copia al Hub

| Signo | Significado |
|---|---|
| ![Sincroniza cada cierto tiempo](img/sync-every.svg){ width="28" } | Sincroniza cada cierto tiempo |
| ![Sincroniza en cada confirmación (flechas con un punto)](img/sync-commit.svg){ width="28" } | Sincroniza en cada confirmación (flechas con un punto) |
| ![Sincronización automática desactivada](img/sync-off.svg){ width="28" } | Sincronización automática desactivada |
| ![Falta la carpeta](img/sync-missing.svg){ width="28" } | Falta la carpeta |
| ![Solo en este equipo](img/sign-local.svg){ width="28" } | Solo en este equipo |

## Barra de herramientas

| | Botón |
|---|---|
| ![Nuevo proyecto](img/tool-new.svg){ width="24" } | Nuevo proyecto |
| ![Abrir carpeta](img/tool-open.svg){ width="24" } | Abrir carpeta |
| ![Clonar](img/tool-clone.svg){ width="24" } | Clonar |
| ![Importar archivo](img/tool-import.svg){ width="24" } | Importar archivo |
| ![Sincronizar](img/tool-sync.svg){ width="24" } | Sincronizar |
| ![Confirmar](img/tool-commit.svg){ width="24" } | Confirmar |
| ![Chat](img/tool-chat.svg){ width="24" } | Chat |
| ![Interfaz Fossil](img/tool-fossil.svg){ width="24" } | Interfaz Fossil |
| ![Mover a otra ventana](img/tool-window.svg){ width="24" } | Mover a otra ventana |

## Otros signos

- El **pequeño esqueleto de pez** de un botón **Interfaz Fossil** es el logotipo de Fossil: señala la salida de Configmagic hacia las páginas de Fossil.
- El **filete verde** bajo la barra de menús está en todos los sitios de Configmagic.
- En el teléfono, los proyectos vienen del Hub: llevan la marca del cilindro.

## Reglas

- Un solo significado por forma y por color: un dibujo nuevo no reutiliza el verde, el amarillo o el rojo para otra cosa.
- Un signo nunca es la única manera de decir algo: cada uno tiene un texto emergente y un nombre para lectores de pantalla.
- La misma marca para el mismo proyecto en todas partes: pestañas, listas, título del proyecto.
