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

### Linux y FreeBSD

```sh
curl -fsSL https://github.com/jeskesolutions/hypehost-cli/releases/latest/download/install.sh | sh
```

Con `wget`, usa `wget -O- https://github.com/jeskesolutions/hypehost-cli/releases/latest/download/install.sh | sh`.

El instalador añade el directorio del binario al `PATH` en la configuración del shell. Ejecuta el comando que muestra al final o vuelve a abrir la terminal.

### Windows (PowerShell)

```powershell
curl.exe -fsSL https://github.com/jeskesolutions/hypehost-cli/releases/latest/download/install.ps1 -o install.ps1
powershell.exe -NoProfile -ExecutionPolicy Bypass -File .\install.ps1
$env:Path = "$env:LOCALAPPDATA\hypehost-cli\bin;$env:Path"
```

## uso

Ejecuta `hypehost-cli` para abrir el menú. En el primer uso, elige el idioma, crea un token con los permisos que necesites y pégalo en la terminal. [Página de tokens de HypeHost](https://app.hypehost.com.br/user/api-tokens)

Los resultados aparecen en la misma pantalla. Usa las flechas para desplazarte y `Esc` para volver a la lista de comandos. Pulsa `Enter` en el campo de servicio vacío para elegir un servicio Cloud o Bare Metal, o ingresa su ID directamente.

```sh
hypehost-cli me
hypehost-cli cloud list
hypehost-cli baremetal list
hypehost-cli notifications list
hypehost-cli tickets list
```

Los IDs de servicios, notificaciones, reglas de firewall, copias de seguridad, restauraciones y tickets usan los 8 caracteres hexadecimales del primer grupo de un UUIDv4, como en `hypehost-cli cloud show a1b2c3d4`.

Usa `hypehost-cli --help` para listar los comandos o añade `--help` al subcomando que quieras consultar. Ejecuta `hypehost-cli update` para actualizar el binario. Para obtener una salida estructurada, usa `--return json`, `--return yaml` o `--return toml`. Los errores devuelven `error.message` y, cuando hay un estado HTTP, `error.http_status`.

Ejecuta `hypehost-cli uninstall` para eliminar el ejecutable. El token y las preferencias se conservan para una futura instalación.

## configuración

`hypehost-cli config` muestra las preferencias y la ubicación del archivo. Las variables de entorno `HYPEHOST_API_URL`, `HYPEHOST_API_TOKEN` y `HYPEHOST_LANG` tienen prioridad sobre los valores guardados.

El CLI guarda el token en texto plano por defecto. Usa `hypehost-cli config set --token` para reemplazarlo o `hypehost-cli config set --protect-token` para protegerlo con una contraseña.

Usa `--debug` para ver el diagnóstico HTTP. Ejecuta `hypehost-cli config set --log-to-file` para guardar los registros en el directorio de configuración.

## desarrollo

Con Go 1.27 o posterior, ejecuta `go build .` para compilar y `go test ./...` para ejecutar las pruebas. Ejecuta directamente el binario compilado para comprobar los mensajes y códigos de salida del CLI. [Guía del proyecto](AGENTS.md)

## licencia

[Apache License 2.0](LICENSE).
