<p align="center">
  <a href="https://hypehost.com.br/">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="docs/assets/hypehost-wordmark.png">
      <img src="docs/assets/hypehost-mark.png" height="52" alt="HypeHost">
    </picture>
  </a>
</p>

<h1 align="center">HypeHost CLI</h1>

<p align="center">
  Administra tus servidores en la nube y consulta tus servidores bare metal, notificaciones y solicitudes de soporte desde la terminal.
</p>

<p align="center">
  <a href="https://github.com/jeskesolutions/hypehost-cli/releases">versiones</a>
  · Linux, FreeBSD y Windows
  · cero telemetría
</p>

<p align="center">
  <a href="README.md">Português (Brasil)</a> · <a href="README.en.md">English</a> · <strong>Español</strong>
</p>

## instalación

El instalador descarga el binario AMD64 o ARM64 de la [última versión estable](https://github.com/jeskesolutions/hypehost-cli/releases/latest) y verifica su suma SHA-256 antes de instalarlo.

### linux y freebsd

**con curl**

```sh
curl -fsSL https://github.com/jeskesolutions/hypehost-cli/releases/latest/download/install.sh | sh
```

**con wget**

```sh
wget -O- https://github.com/jeskesolutions/hypehost-cli/releases/latest/download/install.sh | sh
```

El binario se instala en `~/.local/bin`. Añade ese directorio al `PATH` de tu sesión y consulta tu perfil.

```sh
export PATH="$HOME/.local/bin:$PATH"
hypehost-cli me
```

### windows

En PowerShell, descarga el instalador con `curl.exe` o `wget.exe`.

```powershell
curl.exe -fsSL https://github.com/jeskesolutions/hypehost-cli/releases/latest/download/install.ps1 -o install.ps1
```

```powershell
wget.exe -O install.ps1 https://github.com/jeskesolutions/hypehost-cli/releases/latest/download/install.ps1
```

Ejecuta el instalador y añade el directorio del binario al `PATH` de tu sesión.

```powershell
powershell.exe -NoProfile -ExecutionPolicy Bypass -File .\install.ps1
$env:Path = "$env:LOCALAPPDATA\hypehost-cli\bin;$env:Path"
hypehost-cli me
```

## actualización

Ejecuta el siguiente comando para actualizar el binario instalado a la última versión estable.

```sh
hypehost-cli update
```

El comando usa la versión pública de GitHub y verifica la suma SHA-256 del binario antes de instalarlo. Puedes ejecutarlo antes de la configuración inicial. Usa `--return json` para leer el resultado en scripts.

Para exigir también la atestación de la CI, inicia sesión con [GitHub CLI](https://cli.github.com/) y ejecuta `HYPEHOST_VERIFY_PROVENANCE=1 hypehost-cli update` en Linux o FreeBSD. En PowerShell, define `$env:HYPEHOST_VERIFY_PROVENANCE = '1'` antes de ejecutar `hypehost-cli update`. En Windows, el ejecutable anterior puede quedar en `hypehost-cli.exe.update-backup` hasta el siguiente reemplazo.

## primer uso

La primera vez que ejecutes el CLI en una terminal, verás **configuración inicial** y el asistente te guiará por los pasos pendientes.

1. Elige un idioma con las flechas y pulsa `enter`.
2. Cuando el CLI abra la [página de tokens de HypeHost](https://app.hypehost.com.br/user/api-tokens), crea un token con los permisos que necesitas y cópialo.
3. Pega el token en el campo oculto de la terminal y pulsa `enter` para terminar.

## comandos

Ejecuta `hypehost-cli` en una terminal para abrir el menú. Usa las flechas para navegar, `enter` para abrir un grupo o seleccionar un comando y `esc` para volver. Completa los argumentos y opciones que necesites y selecciona **ejecutar**. Usa `hypehost-cli --help` para ver la lista en texto.

Antes de ejecutar un comando de la API, el CLI consulta `GET /api/client/v1/me` para validar el token. En la terminal, te saluda por tu nombre y anuncia la acción. Si la consulta falla, el CLI se detiene antes de ejecutar la acción.

| comando | resultado |
| --- | --- |
| `hypehost-cli me` | muestra tu nombre, correo electrónico y los datos disponibles para tu token. |
| `hypehost-cli cloud list` | lista tus servidores en la nube. |
| `hypehost-cli cloud show a1b2c3d4` | muestra los detalles de un servidor en la nube. |
| `hypehost-cli baremetal list` | lista tus servidores bare metal. |
| `hypehost-cli notifications list` | lista tus notificaciones sin leer. |
| `hypehost-cli tickets list` | lista tus solicitudes de soporte. |
| `hypehost-cli config` | muestra la ubicación del archivo de configuración y las preferencias guardadas. |
| `hypehost-cli` | abre el menú interactivo de comandos y subcomandos. |

Sustituye los identificadores de ejemplo por los que devuelven los comandos de listado. Usa `--help` con cualquier subcomando para ver sus argumentos y opciones.

```sh
hypehost-cli cloud list --page 1 --per-page 15
hypehost-cli cloud metrics a1b2c3d4 --timeframe week
hypehost-cli tickets show 123
```

<details>
<summary>catálogo de comandos de la API</summary>

| grupo | subcomandos |
| --- | --- |
| `notifications` | `list`, `read`, `read-all` |
| `cloud` | `list`, `show`, `power`, `hostname`, `volumes`, `activities`, `resources`, `metrics` |
| `cloud network` | `show`, `primary`, `reverse`, `bgp` |
| `cloud access` | `show`, `password`, `console` |
| `cloud reinstall` | `options`, `run` |
| `cloud firewall` | `show`, `create`, `batch`, `options`, `reorder`, `update`, `toggle`, `delete`, `flush` |
| `cloud rescue` | `show`, `enable`, `disable`, `execute` |
| `cloud backups` | `list`, `create`, `restore`, `restore-status`, `delete` |
| `baremetal` | `list`, `show`, `hardware` |
| `baremetal network` | `show`, `reverse` |
| `tickets` | `list`, `show` |

La disponibilidad de las rutas de la API v1 depende de la instancia y de los permisos del token. Para operaciones con cuerpo JSON, usa `--body-file archivo.json` o `--body-file -` para leer desde stdin. Las opciones indicadas en el comando tienen prioridad sobre los valores del archivo. Incluye `password` y `password_confirmation` en el cuerpo JSON para cambiar la contraseña o reinstalar el sistema. Al restaurar una copia de seguridad, `--confirm` autoriza sobrescribir los datos actuales.

</details>

## formatos de salida

Por defecto, el CLI muestra el banner y la respuesta en texto. Usa `--return` para escribir JSON, YAML o TOML en stdout y redirigir el resultado o pasarlo a otro comando.

```sh
hypehost-cli me --return json
hypehost-cli baremetal hardware b2c3d4e5 --return yaml
hypehost-cli notifications list --return toml
```

En TOML, las listas del nivel superior quedan bajo la clave `data` y se omiten los campos `null`. La salida de texto muestra tamaños y tasas con unidades fáciles de leer, como `80 GiB` y `100 Mbit/s`. La salida estructurada contiene los valores numéricos de la API.

## configuración

En Linux y FreeBSD, el archivo de configuración está en `~/.config/hypehost-cli/config.toml` y respeta `XDG_CONFIG_HOME`. En Windows está en `%APPDATA%\hypehost-cli\config.toml`.

```sh
hypehost-cli config set --language es --return-type text
hypehost-cli config set --url https://app.hypehost.com.br/api/client
hypehost-cli config set --token
hypehost-cli config set --protect-token
```

Los idiomas disponibles son portugués de Brasil (`pt-BR`), español (`es`) e inglés (`en`). La opción `--return` tiene prioridad sobre el formato guardado.

Por defecto, el CLI guarda el token en texto plano en `token`. La opción `--protect-token` protege el token guardado con una contraseña y almacena el valor cifrado con AES-256-GCM en `token_encrypted`. Usa `hypehost-cli config set --token --protect-token` para proteger un token nuevo al guardarlo. El CLI solicita la contraseña para cargar un token protegido. Para volver a guardarlo en texto plano, ejecuta `hypehost-cli config set --protect-token=false` e introduce tu contraseña actual.

| variable | efecto |
| --- | --- |
| `HYPEHOST_API_URL` | sustituye la URL base de la API guardada. |
| `HYPEHOST_API_TOKEN` | proporciona un token bearer con prioridad sobre el token guardado. |
| `HYPEHOST_LANG` | sustituye el idioma guardado. |
| `HYPEHOST_CONFIG_PASSPHRASE` | proporciona la contraseña para proteger o desbloquear el token en scripts. |
| `HYPEHOST_DEBUG_LOG` | guarda el diagnóstico HTTP en un archivo separado en la ruta indicada. |

## registros y colores

En la terminal, los errores aparecen en rojo, las confirmaciones en verde, los avisos en amarillo y los mensajes de depuración en magenta. Usa `hypehost-cli me --debug` para ver el diagnóstico HTTP en stderr. Los registros HTTP incluyen el método, el patrón de la ruta, el estado, la duración y el resultado. La salida de `--return` sigue disponible en stdout para los scripts.

Activa el registro en archivo desde la configuración para guardar los registros de los comandos.

```sh
hypehost-cli config set --log-to-file
```

El CLI escribe un registro JSON por línea en `~/.config/hypehost-cli/hypehost-cli.log` en Linux y FreeBSD, respetando `XDG_CONFIG_HOME`, y en `%APPDATA%\hypehost-cli\hypehost-cli.log` en Windows. Al activar el registro en archivo, `--debug` guarda allí el diagnóstico HTTP. Para desactivarlo, ejecuta `hypehost-cli config set --log-to-file=false`.

### HTTP 403 al consultar la API

Cuando la API devuelve HTTP 403 para el token guardado, el CLI elimina esa credencial de la configuración local y muestra en rojo el comando para reactivar el acceso. Guarda un token válido con `hypehost-cli config set --token` o usa `--protect-token` para proteger el nuevo token con una contraseña. Si la credencial provino de `HYPEHOST_API_TOKEN`, actualiza esa variable.

Ejecuta `hypehost-cli me --debug` para ver el estado y el resultado de la solicitud. El resultado `cloudflare_challenge` indica que Cloudflare devolvió un desafío de navegador en lugar de la respuesta de la API. El administrador de la zona puede encontrar el evento de `/api/client/v1/me` en Security Events y revisar la política de desafíos para el tráfico de la API. [Cómo identifica Cloudflare las respuestas de desafío](https://developers.cloudflare.com/cloudflare-challenges/challenge-types/challenge-pages/detect-response/)

## versión y procedencia

Define `HYPEHOST_VERSION` para elegir una etiqueta publicada y `HYPEHOST_INSTALL_DIR` para cambiar el directorio de instalación. El instalador de PowerShell también acepta `-Version` y `-InstallDir`.

Para verificar el instalador antes de ejecutarlo, descarga el archivo de una etiqueta específica y comprueba su atestación con [GitHub CLI](https://cli.github.com/) tras iniciar sesión. Sustituye `v0.1.0` en el ejemplo por una etiqueta publicada. Al definir `HYPEHOST_VERIFY_PROVENANCE=1`, también se exige la atestación del binario antes de instalarlo.

```sh
curl -fsSL https://github.com/jeskesolutions/hypehost-cli/releases/download/v0.1.0/install.sh -o install.sh &&
  gh attestation verify ./install.sh --repo jeskesolutions/hypehost-cli \
    --signer-workflow jeskesolutions/hypehost-cli/.github/workflows/ci.yml \
    --source-ref refs/tags/v0.1.0 --deny-self-hosted-runners &&
  HYPEHOST_VERSION=v0.1.0 HYPEHOST_VERIFY_PROVENANCE=1 sh ./install.sh
```

En Windows, verifica `install.ps1` y define `$env:HYPEHOST_VERIFY_PROVENANCE = '1'` antes de ejecutar el instalador. Usa la misma etiqueta para verificar e instalar.

## desarrollo

Para compilar desde el código fuente, instala [Go 1.27 o posterior](https://go.dev/dl/).

```sh
git clone https://github.com/jeskesolutions/hypehost-cli.git
cd hypehost-cli
go build -o hypehost-cli .
./hypehost-cli me
```

En Windows, compila con `go build -o hypehost-cli.exe .` y ejecuta `.\hypehost-cli.exe me`.

```sh
goimports -w -local github.com/jeskesolutions/hypehost-cli main.go internal pkg
golangci-lint run ./...
go test ./...
```

El ejecutable incorpora los catálogos TOML de [`internal/i18n/locales`](internal/i18n/locales). Las categorías de error reutilizables están en [`pkg/errors`](pkg/errors). Consulta las pautas del proyecto en [`AGENTS.md`](AGENTS.md).

La [CI](.github/workflows/ci.yml) ejecuta pruebas en Linux y Windows, compila los seis binarios y genera atestaciones para los artefactos. El [flujo de publicación](.github/workflows/release.yml) publica los binarios, instaladores, la licencia y `checksums.txt` para las etiquetas de commits de `main`. Las etiquetas con sufijo, como `v0.1.0-rc.1`, generan versiones preliminares.

## licencia

[Apache License 2.0](LICENSE).
