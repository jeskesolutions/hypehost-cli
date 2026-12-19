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
  Gerencie seus servidores cloud e consulte bare metal, notificações e tickets pelo terminal.
</p>

<p align="center">
  <a href="https://github.com/jeskesolutions/hypehost-cli/releases">releases</a>
  · Linux, FreeBSD e Windows
  · zero telemetria
</p>

<p align="center">
  <strong>Português (Brasil)</strong> · <a href="README.en.md">English</a> · <a href="README.es.md">Español</a>
</p>

## instalação

### Linux e FreeBSD

```sh
curl -fsSL https://github.com/jeskesolutions/hypehost-cli/releases/latest/download/install.sh | sh
```

Com `wget`, use `wget -O- https://github.com/jeskesolutions/hypehost-cli/releases/latest/download/install.sh | sh`.

O instalador adiciona o diretório do binário ao `PATH` na configuração do shell. Execute o comando exibido ao final ou reabra o terminal.

### Windows (PowerShell)

```powershell
curl.exe -fsSL https://github.com/jeskesolutions/hypehost-cli/releases/latest/download/install.ps1 -o install.ps1
powershell.exe -NoProfile -ExecutionPolicy Bypass -File .\install.ps1
$env:Path = "$env:LOCALAPPDATA\hypehost-cli\bin;$env:Path"
```

## uso

Execute `hypehost-cli` para abrir o menu. No primeiro acesso, escolha o idioma, crie um token com as permissões que você vai usar e cole-o no terminal. [Página de tokens da HypeHost](https://app.hypehost.com.br/user/api-tokens)

No menu, o resultado aparece na mesma tela. Use as setas para rolar e `Esc` para voltar à lista de comandos. Selecione um serviço Cloud ou Bare Metal com `Enter` no campo de serviço vazio ou digite o ID diretamente.

```sh
hypehost-cli me
hypehost-cli cloud list
hypehost-cli baremetal list
hypehost-cli notifications list
hypehost-cli tickets list
```

Os IDs de serviços, notificações, regras de firewall, backups, restaurações e tickets usam os 8 caracteres hexadecimais do primeiro grupo do UUIDv4, como em `hypehost-cli cloud show a1b2c3d4`.

Use `hypehost-cli --help` para listar os comandos ou acrescente `--help` ao subcomando desejado. Para atualizar o binário, execute `hypehost-cli update`. A saída estruturada aceita `--return json`, `--return yaml` e `--return toml`. Falhas retornam `error.message` e, quando houver um status HTTP, `error.http_status`.

Para desinstalar, execute `hypehost-cli uninstall`. O token e as preferências ficam disponíveis para reinstalação.

## configuração

`hypehost-cli config` mostra as preferências e a localização do arquivo. As variáveis `HYPEHOST_API_URL`, `HYPEHOST_API_TOKEN` e `HYPEHOST_LANG` têm prioridade sobre os valores salvos.

O token é salvo em texto simples por padrão. Use `hypehost-cli config set --token` para trocá-lo ou `hypehost-cli config set --protect-token` para protegê-lo com senha.

Use `--debug` para diagnóstico HTTP. Para salvar os registros na pasta de configuração, execute `hypehost-cli config set --log-to-file`.

## desenvolvimento

Com Go 1.27 ou mais recente, use `go build .` para compilar e `go test ./...` para rodar os testes. Execute o binário compilado diretamente para conferir as mensagens e os códigos de saída do CLI. [Orientações do projeto](AGENTS.md)

## licença

[Apache License 2.0](LICENSE).
