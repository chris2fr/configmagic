# Desplegar

El sitio de administración debe estar detrás del mismo inicio de sesión que los proyectos. Con el inicio de sesión por cabecera confía en una cabecera, y solo de los proxies que usted nombre (de forma predeterminada esta máquina), así que nada salvo el proxy debe alcanzarlo. La misma línea de órdenes sirve con `configmagic-server run` (vea [configmagic-server](server.md)), que además puede iniciar la sesión de las personas con `oidc` y ejecutar los servicios de cuentas, página de solicitudes y lista de servidores; si su proxy está en otra máquina, añada `--trusted-proxy`.

## Forma

```
navegador ── HTTPS ── Caddy ── nginx (auth_request) ── configmagic serve-admin  (127.0.0.1:8099)
                                        │
                                        └─ oauth2-proxy ── Keycloak
```

1. El proxy autentica a la persona con Keycloak.
2. El proxy pone en `X-Forwarded-Email` el correo verificado, **sustituyendo** cualquier cosa que enviara el cliente.
3. `serve-admin` lee esa cabecera y compara el correo con `--admins` y con los usuarios Fossil del proyecto.

## Fragmento de nginx (ilustración)

```nginx
location / {
    auth_request /oauth2/auth;
    auth_request_set $email $upstream_http_x_auth_request_email;
    proxy_set_header X-Forwarded-Email $email;   # sobrescribe el valor del cliente
    proxy_pass http://127.0.0.1:8099;
}
```

Más seguro que un puerto al que llega cualquier cuenta de la máquina: `--listen unix:/run/configmagic/admin.sock` y `proxy_pass http://unix:/run/configmagic/admin.sock;`. El socket tiene modo `0660`: solo se conecta el grupo del servicio, donde se pone el proxy.

Ejecute oauth2-proxy con `--set-xauthrequest` para que devuelva el correo. Use un cliente dedicado al sitio de administración y una lista de admitidos más estrecha que la de los proyectos.

## Servicio

Un usuario de sistema dedicado que pueda leer y escribir los repositorios y las listas, y nada más:

```ini
[Service]
User=configmagic
ExecStart=/usr/local/bin/configmagic serve-admin --repos /var/fossil --emails-dir /etc/configmagic/emails --admins /etc/configmagic/admins.txt --audit /var/log/configmagic-admin.log
Restart=on-failure
```

El programa usa Fossil: la copia incluida, `CONFIGMAGIC_FOSSIL` o `fossil` en el PATH.

**El usuario del servicio necesita una carpeta personal en la que pueda escribir.** Fossil se niega a funcionar con un `HOME` sin escritura («home directory ... must be writeable»), como el `/var/empty` de un usuario de sistema. Ponga `HOME` en la carpeta de estado del servicio, por ejemplo `Environment=HOME=/var/lib/configmagic-admin` con `StateDirectory=configmagic-admin`. El programa Fossil extraído del paquete también se guarda ahí.

## Comprobaciones antes de abrirlo

- [ ] El grupo del servicio puede escribir en la **carpeta** de repositorios (modo `2770`): SQLite lo necesita para su archivo de diario.
- [ ] El usuario del servicio puede escribir en `HOME` (ver arriba).
- [ ] Escucha solo en 127.0.0.1; nada salvo el proxy puede conectar.
- [ ] El proxy sobrescribe `X-Forwarded-Email`. Pruébelo: envíe usted la cabecera desde fuera; no debe tener efecto.
- [ ] `admins.txt` contiene solo personas que deban ver todos los proyectos.
- [ ] Cada proyecto tiene al menos un administrador con `a` o `s`.
- [ ] El servicio puede escribir el archivo de auditoría y este se copia.
- [ ] Los archivos de repositorio y las listas están en la copia de seguridad.

## Lo comprobado en un servidor real, y lo que no

Comprobado (despliegue de diciembre de 2026): inicio de sesión con Keycloak y oauth2-proxy, la cabecera de correo que llega al sitio, la prueba de cabecera falsificada (una cabecera enviada desde fuera no tiene efecto), cambiar permisos, añadir un correo admitido (oauth2-proxy se reinicia y la cuenta Fossil se crea en segundos) y un cierre de sesión completo con un `/logout` que pasa por el proxy hasta Keycloak.

Aún sin comprobar: aplicar un tema a un proyecto en uso, y Fossil 2.28 con el tema (probado en 2.23).
