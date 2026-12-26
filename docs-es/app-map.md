# Mapa de la aplicación de escritorio

Todas las pantallas de la aplicación de escritorio y las pestañas que hay dentro. Las mismas pantallas se abren en un navegador con `configmagic gui`. Cómo usarlas: [Trabajar con los archivos](start/app.md).

```text
ConfigMagic
│
├── Pantalla de inicio (botones)
│   ├── Pantalla de inicio ......... pulse el logotipo, proyectos recientes
│   ├── Proyectos, en pestañas de carpeta
│   │   ├── [Local]          los de este ordenador · Nuevo proyecto · Abrir carpeta · Importar archivo · carpeta raíz
│   │   ├── [Público]        los del Hub · Clonar por dirección
│   │   ├── [Protegido]      con sesión iniciada · Pedir un proyecto nuevo · Clonar por dirección
│   │   └── [Privado]        con sesión iniciada · Pedir un proyecto nuevo · Clonar por dirección
│   ├── Iniciar sesión en el Hub .... solo mientras no haya sesión
│   ├── ⚙ (arriba a la derecha) Ajustes de ConfigMagic
│   │   ├── [Ajustes locales de todo el sistema]  idioma, apariencia, carpetas, gestor de archivos,
│   │   │                                         intervalo de sincronización, actualizaciones, CMDB, Pedidos, Fossil
│   │   └── [Ajustes de todo el Hub]              abrir la administración del Hub,
│   │                                             nombre de dominio del Hub (opcional)
│   ├── 👤 (arriba a la derecha) Mi cuenta .. sus proyectos, enlaces útiles, entrar y salir
│   └── Abrir en el navegador
│
├── Un proyecto abierto
│   │
│   ├── Pantalla de inicio del proyecto, barra superior
│   │   ├── ← ConfigMagic
│   │   ├── Tickets · Wiki · Foro · Chat · Descargas · Archivos · Historial · Ramas · Etiquetas
│   │   ├── Chat (solo en Remoto) · CMDB (solo en Local, alfa)
│   │   └── Arriba a la derecha: engranaje, icono Sincronizar (luego pregunta por la sincronización automática)
│   ├── [Remoto] ..................... el proyecto en el servidor (Enlazar con el Hub, si no hay) · Interfaz de Fossil
│   ├── [Local] ...................... la copia de este ordenador (Clonar, si no está aquí) · Interfaz de Fossil
│   │   └── Archivos → Directorio de trabajo: Archivos · Añadir · Confirmar · Ramas y etiquetas
│   └── La ventana del engranaje
│       ├── [General] ................ detalles, tema, este ordenador
│       ├── [Admin. del proyecto] .... Cuentas · Solicitudes de acceso · Abrir en hub.configmagic.com/admin
│       ├── [Sincronización] ......... sincronización automática y su comprobación, dirección del servidor,
│       │                              Enviar · Recibir
│       └── [Ajustes locales] ........ archivo de repositorio, usuario predeterminado, archivos ignorados,
│                                      abrir la carpeta con, guardar una copia, mover, usar otro
│
└── Menús (Archivo, Ver, Sitios, Ayuda)   las mismas pantallas, más Gestionar proyectos y Acerca de
```

`[ ]` indica una pestaña. Una vista solo aparece si el proyecto la tiene y usted puede verla. Un proyecto que no está en este ordenador muestra solo **Remoto** y **Ajustes**.
