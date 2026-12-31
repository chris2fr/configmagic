# Mapa de la aplicación de escritorio

Todas las pantallas de la aplicación de escritorio y las pestañas que hay dentro. Las mismas pantallas se abren en un navegador con `configmagic webapp`. Cómo usarlas: [Trabajar con los archivos](start/app.md).

```text
Configmagic
│
├── Pestañas: [Bienvenida] · [un proyecto] · [otro] …      ⧉ a una ventana propia
├── Barra de herramientas (sigue a la pestaña)
├── Menús: Proyecto · Hub · Administración · Editar · Ver · Ventana · Ayuda
│
├── Bienvenida
│   ├── ☰ Lugares (a la izquierda)
│   │   ├── Mis proyectos ........... aquellos de cuyo equipo forma parte
│   │   ├── Local ................... este equipo: Nuevo proyecto · Abrir carpeta · Importar
│   │   └── Hub ..................... Públicos · Protegidos · Privados (con la sesión iniciada)
│   ├── Proyectos recientes
│   └── Arriba a la derecha: ayuda, chat, idioma, ⚙ Ajustes, 👤 Mi cuenta
│
└── La pestaña de un proyecto
    ├── Vistas: Tickets · Wiki · Foro · Chat · Descargas · Archivos · Historial · Ramas · Etiquetas · CMDB (Local, alfa)
    ├── [Remoto] ..................... el proyecto en el servidor · Interfaz Fossil
    ├── [Local] ...................... la copia de este equipo · Interfaz Fossil
    │   └── Archivos → Carpeta de trabajo: Archivos · Añadir · Confirmar · Ramas y etiquetas
    └── La ventana del engranaje: General · Administración del proyecto · Sincronización · Ajustes locales
```

`[ ]` indica una pestaña. Una vista solo aparece si el proyecto la tiene y usted puede verla. Un proyecto que no está en este ordenador muestra solo **Remoto** y **Ajustes**.
